// Package uitest builds interface maps for tests.
package uitest

import (
	"embed"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/altvoratech/souei/internal/testkit"
	"github.com/altvoratech/souei/internal/ui/extract"
	"github.com/altvoratech/souei/internal/ui/graph"
)

//go:embed testdata
var samples embed.FS

// Graph scans a project made of files.
func Graph(t testing.TB, files map[string]string) *graph.Graph {
	t.Helper()
	_, g, e := extract.Run(testkit.Dir(t, files), "", nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	return g
}

// Sample returns one of the projects in testdata.
func Sample(t testing.TB, name string) map[string]string {
	t.Helper()
	root, e := fs.Sub(samples, "testdata/"+name)
	if e != nil {
		t.Fatal(e)
	}
	files := map[string]string{}
	e = fs.WalkDir(root, ".", func(file string, d fs.DirEntry, e error) error {
		if e != nil || d.IsDir() {
			return e
		}
		b, e := fs.ReadFile(root, file)
		files[file] = string(b)
		return e
	})
	if e != nil || len(files) == 0 {
		t.Fatal(name, e)
	}
	return files
}

// SampleGraph scans one of the projects in testdata.
func SampleGraph(t testing.TB, name string) *graph.Graph {
	t.Helper()
	return Graph(t, Sample(t, name))
}

// PageSource uses a condition, both sides of a ternary and a loop.
const PageSource = `import { Card } from "../ui/card";
export default function Page({ items, open }) {
  return <main className={open ? "a" : "b"}>
    {open && <Card title="Olá <mundo>">Texto interno</Card>}
    {open ? <b>sim</b> : <i>não</i>}
    {items.map((item) => <Card key={item.id} />)}
  </main>;
}`

// Project writes a small app and returns its root and reports directory.
func Project(t *testing.T) (string, string) {
	t.Helper()
	root := testkit.Dir(t, map[string]string{
		"app/layout.tsx":   `export default function Layout({ children }) { return <body><nav/>{children}</body> }`,
		"app/page.tsx":     PageSource,
		"ui/card.tsx":      `export function Card({ title, children }) { return <section className="flex gap-4"><h2>{title}</h2>{children}</section> }`,
		"ui/old/gone.tsx":  `export function Gone() { return <p>Antigo</p> }`,
		"app/globals.css":  `:root{--accent:#f00}`,
		"public/cover.png": "png",
	})
	return root, filepath.Join(root, "souei/out")
}
