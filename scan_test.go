package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		full := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestAgentDirectoriesExcluded(t *testing.T) {
	root := fixture(t, map[string]string{
		".agents/package.json":          `{"name":"tools"}`,
		".claude/skills/tool.ts":        `import "../../agents/app"`,
		"web/.agents/skills/tool.ts":    `import "../../../agents/app"`,
		"web/.claude/package.json":      `{"name":"tools"}`,
		"agents/app.ts":                 `export const app = true`,
		"web/.claude-example/config.ts": "",
	})
	p, err := scan(root, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Files) != 2 || len(p.Workspaces) != 0 || p.Files["web/.claude-example/config.ts"] == nil ||
		p.Files["agents/app.ts"] == nil || len(p.Files["agents/app.ts"].UsedBy) != 0 {
		t.Fatalf("unexpected inventory: files=%v workspaces=%v", p.Files, p.Workspaces)
	}
}

func TestWorkspaceBoundaries(t *testing.T) {
	root := fixture(t, map[string]string{
		"package.json":              `{"workspaces":{"packages":["pkgs/*"]}}`,
		"pkgs/client/package.json":  `{"name":"@demo/client","exports":{"./*":"./src/*.ts"},"imports":{"#html":{"types":"./template.d.ts","browser":"./viewer.html?raw","default":"./viewer.html"}}}`,
		"pkgs/client/src/export.ts": `import template from "#html"; export { save } from "./save.js"`,
		"pkgs/client/src/save.ts":   `export function save() {}`,
		"pkgs/client/template.d.ts": "declare const html: string",
		"pkgs/client/viewer.html":   "<a></a>",
		"pkgs/app/package.json":     `{"name":"app","devDependencies":{"@demo/client":"workspace:*"}}`,
		"pkgs/app/tsconfig.json":    `{"compilerOptions":{"paths":{"@/*":["src/*"],}}}`,
		"pkgs/app/src/index.tsx":    `import "@/menu"; import "./missing"; import "external"; // import "./fake"`,
		"pkgs/app/src/menu.ts":      `export const open = () => import("@demo/client/export")`,
		"pkgs/cli/package.json":     `{"name":"cli"}`,
		"pkgs/cli/script/build.ts":  `const dir=path.resolve(import.meta.dirname, "../../app")`,
		".github/workflows/app.yml": "working-directory: pkgs/app",
		"pkgs/app/src/unused.ts":    "// import('@demo/client/export')",
		"pkgs/client/src/cycle.ts":  `import "./cycle2"`,
		"pkgs/client/src/cycle2.ts": `import "./cycle"`,
	})
	p, err := scan(root, filepath.Join(root, "out"), nil)
	if err != nil {
		t.Fatal(err)
	}
	f := p.Files["pkgs/client/src/export.ts"]
	if !slices.Equal(f.Imports, []string{"pkgs/client/src/save.ts", "pkgs/client/template.d.ts", "pkgs/client/viewer.html"}) || !slices.Equal(f.UsedBy, []string{"pkgs/app/src/menu.ts"}) {
		t.Fatalf("export: %+v", f)
	}
	index := p.Files["pkgs/app/src/index.tsx"]
	if !slices.Equal(index.Unresolved, []string{"./missing"}) || !slices.Equal(index.External, []string{"external"}) || !p.Files["pkgs/app/src/unused.ts"].Orphan {
		t.Fatalf("index: %+v", index)
	}
	if names := p.relations("pkgs/client/template.d.ts", true, true); !slices.Equal(names, []string{"pkgs/app/src/index.tsx", "pkgs/app/src/menu.ts", "pkgs/client/src/export.ts"}) {
		t.Fatal(names)
	}
	if names := p.relations("pkgs/client/src/cycle.ts", false, true); !slices.Equal(names, []string{"pkgs/client/src/cycle2.ts"}) {
		t.Fatal(names)
	}
	if names := p.relations("pkgs/client", true, true); !slices.Equal(names, []string{"pkgs/app", "pkgs/cli"}) {
		t.Fatal(names)
	}
	w := p.Workspaces["pkgs/app"]
	if !slices.Equal(w.Deps["pkgs/client"], []string{"dev", "import"}) || !slices.Contains(w.References, ".github/workflows/app.yml") {
		t.Fatalf("%+v", w)
	}
}

func TestLanguageEdges(t *testing.T) {
	root := fixture(t, map[string]string{
		"site/post.mdx":   "import Demo from './Demo.astro'\n\n```js\nimport './fake'\n```",
		"site/Demo.astro": "---\nimport './style.css'\n---\n<script>import './ui'</script>",
		"site/style.css":  "", "site/ui.ts": "",
		"go.mod": "module demo\n", "main.go": "package main\nimport \"demo/lib\"\n//go:embed view.html\nvar view string",
		"lib/pkg.go": "package lib", "lib/pkg_test.go": "package lib", "view.html": "",
		"backend/src/app/main.py": "from . import util\nfrom app.data import fetch\nimport os",
		"backend/src/app/util.py": "", "backend/src/app/data.py": "def fetch(): pass",
	})
	p, err := scan(root, filepath.Join(root, "out"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string][]string{
		"site/post.mdx":           {"site/Demo.astro"},
		"site/Demo.astro":         {"site/style.css", "site/ui.ts"},
		"main.go":                 {"lib/pkg.go", "view.html"},
		"backend/src/app/main.py": {"backend/src/app/data.py", "backend/src/app/util.py"},
	} {
		f := p.Files[file]
		if !slices.Equal(f.Imports, want) || len(f.Unresolved) > 0 {
			t.Errorf("%+v", f)
		}
	}
}

func TestHistoryAndHTML(t *testing.T) {
	root := fixture(t, map[string]string{"a.ts": "import './b'", "b.ts": "", "c.ts": ""})
	for _, target := range []string{"b", "b", "c"} {
		if err := os.WriteFile(filepath.Join(root, "a.ts"), []byte("import './"+target+"'"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := run([]string{"scan", "--note", "</script><script>bad()", "--out", filepath.Join(root, "result"), root}); err != nil {
			t.Fatal(err)
		}
	}
	var p project
	if err := read(filepath.Join(root, "result", "project-map.json"), &p); err != nil {
		t.Fatal(err)
	}
	if p.History != nil || len(p.Files) != 3 {
		t.Fatalf("expected project-map.json without history: history=%v files=%d", p.History != nil, len(p.Files))
	}
	if p.Files["a.ts"].Path != "a.ts" || p.Files["b.ts"].Exports == nil {
		t.Fatalf("project-map.json did not hydrate file fields: %+v %+v", p.Files["a.ts"], p.Files["b.ts"])
	}
	var h history
	if err := read(filepath.Join(root, "result", "history.json"), &h); err != nil {
		t.Fatal(err)
	}
	if len(h.Snapshots) != 2 {
		t.Fatalf("snapshots=%d", len(h.Snapshots))
	}
	b, err := os.ReadFile(filepath.Join(root, "result", "project-map.html"))
	if err != nil || bytes.Contains(b, []byte("</script><script>bad()")) || !bytes.Contains(b, []byte(`\u003c/script\u003e`)) {
		t.Fatalf("HTML inválido: %v", err)
	}
	const startTag = `<script id="project-map-data" type="application/json">`
	_, after, ok := bytes.Cut(b, []byte(startTag))
	if !ok {
		t.Fatal("missing embedded map data script tag")
	}
	payload, _, ok := bytes.Cut(after, []byte(`</script>`))
	if !ok {
		t.Fatal("missing closing script tag")
	}
	var htmlProj project
	if err := json.Unmarshal(payload, &htmlProj); err != nil {
		t.Fatalf("invalid embedded HTML JSON: %v", err)
	}
	if htmlProj.History == nil || len(htmlProj.History.Snapshots) != 2 || len(htmlProj.Files) != 3 {
		t.Fatalf("unexpected embedded HTML payload: %+v", htmlProj.History)
	}
}

func TestAppendPreservesPriorAnalyzerData(t *testing.T) {
	root := fixture(t, map[string]string{"a.ts": "export const a = 1"})
	out := t.TempDir()
	name := filepath.Join(out, "history.json")
	old := `{"snapshots":[{"id":1,"hash":"old","analyzer":2,"files":{"a.ts":{"role":"module","route":"/","directive":"use client","orphan":true,"reach":"unknown"}}}],"journal":[{"id":1,"hash":"old"}]}`
	if err := os.WriteFile(name, []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"scan", "--out", out, root}); err != nil {
		t.Fatal(err)
	}
	var h history
	if err := read(name, &h); err != nil {
		t.Fatal(err)
	}
	f := h.Snapshots[0].Files["a.ts"]
	if len(h.Snapshots) != 2 || f.Route != "/" || f.Directive != "use client" || !f.Orphan || f.Reach != "unknown" {
		t.Fatalf("lost historical metadata: %+v", h.Snapshots)
	}
}

func TestReimportKeepsOriginalJournalEntry(t *testing.T) {
	h := history{Commits: []snapshot{{stamp: stamp{Commit: "abc", ContentHash: "same", Hash: "old"}}}}
	h.recordCommits()
	h.Commits[0].Hash = "new"
	h.recordCommits()
	h.recordCommits()
	if len(h.Journal) != 2 || h.Journal[0].Hash != "old" || h.Journal[1].Hash != "new" || h.Commits[0].ID != 2 {
		t.Fatalf("unexpected imported history: %+v", h)
	}
}

func TestLineEndingsKeepRawIdentity(t *testing.T) {
	root := fixture(t, map[string]string{"demo.cmd": "first\nsecond\n"})
	out := t.TempDir()
	var states []snapshot
	for _, text := range []string{"first\nsecond\n", "first\r\nsecond\r\n", "first\r\nedited\r\n"} {
		if err := os.WriteFile(filepath.Join(root, "demo.cmd"), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
		p, err := scan(root, out, nil)
		if err != nil {
			t.Fatal(err)
		}
		s, err := p.structure()
		if err != nil {
			t.Fatal(err)
		}
		states = append(states, s)
	}
	a, b, c := states[0], states[1], states[2]
	if a.ContentHash == b.ContentHash || a.Hash != b.Hash || a.Files["demo.cmd"].normalizedDigest() != b.Files["demo.cmd"].normalizedDigest() ||
		b.Files["demo.cmd"].normalizedDigest() == c.Files["demo.cmd"].normalizedDigest() {
		t.Fatal("line endings must keep raw identity and distinguish real edits")
	}
}

func TestCommitHistory(t *testing.T) {
	root := fixture(t, map[string]string{
		"src/a.ts":                `export { b } from "./b.js"`,
		"src/b.ts":                `export const b = 1`,
		".env":                    "private",
		".claude/skills/guide.md": "instructions",
		"src/.agents/tool.ts":     `import "../a"`,
	})
	out := t.TempDir()
	gitRun := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=Example", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Example", "GIT_COMMITTER_EMAIL=test@example.com")
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s: %v", args, b, err)
		}
		return string(bytes.TrimSpace(b))
	}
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
	scanHistory := func(options ...string) history {
		t.Helper()
		args := append([]string{"scan", "--root", root, "--out", out}, options...)
		if err := run(args); err != nil {
			t.Fatal(err)
		}
		var h history
		if err := read(filepath.Join(out, "history.json"), &h); err != nil {
			t.Fatal(err)
		}
		return h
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
	a.Files[".claude/legacy.md"] = structure{Role: "docs"}
	if err := h.importCommits(root, out, 3, nil); err != nil {
		t.Fatal(err)
	}
	if len(h.Commits[0].Files) != 2 {
		t.Fatal("reused a cached commit containing agent files")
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
	if !slices.ContainsFunc(h.Journal, func(e stamp) bool { return e.Imported && e.Commit == newHead }) {
		t.Fatal("lost the later commit when selecting the earlier one")
	}
}

func TestReturnAfterEviction(t *testing.T) {
	root := fixture(t, map[string]string{"app.py": "value = 10"})
	out := t.TempDir()
	for i := 0; i < 13; i++ {
		// Same file, byte count, imports, exports and lines throughout.
		value := 10 + i%12
		if err := os.WriteFile(filepath.Join(root, "app.py"), []byte(fmt.Sprintf("value = %d", value)), 0644); err != nil {
			t.Fatal(err)
		}
		if err := run([]string{"scan", "--out", out, root}); err != nil {
			t.Fatal(err)
		}
	}
	if err := run([]string{"scan", "--out", out, "--note", "back", root}); err != nil {
		t.Fatal(err)
	}
	var h history
	if err := read(filepath.Join(out, "history.json"), &h); err != nil {
		t.Fatal(err)
	}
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

func assertSnapshotFilesEqual(t *testing.T, label string, got, want map[string]structure) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: file count got=%d want=%d", label, len(got), len(want))
	}
	for name, w := range want {
		g, ok := got[name]
		if !ok {
			t.Fatalf("%s: missing file %s", label, name)
		}
		if !g.equal(w) {
			t.Fatalf("%s: file %s mismatch:\ngot:  %+v\nwant: %+v", label, name, g, w)
		}
	}
}

func TestHistoryDeltaRoundTripAndSize(t *testing.T) {
	files := map[string]string{}
	for i := 0; i < 80; i++ {
		files[fmt.Sprintf("src/pkg-%02d/mod-%02d.ts", i%10, i)] = fmt.Sprintf("export const v%d = %d\nexport function fn%d() { return %d }\n", i, i, i, i)
	}
	root := fixture(t, files)
	out := t.TempDir()

	var expected []map[string]structure
	doScan := func(extraArgs ...string) {
		t.Helper()
		p, err := scan(root, out, nil)
		if err != nil {
			t.Fatal(err)
		}
		s, err := p.structure()
		if err != nil {
			t.Fatal(err)
		}
		expected = append(expected, s.Files)
		args := append([]string{"scan", "--out", out}, extraArgs...)
		args = append(args, root)
		if err := run(args); err != nil {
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

	var h history
	if err := read(filepath.Join(out, "history.json"), &h); err != nil {
		t.Fatal(err)
	}
	if len(h.Snapshots) != len(expected) {
		t.Fatalf("snapshots=%d want=%d", len(h.Snapshots), len(expected))
	}
	for i := range expected {
		assertSnapshotFilesEqual(t, fmt.Sprintf("snapshot[%d]", i), h.Snapshots[i].Files, expected[i])
	}

	rawHist, err := os.ReadFile(filepath.Join(out, "history.json"))
	if err != nil {
		t.Fatal(err)
	}
	singleBytes, err := json.Marshal(h.Snapshots[len(h.Snapshots)-1].Files)
	if err != nil {
		t.Fatal(err)
	}
	if len(rawHist) >= 2*len(singleBytes) {
		t.Fatalf("history.json not compacted: raw=%d single=%d", len(rawHist), len(singleBytes))
	}

	rawMap, err := os.ReadFile(filepath.Join(out, "project-map.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{`"history":`, `"exports":[]`, `"path":`} {
		if bytes.Contains(rawMap, []byte(forbidden)) {
			t.Fatalf("project-map.json still contains %s", forbidden)
		}
	}
}

func TestLegacyHistoryAutoCompactsOnUnchangedScan(t *testing.T) {
	files := map[string]string{}
	for i := 0; i < 60; i++ {
		files[fmt.Sprintf("lib/f-%02d.ts", i)] = fmt.Sprintf("export const x%d = %d\n", i, i)
	}
	root := fixture(t, files)
	out := t.TempDir()

	p, err := scan(root, out, nil)
	if err != nil {
		t.Fatal(err)
	}
	cur, err := p.structure()
	if err != nil {
		t.Fatal(err)
	}

	var legacySnaps []wireSnapshot
	var journal []stamp
	for i := 0; i < 6; i++ {
		snapFiles := make(map[string]structure, len(cur.Files))
		for k, v := range cur.Files {
			snapFiles[k] = v
		}
		st := stamp{
			ID:          i + 1,
			Hash:        fmt.Sprintf("legacyhash%06d", i),
			ContentHash: fmt.Sprintf("legacycontent%051d", i),
			Timestamp:   fmt.Sprintf("2026-12-16T10:0%d:00Z", i),
		}
		if i == 0 {
			f := snapFiles["lib/f-00.ts"]
			f.Route = "/home"
			f.Directive = "use client"
			f.Orphan = true
			f.Reach = "unknown"
			snapFiles["lib/f-00.ts"] = f
		}
		if i == 5 {
			st = cur.stamp
			st.ID = 6
		}
		legacySnaps = append(legacySnaps, wireSnapshot{
			stamp:    st,
			Analyzer: analyzerVersion,
			Totals:   cur.Totals,
			Files:    snapFiles,
		})
		journal = append(journal, st)
	}
	legacyBytes, err := json.Marshal(wireHistory{
		Snapshots: legacySnaps,
		Journal:   journal,
		Status:    "created",
	})
	if err != nil {
		t.Fatal(err)
	}
	histPath := filepath.Join(out, "history.json")
	if err := os.WriteFile(histPath, legacyBytes, 0600); err != nil {
		t.Fatal(err)
	}

	if err := run([]string{"scan", "--out", out, root}); err != nil {
		t.Fatal(err)
	}
	compactedBytes, err := os.ReadFile(histPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(compactedBytes) >= len(legacyBytes)/2 {
		t.Fatalf("legacy history did not compact on unchanged scan: before=%d after=%d", len(legacyBytes), len(compactedBytes))
	}
	if !bytes.Contains(compactedBytes, []byte(`"delta":true`)) {
		t.Fatal("expected compacted history.json to contain delta entries")
	}
	var h history
	if err := read(histPath, &h); err != nil {
		t.Fatal(err)
	}
	if len(h.Snapshots) != 6 {
		t.Fatalf("snapshots=%d want=6", len(h.Snapshots))
	}
	f0 := h.Snapshots[0].Files["lib/f-00.ts"]
	if f0.Route != "/home" || f0.Directive != "use client" || !f0.Orphan || f0.Reach != "unknown" {
		t.Fatalf("lost legacy fields after compaction: %+v", f0)
	}
	info1, err := os.Stat(histPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := run([]string{"scan", "--out", out, root}); err != nil {
		t.Fatal(err)
	}
	info2, err := os.Stat(histPath)
	if err != nil {
		t.Fatal(err)
	}
	if !info1.ModTime().Equal(info2.ModTime()) {
		t.Fatal("expected second unchanged scan not to rewrite already-compacted history.json")
	}
}

func captureRunStdout(t *testing.T, args []string) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	runErr := run(args)
	w.Close()
	out, readErr := io.ReadAll(r)
	r.Close()
	if runErr != nil {
		t.Fatalf("run %v: %v", args, runErr)
	}
	if readErr != nil {
		t.Fatal(readErr)
	}
	return string(out)
}

func TestInspectCLIOutputPreservesSchema(t *testing.T) {
	root := fixture(t, map[string]string{
		"package.json": `{"name":"demo"}`,
		"empty.md":     "# hi\n",
		"index.ts":     `import "./dep"`,
		"dep.ts":       `export const d = 1`,
	})
	out := t.TempDir()
	if err := run([]string{"scan", "--out", out, root}); err != nil {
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
	root := fixture(t, map[string]string{
		"src/app.ts":               "export const app = 1\n",
		"node_modules/pkg/idx.js":  "module.exports = 1\n",
		".venv/lib/site.py":        "x = 1\n",
		"__pycache__/mod.pyc":      "bin",
		".next/cache/chunk.js":     "console.log(1)\n",
		".turbo/cache.json":        "{}\n",
		"sub/.wrangler/state.json": "{}\n",
	})
	gitRun := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=Example", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Example", "GIT_COMMITTER_EMAIL=test@example.com")
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s: %v", args, b, err)
		}
		return string(bytes.TrimSpace(b))
	}
	gitRun("init", "-q")
	gitRun("add", "src/app.ts")
	gitRun("commit", "-qm", "init")

	customOut := filepath.Join(root, "custom-out")
	if err := run([]string{"scan", "--out", customOut, root}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(customOut, ".gitignore")); err != nil {
		t.Fatalf("expected .gitignore inside custom --out dir: %v", err)
	}
	if err := run([]string{"scan", "--commits", "1", root}); err != nil {
		t.Fatal(err)
	}

	var p project
	if err := read(filepath.Join(root, "project-map", "out", "project-map.json"), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Files) != 1 || p.Files["src/app.ts"] == nil {
		t.Fatalf("unexpected files in project-map.json: %v", p.Files)
	}
	var h history
	if err := read(filepath.Join(root, "project-map", "out", "history.json"), &h); err != nil {
		t.Fatal(err)
	}
	if len(h.Snapshots[0].Files) != 1 || len(h.Commits[0].Files) != 1 {
		t.Fatalf("excluded files leaked into history: snap=%v commit=%v", h.Snapshots[0].Files, h.Commits[0].Files)
	}
	status := gitRun("status", "--porcelain")
	if strings.Contains(status, "custom-out") || strings.Contains(status, "project-map") {
		t.Fatalf("output dirs should be gitignored, got status:\n%s", status)
	}
}

func TestHistoryNextIDAndEmptyContentHashReturn(t *testing.T) {
	h := history{
		Journal: []stamp{
			{ID: 10, Hash: "h1", ContentHash: ""},
		},
		Snapshots: []snapshot{
			{stamp: stamp{ID: 10, Hash: "h1", ContentHash: ""}},
		},
	}
	if got := h.nextID(); got != 11 {
		t.Fatalf("nextID=%d want=11", got)
	}
	h.Commits = []snapshot{{stamp: stamp{ID: 25, Hash: "c1"}}}
	if got := h.nextID(); got != 26 {
		t.Fatalf("nextID=%d want=26", got)
	}
	if got := h.returnTo(snapshot{stamp: stamp{ContentHash: ""}}, h.Snapshots[0]); got != 0 {
		t.Fatalf("returnTo for empty ContentHash=%d want=0", got)
	}
	h.recordScan(snapshot{stamp: stamp{Hash: "h2", ContentHash: ""}})
	if h.Snapshots[1].ID != 26 || h.Snapshots[1].ReturnTo != 0 {
		t.Fatalf("unexpected recorded snapshot: %+v", h.Snapshots[1])
	}
}

func TestViewerHTMLHydration(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not installed")
	}
	root := fixture(t, map[string]string{
		"a.ts": `export const a = 1`,
		"b.ts": `export const b = 1`,
		"c.ts": `export const c = 1`,
	})
	out := t.TempDir()
	gitRun := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=Example", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Example", "GIT_COMMITTER_EMAIL=test@example.com")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s: %v", args, b, err)
		}
	}
	gitRun("init", "-q")
	gitRun("add", ".")
	gitRun("commit", "-qm", "c1")
	if err := os.WriteFile(filepath.Join(root, "b.ts"), []byte("export const b = 2\nexport const b2 = 3\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "d.ts"), []byte("export const d = 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitRun("add", ".")
	gitRun("commit", "-qm", "c2")
	gitRun("rm", "-q", "c.ts")
	gitRun("commit", "-qm", "c3")
	if err := os.WriteFile(filepath.Join(root, "a.ts"), []byte("export const a = 99\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"scan", "--out", out, "--commits", "3", root}); err != nil {
		t.Fatal(err)
	}

	htmlBytes, err := os.ReadFile(filepath.Join(out, "project-map.html"))
	if err != nil {
		t.Fatal(err)
	}
	_, afterData, ok := bytes.Cut(htmlBytes, []byte(`<script id="project-map-data" type="application/json">`))
	if !ok {
		t.Fatal("missing data tag")
	}
	payload, _, ok := bytes.Cut(afterData, []byte(`</script>`))
	if !ok {
		t.Fatal("missing closing data tag")
	}
	_, afterHydrate, ok := bytes.Cut(htmlBytes, []byte(`// hydrate-start`))
	if !ok {
		t.Fatal("missing hydrate-start marker")
	}
	hydrateJS, _, ok := bytes.Cut(afterHydrate, []byte(`// hydrate-end`))
	if !ok {
		t.Fatal("missing hydrate-end marker")
	}

	script := "const fs = require('fs');\nconst MAP = JSON.parse(fs.readFileSync(0, 'utf8'));\n" + string(hydrateJS) + "\nprocess.stdout.write(JSON.stringify(MAP));\n"
	cmd := exec.Command("node", "-e", script)
	cmd.Stdin = bytes.NewReader(payload)
	nodeOut, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node hydration failed: %v\n%s", err, nodeOut)
	}

	var jsMap project
	if err := json.Unmarshal(nodeOut, &jsMap); err != nil {
		t.Fatalf("unmarshal node output: %v", err)
	}
	var goHist history
	if err := read(filepath.Join(out, "history.json"), &goHist); err != nil {
		t.Fatal(err)
	}
	if len(jsMap.History.Commits) != len(goHist.Commits) || len(jsMap.History.Snapshots) != len(goHist.Snapshots) {
		t.Fatalf("length mismatch js=(%d,%d) go=(%d,%d)", len(jsMap.History.Commits), len(jsMap.History.Snapshots), len(goHist.Commits), len(goHist.Snapshots))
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
