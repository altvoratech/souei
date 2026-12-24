package page

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/altvoratech/souei/internal/diag"
	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/preview"
	"github.com/altvoratech/souei/internal/ui/query"
	"github.com/altvoratech/souei/internal/web"
)

const (
	InterfaceFile  = "project-map-ui.html"
	ValidationFile = "project-map-validation.html"
)

// WriteAll writes the optional outputs of ui scan --all: indexes, validation and previews.
func WriteAll(g *graph.Graph, p *Page, dir string) error {
	if e := g.Validate().Result(false); e != nil {
		return e
	}
	if e := query.WriteIndexes(g, filepath.Join(dir, "ui/indexes"), query.IndexNames); e != nil {
		return e
	}
	p.Mode = "validation"
	if e := web.Render(filepath.Join(dir, ValidationFile), web.Interface, p, p.Hash); e != nil {
		return e
	}
	for _, route := range slices.Sorted(maps.Keys(g.Routes)) {
		doc, e := preview.HTML(g, route, "", "reconstructed", nil, nil)
		if e != nil {
			return e
		}
		if e = files.Stream(filepath.Join(dir, "ui/previews", preview.FileName(route)), strings.NewReader(web.StampDocument(doc, p.Hash))); e != nil {
			return e
		}
	}
	return nil
}

// Stale checks the pages and previews saved in dir against the current map.
func Stale(dir string, g *graph.Graph) (diag.List, error) {
	names := []string{filepath.Join(dir, InterfaceFile), filepath.Join(dir, ValidationFile)}
	previews := filepath.Join(dir, "ui/previews")
	entries, e := os.ReadDir(previews)
	if e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	for _, f := range entries {
		if strings.HasSuffix(f.Name(), ".html") {
			names = append(names, filepath.Join(previews, f.Name()))
		}
	}
	return web.Outdated(names, web.Fingerprint(g))
}
