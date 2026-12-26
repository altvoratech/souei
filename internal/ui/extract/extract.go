// Package extract builds the interface map of React and Next.js projects.
package extract

import (
	"maps"
	"path"
	"path/filepath"
	"slices"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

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
}

func newExtractor() *extractor {
	return &extractor{graph: graph.New(), defaults: graph.Map{}, imports: map[string]graph.Map{}}
}

func (x *extractor) Stylesheet(file string, src []byte) {
	x.graph.CSS = append(x.graph.CSS, css.Parse(file, string(src))...)
	for _, url := range css.Resources(string(src)) {
		x.urls = append(x.urls, [2]string{file, url})
	}
}

func (x *extractor) Tree(file string, root *tree_sitter.Node, src []byte) {
	if ext := path.Ext(file); ext == ".tsx" || ext == ".jsx" {
		x.extract(file, root, src)
	}
}

func (x *extractor) Import(file, spec, target string) {
	if x.imports[file] != nil {
		x.imports[file]["@"+spec] = target
	}
}

// Run analyzes the project at root once and returns both of its maps. Files under out,
// if any, are its own reports and are skipped.
func Run(root, out string, status *progress.Progress) (*project.Project, *graph.Graph, error) {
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
	p, e := scan.RunWith(root, out, status, x)
	if e != nil {
		return nil, nil, e
	}
	return p, x.finish(p), nil
}

// Commit is Run for a commit, read from Git without a checkout.
func Commit(root, out, id, date string) (*project.Project, *graph.Graph, error) {
	x := newExtractor()
	p, e := scan.Commit(root, out, id, date, x)
	if e != nil {
		return nil, nil, e
	}
	return p, x.finish(p), nil
}

// finish connects what the pass over the files collected.
func (x *extractor) finish(p *project.Project) *graph.Graph {
	g := x.graph
	x.resources(p)
	g.Sources = graph.Map{}
	for _, c := range g.Components {
		file := c.Source.File
		g.Sources[file] = p.Files[file].Digest
	}
	for _, k := range slices.Sorted(maps.Keys(p.Files)) {
		for _, s := range p.Files[k].Signals {
			if s == "partial parse" || s == "over 4 MiB" {
				g.Warnings = append(g.Warnings, k+": "+s)
			}
		}
	}
	x.link()
	x.routes()
	return g
}
