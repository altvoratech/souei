package extract

import (
	"strings"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/altvoratech/souei/internal/ui/graph"
)

func (d *fileData) bind(n *ts.Node, b []byte) {
	src := strings.Trim(field(n, "source", b), "\"'")
	if d.Imports == nil {
		d.Imports = graph.Map{}
	}
	var walk func(*ts.Node)
	walk = func(a *ts.Node) {
		if a.Kind() == "import_specifier" {
			name := field(a, "name", b)
			alias := field(a, "alias", b)
			if alias == "" {
				alias = name
			}
			d.Imports[alias] = src + "#" + name
			return
		}
		if a.Kind() == "identifier" {
			d.Imports[a.Utf8Text(b)] = src + "#default"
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
			if strings.HasSuffix(f, ".json") {
				return
			}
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
