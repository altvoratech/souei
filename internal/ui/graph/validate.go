package graph

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/altvoratech/souei/internal/diag"
)

// Validate reports broken references and what static analysis cannot decide.
func (g *Graph) Validate() diag.List {
	d := diag.List{}
	ids := map[string]bool{}
	var visit func(*Node, string, int)
	visit = func(n *Node, parent string, depth int) {
		if n == nil || depth > 512 {
			d.Add("ERROR", parent, "null node or excessive depth")
			return
		}
		s := n.Source
		if n.ID == "" || ids[n.ID] || n.Parent != parent || n.Tag == "" || n.Kind == "" || !filepath.IsLocal(s.File) || s.Line < 1 || s.Column < 1 || s.EndColumn < 1 || s.EndLine < s.Line || s.Line == s.EndLine && s.EndColumn < s.Column {
			d.Add("ERROR", n.ID, "invalid ID, parent or range")
			return
		}
		ids[n.ID] = true
		if n.Target != "" && g.Components[n.Target] == nil {
			d.Add("ERROR", n.ID, "broken reference: "+n.Target)
		}
		if inference := n.Props["$inference"]; inference != "" && n.Props["$data"] != "" {
			d.Add("UNRESOLVED", n.ID, n.Target+": "+inference)
		}
		if n.Kind == "condition" {
			d.Add("UNRESOLVED", n.ID, "run-time condition")
		} else if n.Style["unresolved"] != "" || n.Style["inline-expression"] != "" {
			d.Add("UNRESOLVED", n.ID, "dynamic style")
		}
		if is := n.Props["is"]; n.Kind == "element" && n.Tag == "component" && strings.HasPrefix(is, "{") {
			d.Add("UNRESOLVED", n.ID, "dynamic component: "+is)
		}
		if n.Kind == "element" && n.Tag != "Fragment" && !strings.HasSuffix(s.File, ".json") && (n.Tag[0] >= 'A' && n.Tag[0] <= 'Z' || strings.Contains(n.Tag, "-") && strings.HasSuffix(s.File, ".vue")) {
			d.Add("UNRESOLVED", n.ID, "external component: "+n.Tag)
		}
		if n.Composition == "layered" && len(Layers(n)) < 2 {
			d.Add("CRITICAL", n.ID, "incomplete layers")
		}
		if n.InferredRegion == "hero" && n.Composition == "" {
			d.Add("WARNING", n.ID, "undetermined geometry")
		}
		for _, c := range n.Children {
			visit(c, n.ID, depth+1)
		}
	}
	for _, k := range slices.Sorted(maps.Keys(g.Components)) {
		visit(g.Components[k], "", 0)
	}
	for _, k := range slices.Sorted(maps.Keys(g.Routes)) {
		if !strings.HasPrefix(k, "/") || len(g.Routes[k]) == 0 {
			d.Add("ERROR", k, "invalid route")
		}
	}
	for _, k := range slices.Sorted(maps.Keys(g.Assets)) {
		v := g.Assets[k]
		if strings.HasPrefix(v, "missing:") {
			d.Add("WARNING", k, v)
		} else if v == "external" || v == "dynamic" {
			d.Add("UNRESOLVED", k, v)
		}
	}
	for _, w := range g.Warnings {
		d.Add("WARNING", "scan", w)
	}
	return d
}
