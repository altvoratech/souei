package graph

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"

	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/set"
)

// Summary returns what the history keeps of the interface.
func (g *Graph) Summary() project.Interface {
	out := project.Interface{}
	for route, chain := range g.Routes {
		out[route] = project.Element{Kind: "route", Uses: chain}
	}
	for key, c := range g.Components {
		out[key] = c.summary()
	}
	for _, r := range g.Tokens() {
		key := r.Key()
		if e, ok := out[key]; ok {
			maps.Copy(e.Tokens, r.Rules)
		} else {
			out[key] = project.Element{Kind: "tokens", Tokens: r.Rules}
		}
	}
	return out
}

func (n *Node) summary() project.Element {
	e := project.Element{Kind: "component"}
	h := sha256.New()
	var visit func(*Node, int)
	visit = func(n *Node, depth int) {
		e.Nodes++
		if n.Target != "" {
			e.Uses = append(e.Uses, n.Target)
		}
		fmt.Fprintf(h, "%d %q %q %q %q", depth, n.Kind, n.Tag, n.Target, n.Expression)
		for _, k := range slices.Sorted(maps.Keys(n.Props)) {
			fmt.Fprintf(h, " %q=%q", k, n.Props[k])
		}
		fmt.Fprintln(h)
		for _, c := range n.Children {
			visit(c, depth+1)
		}
	}
	visit(n, 0)
	for _, k := range slices.Sorted(maps.Keys(n.Data)) {
		fmt.Fprintf(h, "data %q=%s\n", k, n.Data[k])
	}
	for _, r := range n.Resources {
		// Printing a map sorts its keys.
		fmt.Fprintf(h, "%s %t %q %q\n", r.Kind, r.Head, r.Props, r.Text)
	}
	e.Uses = set.Sorted(e.Uses)
	e.Hash = fmt.Sprintf("%x", h.Sum(nil))[:16]
	return e
}
