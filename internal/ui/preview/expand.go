package preview

import (
	"fmt"
	"strings"

	"github.com/altvoratech/souei/internal/ui/graph"
)

type element struct {
	ID, Tag, Text, Asset string
	Style                graph.Map
	Children             []*element
}

func expandRoute(g *graph.Graph, route, region string) ([]*element, []string, error) {
	keys := g.Routes[route]
	if len(keys) == 0 {
		keys = g.Select(route)
		if len(keys) == 0 {
			return nil, nil, fmt.Errorf("rota ausente: %s", route)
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
	var expand func(*graph.Node, []*element, graph.Map) []*element
	expand = func(n *graph.Node, slot []*element, props graph.Map) []*element {
		budget--
		if budget < 0 {
			return nil
		}
		if n.Kind == "text" {
			return []*element{{ID: n.ID, Text: n.Expression}}
		}
		if n.Kind == "expression" && len(n.Children) == 0 {
			expr := strings.Trim(n.Expression, "{} ")
			if expr == "children" || expr == "props.children" {
				return slot
			}
			if v := props[strings.TrimPrefix(expr, "props.")]; v != "" && !strings.HasPrefix(v, "{") {
				return []*element{{ID: n.ID, Text: v}}
			}
			if expr != "" {
				warnings = append(warnings, n.ID+": expressão não resolvida")
			}
			return nil
		}
		children := n.Children
		if n.Kind == "condition" {
			cond := strings.TrimSpace(n.Expression)
			// The path after an early return is the usual one.
			holds := cond == "true" || cond != "false" && n.Props["return"] == ""
			if cond != "true" && cond != "false" {
				assumed := "verdadeira"
				if !holds {
					assumed = "falsa"
				}
				warnings = append(warnings, n.ID+": condição presumida "+assumed+": "+cond)
			}
			if n.Tag == "ternary_expression" || n.Tag == "if_statement" {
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
		for _, c := range children {
			body = append(body, expand(c, slot, props)...)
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
				warnings = append(warnings, "recursão: "+n.Target)
				return nil
			}
			active[n.Target] = true
			out := expand(g.Components[n.Target], body, n.Props)
			delete(active, n.Target)
			return out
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
			out = expand(g.Components[keys[i]], out, nil)
		}
	}
	if budget < 0 {
		return nil, nil, fmt.Errorf("limite de expansão excedido")
	}
	return out, warnings, nil
}
