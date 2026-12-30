package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/altvoratech/souei/internal/testkit"
)

// pagePayload returns the JSON embedded in a generated page.
func pagePayload(t *testing.T, file, id string) []byte {
	t.Helper()
	html, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	_, after, found := bytes.Cut(html, []byte(`<script id="`+id+`" type="application/json">`))
	data, _, closed := bytes.Cut(after, []byte(`</script>`))
	if !found || !closed {
		t.Fatal("no payload in", file)
	}
	return data
}

var scanTime = regexp.MustCompile(`"\d{4}-\d\d-\d\dT[^"]+"`)

// The pages read what Go writes through types declared in web/src. The samples checked
// here are the ones that the TypeScript tests use, so a change on one side shows up in
// the other. Run with UPDATE_SAMPLES=1 to write them again.
func TestWebSamples(t *testing.T) {
	root := filepath.Join(testkit.Dir(t, map[string]string{
		"shop/package.json":               `{"name":"shop","workspaces":["packages/*"],"dependencies":{"react":"19"}}`,
		"shop/tsconfig.json":              `{"compilerOptions":{"paths":{"@/*":["./*"]}}}`,
		"shop/packages/ui/package.json":   `{"name":"@shop/ui","exports":{"./*":"./src/*.tsx"}}`,
		"shop/packages/ui/src/button.tsx": `import { useId } from "react"; export function Button({ children }) { return <button className="p-4">{children}</button> }`,
		"shop/app/globals.css":            ":root { --cor: #0f766e; }\n@media (min-width: 768px) { .grade { --cor: red; } }\n",
		"shop/app/layout.tsx":             `import "./globals.css"; export default function Layout({ children }) { return <body>{children}</body> }`,
		"shop/app/page.tsx":               `import { Button } from "@shop/ui/button"; import { missing } from "./gone"; import { Renderer } from "@json-render/react"; import toolbar from "./toolbar.json"; export default function Page({ items, ready }) { if (!ready) return null; return <main className="grid"><h1>Olá</h1><img src="/ausente.png" alt="" />{items.map(i => <Button key={i}>{i}</Button>)}<Renderer spec={toolbar}/></main> }`,
		"shop/app/toolbar.json":           `{"root":"show","state":{"open":false},"elements":{"show":{"type":"Button","props":{"label":"Show tools"},"visible":{"$state":"/open","eq":false},"on":{"press":{"action":"setState","params":{"statePath":"/open","value":true}}}}}}`,
		"shop/scripts/build.ts":           `import path from "node:path"; const app = path.join(import.meta.dir, "../app"); await Bun.file(path.join(app, "globals.css")).text(); await Bun.build({entrypoints: [path.join(app, "page.tsx")]});`,
		"shop/guide.html":                 `<!doctype html><main><section id="steps"><h2>Steps</h2><p id="step"></p></section></main><script>const steps = ["Coffee & tea"]; document.getElementById("step").textContent = steps[0]</script>`,
		"shop/old.ts":                     `export const old = 1`,
	}), "shop")
	commit := func(message string) {
		testkit.Git(t, root, "add", ".")
		testkit.Git(t, root, "commit", "-qm", message)
	}
	testkit.Git(t, root, "init", "-q")
	commit("feat: primeira versão")
	if e := os.Remove(filepath.Join(root, "old.ts")); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "README.md"), []byte("# Shop\n"), 0644); e != nil {
		t.Fatal(e)
	}
	commit("docs: troca arquivo antigo por README")

	out := t.TempDir()
	mustRun(t, "scan", "--commits", "2", "--note", "amostra", "--out", out, root)
	mustRun(t, "ui", "export", "--input", filepath.Join(out, "ui/index.json"))
	// Embedded paths are JSON strings, including escaped Windows separators.
	quotedRoot, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ page, id, sample string }{
		{"souei.html", "souei-data", "map.json"},
		{"souei-ui.html", "payload", "interface.json"},
	} {
		data := scanTime.ReplaceAll(pagePayload(t, filepath.Join(out, c.page), c.id), []byte(`"2026-01-02T03:04:05Z"`))
		data = bytes.ReplaceAll(data, quotedRoot, []byte(`"/shop"`))
		var got bytes.Buffer
		if e := json.Indent(&got, data, "", "  "); e != nil {
			t.Fatal(e)
		}
		got.WriteByte('\n')
		sample := filepath.Join("../../web/test/samples", c.sample)
		if os.Getenv("UPDATE_SAMPLES") != "" {
			if e := os.WriteFile(sample, got.Bytes(), 0644); e != nil {
				t.Fatal(e)
			}
		}
		want, e := os.ReadFile(sample)
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(got.Bytes(), want) {
			t.Errorf("%s changed. Review web/src and run: UPDATE_SAMPLES=1 go test -run TestWebSamples ./internal/cli", c.sample)
		}
	}
}
