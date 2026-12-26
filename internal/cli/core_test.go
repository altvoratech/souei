package cli

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/history"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/scan"
	"github.com/altvoratech/souei/internal/testkit"
	"github.com/altvoratech/souei/internal/ui/store"
	"github.com/altvoratech/souei/skills"
)

func TestHistoryAndHTML(t *testing.T) {
	root := testkit.Dir(t, map[string]string{"a.ts": "import './b'", "b.ts": "", "c.ts": ""})
	for _, target := range []string{"b", "b", "c"} {
		if err := os.WriteFile(filepath.Join(root, "a.ts"), []byte("import './"+target+"'"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := Run([]string{"scan", "--note", "</script><script>bad()", "--out", filepath.Join(root, "result"), root}); err != nil {
			t.Fatal(err)
		}
	}
	var p project.Project
	if err := files.ReadJSON(filepath.Join(root, "result", "souei.json"), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Files) != 3 {
		t.Fatalf("files=%d", len(p.Files))
	}
	if p.Files["a.ts"].Path != "a.ts" || p.Files["b.ts"].Exports == nil {
		t.Fatalf("souei.json did not hydrate file fields: %+v %+v", p.Files["a.ts"], p.Files["b.ts"])
	}
	h := savedHistory(t, filepath.Join(root, "result"))
	if len(h.Snapshots) != 2 {
		t.Fatalf("snapshots=%d", len(h.Snapshots))
	}
	b, err := os.ReadFile(filepath.Join(root, "result", "souei.html"))
	if err != nil || bytes.Contains(b, []byte("</script><script>bad()")) || !bytes.Contains(b, []byte(`\u003c/script\u003e`)) {
		t.Fatalf("invalid HTML: %v", err)
	}
	const startTag = `<script id="souei-data" type="application/json">`
	_, after, ok := bytes.Cut(b, []byte(startTag))
	if !ok {
		t.Fatal("missing embedded map data script tag")
	}
	payload, _, ok := bytes.Cut(after, []byte(`</script>`))
	if !ok {
		t.Fatal("missing closing script tag")
	}
	var htmlProj savedDocument
	if err := json.Unmarshal(payload, &htmlProj); err != nil {
		t.Fatalf("invalid embedded HTML JSON: %v", err)
	}
	if htmlProj.History == nil || len(htmlProj.History.Snapshots) != 2 || len(htmlProj.Files) != 3 {
		t.Fatalf("unexpected embedded HTML payload: %+v", htmlProj.History)
	}
}

func TestAppendPreservesPriorAnalyzerData(t *testing.T) {
	root := testkit.Dir(t, map[string]string{"a.ts": "export const a = 1"})
	out := t.TempDir()
	name := filepath.Join(out, "history.json")
	old := `{"snapshots":[{"id":1,"hash":"old","analyzer":2,"files":{"a.ts":{"role":"module","route":"/","directive":"use client","orphan":true,"reach":"unknown"}}}],"journal":[{"id":1,"hash":"old"}]}`
	if err := os.WriteFile(name, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"scan", "--out", out, root}); err != nil {
		t.Fatal(err)
	}
	h := savedHistory(t, out)
	f := h.Snapshots[0].Files["a.ts"]
	if len(h.Snapshots) != 2 || f.Route != "/" || f.Directive != "use client" || !f.Orphan || f.Reach != "unknown" {
		t.Fatalf("lost historical metadata: %+v", h.Snapshots)
	}
}

func TestCommitHistory(t *testing.T) {
	root := testkit.Dir(t, map[string]string{
		"src/a.ts":                `export { b } from "./b.js"`,
		"src/b.ts":                `export const b = 1`,
		".env":                    "private",
		".claude/skills/guide.md": "instructions",
		"src/.agents/tool.ts":     `import "../a"`,
	})
	out := t.TempDir()
	gitRun := func(args ...string) string { t.Helper(); return testkit.Git(t, root, args...) }
	gitRun("init", "-q")
	gitRun("add", ".")
	gitRun("commit", "-qm", "initial")
	first := gitRun("rev-parse", "HEAD")
	gitRun("mv", "src/b.ts", "src/new name.ts")
	gitRun("commit", "-qm", "rename </script>")
	gitRun("commit", "--allow-empty", "-qm", "same structure")
	head := gitRun("rev-parse", "HEAD")
	if err := os.WriteFile(filepath.Join(root, "src/b.ts"), []byte("export const b = 2\n// local"), 0644); err != nil {
		t.Fatal(err)
	}
	before := gitRun("status", "--porcelain")
	scanHistory := func(options ...string) *history.History {
		t.Helper()
		args := append([]string{"scan", "--root", root, "--out", out}, options...)
		if err := Run(args); err != nil {
			t.Fatal(err)
		}
		return savedHistory(t, out)
	}
	scanHistory("--note", "local")
	h := scanHistory("--commits", "5")
	if len(h.Commits) != 3 || h.Commits[0].Commit != first || h.Commits[2].Commit != head {
		t.Fatalf("unexpected commit selection: %+v", h.Commits)
	}
	a, b, c := h.Commits[0], h.Commits[1], h.Commits[2]
	if len(a.Files) != 2 || len(h.Snapshots[0].Files) != 3 {
		t.Fatal("agent directories must be excluded from Git commits and local scans")
	}
	if !slices.Equal(a.Files["src/a.ts"].Imports, []string{"src/b.ts"}) || len(b.Files["src/a.ts"].Imports) != 0 {
		t.Fatal("historical imports must resolve against their own tree")
	}
	if b.Hash != c.Hash || b.Subject != "rename </script>" || b.Files["src/new name.ts"].Lines != 1 || len(b.Files) != 2 {
		t.Fatal("expected two distinct commits with the same mapped structure")
	}
	if len(h.Snapshots) != 1 || h.Snapshots[0].Note != "local" || h.Snapshots[0].Files["src/b.ts"].Lines != 2 {
		t.Fatal("lost working tree snapshot or note")
	}
	if len(scanHistory("--commits", "2").Commits) != 2 || len(scanHistory().Commits) != 2 {
		t.Fatal("expected the most recent selection to persist across normal scans")
	}
	if gitRun("status", "--porcelain") != before || gitRun("rev-parse", "HEAD") != head {
		t.Fatal("scan changed the checkout")
	}
	gitRun("add", "src/b.ts")
	gitRun("commit", "-qm", "local content committed")
	newHead := gitRun("rev-parse", "HEAD")
	scanHistory("--commits", "1")
	gitRun("checkout", "--detach", head)
	h = scanHistory("--commits", "1")
	last := h.Snapshots[len(h.Snapshots)-1]
	if last.ContentHash != c.ContentHash || last.ReturnTo != c.ID || len(h.Commits) != 1 {
		t.Fatal("checkout should identify the previously imported commit")
	}
	if !slices.ContainsFunc(h.Journal, func(e history.Stamp) bool { return e.Imported && e.Commit == newHead }) {
		t.Fatal("lost the later commit when selecting the earlier one")
	}
}

func TestReturnAfterEviction(t *testing.T) {
	root := testkit.Dir(t, map[string]string{"app.py": "value = 10"})
	out := t.TempDir()
	for i := 0; i < 13; i++ {
		// Same file, byte count, imports, exports and lines throughout.
		value := 10 + i%12
		if err := os.WriteFile(filepath.Join(root, "app.py"), []byte(fmt.Sprintf("value = %d", value)), 0644); err != nil {
			t.Fatal(err)
		}
		if err := Run([]string{"scan", "--out", out, root}); err != nil {
			t.Fatal(err)
		}
	}
	if err := Run([]string{"scan", "--out", out, "--note", "back", root}); err != nil {
		t.Fatal(err)
	}
	h := savedHistory(t, out)
	if len(h.Journal) != 14 || len(h.Snapshots) != 10 {
		t.Fatalf("entries=%d snapshots=%d", len(h.Journal), len(h.Snapshots))
	}
	first, second, last, annotated := h.Journal[0], h.Journal[1], h.Journal[12], h.Journal[13]
	if first.Hash != second.Hash || first.ContentHash == second.ContentHash || len(first.ContentHash) != 64 {
		t.Fatal("content and structural fingerprints must be independent")
	}
	if last.ContentHash != first.ContentHash || last.ReturnTo != first.ID || last.ID == first.ID || last.Note != "" {
		t.Fatalf("missing return: %+v", last)
	}
	if annotated.Note != "back" || annotated.ReturnTo != 0 || annotated.ContentHash != last.ContentHash {
		t.Fatalf("unexpected annotated snapshot: %+v", annotated)
	}
}

func TestHistoryDeltaRoundTripAndSize(t *testing.T) {
	modules := map[string]string{}
	for i := 0; i < 80; i++ {
		modules[fmt.Sprintf("src/pkg-%02d/mod-%02d.ts", i%10, i)] = fmt.Sprintf("export const v%d = %d\nexport function fn%d() { return %d }\n", i, i, i, i)
	}
	root := testkit.Dir(t, modules)
	out := t.TempDir()

	var expected []map[string]history.Structure
	doScan := func(extraArgs ...string) {
		t.Helper()
		p, err := scan.Run(root, out, scan.Options{})
		if err != nil {
			t.Fatal(err)
		}
		s, err := history.Of(p, nil)
		if err != nil {
			t.Fatal(err)
		}
		expected = append(expected, s.Files)
		args := append([]string{"scan", "--out", out}, extraArgs...)
		args = append(args, root)
		if err := Run(args); err != nil {
			t.Fatal(err)
		}
	}

	doScan()
	if err := os.WriteFile(filepath.Join(root, "src/extra.ts"), []byte("export const extra = 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	doScan()
	if err := os.WriteFile(filepath.Join(root, "src/pkg-00/mod-00.ts"), []byte("export const v0 = 99\nexport const added = true\n"), 0644); err != nil {
		t.Fatal(err)
	}
	doScan()
	if err := os.WriteFile(filepath.Join(root, "src/pkg-01/mod-01.ts"), []byte("export const v1 = 1\r\nexport function fn1() { return 1 }\r\n"), 0644); err != nil {
		t.Fatal(err)
	}
	doScan()
	doScan("--note", "sem mudanca")
	doScan("--note", "segunda nota")
	if err := os.Remove(filepath.Join(root, "src/extra.ts")); err != nil {
		t.Fatal(err)
	}
	doScan()
	if err := os.WriteFile(filepath.Join(root, "src/pkg-02/mod-02.ts"), []byte("export const v2 = 42\n"), 0644); err != nil {
		t.Fatal(err)
	}
	doScan()

	h := savedHistory(t, out)
	if len(h.Snapshots) != len(expected) {
		t.Fatalf("snapshots=%d want=%d", len(h.Snapshots), len(expected))
	}
	for i := range expected {
		assertSnapshotFilesEqual(t, fmt.Sprintf("snapshot[%d]", i), h.Snapshots[i].Files, expected[i])
	}

	db, err := sql.Open("sqlite", filepath.Join(out, "souei.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var objects int
	if err := db.QueryRow("SELECT count(*) FROM objects").Scan(&objects); err != nil {
		t.Fatal(err)
	}
	// 80 files, 11 folders and, for each of the 5 changes, the path to the file.
	if objects > 130 {
		t.Fatalf("8 versions of 80 files took %d objects", objects)
	}

	rawMap, err := os.ReadFile(filepath.Join(out, "souei.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{`"history":`, `"exports":[]`, `"path":`} {
		if bytes.Contains(rawMap, []byte(forbidden)) {
			t.Fatalf("souei.json still contains %s", forbidden)
		}
	}
}

func TestInspectCLIOutputPreservesSchema(t *testing.T) {
	root := testkit.Dir(t, map[string]string{
		"package.json": `{"name":"demo"}`,
		"empty.md":     "# hi\n",
		"index.ts":     `import "./dep"`,
		"dep.ts":       `export const d = 1`,
	})
	out := t.TempDir()
	if err := Run([]string{"scan", "--out", out, root}); err != nil {
		t.Fatal(err)
	}

	got := captureRunStdout(t, []string{"inspect", "--out", out, "empty.md"})
	var parsed map[string]any
	if err := json.Unmarshal([]byte(got), &parsed); err != nil {
		t.Fatalf("invalid inspect JSON: %v\n%s", err, got)
	}
	if parsed["path"] != "empty.md" {
		t.Fatalf("expected path=empty.md, got %v", parsed["path"])
	}
	for _, key := range []string{"exports", "importsInternal", "importsExternal", "importsUnresolved", "importedBy", "signals"} {
		arr, ok := parsed[key].([]any)
		if !ok || len(arr) != 0 {
			t.Fatalf("expected %s to be [], got %#v", key, parsed[key])
		}
	}

	wsOut := captureRunStdout(t, []string{"inspect", "--out", out, "demo"})
	if !strings.Contains(wsOut, `"name": "demo"`) {
		t.Fatalf("unexpected workspace inspect output: %s", wsOut)
	}
	depsOut := captureRunStdout(t, []string{"deps", "--out", out, "index.ts"})
	if strings.TrimSpace(depsOut) != "dep.ts" {
		t.Fatalf("unexpected deps output: %q", depsOut)
	}
}

func TestGitInventoryExcludesCachesAndCustomOut(t *testing.T) {
	root := testkit.Dir(t, map[string]string{
		"src/app.ts":               "export const app = 1\n",
		"node_modules/pkg/idx.js":  "module.exports = 1\n",
		".venv/lib/site.py":        "x = 1\n",
		"__pycache__/mod.pyc":      "bin",
		".next/cache/chunk.js":     "console.log(1)\n",
		".turbo/cache.json":        "{}\n",
		"sub/.wrangler/state.json": "{}\n",
	})
	gitRun := func(args ...string) string { t.Helper(); return testkit.Git(t, root, args...) }
	gitRun("init", "-q")
	gitRun("add", "src/app.ts")
	gitRun("commit", "-qm", "init")

	customOut := filepath.Join(root, "custom-out")
	if err := Run([]string{"scan", "--out", customOut, root}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(customOut, ".gitignore")); err != nil {
		t.Fatalf("expected .gitignore inside custom --out dir: %v", err)
	}
	if err := Run([]string{"scan", "--commits", "1", root}); err != nil {
		t.Fatal(err)
	}

	var p project.Project
	if err := files.ReadJSON(filepath.Join(root, "souei", "out", "souei.json"), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Files) != 1 || p.Files["src/app.ts"] == nil {
		t.Fatalf("unexpected files in souei.json: %v", p.Files)
	}
	h := savedHistory(t, filepath.Join(root, "souei", "out"))
	if len(h.Snapshots[0].Files) != 1 || len(h.Commits[0].Files) != 1 {
		t.Fatalf("excluded files leaked into history: snap=%v commit=%v", h.Snapshots[0].Files, h.Commits[0].Files)
	}
	status := gitRun("status", "--porcelain")
	if strings.Contains(status, "custom-out") || strings.Contains(status, "souei") {
		t.Fatalf("output dirs should be gitignored, got status:\n%s", status)
	}
}

func TestViewerHTMLHydration(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	root := testkit.Dir(t, map[string]string{
		"a.ts": `export const a = 1`,
		"b.ts": `export const b = 1`,
		"c.ts": `export const c = 1`,
	})
	out := t.TempDir()
	testkit.Git(t, root, "init", "-q")
	testkit.Git(t, root, "add", ".")
	testkit.Git(t, root, "commit", "-qm", "c1")
	if err := os.WriteFile(filepath.Join(root, "b.ts"), []byte("export const b = 2\nexport const b2 = 3\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "d.ts"), []byte("export const d = 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	testkit.Git(t, root, "add", ".")
	testkit.Git(t, root, "commit", "-qm", "c2")
	testkit.Git(t, root, "rm", "-q", "c.ts")
	testkit.Git(t, root, "commit", "-qm", "c3")
	if err := os.WriteFile(filepath.Join(root, "a.ts"), []byte("export const a = 99\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"scan", "--out", out, "--commits", "3", root}); err != nil {
		t.Fatal(err)
	}

	hydrate, err := filepath.Abs("../../web/src/map/hydrate.ts")
	if err != nil {
		t.Fatal(err)
	}
	script := `import { hydrate } from ` + strconv.Quote("file://"+filepath.ToSlash(hydrate)) + `;
import { readFileSync } from "node:fs";
process.stdout.write(JSON.stringify(hydrate(JSON.parse(readFileSync(0, "utf8")))));`
	cmd := exec.Command("node", "--input-type=module", "-e", script)
	cmd.Stdin = bytes.NewReader(pagePayload(t, filepath.Join(out, "souei.html"), "souei-data"))
	nodeOut, err := cmd.CombinedOutput()
	if bytes.Contains(nodeOut, []byte("ERR_UNKNOWN_FILE_EXTENSION")) {
		t.Skip("this Node does not run TypeScript")
	}
	if err != nil {
		t.Fatalf("node hydration failed: %v\n%s", err, nodeOut)
	}

	var jsMap savedDocument
	if err := json.Unmarshal(nodeOut, &jsMap); err != nil {
		t.Fatalf("unmarshal node output: %v", err)
	}
	goHist := savedHistory(t, out)
	if len(jsMap.History.Commits) != len(goHist.Commits) || len(jsMap.History.Snapshots) != len(goHist.Snapshots) {
		t.Fatalf("length mismatch js=(%d,%d) go=(%d,%d)", len(jsMap.History.Commits), len(jsMap.History.Snapshots), len(goHist.Commits), len(goHist.Snapshots))
	}
	// The page gets a prefix of each digest.
	for _, list := range [][]history.Snapshot{goHist.Commits, goHist.Snapshots} {
		for _, version := range list {
			for name, f := range version.Files {
				f.Digest = f.Digest[:16]
				version.Files[name] = f
			}
		}
	}
	for i := range goHist.Commits {
		assertSnapshotFilesEqual(t, fmt.Sprintf("commit[%d]", i), jsMap.History.Commits[i].Files, goHist.Commits[i].Files)
	}
	for i := range goHist.Snapshots {
		assertSnapshotFilesEqual(t, fmt.Sprintf("snapshot[%d]", i), jsMap.History.Snapshots[i].Files, goHist.Snapshots[i].Files)
	}
	if jsMap.Files["a.ts"].Path != "a.ts" || jsMap.Files["d.ts"].Imports == nil {
		t.Fatalf("JS did not hydrate MAP.files: %+v", jsMap.Files)
	}
}

func TestCoreOutputs(t *testing.T) {
	r, d := testStore(t)
	mustRun(t, "scan", r)
	for _, k := range []string{"souei.db", "souei.json", "souei.html"} {
		if _, e := os.Stat(filepath.Join(d, k)); e != nil {
			t.Fatal(e)
		}
	}
	html := filepath.Join(d, "souei.html")
	if e := os.Remove(html); e != nil {
		t.Fatal(e)
	}
	mustRun(t, "export", "--root", r)
	if _, e := os.Stat(html); e != nil {
		t.Fatal(e)
	}
}

func TestScanSavesAtProjectRoot(t *testing.T) {
	setup := func(t *testing.T) (string, string) {
		root := testkit.Dir(t, map[string]string{
			"app/page.tsx":        "export default function Page(){return <main>Hello</main>}",
			"src/lib/util.ts":     "export const x = 1",
			"nested/app/page.tsx": "export default function Page(){return <main>Nested</main>}",
		})
		for _, dir := range []string{root, filepath.Join(root, "nested")} {
			if b, e := exec.Command("git", "init", "-q", dir).CombinedOutput(); e != nil {
				t.Fatal(e, string(b))
			}
		}
		return root, filepath.Join(root, "src/lib")
	}
	check := func(t *testing.T, root string, want ...string) {
		t.Helper()
		var got []string
		e := filepath.WalkDir(root, func(name string, d os.DirEntry, e error) error {
			if e == nil && (d.Name() == "souei.json" || d.Name() == "index.json") {
				rel, _ := filepath.Rel(root, name)
				got = append(got, filepath.ToSlash(rel))
			}
			return e
		})
		if e != nil || strings.Join(got, " ") != strings.Join(want, " ") {
			t.Fatalf("maps saved in %v, want %v: %v", got, want, e)
		}
	}
	saved := []string{"souei/out/souei.json", "souei/out/ui/index.json"}

	t.Run("current subdirectory", func(t *testing.T) {
		root, sub := setup(t)
		t.Chdir(sub)
		mustRun(t, "scan", ".")
		mustRun(t, "ui", "scan")
		check(t, root, saved...)
		mustRun(t, "inspect", "app/page.tsx")
		mustRun(t, "ui", "context", "/")
		mustRun(t, "ui", "diff", "--reference", ".", "--target", ".")
		mustRun(t, "deps", "--refresh", "app/page.tsx")
		mustRun(t, "ui", "tree", "/", "--refresh")
		check(t, root, saved...)
	})
	t.Run("subdirectory target", func(t *testing.T) {
		root, sub := setup(t)
		mustRun(t, "scan", sub)
		mustRun(t, "ui", "scan", sub)
		check(t, root, saved...)
	})
	t.Run("nested repository", func(t *testing.T) {
		root, _ := setup(t)
		mustRun(t, "scan", filepath.Join(root, "nested/app"))
		mustRun(t, "ui", "scan", filepath.Join(root, "nested/app"))
		check(t, root, "nested/"+saved[0], "nested/"+saved[1])
	})
	t.Run("missing target", func(t *testing.T) {
		root, _ := setup(t)
		for _, args := range [][]string{{"scan", filepath.Join(root, "typo")}, {"ui", "scan", filepath.Join(root, "typo")}} {
			if Run(args) == nil {
				t.Fatal("alvo inexistente aceito:", args)
			}
		}
		check(t, root)
	})
	t.Run("explicit out keeps exact target", func(t *testing.T) {
		root, sub := setup(t)
		out := t.TempDir()
		mustRun(t, "scan", "--out", out, sub)
		p, e := project.Load(filepath.Join(out, "souei.json"))
		if e != nil || len(p.Files) != 1 || p.Files["util.ts"] == nil {
			t.Fatal(p, e)
		}
		mustRun(t, "ui", "scan", filepath.Join(root, "app"), "--out", out)
		mustRun(t, "ui", "context", "page.tsx#Page", "--root", filepath.Join(root, "app"), "--input", store.IndexPath(out))
		check(t, root)
	})
}

// Up to 0.1.1 the reports were in project-map/out, under the name project-map.
func TestScanAdoptsFormerReports(t *testing.T) {
	formerRules := "/.gitignore\n/project-map.html\n/project-map.json\n/history.json\n/ui/\n/project-map-*.html\n"
	setup := func(t *testing.T, rules string) (root, former, out string) {
		root, out = testStore(t)
		former = filepath.Join(root, "project-map/out")
		testkit.Git(t, root, "init", "-q")
		mustRun(t, "scan", "--note", "first", root)
		asFormer(t, root, out, rules)
		return
	}
	names := func(t *testing.T, dir string) string {
		entries, e := os.ReadDir(dir)
		if e != nil {
			t.Fatal(e)
		}
		var list []string
		for _, f := range entries {
			list = append(list, f.Name())
		}
		return strings.Join(list, " ")
	}
	for _, c := range []struct {
		name, rules string
		args        []string
		want        string
	}{
		{"scan", formerRules, []string{"scan"}, ".gitignore cache.db notes.txt souei.db souei.html souei.json ui"},
		{"first versions of .gitignore", "/.gitignore\n/project-map.html\n/project-map.json\n/history.json\n", []string{"scan"}, ".gitignore cache.db notes.txt souei.db souei.html souei.json ui"},
		{"ui scan", formerRules, []string{"ui", "scan"}, ".gitignore cache.db notes.txt souei.db souei.html souei.json ui"},
		{"refresh", formerRules, []string{"deps", "--refresh", "--root"}, ".gitignore cache.db notes.txt souei.db souei.html souei.json ui"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, former, out := setup(t, c.rules)
			args := append(slices.Clone(c.args), root)
			if c.name == "refresh" {
				args = append(args, "app/page.tsx")
			}
			mustRun(t, args...)
			if got := names(t, out); got != c.want {
				t.Fatal(got)
			}
			if _, e := os.Stat(filepath.Dir(former)); !os.IsNotExist(e) {
				t.Fatal("former folder left behind:", e)
			}
			mustRun(t, "scan", root)
			if h := savedHistory(t, out); len(h.Journal) != 1 || h.Journal[0].Note != "first" {
				t.Fatalf("history did not continue: %+v", h.Journal)
			}
			// Only the file that is not ours shows up.
			if got := testkit.Git(t, root, "status", "--porcelain", "-uall", "--", "souei"); strings.TrimSpace(got) != "?? souei/out/notes.txt" {
				t.Fatal(got)
			}
		})
	}
	t.Run("new folder already in use", func(t *testing.T) {
		root, former, out := setup(t, formerRules)
		if e := os.MkdirAll(out, 0755); e != nil {
			t.Fatal(e)
		}
		before := names(t, former)
		mustRun(t, "scan", root)
		if got := names(t, former); got != before {
			t.Fatal("touched the former folder:", got)
		}
		var p project.Project
		if e := files.ReadJSON(filepath.Join(out, "souei.json"), &p); e != nil || len(p.Files) != 1 {
			t.Fatalf("former reports entered the map: %v %v", p.Files, e)
		}
	})
	t.Run("rules of the user", func(t *testing.T) {
		root, _, out := setup(t, "/project-map.json\n!/notes.txt\n")
		mustRun(t, "scan", root)
		if b, e := os.ReadFile(filepath.Join(out, ".gitignore")); e != nil || string(b) != "/souei.json\n!/notes.txt\n" {
			t.Fatal(string(b), e)
		}
	})
}

// Agents refresh the map on every edit. That must not push out the scans of a person.
func TestQueriesRefreshTheMapWithoutRecording(t *testing.T) {
	root, out := testStore(t)
	mustRun(t, "scan", "--note", "mine", root)
	page := filepath.Join(root, "app/page.tsx")
	for i, args := range [][]string{
		{"inspect", "--refresh", "--root", root, "app/page.tsx"},
		{"ui", "tree", "/", "--refresh", "--root", root},
	} {
		if e := os.WriteFile(page, fmt.Appendf(nil, "export const v%d = 1; export default function Page(){return <p>v%d</p>}", i, i), 0600); e != nil {
			t.Fatal(e)
		}
		mustRun(t, args...)
		p, e := project.Load(filepath.Join(out, "souei.json"))
		if e != nil || !slices.Contains(p.Files["app/page.tsx"].Exports, fmt.Sprint("v", i)) {
			t.Fatalf("%v did not update the map: %v", args, e)
		}
		if h := savedHistory(t, out); len(h.Journal) != 1 || h.Journal[0].Note != "mine" {
			t.Fatalf("%v recorded a scan: %+v", args, h.Journal)
		}
	}
	mustRun(t, "diff", "--refresh", "--root", root)
	if h := savedHistory(t, out); len(h.Journal) != 2 {
		t.Fatalf("diff compares the current state: %+v", h.Journal)
	}
}

// Someone who updates the package and only asks a question must not think the history is gone.
func TestQueriesConvertFormerReports(t *testing.T) {
	for _, args := range [][]string{{"history"}, {"impact", "app/page.tsx"}, {"ui", "routes"}, {"update", "--no-install"}} {
		t.Run(args[0], func(t *testing.T) {
			root, out := testStore(t)
			mustRun(t, "scan", "--note", "first", root)
			asFormer(t, root, out, "")
			t.Chdir(root)
			mustRun(t, args...)
			if h := savedHistory(t, out); len(h.Journal) != 1 || h.Journal[0].Note != "first" {
				t.Fatalf("%+v", h.Journal)
			}
			if _, e := os.Stat(filepath.Join(root, "project-map")); !os.IsNotExist(e) {
				t.Fatal("former folder left behind:", e)
			}
		})
	}
}

func TestUpdatePointsToWhatItDoesNotChange(t *testing.T) {
	root, out := testStore(t)
	t.Chdir(root)
	if got := captureRunStdout(t, []string{"update", "--no-install"}); !strings.Contains(got, "souei scan .") {
		t.Fatal(got)
	}
	if _, e := os.Stat(filepath.Join(root, "souei")); !os.IsNotExist(e) {
		t.Fatal("created reports in a project that has none")
	}
	mustRun(t, "scan", root)
	for name, text := range map[string]string{
		".prettierignore":               "dist\nproject-map/\n",
		"package.json":                  `{"scripts":{"open":"open project-map/out/project-map.html"}}`,
		"lib.go":                        "package lib\n\nimport _ \"example.com/project-map/cmd\"\n",
		"notes.md":                      "my-project-map/ and project-map alone",
		".claude/skills/souei/SKILL.md": "older",
		".agents/skills/souei/SKILL.md": strings.ReplaceAll(skills.Souei, "\n", "\r\n"),
	} {
		if e := os.MkdirAll(filepath.Dir(name), 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(name, []byte(text), 0600); e != nil {
			t.Fatal(e)
		}
	}
	got := captureRunStdout(t, []string{"update", "--no-install"})
	for _, want := range []string{".prettierignore:2  project-map/", "package.json:1  ", ".claude/skills/souei"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	for _, other := range []string{"lib.go", "notes.md", ".agents/skills"} {
		if strings.Contains(got, other) {
			t.Fatalf("%q does not use a former name:\n%s", other, got)
		}
	}
	if h := savedHistory(t, out); len(h.Journal) != 1 {
		t.Fatalf("recorded a scan: %+v", h.Journal)
	}
}

// asFormer leaves the reports of out as versions up to 0.1.1 did.
func asFormer(t *testing.T, root, out, rules string) {
	t.Helper()
	former := filepath.Join(root, "project-map/out")
	saved, e := json.Marshal(savedHistory(t, out))
	if e != nil {
		t.Fatal(e)
	}
	if e := os.Remove(filepath.Join(out, "souei.db")); e != nil {
		t.Fatal(e)
	}
	if e := os.MkdirAll(filepath.Dir(former), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.Rename(out, former); e != nil {
		t.Fatal(e)
	}
	if e := os.Remove(filepath.Dir(out)); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{".json", ".html"} {
		if e := os.Rename(filepath.Join(former, "souei"+name), filepath.Join(former, "project-map"+name)); e != nil {
			t.Fatal(e)
		}
	}
	for name, text := range map[string]string{".gitignore": rules, "notes.txt": "mine", "project-map-ui.html": "", "history.json": string(saved)} {
		if e := os.WriteFile(filepath.Join(former, name), []byte(text), 0644); e != nil {
			t.Fatal(e)
		}
	}
}
