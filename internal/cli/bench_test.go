package cli

import (
	"path/filepath"
	"testing"

	"project-map/internal/files"
	"project-map/internal/project"
	"project-map/internal/scan"
	"project-map/internal/testkit"
	"project-map/internal/ui/extract"
	"project-map/internal/ui/page"
	"project-map/internal/ui/preview"
	"project-map/internal/ui/store"
	"project-map/internal/ui/uitest"
	"project-map/internal/web"
)

func BenchmarkStore(b *testing.B) {
	r := testkit.Dir(b, uitest.Sample(b, "overlay"))
	d := b.TempDir()
	p, e := scan.Run(r, d, nil)
	if e != nil {
		b.Fatal(e)
	}
	f := filepath.Join(d, "project-map.json")
	if e = files.EmitJSON(f, p); e != nil {
		b.Fatal(e)
	}
	g, e := extract.Scan(r, d)
	if e != nil {
		b.Fatal(e)
	}
	if e = store.Save(g, d); e != nil {
		b.Fatal(e)
	}
	for name, fn := range map[string]func() error{
		"Scan":         func() error { _, e := scan.Run(r, d, nil); return e },
		"LoadMap":      func() error { _, e := project.Load(f); return e },
		"LoadManifest": func() error { _, e := store.Load(store.IndexPath(d)); return e },
		"UIQuery": func() error {
			g, e := store.Load(store.IndexPath(d))
			if e != nil {
				return e
			}
			_, e = g.Nodes("/", "hero")
			return e
		},
		"UIExport": func() error {
			page, e := page.New(g, "/", "")
			if e != nil {
				return e
			}
			return web.Render(filepath.Join(d, "ui.html"), web.Interface, page, page.Hash)
		},
		"UIValidate": func() error { return g.Validate().Result(false) },
		"UIPreview":  func() error { _, e := preview.HTML(g, "/", "", "reconstructed", nil, nil); return e },
	} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if e := fn(); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

func BenchmarkUIScan(b *testing.B) {
	root := testkit.Dir(b, uitest.Sample(b, "overlay"))
	b.ReportAllocs()
	for b.Loop() {
		if _, e := extract.Scan(root, ""); e != nil {
			b.Fatal(e)
		}
	}
}
