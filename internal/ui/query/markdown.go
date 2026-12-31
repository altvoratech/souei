package query

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/altvoratech/souei/internal/ui/graph"
)

// Markdown writes the text of a component, or of every component in a file, in reading
// order. Data from scripts goes in JSON blocks. Text that only exists at run time is left
// out.
func Markdown(g *graph.Graph, query string) (string, error) {
	keys, e := find(g, query)
	if e != nil {
		return "", e
	}
	if len(keys) > 1 {
		// What another one already shows is not repeated.
		used := map[string]bool{}
		for _, k := range keys {
			for _, target := range g.Components[k].Entry().Uses {
				used[target] = target != k
			}
		}
		if top := slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return used[k] }); len(top) > 0 {
			keys = top
		}
	}
	m := markdown{g: g, active: map[string]bool{}, budget: 30000}
	var out []string
	for _, k := range keys {
		out = append(out, m.blocks(m.component(k, nil))...)
	}
	if m.budget < 0 {
		return "", fmt.Errorf("expansion limit exceeded")
	}
	return strings.Join(out, "\n\n") + "\n", nil
}

type markdown struct {
	g      *graph.Graph
	active map[string]bool
	budget int
}

// component returns the content of a component, with what a use passes to it in its slots.
func (m *markdown) component(key string, slots map[string][]*graph.Node) []*graph.Node {
	c := m.g.Components[key]
	if c == nil || m.active[key] {
		return nil
	}
	m.active[key] = true
	defer delete(m.active, key)
	out := m.expand(c.Children, slots)
	if len(c.Data) > 0 {
		out = append(out, &graph.Node{Kind: "data", Tag: "data", Data: c.Data})
	}
	return out
}

// use returns a component with the children of n in its slots. Those of a slot that it does
// not show go after it, because the map may not have seen where they appear.
func (m *markdown) use(n *graph.Node, slots map[string][]*graph.Node) []*graph.Node {
	filled := map[string][]*graph.Node{}
	var names []string
	for _, c := range n.Children {
		name := c.FillsSlot()
		if part := m.expand([]*graph.Node{c}, slots); len(part) > 0 {
			if filled[name] == nil {
				names = append(names, name)
			}
			filled[name] = append(filled[name], part...)
		}
	}
	out := m.component(n.Target, filled)
	for _, name := range names {
		out = append(out, filled[name]...)
	}
	return out
}

// expand puts components in place and keeps only elements and text.
func (m *markdown) expand(nodes []*graph.Node, slots map[string][]*graph.Node) []*graph.Node {
	var out []*graph.Node
	for _, n := range nodes {
		if m.budget--; m.budget < 0 {
			return nil
		}
		slot, isSlot := n.Slot()
		content, isFilled := slots[slot]
		switch {
		case n.Kind == "text":
			out = append(out, n)
		case isSlot && isFilled:
			out = append(out, content...)
			slots[slot] = nil // Shown once, even if two conditions have the slot.
		case n.Target != "":
			out = append(out, m.use(n, slots)...)
		case n.Kind != "element" || n.Tag == "Fragment":
			out = append(out, m.expand(n.Children, slots)...)
		case n.Tag == "svg" || n.Tag == "script" || n.Tag == "style" || isIcon(n):
		default:
			out = append(out, &graph.Node{Tag: n.Tag, Kind: n.Kind, Source: n.Source, Props: n.Props, Children: m.expand(n.Children, slots)})
		}
	}
	return out
}

// isIcon finds the icon fonts whose text is the name of a drawing.
func isIcon(n *graph.Node) bool {
	class := n.Props["className"]
	return strings.Contains(class, "material-symbols") || strings.Contains(class, "material-icons")
}

// inLine tells what can be part of a paragraph.
func inLine(n *graph.Node) bool {
	if n.Kind == "text" {
		return true
	}
	external := n.Tag[0] >= 'A' && n.Tag[0] <= 'Z'
	return n.Kind == "element" && (graph.Inline(n.Tag) || external) && !slices.ContainsFunc(n.Children, func(c *graph.Node) bool { return !inLine(c) })
}

func isText(n *graph.Node) bool { return n.Kind == "text" }

// blocks writes nodes as separate blocks. Text and what goes with it form a paragraph.
// Without text of its own, a container only sets the layout, and each child stands alone.
func (m *markdown) blocks(nodes []*graph.Node) []string {
	var out []string
	var line []*graph.Node
	flush := func() {
		if s := paragraph(m.inline(line)); s != "" {
			out = append(out, s)
		}
		line = nil
	}
	prose := slices.ContainsFunc(nodes, isText)
	for _, n := range nodes {
		if inLine(n) {
			if line = append(line, n); !prose {
				flush()
			}
			continue
		}
		flush()
		out = append(out, m.block(n)...)
	}
	flush()
	return out
}

func (m *markdown) block(n *graph.Node) []string {
	switch n.Tag {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		if s := m.line(n.Children); s != "" {
			return []string{strings.Repeat("#", int(n.Tag[1]-'0')) + " " + s}
		}
		return nil
	case "p", "figcaption", "dd":
		if !slices.ContainsFunc(n.Children, func(c *graph.Node) bool { return !inLine(c) }) {
			if s := paragraph(m.inline(n.Children)); s != "" {
				return []string{s}
			}
			return nil
		}
	case "summary", "dt":
		if s := strings.ReplaceAll(m.line(n.Children), "**", ""); s != "" {
			return []string{"**" + s + "**"}
		}
		return nil
	case "hr":
		return []string{"---"}
	case "pre":
		return code(n)
	case "blockquote":
		if s := strings.Join(m.blocks(n.Children), "\n\n"); s != "" {
			return []string{indent(s, "> ", "> ")}
		}
		return nil
	case "ul", "ol", "menu":
		return m.list(n)
	case "table":
		return m.table(n)
	case "data":
		var out bytes.Buffer
		enc := json.NewEncoder(&out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		_ = enc.Encode(n.Data) // Every value is already JSON.
		return []string{fenced("json", strings.TrimSpace(out.String()))}
	}
	return m.blocks(n.Children)
}

func (m *markdown) list(n *graph.Node) []string {
	number, e := strconv.Atoi(n.Props["start"])
	if e != nil {
		number = 1
	}
	var items []string
	for _, c := range n.Children {
		children := []*graph.Node{c}
		if c.Tag == "li" {
			children = c.Children
		}
		s := strings.Join(m.blocks(children), "\n\n")
		if s == "" {
			continue
		}
		mark := "- "
		if n.Tag == "ol" {
			mark = strconv.Itoa(number) + ". "
			number++
		}
		items = append(items, indent(s, mark, strings.Repeat(" ", len(mark))))
	}
	if len(items) == 0 {
		return nil
	}
	return []string{strings.Join(items, "\n")}
}

func (m *markdown) table(n *graph.Node) []string {
	var out, rows []string
	columns := 0
	var visit func(*graph.Node)
	visit = func(n *graph.Node) {
		if n.Tag == "caption" {
			if s := paragraph(m.line(n.Children)); s != "" {
				out = append(out, s)
			}
			return
		}
		if n.Tag != "tr" {
			for _, c := range n.Children {
				visit(c)
			}
			return
		}
		var cells []string
		for _, c := range n.Children {
			if c.Tag == "td" || c.Tag == "th" {
				cells = append(cells, strings.ReplaceAll(m.line(c.Children), "|", `\|`))
			}
		}
		if len(cells) == 0 {
			return
		}
		if columns == 0 {
			columns = len(cells)
			rows = append(rows, row(cells, columns), "|"+strings.Repeat("---|", columns))
			return
		}
		rows = append(rows, row(cells, columns))
	}
	visit(n)
	if len(rows) == 0 {
		return out
	}
	return append(out, strings.Join(rows, "\n"))
}

// row fills short rows and joins what goes beyond the header, which Markdown would drop.
func row(cells []string, columns int) string {
	for len(cells) < columns {
		cells = append(cells, "")
	}
	if len(cells) > columns {
		cells = append(cells[:columns-1:columns-1], strings.Join(cells[columns-1:], " "))
	}
	return "| " + strings.Join(cells, " | ") + " |"
}

// line writes everything inside nodes in a single line.
func (m *markdown) line(nodes []*graph.Node) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(m.inline(nodes), "\\\n", " ")), " ")
}

func (m *markdown) inline(nodes []*graph.Node) string {
	var out strings.Builder
	last := byte('\n')
	for i, n := range nodes {
		s := m.span(n)
		if s == "" {
			continue
		}
		if i > 0 && last != ' ' && last != '\n' && s[0] != ' ' && apart(nodes[i-1], n, s[0]) {
			out.WriteByte(' ')
		}
		out.WriteString(s)
		last = s[len(s)-1]
	}
	return out.String()
}

// apart tells if the source has a space between two nodes. JSX text does not say on which
// side it had one.
func apart(a, b *graph.Node, next byte) bool {
	if a.Tag == "jsx_text" || b.Tag == "jsx_text" {
		return !strings.ContainsRune(".,;:!?)", rune(next))
	}
	return a.Source.File != b.Source.File || a.Source.EndLine != b.Source.Line || a.Source.EndColumn != b.Source.Column
}

var marks = graph.Map{"strong": "**", "b": "**", "em": "*", "i": "*", "del": "~~", "s": "~~"}

func (m *markdown) span(n *graph.Node) string {
	if n.Kind == "text" {
		return escape(n.Expression)
	}
	switch n.Tag {
	case "br":
		return "\\\n"
	case "img", "Image":
		if n.Props["src"] == "" || strings.HasPrefix(n.Props["src"], "{") {
			return ""
		}
		return "![" + escape(n.Props["alt"]) + "](" + address(n.Props["src"]) + ")"
	case "code", "kbd", "samp":
		return codeSpan(raw(n))
	case "select":
		var options []string
		for _, c := range n.Children {
			if s := m.line(c.Children); s != "" {
				options = append(options, s)
			}
		}
		return strings.Join(options, " / ")
	}
	s := m.inline(n.Children)
	text := strings.TrimSpace(s)
	if text == "" {
		return s
	}
	open, end := marks[n.Tag], marks[n.Tag]
	href := n.Props["href"]
	switch n.Tag {
	case "NuxtLink", "RouterLink", "nuxt-link", "router-link":
		if to := n.Props["to"]; to != "" {
			href = to
		}
	case "a", "Link":
	default:
		href = ""
	}
	if href != "" && !strings.HasPrefix(href, "{") {
		open, end = "[", "]("+address(href)+")"
	}
	// Markdown only accepts the marks next to the text.
	at := strings.Index(s, text)
	return s[:at] + open + text + end + s[at+len(text):]
}

func address(s string) string {
	if strings.ContainsAny(s, " ()<>") {
		return "<" + strings.NewReplacer("<", "%3C", ">", "%3E").Replace(s) + ">"
	}
	return s
}

func raw(n *graph.Node) string {
	if n.Kind == "text" {
		return n.Expression
	}
	if n.Tag == "br" {
		return "\n"
	}
	var out strings.Builder
	for _, c := range n.Children {
		out.WriteString(raw(c))
	}
	return out.String()
}

func codeSpan(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return ""
	}
	fence := "`"
	for strings.Contains(s, fence) {
		fence += "`"
	}
	if s[0] == '`' || s[len(s)-1] == '`' {
		s = " " + s + " "
	}
	return fence + s + fence
}

func code(n *graph.Node) []string {
	s := strings.TrimRight(raw(n), " \t\r\n")
	if s == "" {
		return nil
	}
	language := ""
	n.Walk(func(c *graph.Node) {
		for _, class := range strings.Fields(c.Props["className"]) {
			if name, ok := strings.CutPrefix(class, "language-"); ok && language == "" {
				language = name
			}
		}
	})
	return []string{fenced(language, s)}
}

func fenced(language, s string) string {
	fence := "```"
	for strings.Contains(s, fence) {
		fence += "`"
	}
	return fence + language + "\n" + s + "\n" + fence
}

func indent(s, first, rest string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		prefix := rest
		if i == 0 {
			prefix = first
		}
		lines[i] = strings.TrimRight(prefix+line, " ")
	}
	return strings.Join(lines, "\n")
}

var special = strings.NewReplacer(`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`, "<", `\<`, "~~", `\~~`)

func escape(s string) string {
	if html.UnescapeString(s) != s {
		s = strings.ReplaceAll(s, "&", "&amp;")
	}
	return special.Replace(s)
}

var blockStart = regexp.MustCompile(`^(?:(\d+)([.)]\s)|(#{1,6}\s|[-+]\s|>|-{3,}|=+$))`)

// paragraph keeps text such as "1. " or "# " from turning into another block.
func paragraph(s string) string {
	s = strings.TrimSpace(s)
	return blockStart.ReplaceAllStringFunc(s, func(start string) string {
		if number := strings.TrimLeft(start, "0123456789"); number != start {
			return start[:len(start)-len(number)] + `\` + number
		}
		return `\` + start
	})
}
