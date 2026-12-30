package extract

import (
	"strings"

	ts "github.com/tree-sitter/go-tree-sitter"
)

func (d *fileData) read(file string, root *ts.Node, b []byte) {
	var visit func(*ts.Node, bool)
	visit = func(n *ts.Node, def bool) {
		switch n.Kind() {
		case "import_statement":
			d.bind(n, b)
			return
		case "export_statement":
			def = strings.HasPrefix(n.Utf8Text(b), "export default")
		case "function_declaration", "variable_declarator", "arrow_function", "function_expression":
			name := field(n, "name", b)
			if name == "" && def {
				name = "default"
			}
			if name != "" && (def || name[0] >= 'A' && name[0] <= 'Z') {
				c := nodeAt(file, name, "component", n)
				jsx(c, n, b)
				if c.Renders() {
					d.loaders(name, n, b)
					d.Components[name] = c.Pack(file)
					if def {
						d.Default = name
					}
					return
				}
			}
		}
		for i := uint(0); i < n.NamedChildCount(); i++ {
			visit(n.NamedChild(i), def)
		}
	}
	visit(root, false)
}
