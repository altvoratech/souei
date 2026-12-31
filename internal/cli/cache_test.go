package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/altvoratech/souei/internal/cache"
	"github.com/altvoratech/souei/internal/scan"
	"github.com/altvoratech/souei/internal/ui/extract"
	"github.com/altvoratech/souei/internal/ui/uitest"
)

// A scan that reuses what the last one read gives the same maps as one that reads it all.
func TestCachedScanMatchesFullScan(t *testing.T) {
	root, out := uitest.Project(t)
	for name, text := range mixedFiles {
		write(t, root, name, text)
	}
	name := filepath.Join(t.TempDir(), "cache.db")
	maps := func(c scan.Cache) string {
		t.Helper()
		p, g, e := extract.Run(root, out, nil, c)
		if e != nil {
			t.Fatal(e)
		}
		p.Meta.GeneratedAt = ""
		data, e := json.Marshal([]any{p, g, g.Summary()})
		if e != nil {
			t.Fatal(e)
		}
		return string(data)
	}
	for _, step := range []struct {
		name   string
		change func()
	}{
		{"first scan", func() {}},
		{"nothing changed", func() {}},
		{"edited file", func() { write(t, root, "ui/card.tsx", `export function Card() { return <p>New</p> }`) }},
		{"import that starts to resolve", func() { write(t, root, "lib/later.ts", `export const later = 1`) }},
		{"import that no longer resolves", func() { os.Remove(filepath.Join(root, "lib/later.ts")) }},
		{"moved file", func() {
			if e := os.Rename(filepath.Join(root, "ui/card.tsx"), filepath.Join(root, "ui/old/card.tsx")); e != nil {
				t.Fatal(e)
			}
		}},
		{"alias to another folder", func() { write(t, root, "tsconfig.json", `{"compilerOptions":{"paths":{"@/*":["./ui/*"]}}}`) }},
	} {
		step.change()
		c := cache.Open(name)
		if got, want := maps(c), maps(nil); got != want {
			t.Fatalf("%s:\n got %s\nwant %s", step.name, got, want)
		}
		if e := c.Save(); e != nil {
			t.Fatal(e)
		}
	}
}

var mixedFiles = map[string]string{
	"tsconfig.json":              `{"compilerOptions":{"paths":{"@/*":["./*"]}}}`,
	"app/other/page.tsx":         `import { later } from "../../lib/later"; import { Card } from "@/card"; export default () => <Card>{later}</Card>`,
	"scripts/build.ts":           `import path from "node:path"; await Bun.write(path.join(import.meta.dir, "../lib/made.js"), "x")`,
	"lib/uses.ts":                "import './made.js'\r\nexport const uses = 1\r\n",
	"tool/main.go":               "package main\n\nimport _ \"embed\"\n\n//go:embed *.txt\nvar text string\n\nfunc Main() {}\n",
	"tool/note.txt":              "note",
	"py/app/__init__.py":         "",
	"py/app/main.py":             "from . import other\nfrom .other import thing\nimport json\n",
	"py/app/other.py":            "def thing(): pass\n",
	"docs/page.mdx":              "import { Card } from '../ui/card'\n\n# Hi\n",
	"site/index.astro":           "---\nimport Card from '../ui/card'\n---\n<Card/>\n<script>import '../lib/uses'</script>\n",
	"broken/partial.tsx":         `export function Half() { return <div`,
	".github/workflows/ci":       "run: ../../tool/main.go",
	"web/nuxt.config.ts":         "",
	"web/app/components/Box.vue": "<template><b/></template>",
	"web/app/pages/index.vue":    "<template><Box/></template>",
}

func write(t *testing.T, root, name, text string) {
	t.Helper()
	name = filepath.Join(root, filepath.FromSlash(name))
	if e := os.MkdirAll(filepath.Dir(name), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(name, []byte(text), 0644); e != nil {
		t.Fatal(e)
	}
}
