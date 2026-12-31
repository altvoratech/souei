package extract

import (
	"bytes"
	"html"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/altvoratech/souei/internal/ui/css"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/tailwind"
)

const (
	htmlSpace = " \t\r\n\f"
	// Unclosed tags nest without end. Below the limit of graph.Validate.
	maxNesting = 400
)

func isHTML(file string) bool { return path.Ext(file) == ".html" || path.Ext(file) == ".htm" }

// These elements are a part of the page on their own.
var landmarks = map[string]bool{
	"header": true, "nav": true, "main": true, "aside": true, "section": true, "article": true,
	"footer": true, "form": true, "dialog": true, "details": true, "table": true,
}

// These elements have no content. The grammar puts the text that follows inside them.
var void = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true,
	"input": true, "link": true, "meta": true, "param": true, "source": true, "track": true, "wbr": true,
}

// part is a component inferred from an HTML file, which has none of its own.
type part struct {
	node  *graph.Node
	above *part
}

type document struct {
	file    string
	src     []byte
	data    *fileData
	lines   []uint // Offset where each line starts.
	nesting int
	page    bool // A whole page, and not a fragment.
	title   string
	styled  map[string]bool // Classes that the CSS in the file mentions.
	parts   map[string]*part
	owners  map[string]*part // The part of each element with an id.
	scripts []*ts.Node
	loads   []graph.Resource
}

// readHTML splits the file into components: landmarks, tables and the containers that
// have both an id and a heading. The rest stays inside the component around it.
func (d *fileData) readHTML(file string, root *ts.Node, b []byte) {
	h := &document{file: file, src: b, data: d, lines: []uint{0}, styled: map[string]bool{}, parts: map[string]*part{}, owners: map[string]*part{}}
	for i, c := range b {
		if c == '\n' {
			h.lines = append(h.lines, uint(i)+1)
		}
	}
	h.collect(root, false)
	name := "Template"
	if h.page {
		name = "Page"
	}
	top := h.add(name, nil, root)
	if h.page && h.title != "" {
		top.node.Props["title"] = h.title
	}
	top.node.Resources = h.loads
	h.children(top.node, top, root, false)
	h.readScripts(top)
	for name, p := range h.parts {
		if p.node.Renders() {
			d.Components[name] = p.node.Pack(file)
		}
	}
	if h.page && top.node.Renders() {
		d.Page = name
	}
}

// collect finds what the file declares about itself, before the elements are read.
func (h *document) collect(n *ts.Node, head bool) {
	for i := range n.NamedChildCount() {
		c := n.NamedChild(i)
		switch c.Kind() {
		case "doctype":
			h.page = true
		case "style_element":
			raw := childOf(c, "raw_text")
			if raw == nil {
				continue
			}
			// The line breaks before it keep the lines of the rules right.
			text := strings.Repeat("\n", int(raw.StartPosition().Row)) + raw.Utf8Text(h.src)
			rules := css.Parse(h.file, text)
			for _, r := range rules {
				for _, class := range classesIn(r.Selector) {
					h.styled[class] = true
				}
			}
			h.data.CSS = append(h.data.CSS, rules...)
			h.data.URLs = append(h.data.URLs, css.Resources(text)...)
		case "script_element":
			h.scripts = append(h.scripts, c)
			props := h.props(c)
			if props["src"] != "" {
				h.data.URLs = append(h.data.URLs, props["src"])
			}
			r := graph.Resource{Kind: "script", Head: head, Props: props}
			if raw := childOf(c, "raw_text"); raw != nil {
				r.Text = raw.Utf8Text(h.src)
			}
			h.loads = append(h.loads, r)
		case "element":
			tag := h.tag(c)
			switch tag {
			case "html", "body":
				h.page = true
			case "title":
				if text := childOf(c, "text"); text != nil && h.title == "" {
					h.title = h.plain(text.StartByte(), h.end(c))
				}
			case "link":
				props := h.props(c)
				rel := strings.Fields(strings.ToLower(props["rel"]))
				if slices.Contains(rel, "stylesheet") {
					h.loads = append(h.loads, graph.Resource{Kind: "stylesheet", Head: head, Props: props})
				}
				if slices.Contains(rel, "stylesheet") || slices.Contains(rel, "icon") {
					h.data.URLs = append(h.data.URLs, props["href"])
				}
			}
			h.collect(c, head || tag == "head")
		case "ERROR":
			h.collect(c, head)
		}
	}
}

// children adds what n contains to parent. Text is what lies between two elements: the
// grammar splits it at entities, drops the spaces around it and reports a bare & as an error.
func (h *document) children(parent *graph.Node, in *part, n *ts.Node, pre bool) {
	flows := graph.Inline(parent.Tag)
	from, before := n.StartByte(), flows
	for i := range n.NamedChildCount() {
		c := n.NamedChild(i)
		tag := ""
		switch c.Kind() {
		case "start_tag", "self_closing_tag":
			from = c.EndByte()
			continue
		case "text", "entity", "end_tag":
			continue
		case "ERROR":
			if !bytes.ContainsRune(h.src[c.StartByte():c.EndByte()], '<') {
				continue
			}
		case "element":
			tag = h.tag(c)
		}
		after := graph.Inline(tag)
		h.text(parent, from, c.StartByte(), before, after, pre)
		from, before = c.EndByte(), after
		if void[tag] {
			from = c.NamedChild(0).EndByte()
		}
		if tag != "" {
			h.element(parent, in, c, tag, pre)
		}
	}
	h.text(parent, from, h.end(n), before, flows, pre)
}

func (h *document) element(parent *graph.Node, in *part, n *ts.Node, tag string, pre bool) {
	if tag == "head" || h.nesting >= maxNesting {
		return
	}
	h.nesting++
	defer func() { h.nesting-- }()
	if tag == "html" {
		// Themes are often a class of the root element.
		for name, value := range h.props(n) {
			if parent.Props[name] == "" {
				parent.Props[name] = value
			}
		}
		h.children(parent, in, n, pre)
		return
	}
	el := nodeAt(h.file, tag, "element", n)
	el.Props = h.props(n)
	if name := h.name(n, tag, el.Props); name != "" {
		// The same position belongs to the use, the component and its first element.
		use := nodeAt(h.file, name, "element", n)
		use.ID += "@" + name
		parent.Add(use)
		in = h.add(name, in, n)
		parent = in.node
	}
	parent.Add(el)
	if id := el.Props["id"]; id != "" && h.owners[id] == nil {
		h.owners[id] = in
	}
	if void[tag] {
		el.Source.EndLine, el.Source.EndColumn = h.position(n.NamedChild(0).EndByte())
		return
	}
	h.children(el, in, n, pre || tag == "pre" || tag == "textarea")
}

func (h *document) add(name string, above *part, n *ts.Node) *part {
	c := nodeAt(h.file, name, "component", n)
	c.ID += "#" + name
	p := &part{c, above}
	h.parts[name] = p
	return p
}

// text adds the text of a range. Outside pre, spaces count as one, and only matter next
// to something in the same line.
func (h *document) text(parent *graph.Node, from, to uint, before, after, pre bool) {
	if from >= to {
		return
	}
	raw := string(h.src[from:to])
	if pre {
		text := strings.ReplaceAll(raw, "\r\n", "\n")
		if parent.Tag == "pre" && len(parent.Children) == 0 {
			text = strings.TrimPrefix(text, "\n")
		}
		if text != "" {
			h.addText(parent, from, to, html.UnescapeString(text))
		}
		return
	}
	start := from + uint(len(raw)-len(strings.TrimLeft(raw, htmlSpace)))
	end := from + uint(len(strings.TrimRight(raw, htmlSpace)))
	if start >= end {
		return
	}
	text := h.plain(start, end)
	if before && start > from {
		text = " " + text
	}
	if after && end < to {
		text += " "
	}
	h.addText(parent, start, end, text)
}

func (h *document) addText(parent *graph.Node, from, to uint, text string) {
	s := graph.Source{File: h.file}
	s.Line, s.Column = h.position(from)
	s.EndLine, s.EndColumn = h.position(to)
	parent.Add(&graph.Node{ID: s.Position(), Tag: "text", Kind: "text", Source: s, Props: graph.Map{}, Style: graph.Map{}, Expression: text})
}

// plain joins the lines of a range. Entities come last, so that &nbsp; survives.
func (h *document) plain(from, to uint) string {
	words := strings.FieldsFunc(string(h.src[from:to]), func(r rune) bool { return strings.ContainsRune(htmlSpace, r) })
	return html.UnescapeString(strings.Join(words, " "))
}

func (h *document) position(offset uint) (line, column uint) {
	i, found := slices.BinarySearch(h.lines, offset)
	if !found {
		i--
	}
	return uint(i) + 1, offset - h.lines[i] + 1
}

// end is where the content of n stops.
func (h *document) end(n *ts.Node) uint {
	if tag := childOf(n, "end_tag"); tag != nil {
		return tag.StartByte()
	}
	return n.EndByte()
}

// tag returns the name of an element. Only SVG has names that depend on the case.
func (h *document) tag(n *ts.Node) string {
	name := childOf(n.NamedChild(0), "tag_name")
	if name == nil {
		return "div"
	}
	s := name.Utf8Text(h.src)
	if s == strings.ToUpper(s) {
		s = strings.ToLower(s)
	}
	return s
}

// props returns the attributes, with class under the name that React uses, so that every
// query reads both in the same way.
func (h *document) props(n *ts.Node) graph.Map {
	out := graph.Map{}
	open := n.NamedChild(0)
	if open == nil {
		return out
	}
	for i := range open.NamedChildCount() {
		a := open.NamedChild(i)
		if a.Kind() != "attribute" {
			continue
		}
		key, value := childOf(a, "attribute_name"), "true"
		if key == nil {
			continue
		}
		if quoted := childOf(a, "quoted_attribute_value"); quoted != nil {
			value = ""
			a = quoted
		}
		if v := childOf(a, "attribute_value"); v != nil {
			value = html.UnescapeString(v.Utf8Text(h.src))
		}
		name := key.Utf8Text(h.src)
		if strings.EqualFold(name, "class") {
			name = "className"
		}
		if _, repeated := out[name]; !repeated {
			out[name] = value
		}
	}
	return out
}

// name returns the name of the component that starts at n, or "" if none does. It comes
// from the id, from a class of the page or from the tag.
func (h *document) name(n *ts.Node, tag string, props graph.Map) string {
	id := props["id"]
	if !landmarks[tag] && (id == "" || tag == "body" || !h.hasHeading(n)) {
		return ""
	}
	base := pascal(id)
	if base == "" {
		for _, class := range strings.Fields(props["className"]) {
			if h.styled[class] && tailwind.Utility(class) == nil {
				base = pascal(class)
				break
			}
		}
	}
	if base == "" || !unicode.IsLetter([]rune(base)[0]) {
		base = pascal(tag) + base
	}
	name := base
	for i := 2; h.parts[name] != nil; i++ {
		name = base + strconv.Itoa(i)
	}
	return name
}

func (h *document) hasHeading(n *ts.Node) bool {
	for i := range n.NamedChildCount() {
		c := n.NamedChild(i)
		if c.Kind() != "element" {
			continue
		}
		if tag := h.tag(c); len(tag) == 2 && tag[0] == 'h' && tag[1] >= '1' && tag[1] <= '6' || h.hasHeading(c) {
			return true
		}
	}
	return false
}

// pascal turns "lab-structure" into "LabStructure".
func pascal(s string) string {
	var out strings.Builder
	for _, word := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		r := []rune(word)
		out.WriteRune(unicode.ToUpper(r[0]))
		out.WriteString(string(r[1:]))
	}
	return out.String()
}

// classesIn lists the classes that a selector mentions.
func classesIn(selector string) []string {
	var out []string
	for _, s := range strings.Split(selector, ".")[1:] {
		end := strings.IndexFunc(s, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_'
		})
		if end < 0 {
			end = len(s)
		}
		if end > 0 {
			out = append(out, s[:end])
		}
	}
	return out
}

func childOf(n *ts.Node, kind string) *ts.Node {
	if n == nil {
		return nil
	}
	for i := range n.NamedChildCount() {
		if c := n.NamedChild(i); c.Kind() == kind {
			return c
		}
	}
	return nil
}
