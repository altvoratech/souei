package extract

import (
	"maps"
	"path"
	"slices"
	"strings"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/altvoratech/souei/internal/nuxt"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/vue"
)

// Besides a name, the layout that a page asks for can be one of these.
const (
	defaultLayout = ""
	noLayout      = "false"
	unknownLayout = "?" // Decided at run time.
)

// pageLayout reads definePageMeta({ layout }) from the script of a page.
func pageLayout(script *ts.Node, src []byte) string {
	for i := uint(0); i < script.NamedChildCount(); i++ {
		call := script.NamedChild(i).NamedChild(0)
		if call == nil || call.Kind() != "call_expression" || field(call, "function", src) != "definePageMeta" {
			continue
		}
		meta := call.ChildByFieldName("arguments").NamedChild(0)
		if meta == nil {
			continue
		}
		for j := uint(0); j < meta.NamedChildCount(); j++ {
			pair := meta.NamedChild(j)
			if pair.Kind() == "shorthand_property_identifier" && pair.Utf8Text(src) == "layout" {
				return unknownLayout
			}
			if pair.Kind() != "pair" || strings.Trim(field(pair, "key", src), `"'`) != "layout" {
				continue
			}
			switch value := pair.ChildByFieldName("value"); value.Kind() {
			case "string":
				return strings.Trim(value.Utf8Text(src), `"'`)
			case "false":
				return noLayout
			}
			return unknownLayout
		}
	}
	return defaultLayout
}

// nuxtRoutes adds a route for each page, inside app.vue, its layout and the pages around it.
func (x *extractor) nuxtRoutes(p *project.Project) {
	names := slices.Sorted(maps.Keys(p.Files))
	for _, app := range x.apps {
		routes := map[string][]string{}
		var pages []string
		layouts := map[string]string{} // name → file
		for _, name := range names {
			if owner, _ := nuxt.Of(x.apps, name); owner != app {
				continue
			}
			if _, ok := app.Route(name); ok {
				pages = append(pages, name)
			}
			if layout, ok := app.Layout(name); ok && layouts[layout] == "" {
				layouts[layout] = name
			}
		}
		root := x.defaults[path.Join(app.Src, "app.vue")]
		if root == "" {
			root = x.defaults[path.Join(app.Src, "App.vue")]
		}
		// The layout of the pages goes in the <NuxtLayout> of app.vue. Nuxt has one of its own
		// for projects without that file.
		wrapped, fixed := root == "", defaultLayout
		for _, key := range slices.Sorted(maps.Keys(x.graph.Components)) {
			c := x.graph.Components[key]
			if owner, ok := nuxt.Of(x.apps, c.Source.File); !ok || owner != app {
				continue
			}
			c.Walk(func(n *graph.Node) {
				if n.Kind != "element" || vue.Pascal(n.Tag) != "NuxtLayout" {
					return
				}
				name := n.Props["name"]
				if strings.HasPrefix(name, "{") {
					name = unknownLayout
				}
				if key == root && len(pages) > 0 {
					wrapped, fixed = true, name
					return
				}
				if name == defaultLayout {
					name = "default"
				}
				if target := x.defaults[layouts[name]]; target != "" {
					n.Target, n.Kind = target, "instance"
				}
			})
		}
		if len(pages) == 0 && root != "" {
			routes["/"] = []string{root}
		}
		for _, page := range pages {
			key := x.defaults[page]
			if key == "" {
				continue
			}
			var chain []string
			if root != "" {
				chain = append(chain, root)
			}
			segments := append(parents(app, page, p), page)
			if wrapped {
				if layout := x.layoutOf(segments, fixed, layouts); layout != "" {
					chain = append(chain, layout)
				}
			}
			for _, file := range segments {
				if key := x.defaults[file]; key != "" {
					chain = append(chain, key)
				}
			}
			route, _ := app.Route(page)
			// A page and the index inside it have the same route: the longest chain has both.
			if len(chain) > len(routes[route]) {
				routes[route] = chain
			}
		}
		// Routes do not say their application, so the first one keeps the route.
		for _, route := range slices.Sorted(maps.Keys(routes)) {
			chain := routes[route]
			if other := x.graph.Routes[route]; len(other) > 0 {
				x.warn(graph.FileOf(chain[len(chain)-1]), "route "+route+" belongs to "+graph.FileOf(other[len(other)-1]))
				continue
			}
			x.graph.Routes[route] = chain
		}
	}
}

// parents returns the pages around another: person.vue shows the ones in person/.
func parents(app nuxt.App, page string, p *project.Project) []string {
	var out []string
	pages := path.Join(app.Src, "pages")
	for dir := path.Dir(page); dir != pages; dir = path.Dir(dir) {
		if p.Files[dir+".vue"] != nil {
			out = append(out, dir+".vue")
		}
	}
	slices.Reverse(out)
	return out
}

// layoutOf returns the layout of a route. The innermost page that sets one wins, and the
// name written in app.vue wins over all of them.
func (x *extractor) layoutOf(pages []string, fixed string, layouts map[string]string) string {
	name, from := fixed, ""
	for _, page := range slices.Backward(pages) {
		if name != defaultLayout {
			break
		}
		name, from = x.layouts[page], page
	}
	switch name {
	case noLayout:
		return ""
	case unknownLayout:
		x.warn(from, "layout decided at run time")
		return ""
	case defaultLayout:
		return x.defaults[layouts["default"]]
	}
	if layouts[name] == "" {
		x.warn(from, "layout not found: "+name)
	}
	return x.defaults[layouts[name]]
}

func (x *extractor) warn(file, message string) {
	if file == "" {
		file = "app.vue"
	}
	if w := file + ": " + message; !slices.Contains(x.graph.Warnings, w) {
		x.graph.Warnings = append(x.graph.Warnings, w)
	}
}
