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
	for _, name := range []string{"project-map.html", "project-map-ui.html", "project-map-validation.html", "ui/indexes/assets.json", "ui/indexes/routes.json", "ui/indexes/tokens.json", "ui/indexes/components.json", "ui/previews/home.html"} {
		if _, e := os.Stat(filepath.Join(d, name)); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := os.Stat(filepath.Join(d, "ui/snapshots")); !os.IsNotExist(e) {
		t.Fatal("browser")
	}
	for i := 0; i < 2; i++ {
		p, e := project.Load(filepath.Join(d, "project-map.json"))
		if e != nil {
			t.Fatal(e)
		}
		g, e := store.Load(r)
		if e != nil {
			t.Fatal(e)
		}
		core, e := web.Outdated([]string{filepath.Join(d, "project-map.html")}, web.Fingerprint(p))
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
	if _, e := project.Load(filepath.Join(d, "project-map.json")); e != nil {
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
	b, e := os.ReadFile(filepath.Join(d, "project-map-ui.html"))
	if e != nil || !strings.Contains(string(b), "app/page.tsx#Page") {
		t.Fatal("HTML da interface ausente ou sem dados", e)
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
	if _, e = store.Load(root); e == nil || !strings.Contains(e.Error(), "ui scan") {
		t.Fatal("aceitou parte de outro scan:", e)
	}
	if e = os.Remove(part); e != nil {
		t.Fatal(e)
	}
	if _, e = store.Load(root); e == nil {
		t.Fatal("aceitou parte ausente")
	}
	mustRun(t, "ui", "scan", root)
	if _, e = store.Load(root); e != nil {
		t.Fatal("novo scan não corrigiu:", e)
	}
}

func TestUIStoreRemovesOnlyItsOwnFiles(t *testing.T) {
	root, out := uitest.Project(t)
	ui := filepath.Join(out, "ui")
	mustRun(t, "ui", "scan", root)
	mine := filepath.Join(ui, "components/ui/button.tsx")
	legacy := filepath.Join(ui, "manifest.json")
	for name, text := range map[string]string{mine: "do usuário", legacy: `{"Version":1,"Components":{},"Routes":{}}`} {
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
			t.Fatal("sobrou:", name)
		}
	}
	if b, e := os.ReadFile(mine); e != nil || string(b) != "do usuário" {
		t.Fatal("apagou arquivo que não criou:", e)
	}
	if e := os.WriteFile(legacy, []byte(`{"name":"outro app"}`), 0600); e != nil {
		t.Fatal(e)
	}
	mustRun(t, "ui", "scan", root)
	if _, e := os.Stat(legacy); e != nil {
		t.Fatal("apagou manifest.json de outro formato")
	}
}

func TestUISearchAndReadFlags(t *testing.T) {
	root, _ := uitest.Project(t)
	mustRun(t, "ui", "scan", root)
	mustRun(t, "ui", "search", "card", "--root", root, "--limit", "1")
	mustRun(t, "ui", "read", "Card", "--root", root, "--max-bytes", "0")
	for _, args := range [][]string{{"search", "--root", root}, {"search", "card", "--root", root, "--limit", "0"}, {"read", "Card", "--root", root, "--max-bytes", "-1"}} {
		if runUI(args) == nil {
			t.Fatal("aceitou:", args)
		}
	}
}
