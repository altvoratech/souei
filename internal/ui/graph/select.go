package graph

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Nodes returns the components of a route or name or, with region, the nodes in it.
func (g *Graph) Nodes(query, region string) ([]*Node, error) {
	var roots []*Node
	for _, key := range g.Select(query) {
		c := g.Components[key]
		if region == "" {
			roots = append(roots, c)
		} else {
			c.Walk(func(n *Node) {
				if n.InferredRegion == region {
					roots = append(roots, n)
				}
			})
		}
	}
	if len(roots) == 0 {
		return nil, fmt.Errorf("alvo ou região não encontrado: %s %s", query, region)
	}
	return roots, nil
}

// Subset returns the part of the graph needed to show a route or region.
func (g *Graph) Subset(route, region string) (*Graph, error) {
	if route == "" && region == "" {
		return g, nil
	}
	if route == "" {
		route = "/"
	}
	ns, e := g.Nodes(route, region)
	if e != nil {
		return nil, e
	}
	s := New()
	s.Sources = Map{}
	s.Warnings = g.Warnings
	s.CSS = g.CSS
	for _, node := range ns {
		key := node.ID
		if region == "" {
			key = node.Source.File + "#" + node.Tag
		}
		s.Components[key] = node
		s.Routes[route] = append(s.Routes[route], key)
	}
	for i := 0; i < len(s.Routes[route]); i++ {
		n := s.Components[s.Routes[route][i]]
		n.Walk(func(c *Node) {
			if c.Target != "" && s.Components[c.Target] == nil {
				s.Components[c.Target] = g.Components[c.Target]
				s.Routes[route] = append(s.Routes[route], c.Target)
			}
			s.Sources[c.Source.File] = g.Sources[c.Source.File]
			key := c.Source.File + " → " + c.Props["src"]
			if v, ok := g.Assets[key]; ok {
				s.Assets[key] = v
			}
		})
	}
	if keys, ok := g.Routes[route]; ok && region == "" {
		s.Routes[route] = keys
	}
	if region != "" {
		s.CSS = nil
		var text strings.Builder
		for _, n := range ns {
			n.Walk(func(c *Node) { text.WriteString(c.Props["className"] + " " + c.Props["style"] + " ") })
		}
		for _, r := range g.Tokens() {
			maps.DeleteFunc(r.Rules, func(k, _ string) bool {
				return k != "font-family" && !strings.Contains(text.String(), strings.TrimPrefix(strings.TrimPrefix(k, "--color-"), "--"))
			})
			if len(r.Rules) > 0 {
				s.CSS = append(s.CSS, r)
			}
		}
	}
	return s, nil
}

// Select returns a route, key or component name and everything it uses, in order.
func (g *Graph) Select(query string) []string {
	queue := slices.Clone(g.Routes[query])
	if g.Components[query] != nil {
		queue = []string{query}
	} else if len(queue) == 0 {
		for k, n := range g.Components {
			if n.Tag == query {
				queue = append(queue, k)
			}
		}
		slices.Sort(queue)
	}
	seen := map[string]bool{}
	var keys []string
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		if seen[k] {
			continue
		}
		seen[k] = true
		keys = append(keys, k)
		g.Components[k].Walk(func(n *Node) {
			if n.Target != "" {
				queue = append(queue, n.Target)
			}
		})
	}
	return keys
}
