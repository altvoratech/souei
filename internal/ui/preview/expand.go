package preview

import (
	"fmt"
	"strings"

	"github.com/altvoratech/souei/internal/ui/graph"
)

type element struct {
	ID, Tag, Text, Asset string
	placeholder          string
	Style                graph.Map
	Children             []*element
}

func expandRoute(g *graph.Graph, route, region string) ([]*element, []string, error) {
	keys := g.Routes[route]
	if len(keys) == 0 {
		keys = g.Select(route)
		if len(keys) == 0 {
			return nil, nil, fmt.Errorf("missing route: %s", route)
		}
		keys = keys[:1]
	}
	var roots []*graph.Node
	if region != "" {
		var e error
		roots, e = g.Nodes(route, region)
		if e != nil {
			return nil, nil, e
		}
	}
	var warnings []string
	active := map[string]bool{}
	budget := 30000
	var expand func(*graph.Node, map[string][]*element, graph.Map) []*element
	expand = func(n *graph.Node, slot map[string][]*element, props graph.Map) []*element {
		budget--
		if budget < 0 {
			return nil
		}
		if n.Kind == "text" {
			return []*element{{ID: n.ID, Text: n.Expression}}
		}
		jsonNode := n.Kind == "element" && strings.HasSuffix(n.Source.File, ".json")
		if jsonNode {
			if n.Props["$shown"] == "false" {
				return nil
			}
			if n.Props["$visible"] != "" && n.Props["$shown"] != "true" {
				warnings = append(warnings, n.ID+": unresolved visibility; assumed visible")
			}
		}
		if name, ok := n.Slot(); ok {
			if len(slot[name]) > 0 {
				return slot[name]
			}
			var fallback []*element
			for _, c := range n.Children {
				fallback = append(fallback, expand(c, slot, props)...)
			}
			return fallback
		}
		if n.Kind == "expression" && len(n.Children) == 0 {
			if n.Tag == "template" {
				return nil
			}
			expr := strings.Trim(n.Expression, "{} ")
			if v := props[strings.TrimPrefix(expr, "props.")]; v != "" && !strings.HasPrefix(v, "{") {
				return []*element{{ID: n.ID, Text: v}}
			}
			if expr != "" {
				warnings = append(warnings, n.ID+": unresolved expression")
			}
			return nil
		}
		children := n.Children
		if n.Kind == "condition" {
			cond := strings.TrimSpace(n.Expression)
			// The path after an early return is the usual one.
			holds := cond == "true" || cond != "false" && n.Props["return"] == ""
			if cond != "true" && cond != "false" {
				assumed := "true"
				if !holds {
					assumed = "false"
				}
				warnings = append(warnings, n.ID+": condition assumed "+assumed+": "+cond)
			}
			if n.Tag == "ternary_expression" || n.Tag == "if_statement" || n.Tag == "v-if" {
				branch := "consequence"
				if !holds {
					branch = "alternative"
				}
				var selected []*graph.Node
				for _, child := range children {
					if child.Props["branch"] == branch {
						selected = append(selected, child)
					}
				}
				children = selected
			} else if cond == "false" {
				return nil
			}
		}
		var body []*element
		filled := map[string][]*element{} // The same content, by the slot it goes to.
		var attachments []attachment
		for _, c := range children {
			nodes := expand(c, slot, props)
			if n.Target != "" && c.Kind == "instance" && len(nodes) > 0 {
				if kind := c.Props["$data"]; kind == "spec" || kind == "document" {
					marker := &element{}
					attachments = append(attachments, attachment{kind, marker, nodes})
					nodes = []*element{marker}
				}
			}
			body = append(body, nodes...)
			filled[c.FillsSlot()] = append(filled[c.FillsSlot()], nodes...)
		}
		if n.Kind == "component" && len(body) == 0 {
			// Every JSX is behind an early return: show the first one.
			for _, c := range children {
				for _, early := range c.Children {
					if len(body) == 0 && c.Props["return"] != "" {
						body = append(body, expand(early, slot, props)...)
					}
				}
			}
		}
		if n.Target != "" {
			if active[n.Target] {
				warnings = append(warnings, "recursion: "+n.Target)
				return nil
			}
			active[n.Target] = true
			out := expand(g.Components[n.Target], filled, n.Props)
			delete(active, n.Target)
			for _, a := range attachments {
				a.place(&out)
			}
			return out
		}
		if jsonNode {
			return []*element{jsonElement(g, n, body, &warnings)}
		}
		if n.Kind != "element" || n.Tag == "Fragment" {
			return body
		}
		s := resolvedStyle(g, n)
		return []*element{{ID: n.ID, Tag: n.Tag, Style: s, Asset: n.Source.File + " → " + n.Props["src"], Children: body}}
	}
	var out []*element
	if region != "" {
		for _, n := range roots {
			out = append(out, expand(n, nil, nil)...)
		}
	} else {
		for i := len(keys) - 1; i >= 0; i-- {
			out = expand(g.Components[keys[i]], map[string][]*element{"default": out}, nil)
		}
	}
	if budget < 0 {
		return nil, nil, fmt.Errorf("expansion limit exceeded")
	}
	return out, warnings, nil
}
