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
			d.Add("ERROR", parent, "nó nulo ou profundidade excessiva")
			return
		}
		s := n.Source
		if n.ID == "" || ids[n.ID] || n.Parent != parent || n.Tag == "" || n.Kind == "" || !filepath.IsLocal(s.File) || s.Line < 1 || s.Column < 1 || s.EndColumn < 1 || s.EndLine < s.Line || s.Line == s.EndLine && s.EndColumn < s.Column {
			d.Add("ERROR", n.ID, "ID, pai ou intervalo inválido")
			return
		}
		ids[n.ID] = true
		if n.Target != "" && g.Components[n.Target] == nil {
			d.Add("ERROR", n.ID, "referência quebrada: "+n.Target)
		}
		if n.Kind == "condition" {
			d.Add("UNRESOLVED", n.ID, "condição em tempo de execução")
		} else if n.Style["unresolved"] != "" || n.Style["inline-expression"] != "" {
			d.Add("UNRESOLVED", n.ID, "estilo dinâmico")
		}
		if n.Kind == "element" && n.Tag != "Fragment" && n.Tag[0] >= 'A' && n.Tag[0] <= 'Z' {
			d.Add("UNRESOLVED", n.ID, "componente externo: "+n.Tag)
		}
		if n.Composition == "layered" && len(Layers(n)) < 2 {
			d.Add("CRITICAL", n.ID, "camadas incompletas")
		}
		if n.InferredRegion == "hero" && n.Composition == "" {
			d.Add("WARNING", n.ID, "geometria indeterminada")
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
			d.Add("ERROR", k, "rota inválida")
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
