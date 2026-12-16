package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func scanFixture(t *testing.T, files map[string]string) *project {
	t.Helper()
	root := fixture(t, files)
	p, err := scan(root, filepath.Join(root, "out"), nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFrameworkScopes(t *testing.T) {
	files := map[string]string{
		"package.json":                         `{"workspaces":["units/*"]}`,
		"units/a/package.json":                 `{"name":"a","dependencies":{"next":"16"}}`,
		"units/b/package.json":                 `{"name":"b"}`,
		"units/c/package.json":                 `{"name":"c","devDependencies":{"astro":"6"}}`,
		"units/c/astro.config.mjs":             `export default defineConfig({srcDir:"./website"})`,
		"units/c/website/pages/index.astro":    `<main/>`,
		"units/c/website/pages/_private.astro": `<main/>`,
		"units/a/demo/package.json":            `{"private":true}`,
		"units/a/demo/app/page.tsx":            `export default function Example(){}`,
	}
	for _, dir := range []string{"units/a/", "units/b/", "units/c/"} {
		files[dir+"src/app/(store)/[sku]/page.tsx"] = `/* head */ "use client"; export default function Product() {}`
		files[dir+"src/app/robots.ts"] = `export default function robots() {}`
		files[dir+"src/app/_private/page.tsx"] = `export default function Helper() {}`
		files[dir+"src/pages/index.astro"] = `<main/>`
	}
	p := scanFixture(t, files)
	for name, f := range p.Files {
		want := map[string]string{
			"units/a/src/app/(store)/[sku]/page.tsx": "/[sku]",
			"units/a/src/app/robots.ts":              "/robots.txt",
			"units/c/website/pages/index.astro":      "/",
		}[name]
		if f.Route != want || (want != "" && (f.Orphan || !slices.Contains(f.Signals, "entrada"))) {
			t.Errorf("%s: route=%q (want %q), signals=%v", name, f.Route, want, f.Signals)
		}
	}
	if p.Files["units/a/src/app/(store)/[sku]/page.tsx"].Directive != "use client" {
		t.Fatal("lost module directive")
	}
}

func TestNextConfigAndWorkspaceInheritance(t *testing.T) {
	p := scanFixture(t, map[string]string{
		"package.json":                   `{"workspaces":["pkgs/*"],"dependencies":{"next":"16"}}`,
		"pkgs/web/package.json":          `{"name":"web"}`,
		"pkgs/web/app/page.tsx":          `export default function Page(){}`,
		"pkgs/site/package.json":         `{"name":"site"}`,
		"pkgs/site/next.config.ts":       `const config = {pageExtensions: ['jsx']}; export default config;`,
		"pkgs/site/app/page.tsx":         `export default function Example(){}`,
		"pkgs/site/app/nested/page.jsx":  `export default function Page(){}`,
		"pkgs/site/src/app/alt/page.jsx": `export default function Alt(){}`,
		"pkgs/site/app/robots.ts":        `export default function robots(){}`,
		"outside/package.json":           `{"name":"other"}`,
		"outside/app/page.tsx":           `export default function Other(){}`,
	})
	for name, want := range map[string]string{
		"pkgs/web/app/page.tsx":          "/",
		"pkgs/site/app/page.tsx":         "",
		"pkgs/site/app/nested/page.jsx":  "/nested",
		"pkgs/site/src/app/alt/page.jsx": "",
		"pkgs/site/app/robots.ts":        "/robots.txt",
		"outside/app/page.tsx":           "",
	} {
		if f := p.Files[name]; f.Route != want {
			t.Errorf("%s: route=%q, want %q", name, f.Route, want)
		}
	}
}

func TestSemanticEvidenceNotNames(t *testing.T) {
	p := scanFixture(t, map[string]string{
		"package.json":               `{"dependencies":{"next":"16","next-intl":"4"}}`,
		"app/secret/page.tsx":        `import "../../lib/post-url"; export default function Page(){ "use server"; }`,
		"lib/gated-paths.ts":         `export const GATED_PATHS = ['secret'] as const`,
		"lib/post-url.ts":            `export function unrelated(){}`,
		"another.ts":                 `import "./unusual"`,
		"unusual.ts":                 `import "next-intl/server"`,
		"agents/adk/mock.py":         `def FastAPI(): pass` + "\napp = FastAPI()",
		"intelligence/flows/task.py": `class APIRouter: pass` + "\nr = APIRouter()",
		"elsewhere/start.py":         "from fastapi import FastAPI as Create\napp = Create()",
		"elsewhere/r.py":             "import fastapi as fa\nrouter = fa.APIRouter()",
	})
	for name, role := range map[string]string{
		"app/secret/page.tsx": "route-page", "lib/post-url.ts": "module",
		"agents/adk/mock.py": "python", "intelligence/flows/task.py": "python",
		"elsewhere/start.py": "py-app", "elsewhere/r.py": "py-router",
	} {
		if f := p.Files[name]; f.Role != role || f.Directive != "" || slices.Contains(f.Signals, "next-intl") {
			t.Errorf("%s: expected %s without guessed signals, got %+v", name, role, f)
		}
	}
	if !slices.Contains(p.Files["another.ts"].Signals, "via import: next-intl") || !slices.Contains(p.Files["unusual.ts"].Signals, "next-intl") {
		t.Fatal("dependency evidence should survive arbitrary file names")
	}
}

func TestReachabilityIsNotImporterCount(t *testing.T) {
	p := scanFixture(t, map[string]string{
		"package.json":        `{"exports":"./start.ts","bin":{"demo":"./cli.ts"},"scripts":{"start":"node scripts/run.js"}}`,
		"start.ts":            `import "./live"`,
		"live.ts":             `import "./start"`,
		"scripts/run.js":      `import "../task"`,
		"task.ts":             `export const task = 1`,
		"cli.ts":              `export {}`,
		"index.ts":            `export {}`,
		"old.ts":              `import "./helper"`,
		"helper.ts":           `export const helper = 1`,
		"alone.ts":            `export const alone = 1`,
		"cycle1.ts":           `import "./cycle2"`,
		"cycle2.ts":           `import "./cycle1"`,
		"nested/package.json": `{}`,
		"nested/alone.ts":     `export const unknown = 1`,
		"app.py":              `import os`,
	})
	for name, want := range map[string]string{
		"start.ts": "entry", "cli.ts": "entry", "scripts/run.js": "entry",
		"live.ts": "reachable", "task.ts": "reachable",
		"old.ts": "unreachable", "helper.ts": "unreachable", "cycle1.ts": "unreachable",
		"cycle2.ts": "unreachable", "alone.ts": "unreachable", "index.ts": "unreachable",
		"nested/alone.ts": "unknown", "app.py": "unknown",
	} {
		if got := p.Files[name].Reach; got != want {
			t.Errorf("%s: reach=%q, want %q", name, got, want)
		}
	}
	if !p.Files["old.ts"].Orphan || p.Files["helper.ts"].Orphan || p.Files["cycle1.ts"].Orphan || p.Files["cli.ts"].Orphan {
		t.Fatal("orphan status must reflect direct consumers and exclude entries")
	}
	if !slices.Contains(p.Files["alone.ts"].Signals, "isolado") || slices.Contains(p.Files["old.ts"].Signals, "isolado") {
		t.Fatal("isolated status requires zero incoming and outgoing dependencies")
	}
}

func TestGoEntryPackage(t *testing.T) {
	p := scanFixture(t, map[string]string{
		"go.mod":         "module demo\n",
		"cmd/program.go": "package main\nfunc main(){ run() }",
		"cmd/action.go":  "package main\nimport \"demo/work\"\nfunc run(){ work.Do() }",
		"work/other.go":  "package work\nfunc Do() {}",
		"work/helper.go": "package work\nfunc main() {}",
	})
	if p.Files["cmd/program.go"].Reach != "entry" || p.Files["cmd/action.go"].Reach != "reachable" ||
		p.Files["work/other.go"].Reach != "reachable" || p.Files["work/helper.go"].Reach != "reachable" ||
		len(p.Files["cmd/program.go"].Imports) != 0 {
		t.Fatal("Go package reach should include siblings without adding artificial imports")
	}
}
