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
		"loja/package.json":               `{"name":"loja","workspaces":["packages/*"],"dependencies":{"react":"19"}}`,
		"loja/tsconfig.json":              `{"compilerOptions":{"paths":{"@/*":["./*"]}}}`,
		"loja/packages/ui/package.json":   `{"name":"@loja/ui","exports":{"./*":"./src/*.tsx"}}`,
		"loja/packages/ui/src/button.tsx": `import { useId } from "react"; export function Button({ children }) { return <button className="p-4">{children}</button> }`,
		"loja/app/globals.css":            ":root { --cor: #0f766e; }\n@media (min-width: 768px) { .grade { --cor: red; } }\n",
		"loja/app/layout.tsx":             `import "./globals.css"; export default function Layout({ children }) { return <body>{children}</body> }`,
		"loja/app/page.tsx":               `import { Button } from "@loja/ui/button"; import { missing } from "./gone"; export default function Page({ items, ready }) { if (!ready) return null; return <main className="grid"><h1>Olá</h1><img src="/ausente.png" alt="" />{items.map(i => <Button key={i}>{i}</Button>)}</main> }`,
		"loja/scripts/build.ts":           `import path from "node:path"; const app = path.join(import.meta.dir, "../app"); await Bun.file(path.join(app, "globals.css")).text(); await Bun.build({entrypoints: [path.join(app, "page.tsx")]});`,
		"loja/old.ts":                     `export const old = 1`,
	}), "loja")
	commit := func(message string) {
		testkit.Git(t, root, "add", ".")
		testkit.Git(t, root, "commit", "-qm", message)
	}
	testkit.Git(t, root, "init", "-q")
	commit("feat: primeira versão")
	if e := os.Remove(filepath.Join(root, "old.ts")); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "LEIAME.md"), []byte("# Loja\n"), 0644); e != nil {
		t.Fatal(e)
	}
	commit("docs: troca arquivo antigo por LEIAME")

	out := t.TempDir()
	mustRun(t, "scan", "--commits", "2", "--note", "amostra", "--out", out, root)
	mustRun(t, "ui", "scan", "--out", out, root)
	for _, c := range []struct{ page, id, sample string }{
		{"project-map.html", "project-map-data", "map.json"},
		{"project-map-ui.html", "payload", "interface.json"},
	} {
		data := scanTime.ReplaceAll(pagePayload(t, filepath.Join(out, c.page), c.id), []byte(`"2026-01-02T03:04:05Z"`))
		data = bytes.ReplaceAll(data, []byte(root), []byte("/loja"))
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
