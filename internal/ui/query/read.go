package query

import (
	"fmt"
	"strings"

	"github.com/altvoratech/souei/internal/set"
	"github.com/altvoratech/souei/internal/ui/graph"
)

// ReadText prints the saved outline of a component, of every component in a file
// or of those sharing a name.
func ReadText(g *graph.Graph, query string) (string, error) {
	var keys []string
	if g.Components[query] != nil {
		keys = []string{query}
	} else {
		for k, c := range g.Components {
			if c.Tag == query || graph.FileOf(k) == query {
				keys = append(keys, k)
			}
		}
	}
	if len(keys) == 0 {
		return "", fmt.Errorf("componente ou arquivo não encontrado: %s\nProcure com: souei ui search '%s'", query, query)
	}
	usedBy, routes := map[string][]string{}, map[string][]string{}
	for k, c := range g.Components {
		for _, target := range c.Entry().Uses {
			usedBy[target] = append(usedBy[target], k)
		}
	}
	for route := range g.Routes {
		for _, k := range g.Select(route) {
			routes[k] = append(routes[k], route)
		}
	}
	var buf strings.Builder
	for _, k := range set.Sorted(keys) {
		c := g.Components[k]
		fmt.Fprintf(&buf, "# %s (L%d–L%d)\n", k, c.Source.Line, c.Source.EndLine)
		for _, part := range []struct {
			label string
			names []string
		}{{"Rotas", routes[k]}, {"Usa", c.Entry().Uses}, {"Usado por", usedBy[k]}} {
			if len(part.names) > 0 {
				buf.WriteString(part.label + ": " + strings.Join(set.Sorted(part.names), ", ") + "\n")
			}
		}
		buf.WriteString("\n")
		var show func(*graph.Node, int)
		show = func(parent *graph.Node, depth int) {
			returned := false
			for _, n := range parent.Children {
				otherwise := returned || n.Props["branch"] == "alternative"
				returned = returned || n.Props["return"] != ""
				if n.Kind == "expression" && len(n.Children) > 0 {
					show(n, depth)
					continue
				}
				// Already part of the text of the condition around it.
				if n.Kind == "condition" && parent.Kind == "condition" && len(n.Children) == 0 && n.Props["return"] == "" {
					continue
				}
				label := brief(n)
				if otherwise {
					label = "senão: " + label
				}
				fmt.Fprintf(&buf, "%sL%d %s\n", strings.Repeat("  ", depth), n.Source.Line, label)
				show(n, depth+1)
			}
		}
		show(c, 0)
		buf.WriteString("\n")
	}
	return buf.String(), nil
}

// Cap keeps whole lines within limit and says what was left out.
func Cap(s string, limit int) string {
	if limit <= 0 || len(s) <= limit {
		return s
	}
	cut := strings.LastIndexByte(s[:limit], '\n') + 1
	return fmt.Sprintf("%s[saída limitada: %d de %d B. Use --max-bytes 0 para ver tudo]\n", s[:cut], cut, len(s))
}
