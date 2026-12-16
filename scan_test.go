package main

import (
	"bytes"
	"os"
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
