package cli

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/testkit"
	"github.com/altvoratech/souei/internal/ui/capture"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/page"
	"github.com/altvoratech/souei/internal/ui/store"
	"github.com/altvoratech/souei/internal/ui/uitest"
	"github.com/altvoratech/souei/internal/web"
)

func TestAllStatic(t *testing.T) {
	r, d := testStore(t)
	t.Setenv("PATH", t.TempDir())
	mustRun(t, "scan", r)
	mustRun(t, "ui", "scan", r, "--all")
	for _, name := range []string{"souei.html", "souei-validation.html", "ui/indexes/assets.json", "ui/indexes/routes.json", "ui/indexes/tokens.json", "ui/indexes/components.json", "ui/previews/home.html"} {
		if _, e := os.Stat(filepath.Join(d, name)); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := os.Stat(filepath.Join(d, "ui/snapshots")); !os.IsNotExist(e) {
		t.Fatal("browser")
	}
	for i := 0; i < 2; i++ {
		p, e := project.Load(filepath.Join(d, "souei.json"))
		if e != nil {
			t.Fatal(e)
		}
		g, e := store.Load(r)
		if e != nil {
			t.Fatal(e)
		}
		core, e := web.Outdated([]string{filepath.Join(d, "souei.html")}, web.Fingerprint(p))
		if e != nil {
			t.Fatal(e)
		}
		ui, e := page.Stale(d, g)
		if e != nil || (len(core) > 0) != (i == 1) || (len(ui) > 0) != (i == 1) {
			t.Fatal(core, ui, e)
		}
		if i == 0 {
			if e := os.WriteFile(filepath.Join(r, "app/page.tsx"), []byte("export default function Page(){return <main>Alterado</main>}"), 0600); e != nil {
				t.Fatal(e)
			}
			// Both update the saved maps without regenerating HTML.
			mustRun(t, "deps", "--refresh", "--root", r, "app/page.tsx")
			mustRun(t, "ui", "tree", "/", "--refresh", "--root", r)
		}
	}
}

func TestLoadStores(t *testing.T) {
	r, d := testStore(t)
	mustRun(t, "scan", r)
	mustRun(t, "ui", "scan", r)
	if _, e := project.Load(filepath.Join(d, "souei.json")); e != nil {
		t.Fatal(e)
	}
	if _, e := store.Load(r); e != nil {
		t.Fatal(e)
	}
	g := graph.New()
	g.Routes["/"] = []string{"missing"}
	if e := store.Save(g, d); e != nil {
		t.Fatal(e)
	}
	if _, e := store.Load(store.IndexPath(d)); e == nil {
		t.Fatal("route")
	}
	if e := files.EmitJSON(store.IndexPath(d), store.Index{Version: graph.Version + 1, Routes: g.Routes, Files: map[string]store.Part{}, Assets: g.Assets}); e != nil {
		t.Fatal(e)
	}
	if _, e := store.Load(store.IndexPath(d)); e == nil {
		t.Fatal("version")
	}
}

func TestMinimalUI(t *testing.T) {
	r, d := testStore(t)
	mustRun(t, "ui", "scan", r)
	var saved []string
	e := filepath.WalkDir(filepath.Join(d, "ui"), func(name string, f os.DirEntry, e error) error {
		if e == nil && !f.IsDir() {
			rel, _ := filepath.Rel(d, name)
			saved = append(saved, filepath.ToSlash(rel))
		}
		return e
	})
	if e != nil || strings.Join(saved, " ") != "ui/components/app/page.tsx.json ui/index.json ui/styles.json" {
		t.Fatal(saved, e)
	}
	b, e := os.ReadFile(filepath.Join(d, "souei.html"))
	if e != nil || !strings.Contains(string(b), "app/page.tsx#Page") {
		t.Fatal("interface HTML missing or without data", e)
	}
}

func TestUIDiffAndSavedContract(t *testing.T) {
	shop := func(gap, css string) string {
		root := testkit.Dir(t, map[string]string{
			"app/page.tsx":    `import "./globals.css"; import { Card } from "../ui/card"; export default function Page() { return <main><Card/></main> }`,
			"app/globals.css": css,
			"ui/card.tsx":     `export function Card() { return <div className="flex ` + gap + `"/> }`,
		})
		mustRun(t, "scan", "--no-history", root)
		return root
	}
	const css = `:root { --color: red; }`
	ref, moved, changed := shop("gap-4", css), shop("gap-4", "\n"+css), shop("gap-8", "\n"+css)
	name := filepath.Join(t.TempDir(), "main.json")
	mustRun(t, "ui", "contract", "/", "--root", ref, "--region", "main", "--out", name)
	for _, args := range [][]string{
		{"ui", "diff", "--reference", ref, "--target"},
		{"ui", "check", "--contract", name, "--target"},
	} {
		if got := strings.TrimSpace(captureRunStdout(t, append(args, moved))); got != "PASS" {
			t.Fatal(args, got)
		}
		if err := Run(append(args, changed)); err == nil || err.Error() != "differences: 1" {
			t.Fatal(args, err)
		}
	}
}

func TestUICheckSavedTokenLines(t *testing.T) {
	root, _ := testStore(t)
	write(t, root, "app/globals.css", ":root { --color: blue; }\n@media print { :root { --color: black; } }")
	mustRun(t, "scan", root)
	dir := t.TempDir()
	write(t, dir, "old.json", `{"Version":1,"Route":"/","Required":{
		"theme.app/globals.css:2 :root.--color":"red",
		"theme.app/globals.css:10 :root.--color":"blue",
		"theme.app/globals.css:11 @media print › :root.--color":"black"
	}}`)
	args := []string{"ui", "check", "--contract", filepath.Join(dir, "old.json"), "--target", root}
	if got := strings.TrimSpace(captureRunStdout(t, args)); got != "PASS" {
		t.Fatal(got)
	}
	write(t, root, "app/globals.css", ":root { --color: blue; }\n@media print { :root { --color: gray; } }")
	mustRun(t, "scan", root)
	if err := Run(args); err == nil || err.Error() != "differences: 1" {
		t.Fatal("changed print token:", err)
	}
}

func TestStoredQuery(t *testing.T) {
	r, d := testStore(t)
	mustRun(t, "ui", "scan", r)
	f := store.IndexPath(d)
	if e := os.Rename(filepath.Join(r, "app"), filepath.Join(r, "other")); e != nil {
		t.Fatal(e)
	}
	mustRun(t, "ui", "tree", "/", "--root", r)
	mustRun(t, "ui", "tree", "/", "--input", f)
	if e := runUI([]string{"tree", "/", "--root", r, "--refresh"}); e == nil {
		t.Fatal("stale")
	}
}

func TestSelectiveIndex(t *testing.T) {
	r, d := testStore(t)
	mustRun(t, "ui", "scan", r)
	mustRun(t, "ui", "indexes", "--root", r, "--routes")
	entries, e := os.ReadDir(filepath.Join(d, "ui/indexes"))
	if e != nil || len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), "routes.") {
		t.Fatal(entries, e)
	}
}

func TestPortable(t *testing.T) {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 1, 1)))
	r := testkit.Dir(t, map[string]string{"public/a.png": b.String(), "app/page.tsx": `export default function Page(){return <img src="/a.png"/>}`})
	d := t.TempDir()
	mustRun(t, "ui", "scan", r, "--out", d)
	f := filepath.Join(d, "1x1.json")
	if e := files.EmitJSON(f, capture.Snapshot{Version: 1, Viewport: "1x1", PNG: b.Bytes()}); e != nil {
		t.Fatal(e)
	}
	file := filepath.Join(t.TempDir(), "portable.html")
	args := []string{"export", "--root", r, "--input", store.IndexPath(d), "--out", file, "--portable", "--include-source", "--include-snapshots", "--snapshots", d, "--views", "1x1"}
	if e := runUI(args); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(r, "public/a.png"), []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	if runUI(args) == nil {
		t.Fatal("asset alterado")
	}
	raw, e := os.ReadFile(file)
	if e != nil || !bytes.Contains(raw, []byte("data:image/png;base64,iVBOR")) || !bytes.Contains(raw, []byte("export default function")) || !bytes.Contains(raw, []byte("1x1")) {
		t.Fatal(e)
	}
	if _, e := files.ReadVerified(r, "../secret", strings.Repeat("0", 64), 1); e == nil {
		t.Fatal("escape")
	}
	if _, e := files.ReadVerified(r, "public/a.png", "x", 1); e == nil {
		t.Fatal("size")
	}
}

func TestUISource(t *testing.T) {
	r, _ := testStore(t)
	mustRun(t, "ui", "scan", r)
	args := []string{"context", "/", "--root", r}
	if e := runUI(args); e != nil {
		t.Fatal(e)
	}
	f := filepath.Join(r, "app/page.tsx")
	if e := os.WriteFile(f, []byte("changed"), 0600); e != nil {
		t.Fatal(e)
	}
	if runUI(args) == nil {
		t.Fatal("stale")
	}
	if e := os.Rename(f, f+".old"); e != nil {
		t.Fatal(e)
	}
	if runUI(args) == nil {
		t.Fatal("missing")
	}
}

func TestUIStoreDetectsMixedParts(t *testing.T) {
	root, out := uitest.Project(t)
	mustRun(t, "ui", "scan", root)
	part := store.PartPath(filepath.Join(out, "ui"), "app/page.tsx")
	b, e := os.ReadFile(part)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(part, append(b, ' '), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = store.Load(root); e == nil || !strings.Contains(e.Error(), "souei scan") {
		t.Fatal("accepted a part of another scan:", e)
	}
	if e = os.Remove(part); e != nil {
		t.Fatal(e)
	}
	if _, e = store.Load(root); e == nil {
		t.Fatal("accepted a missing part")
	}
	mustRun(t, "ui", "scan", root)
	if _, e = store.Load(root); e != nil {
		t.Fatal("a new scan did not fix it:", e)
	}
}

func TestUIStoreRemovesOnlyItsOwnFiles(t *testing.T) {
	root, out := uitest.Project(t)
	ui := filepath.Join(out, "ui")
	mustRun(t, "ui", "scan", root)
	mine := filepath.Join(ui, "components/ui/button.tsx")
	legacy := filepath.Join(ui, "manifest.json")
	for name, text := range map[string]string{mine: "by the user", legacy: `{"Version":1,"Components":{},"Routes":{}}`} {
		if e := os.WriteFile(name, []byte(text), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.RemoveAll(filepath.Join(root, "ui/old")); e != nil {
		t.Fatal(e)
	}
	mustRun(t, "ui", "scan", root)
	for _, name := range []string{store.PartPath(ui, "ui/old/gone.tsx"), filepath.Join(ui, "components/ui/old"), legacy} {
		if _, e := os.Stat(name); !os.IsNotExist(e) {
			t.Fatal("left behind:", name)
		}
	}
	if b, e := os.ReadFile(mine); e != nil || string(b) != "by the user" {
		t.Fatal("removed a file it did not create:", e)
	}
	if e := os.WriteFile(legacy, []byte(`{"name":"outro app"}`), 0600); e != nil {
		t.Fatal(e)
	}
	mustRun(t, "ui", "scan", root)
	if _, e := os.Stat(legacy); e != nil {
		t.Fatal("removed a manifest.json of another format")
	}
}

func TestUISearchAndReadFlags(t *testing.T) {
	root, _ := uitest.Project(t)
	mustRun(t, "ui", "scan", root)
	mustRun(t, "ui", "search", "card", "--root", root, "--limit", "1")
	mustRun(t, "ui", "read", "Card", "--root", root, "--max-bytes", "0")
	for _, args := range [][]string{{"search", "--root", root}, {"search", "card", "--root", root, "--limit", "0"}, {"read", "Card", "--root", root, "--max-bytes", "-1"}} {
		if runUI(args) == nil {
			t.Fatal("accepted:", args)
		}
	}
}
