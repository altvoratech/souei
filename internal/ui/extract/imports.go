package extract

import (
	"strings"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/altvoratech/souei/internal/ui/graph"
)

func (x *extractor) bind(file string, n *ts.Node, b []byte) {
	src := strings.Trim(field(n, "source", b), "\"'")
	if x.imports[file] == nil {
		x.imports[file] = graph.Map{}
	}
	var walk func(*ts.Node)
	walk = func(a *ts.Node) {
		if a.Kind() == "import_specifier" {
			name := field(a, "name", b)
			alias := field(a, "alias", b)
			if alias == "" {
				alias = name
			}
			x.imports[file][alias] = src + "#" + name
			return
		}
		if a.Kind() == "identifier" {
			x.imports[file][a.Utf8Text(b)] = src + "#default"
			return
		}
		for i := uint(0); i < a.NamedChildCount(); i++ {
			walk(a.NamedChild(i))
		}
	}
	walk(n)
}

func (x *extractor) link() {
	for _, c := range x.graph.Components {
		c.Walk(func(n *graph.Node) {
			if n.Kind != "element" {
				return
			}
			styles(n)
			f := n.Source.File
			k := f + "#" + n.Tag
			if ref := x.imports[f][n.Tag]; ref != "" {
				spec, name, _ := strings.Cut(ref, "#")
				dest := x.imports[f]["@"+spec]
				k = dest + "#" + name
				if name == "default" {
					k = x.defaults[dest]
				}
			}
			if x.graph.Components[k] != nil {
				n.Target = k
				n.Kind = "instance"
			}
		})
		c.Walk(layout)
		c.Walk(region)
	}
}
