package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
	if len(p.History.Snapshots) != 2 || len(p.Files) != 3 {
		t.Fatalf("snapshots=%d files=%d", len(p.History.Snapshots), len(p.Files))
	}
	b, err := os.ReadFile(filepath.Join(root, "result", "project-map.html"))
	if err != nil || bytes.Contains(b, []byte("</script><script>bad()")) || !bytes.Contains(b, []byte(`\u003c/script\u003e`)) {
		t.Fatalf("HTML inválido: %v", err)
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
