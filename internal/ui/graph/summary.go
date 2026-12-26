package graph

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"
	"strings"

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
		// The line is left out: moving a rule is not a change.
		key := r.File + " " + strings.Join(append(slices.Clone(r.Context), r.Selector), " › ")
		e, ok := out[key]
		if !ok {
			e = project.Element{Kind: "tokens", Tokens: map[string]string{}}
		}
		maps.Copy(e.Tokens, r.Rules)
		out[key] = e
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
	e.Uses = set.Sorted(e.Uses)
	e.Hash = fmt.Sprintf("%x", h.Sum(nil))[:16]
	return e
}
