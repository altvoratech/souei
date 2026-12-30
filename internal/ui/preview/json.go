package preview

import (
	"maps"
	"slices"
	"strings"

	"github.com/altvoratech/souei/internal/ui/graph"
)

// An attached spec or document represents data passed to a component, not
// ordinary JSX children. Keep its place in the children slot as a fallback.
type attachment struct {
	kind   string
	marker *element
	nodes  []*element
}

func (a attachment) place(out *[]*element) {
	outlet := "Renderer"
	if a.kind == "document" {
		outlet = "EditorContent"
	}
	var slot *[]*element
	var index int
	var mount func(*[]*element) bool
	mount = func(items *[]*element) bool {
		for i, item := range *items {
			if item.Tag == outlet {
				item.Children = append(item.Children, a.nodes...)
				return true
			}
			if item == a.marker && slot == nil {
				slot, index = items, i
			}
			if mount(&item.Children) {
				return true
			}
		}
		return false
	}
	if mount(out) {
		return
	}
	// Only replace the first slot, even if the host repeats {children}.
	if slot != nil {
		*slot = slices.Replace(*slot, index, index+1, a.nodes...)
	} else {
		*out = append(*out, a.nodes...)
	}
}

var stackGap = graph.Map{"none": "0", "xs": "0.25rem", "sm": "0.5rem", "md": "1rem", "lg": "1.5rem", "xl": "2rem"}
var stackAlign = graph.Map{"start": "flex-start", "end": "flex-end", "center": "center", "stretch": "stretch", "baseline": "baseline"}
var stackJustify = graph.Map{"start": "flex-start", "end": "flex-end", "center": "center", "between": "space-between", "around": "space-around", "evenly": "space-evenly"}

// jsonElement consumes the initial values on the graph, never the expressions,
// actions, URLs or raw HTML attributes from the source data.
func jsonElement(g *graph.Graph, n *graph.Node, body []*element, warnings *[]string) *element {
	p := n.Props
	warn := func(message string) { *warnings = append(*warnings, n.ID+": "+message) }
	for key := range p {
		if prop, ok := strings.CutPrefix(key, "$expr."); ok {
			if _, resolved := p[prop]; !resolved {
				warn("unresolved JSON property")
				break
			}
		}
	}
	e := &element{ID: n.ID, Tag: "div"}
	text := func(value string) {
		if value != "" {
			e.Children = append(e.Children, &element{Text: value})
		}
	}
	switch n.Tag {
	case "Stack":
		s := graph.Map{"display": "flex", "flex-direction": "column", "gap": "1rem"}
		if p["direction"] == "horizontal" {
			s["flex-direction"] = "row"
		}
		if gap := stackGap[p["gap"]]; gap != "" {
			s["gap"] = gap
		}
		if align := stackAlign[p["align"]]; align != "" {
			s["align-items"] = align
		}
		if justify := stackJustify[p["justify"]]; justify != "" {
			s["justify-content"] = justify
		}
		e.Style = s
	case "Card", "block":
		e.Tag = "section"
		e.Style = graph.Map{"display": "grid", "gap": "1rem", "padding": "1.5rem", "border": "1px solid #ddd", "border-radius": "0.75rem"}
		detail := p["description"]
		if n.Tag == "block" {
			e.Tag, detail = "aside", p["body"]
		}
		if title := p["title"]; title != "" {
			e.Children = append(e.Children, &element{ID: n.ID + "/title", Tag: "h2", Children: []*element{{Text: title}}})
		}
		if detail != "" {
			e.Children = append(e.Children, &element{ID: n.ID + "/detail", Tag: "p", Children: []*element{{Text: detail}}})
		}
	case "Heading", "heading":
		switch level := strings.TrimPrefix(p["level"], "h"); level {
		case "1", "2", "3", "4", "5", "6":
			e.Tag = "h" + level
		default:
			e.Tag = "h2"
			if level != "" {
				warn("unsupported heading level")
			}
		}
		text(p["text"])
	case "Text":
		e.Tag = "p"
		if p["variant"] == "muted" {
			e.Style = graph.Map{"color": "#666"}
		}
		text(p["text"])
	case "Link":
		e.Tag = "span"
		e.Style = graph.Map{"text-decoration": "underline"}
		text(p["label"])
	case "Badge":
		e.Tag = "span"
		e.Style = graph.Map{"background": "#eee", "color": "#222", "padding": "0.25rem 0.5rem", "border-radius": "1rem"}
		text(p["text"])
	case "Button":
		e.Tag = "button"
		e.Style = graph.Map{"padding": "0.5rem 1rem", "border-radius": "0.5rem", "border": "none", "background": "#222", "color": "white"}
		if p["variant"] == "secondary" {
			e.Style["background"], e.Style["color"] = "#eee", "#222"
		}
		if p["disabled"] == "true" {
			e.Style["opacity"] = "0.5"
		}
		text(p["label"])
	case "Input":
		e.Tag = "label"
		e.Style = graph.Map{"display": "grid", "gap": "0.5rem"}
		text(p["label"])
		e.Children = append(e.Children, &element{ID: n.ID + "/input", Tag: "input", Text: p["value"], placeholder: p["placeholder"], Style: graph.Map{"padding": "0.5rem", "border": "1px solid #ddd", "border-radius": "0.5rem"}})
	case "doc":
		e.Tag = "article"
		e.Style = graph.Map{"display": "grid", "gap": "1rem"}
	case "paragraph":
		e.Tag = "p"
	case "bulletList":
		e.Tag = "ul"
	case "orderedList":
		e.Tag = "ol"
	case "listItem":
		e.Tag = "li"
	case "hardBreak":
		e.Tag = "br"
	case "jsonRenderBlock":
		if len(body) == 0 {
			warn("unresolved document block")
		}
	default:
		warn("unsupported JSON element: " + n.Tag)
	}
	if p["className"] != "" || len(n.Style) != 0 {
		style := resolvedStyle(g, n)
		if e.Style == nil {
			e.Style = style
		} else {
			maps.Copy(e.Style, style)
		}
	}
	if len(e.Children) == 0 {
		e.Children = body
	} else {
		e.Children = append(e.Children, body...)
	}
	return e
}
