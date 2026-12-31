package scan

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/altvoratech/souei/internal/testkit"
)

func TestAgentDirectoriesExcluded(t *testing.T) {
	root := testkit.Dir(t, map[string]string{
		".agents/package.json":          `{"name":"tools"}`,
		".claude/skills/tool.ts":        `import "../../agents/app"`,
		"web/.agents/skills/tool.ts":    `import "../../../agents/app"`,
		"web/.claude/package.json":      `{"name":"tools"}`,
		"agents/app.ts":                 `export const app = true`,
		"web/.claude-example/config.ts": "",
	})
	p, err := Run(root, t.TempDir(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Files) != 2 || len(p.Workspaces) != 0 || p.Files["web/.claude-example/config.ts"] == nil ||
		p.Files["agents/app.ts"] == nil || len(p.Files["agents/app.ts"].UsedBy) != 0 {
		t.Fatalf("unexpected inventory: files=%v workspaces=%v", p.Files, p.Workspaces)
	}
}

func TestWorkspaceBoundaries(t *testing.T) {
	root := testkit.Dir(t, map[string]string{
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
	p, err := Run(root, filepath.Join(root, "out"), Options{})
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
	if names := p.Relations("pkgs/client/template.d.ts", true, true); !slices.Equal(names, []string{"pkgs/app/src/index.tsx", "pkgs/app/src/menu.ts", "pkgs/client/src/export.ts"}) {
		t.Fatal(names)
	}
	if names := p.Relations("pkgs/client/src/cycle.ts", false, true); !slices.Equal(names, []string{"pkgs/client/src/cycle2.ts"}) {
		t.Fatal(names)
	}
	if names := p.Relations("pkgs/client", true, true); !slices.Equal(names, []string{"pkgs/app", "pkgs/cli"}) {
		t.Fatal(names)
	}
	w := p.Workspaces["pkgs/app"]
	if !slices.Equal(w.Deps["pkgs/client"], []string{"dev", "import"}) || !slices.Contains(w.References, ".github/workflows/app.yml") {
		t.Fatalf("%+v", w)
	}
}

func TestLanguageEdges(t *testing.T) {
	root := testkit.Dir(t, map[string]string{
		"site/post.mdx":   "import Demo from './Demo.astro'\n\n```js\nimport './fake'\n```",
		"site/Demo.astro": "---\nimport './style.css'\n---\n<script>import './ui'</script>",
		"site/style.css":  "", "site/ui.ts": "",
		"vite/index.html":  `<link href="/icon.svg" rel=icon><link href="https://a.b/c.css"/><script type="module" src="/src/main.ts?v=1"></script><script type="module">import "./src/inline"</script><script src="gone.js"></script>`,
		"vite/src/main.ts": "", "vite/src/inline.ts": "", "vite/public/icon.svg": "",
		"go.mod": "module demo\n", "main.go": "package main\nimport \"demo/lib\"\n//go:embed view.html\nvar view string",
		"lib/pkg.go": "package lib", "lib/pkg_test.go": "package lib", "view.html": "",
		"backend/src/app/main.py": "from . import util\nfrom app.data import fetch\nimport os",
		"backend/src/app/util.py": "", "backend/src/app/data.py": "def fetch(): pass",
	})
	p, err := Run(root, filepath.Join(root, "out"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string][]string{
		"site/post.mdx":           {"site/Demo.astro"},
		"site/Demo.astro":         {"site/style.css", "site/ui.ts"},
		"vite/index.html":         {"vite/public/icon.svg", "vite/src/inline.ts", "vite/src/main.ts"},
		"main.go":                 {"lib/pkg.go", "view.html"},
		"backend/src/app/main.py": {"backend/src/app/data.py", "backend/src/app/util.py"},
	} {
		f := p.Files[file]
		if !slices.Equal(f.Imports, want) || len(f.Unresolved) > 0 {
			t.Errorf("%+v", f)
		}
	}
}
