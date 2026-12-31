package extract

import (
	"encoding/json"
	"html"
	"path"
	"strings"
	"unicode"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/altvoratech/souei/internal/ui/css"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/vue"
)

// Component runs in parallel with the other files, so it does not touch the graph.
func (x *extractor) Component(file string, sfc *vue.File, script *ts.Node, src []byte) json.RawMessage {
	d := fileData{Components: map[string]graph.Wire{}}
	if script != nil {
		d.Layout = pageLayout(script, src)
		for i := uint(0); i < script.NamedChildCount(); i++ {
			// Types are not components.
			if n := script.NamedChild(i); n.Kind() == "import_statement" && (n.ChildCount() < 2 || n.Child(1).Kind() != "type") {
				d.bind(n, src)
			}
		}
	}
	styles := string(sfc.Mask(src, func(b *vue.Node) bool {
		lang, _ := b.Attr("lang")
		return b.Tag == "style" && (lang == "" || lang == "css" || lang == "postcss")
	}))
	d.CSS, d.URLs = css.Parse(file, styles), css.Resources(styles)
	if root, _ := sfc.Template(); root != nil {
		t := template{file: file, src: src, lines: vue.NewLines(src)}
		c := t.node(ownName(file), "component", 0, sfc.Blocks[len(sfc.Blocks)-1].End)
		t.children(c, root.Children)
		if c.Renders() {
			d.Components[c.Tag] = c.Pack(file)
			d.Default = c.Tag
		}
	}
	return d.encode()
}

// ownName is the name of the component in a file, which it can use for itself.
func ownName(file string) string { return strings.TrimSuffix(path.Base(file), ".vue") }

// template turns the tree of a Vue template into the nodes that JSX gives.
type template struct {
	file  string
	src   []byte
	lines vue.Lines
	pre   int // Depth inside <pre>, where line breaks count.
}

func (t *template) node(tag, kind string, start, end int) *graph.Node {
	s := graph.Source{File: t.file}
	s.Line, s.Column = t.lines.At(start)
	s.EndLine, s.EndColumn = t.lines.At(end)
	return &graph.Node{ID: s.Position(), Tag: tag, Kind: kind, Source: s, Props: graph.Map{}, Style: graph.Map{}}
}

// directive returns a node for a v-if or v-for around n. It starts at the directive, so its
// ID is not the one of the tag.
func (t *template) directive(n *vue.Node, a *vue.Attr, tag, kind string) *graph.Node {
	el := t.node(tag, kind, a.Start, n.End)
	el.Expression = strings.TrimSpace(a.Value)
	return el
}

func (t *template) children(parent *graph.Node, list []*vue.Node) {
	var open *graph.Node // The condition that a v-else continues.
	for _, n := range list {
		if n.Kind != vue.Element {
			text := strings.TrimSpace(n.Text)
			if text == "" {
				continue
			}
			open = nil
			start := n.Start + strings.Index(n.Text, text)
			el := t.node("text", "text", start, start+len(text))
			if n.Kind == vue.Interpolation {
				el.Tag, el.Kind = "interpolation", "expression"
			} else {
				if t.pre == 0 {
					text = strings.Join(strings.Fields(text), " ")
				}
				text = html.UnescapeString(text)
			}
			el.Expression = text
			parent.Add(el)
			continue
		}
		var condition, otherwise *vue.Attr
		chained := false
		for i := range n.Attrs {
			switch a := &n.Attrs[i]; a.Name {
			case "v-if":
				condition = a
			case "v-else-if":
				condition, chained = a, true
			case "v-else":
				otherwise = a
			}
		}
		switch {
		case condition != nil:
			el := t.directive(n, condition, "v-if", "condition")
			t.branch(el, n, "consequence")
			if chained && open != nil {
				el.Props["branch"] = "alternative"
				open.Add(el)
			} else {
				parent.Add(el)
			}
			open = el
		case otherwise != nil && open != nil:
			t.branch(open, n, "alternative")
			open = nil
		default:
			t.loop(parent, n)
			open = nil
		}
	}
}

func (t *template) branch(el *graph.Node, n *vue.Node, key string) {
	before := len(el.Children)
	t.loop(el, n)
	for _, added := range el.Children[before:] {
		added.Props["branch"] = key
	}
}

// loop adds n, inside its v-for if it has one. As in Vue 3, v-if is evaluated first.
func (t *template) loop(parent *graph.Node, n *vue.Node) {
	for i := range n.Attrs {
		if a := &n.Attrs[i]; a.Name == "v-for" {
			el := t.directive(n, a, "v-for", "expression")
			parent.Add(el)
			parent = el
			break
		}
	}
	t.element(parent, n)
}

func (t *template) element(parent *graph.Node, n *vue.Node) {
	el := t.node(n.Tag, "element", n.Start, n.End)
	switch name := vue.Pascal(n.Tag); {
	case n.Tag == "template":
		slot, scope, ok := slotContent(n)
		if !ok {
			t.children(parent, n.Children)
			return
		}
		el.Kind, el.Expression = "expression", "#"+slot
		el.Props["slot"] = slot
		if scope != "" {
			el.Props["scope"] = "{" + scope + "}"
		}
	case n.Tag == "slot":
		el.Kind, el.Expression = "expression", "<slot>"
		attributes(el, n)
		if name := el.Props["name"]; strings.HasPrefix(name, "{") {
			el.Expression = `<slot :name="` + strings.Trim(name, "{}") + `">`
		} else if name != "" {
			el.Expression = `<slot name="` + name + `">`
		}
	case name == "NuxtPage" || name == "RouterView":
		// The page of the route goes here.
		el.Tag, el.Kind, el.Expression = "slot", "expression", "<"+name+">"
		attributes(el, n)
		delete(el.Props, "name") // A named view, not a slot.
	default:
		attributes(el, n)
	}
	parent.Add(el)
	if n.Tag == "pre" {
		t.pre++
		defer func() { t.pre-- }()
	}
	t.children(el, n.Children)
}

// slotContent reads the slot that a <template> fills, such as #top="{ item }".
func slotContent(n *vue.Node) (name, scope string, ok bool) {
	for _, a := range n.Attrs {
		name, short := strings.CutPrefix(a.Name, "#")
		if !short {
			rest, long := strings.CutPrefix(a.Name, "v-slot")
			if !long || rest != "" && rest[0] != ':' {
				continue
			}
			name = strings.TrimPrefix(rest, ":")
		}
		if name == "" {
			name = "default"
		}
		return name, strings.TrimSpace(a.Value), true
	}
	return "", "", false
}

// attributes copies the attributes of a tag to props. Bindings keep their expression in
// braces, as in JSX.
func attributes(el *graph.Node, n *vue.Node) {
	for _, a := range n.Attrs {
		value := a.Value
		if !a.HasValue {
			value = "true"
		}
		bound := "true"
		if a.HasValue {
			bound = "{" + strings.TrimSpace(a.Value) + "}"
		}
		name, short := strings.CutPrefix(a.Name, ":")
		if !short {
			name, short = strings.CutPrefix(a.Name, "v-bind:")
		}
		switch {
		case a.Name == "v-if" || a.Name == "v-else-if" || a.Name == "v-else" || a.Name == "v-for":
		case a.Name == "v-bind":
			el.Props["{..."+strings.TrimSpace(a.Value)+"}"] = "spread"
		case short:
			if !a.HasValue {
				bound = "{" + name + "}" // Same name: ":id" is ":id="id"".
			}
			if _, static := n.Attr(name); static && (name == "class" || name == "style") {
				name = ":" + name
			} else if name == "class" {
				name = "className"
			}
			el.Props[name] = bound
		case strings.HasPrefix(a.Name, "v-on:"):
			el.Props["@"+strings.TrimPrefix(a.Name, "v-on:")] = bound
		case strings.HasPrefix(a.Name, "@") || strings.HasPrefix(a.Name, "#") || strings.HasPrefix(a.Name, "v-"):
			el.Props[a.Name] = bound
		case a.Name == "class":
			el.Props["className"] = value
		default:
			el.Props[a.Name] = value
		}
	}
}

// isComponentTag tells a component from a native tag, which Vue never replaces.
func isComponentTag(tag string) bool {
	return strings.Contains(tag, "-") || strings.ContainsFunc(tag, unicode.IsUpper)
}

// vueTarget finds the component of a tag: what the script imports, then what Nuxt imports by
// itself, then the file itself.
func (x *extractor) vueTarget(file, tag string) string {
	if !isComponentTag(tag) {
		return ""
	}
	name := vue.Pascal(tag)
	for _, local := range []string{tag, name, strings.ToLower(name[:1]) + name[1:]} {
		if ref := x.imports[file][local]; ref != "" && !strings.HasPrefix(ref, "#components#") {
			return x.imported(file, ref)
		}
	}
	if dest := x.imports[file]["@<"+name+">"]; dest != "" {
		return x.defaults[dest]
	}
	if vue.Pascal(ownName(file)) == name {
		return x.defaults[file]
	}
	return ""
}
