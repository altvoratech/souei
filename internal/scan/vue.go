package scan

import (
	"maps"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/altvoratech/souei/internal/nuxt"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/set"
	"github.com/altvoratech/souei/internal/vue"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

// readVue reads a component as a module: its scripts, plus the tags of its template that
// could be components.
func (p parsers) readVue(f *facts, name string, b []byte, v Visitor) error {
	sfc := vue.Parse(b)
	f.Exports = append(f.Exports, "default")
	if sfc.Broken {
		f.Signals = append(f.Signals, "partial parse")
	}
	template, supported := sfc.Template()
	if !supported {
		f.Signals = append(f.Signals, "unsupported template")
	}
	language, scripts := "ts", false
	for _, block := range sfc.Blocks {
		if block.Tag != "script" && block.Tag != "style" {
			continue
		}
		if src, _ := block.Attr("src"); src != "" {
			f.JS = append(f.JS, src)
		}
		if block.Tag == "script" {
			scripts = true
			if lang, _ := block.Attr("lang"); lang == "tsx" || lang == "jsx" {
				language = "tsx"
			}
		}
	}
	visit := func(script *tree_sitter.Node) {
		f.Components = componentTags(template, script, b)
		if v != nil {
			f.Extra = v.Component(name, sfc, script, b)
		}
	}
	if !scripts {
		visit(nil)
		return nil
	}
	masked := sfc.Mask(b, func(block *vue.Node) bool { return block.Tag == "script" })
	return p.parse(language, f, name, masked, visit)
}

// componentTags returns the names that only a framework can resolve: the ones that the
// script does not define, and the ones it asks for in "#components".
func componentTags(template *vue.Node, script *tree_sitter.Node, src []byte) []string {
	var names []string
	defined := map[string]bool{}
	if script != nil {
		for i := uint(0); i < script.NamedChildCount(); i++ {
			switch n := script.NamedChild(i); n.Kind() {
			case "import_statement":
				source := n.ChildByFieldName("source")
				if source != nil && strings.Trim(source.Utf8Text(src), `'"`) == "#components" {
					names = append(names, imported(n, "name", src)...)
				} else if n.ChildCount() < 2 || n.Child(1).Kind() != "type" {
					for _, name := range imported(n, "alias", src) {
						defined[vue.Pascal(name)] = true
					}
				}
			case "lexical_declaration", "variable_declaration":
				for j := uint(0); j < n.NamedChildCount(); j++ {
					if name := n.NamedChild(j).ChildByFieldName("name"); name != nil && name.Kind() == "identifier" {
						defined[vue.Pascal(name.Utf8Text(src))] = true
					}
				}
			}
		}
	}
	var walk func(*vue.Node)
	walk = func(n *vue.Node) {
		if strings.Contains(n.Tag, "-") || strings.ContainsFunc(n.Tag, unicode.IsUpper) {
			if name := vue.Pascal(n.Tag); !defined[name] {
				names = append(names, name)
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	if template != nil {
		walk(template)
	}
	return set.Sorted(names)
}

// imported returns the names of an import: the original ones, or the local ones with "alias".
func imported(n *tree_sitter.Node, field string, src []byte) []string {
	if n.Kind() == "import_specifier" {
		name := n.ChildByFieldName(field)
		if name == nil {
			name = n.ChildByFieldName("name")
		}
		if name == nil {
			return nil
		}
		return []string{name.Utf8Text(src)}
	}
	if n.Kind() == "identifier" {
		return []string{n.Utf8Text(src)}
	}
	var names []string
	for i := uint(0); i < n.NamedChildCount(); i++ {
		names = append(names, imported(n.NamedChild(i), field, src)...)
	}
	return names
}

// initNuxt adds what Nuxt knows by convention: aliases, and files that nothing imports.
func (r *resolver) initNuxt(names []string) {
	r.apps = nuxt.Find(names)
	r.components = map[nuxt.App]map[string][]string{}
	for _, app := range r.apps {
		r.components[app] = app.Components(names)
		if r.aliases[app.Dir] == nil {
			r.aliases[app.Dir] = map[string][]string{}
		}
		for _, dir := range slices.Collect(maps.Keys(r.aliases)) {
			if owner, ok := nuxt.Of(r.apps, path.Join(dir, "_")); !ok || owner != app {
				continue
			}
			if r.aliases[dir] == nil {
				r.aliases[dir] = map[string][]string{}
			}
			for alias, targets := range app.Aliases() {
				if r.aliases[dir][alias] == nil {
					r.aliases[dir][alias] = targets
				}
			}
		}
	}
	for _, name := range names {
		if app, ok := nuxt.Of(r.apps, name); ok && app.Entry(name) {
			r.Files[name].Signals = append(r.Files[name].Signals, "entry point")
		}
	}
}

// autoImports links the components that Nuxt imports by itself. The name comes from the
// path, so the edge is marked as inferred. Names that are not found often come from a package.
func (r *resolver) autoImports(f *project.File, names []string) {
	app, ok := nuxt.Of(r.apps, f.Path)
	if !ok {
		return
	}
	components := r.components[app]
	for _, name := range names {
		files := components[name]
		if files == nil {
			files = components[strings.TrimPrefix(name, "Lazy")]
		}
		if files == nil {
			continue
		}
		for _, file := range files {
			edge := project.BuildEdge{Path: file, Kind: "component"}
			if file != f.Path && !slices.Contains(f.Imports, file) && !slices.Contains(f.Build, edge) {
				f.Build = append(f.Build, edge)
			}
		}
		r.connect(f, "<"+name+">", files)
	}
}
