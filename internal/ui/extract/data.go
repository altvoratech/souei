package extract

import (
	"maps"
	"slices"
	"strings"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/ui/graph"
)

// Remember direct loader calls in a component's own body, not calls inside
// handlers. The loader's imports are resolved later, even on a cache hit.
func (d *fileData) loaders(component string, n *ts.Node, b []byte) {
	if n.Kind() == "variable_declarator" {
		n = n.ChildByFieldName("value")
	}
	if n == nil {
		return
	}
	body := n.ChildByFieldName("body")
	if body == nil || body.Kind() != "statement_block" {
		return
	}
	for i := range body.NamedChildCount() {
		decl := body.NamedChild(i)
		if decl.Kind() != "lexical_declaration" || decl.Child(0).Kind() != "const" {
			continue
		}
		for j := range decl.NamedChildCount() {
			v := decl.NamedChild(j)
			name, value := v.ChildByFieldName("name"), v.ChildByFieldName("value")
			if name == nil || name.Kind() != "identifier" || value == nil {
				continue
			}
			if value.Kind() == "await_expression" {
				value = value.NamedChild(0)
			}
			if value != nil && value.Kind() == "call_expression" {
				if d.Imports == nil {
					d.Imports = graph.Map{}
				}
				d.Imports[component+":"+name.Utf8Text(b)] = field(value, "function", b)
			}
		}
	}
}

// importedFile returns the file that a name written in file comes from.
func (x *extractor) importedFile(file, name string) string {
	bindings := x.imports[file]
	i := strings.LastIndex(bindings[name], "#") // A path such as "#data/view.json" has its own.
	if i < 0 {
		return ""
	}
	return bindings["@"+bindings[name][:i]]
}

// The same wrapper may render different specs on the same route. Attach the
// data to the invocation; never change the definition shared by its callers.
func (x *extractor) linkData(p *project.Project) {
	g := x.graph
	editors := map[string]bool{}
	for key, c := range g.Components {
		c.Walk(func(n *graph.Node) {
			if x.imports[n.Source.File][n.Tag] == "@tiptap/react#EditorContent" {
				editors[key] = true
			}
		})
	}
	for _, key := range slices.Sorted(maps.Keys(g.Components)) {
		c := g.Components[key]
		file := c.Source.File
		bindings := x.imports[file]
		if len(bindings) == 0 {
			continue
		}
		c.Walk(func(n *graph.Node) {
			if n.Kind != "instance" && n.Kind != "element" {
				return
			}
			if name := identifier(n.Props["spec"]); name != "" {
				if data := x.importedFile(file, name) + "#Spec"; g.Components[data] != nil {
					attach(n, data, "spec", "")
				}
			}
			if !editors[n.Target] && bindings[n.Tag] != "@tiptap/react#EditorContent" {
				return
			}
			for _, prop := range slices.Sorted(maps.Keys(n.Props)) {
				name := identifier(n.Props[prop])
				if name == "" {
					continue
				}
				if data := x.importedFile(file, name) + "#Document"; g.Components[data] != nil {
					attach(n, data, "document", "")
					return
				}
				loader := bindings[c.Tag+":"+name]
				source := x.importedFile(file, loader)
				if source == "" {
					continue
				}
				var docs []string
				for _, dep := range p.Files[source].Imports {
					if g.Components[dep+"#Document"] != nil {
						docs = append(docs, dep+"#Document")
					}
				}
				switch len(docs) {
				case 0:
					continue
				case 1:
					// A database may replace the seed. Keep the provenance visible.
					attach(n, docs[0], "document", "inferred from "+loader+" in "+source+"; runtime data may differ")
				default:
					g.Warnings = append(g.Warnings, n.ID+": ambiguous Tiptap documents from "+source)
				}
				return
			}
		})
	}
}

func identifier(prop string) string {
	if strings.HasPrefix(prop, "{") && strings.HasSuffix(prop, "}") {
		return strings.TrimSpace(prop[1 : len(prop)-1])
	}
	return ""
}

func attach(n *graph.Node, target, kind, inference string) {
	tag := target[strings.LastIndexByte(target, '#')+1:]
	props := graph.Map{"$data": kind}
	if inference != "" {
		props["$inference"] = inference
	}
	n.Add(&graph.Node{ID: n.ID + "@" + kind, Tag: tag, Kind: "instance", Source: n.Source, Target: target, Props: props, Style: graph.Map{}})
}
