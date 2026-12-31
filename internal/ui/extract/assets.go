package extract

import (
	"path"
	"strings"

	"github.com/altvoratech/souei/internal/nuxt"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/ui/graph"
)

func (x *extractor) asset(p *project.Project, file, src string) {
	if src == "" {
		return
	}
	key := file + " → " + src
	if strings.HasPrefix(src, "{") {
		x.graph.Assets[key] = "dynamic"
		return
	}
	if strings.Contains(src, ":") || strings.HasPrefix(src, "//") {
		x.graph.Assets[key] = "external"
		return
	}
	s, _, _ := strings.Cut(src, "?")
	dest := path.Join(path.Dir(file), s)
	app, isNuxt := nuxt.Of(x.apps, file)
	if aliased := app.Resolve(s); isNuxt && aliased != "" {
		dest = aliased
	} else if strings.HasPrefix(s, "/") {
		dest = path.Join(app.Dir, "public", s)
	} else if path.Ext(file) == ".vue" && (strings.HasPrefix(s, "@/") || strings.HasPrefix(s, "~")) {
		// An alias that only the configuration of the bundler knows.
		x.graph.Assets[key] = "dynamic"
		return
	}
	x.graph.Assets[key] = "missing: " + dest
	if f := p.Files[dest]; f != nil {
		x.graph.Assets[key] = dest + " sha256:" + f.Digest
	}
}

// resources runs after the analysis, when every file already has its digest.
func (x *extractor) resources(p *project.Project) {
	for _, c := range x.graph.Components {
		c.Walk(func(n *graph.Node) { x.asset(p, n.Source.File, n.Props["src"]) })
	}
	for _, u := range x.urls {
		x.asset(p, u[0], u[1])
	}
}
