// Package extract builds a shared interface map from JSX, Vue, HTML and declarative JSON.
package extract

import (
	"encoding/json"
	"maps"
	"path"
	"path/filepath"
	"slices"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/altvoratech/souei/internal/nuxt"
	"github.com/altvoratech/souei/internal/progress"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/scan"
	"github.com/altvoratech/souei/internal/ui/css"
	"github.com/altvoratech/souei/internal/ui/graph"
)

// extractor builds the UI graph while the core analysis walks the project, so each
// file is read and parsed only once.
type extractor struct {
	graph    *graph.Graph
	defaults graph.Map            // file → component of its default export
	imports  map[string]graph.Map // file → local name → "spec#export", and "@spec" → file
	urls     [][2]string          // stylesheet, url
	layouts  graph.Map            // Nuxt page → layout it asks for
	apps     []nuxt.App
}

func newExtractor() *extractor {
	return &extractor{graph: graph.New(), defaults: graph.Map{}, imports: map[string]graph.Map{}, layouts: graph.Map{}}
}

// fileData is what one file gives to the graph, saved between scans.
type fileData struct {
	Components map[string]graph.Wire `json:",omitempty"` // By name.
	Default    string                `json:",omitempty"`
	Page       string                `json:",omitempty"` // Component of a whole HTML page.
	Imports    graph.Map             `json:",omitempty"`
	CSS        []css.Rule            `json:",omitempty"`
	URLs       []string              `json:",omitempty"`
	Layout     string                `json:",omitempty"` // Of a Nuxt page.
	Warnings   []string              `json:",omitempty"`
}

func (d *fileData) encode() json.RawMessage {
	// Strings, numbers and maps of strings: it cannot fail.
	b, _ := json.Marshal(d)
	return b
}

// Per-file visitors run in parallel, so they do not touch the graph.
func (x *extractor) Stylesheet(file string, src []byte) json.RawMessage {
	d := fileData{CSS: css.Parse(file, string(src)), URLs: css.Resources(string(src))}
	return d.encode()
}

func (x *extractor) Tree(file string, root *tree_sitter.Node, src []byte) json.RawMessage {
	d := fileData{Components: map[string]graph.Wire{}}
	switch ext := path.Ext(file); {
	case ext == ".tsx" || ext == ".jsx":
		d.read(file, root, src)
	case isHTML(file):
		d.readHTML(file, root, src)
	default:
		return nil
	}
	return d.encode()
}

func (x *extractor) File(file string, data json.RawMessage) error {
	var d fileData
	if e := json.Unmarshal(data, &d); e != nil {
		return e
	}
	for name, w := range d.Components {
		readable(w.Data)
		x.graph.Components[file+"#"+name] = w.Unpack("", file)
	}
	if d.Default != "" {
		x.defaults[file] = file + "#" + d.Default
	}
	if d.Page != "" {
		x.graph.Routes["/"+file] = []string{file + "#" + d.Page}
	}
	if d.Imports == nil && path.Ext(file) == ".vue" {
		d.Imports = graph.Map{} // Its components may come without an import.
	}
	if d.Imports != nil {
		x.imports[file] = d.Imports
	}
	if d.Layout != "" {
		x.layouts[file] = d.Layout
	}
	x.graph.CSS = append(x.graph.CSS, d.CSS...)
	x.graph.Warnings = append(x.graph.Warnings, d.Warnings...)
	for _, url := range d.URLs {
		x.urls = append(x.urls, [2]string{file, url})
	}
	return nil
}

func (x *extractor) Import(file, spec, target string) {
	if x.imports[file] != nil {
		x.imports[file]["@"+spec] = target
	}
}

// Run analyzes the project at root once and returns both of its maps. Files under out,
// if any, are its own reports and are skipped.
func Run(root, out string, status *progress.Progress, cache scan.Cache) (*project.Project, *graph.Graph, error) {
	root, e := filepath.Abs(root)
	if e != nil {
		return nil, nil, e
	}
	if out != "" {
		if out, e = filepath.Abs(out); e != nil {
			return nil, nil, e
		}
	}
	x := newExtractor()
	p, e := scan.Run(root, out, scan.Options{Status: status, Visitor: x, Cache: cache})
	if e != nil {
		return nil, nil, e
	}
	return p, x.finish(p), nil
}

// Commit is Run for a commit, read from Git without a checkout.
func Commit(root, out, id, date string, cache scan.Cache) (*project.Project, *graph.Graph, error) {
	x := newExtractor()
	p, e := scan.Commit(root, out, id, date, scan.Options{Visitor: x, Cache: cache})
	if e != nil {
		return nil, nil, e
	}
	return p, x.finish(p), nil
}

// finish connects what the pass over the files collected.
func (x *extractor) finish(p *project.Project) *graph.Graph {
	g := x.graph
	x.apps = nuxt.Find(slices.Sorted(maps.Keys(p.Files)))
	x.resources(p)
	g.Sources = graph.Map{}
	hasData := false
	for _, c := range g.Components {
		file := c.Source.File
		hasData = hasData || path.Ext(file) == ".json"
		g.Sources[file] = p.Files[file].Digest
	}
	for _, k := range slices.Sorted(maps.Keys(p.Files)) {
		for _, s := range p.Files[k].Signals {
			if s == "partial parse" || s == "unsupported template" || s == "over 4 MiB" {
				g.Warnings = append(g.Warnings, k+": "+s)
			}
		}
	}
	x.link()
	if hasData {
		x.linkData(p)
	}
	x.routes()
	x.nuxtRoutes(p)
	return g
}
