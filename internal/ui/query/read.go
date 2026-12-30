package query

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/altvoratech/souei/internal/set"
	"github.com/altvoratech/souei/internal/ui/graph"
)

// find returns the keys of a component, of every component in a file or of those sharing
// a name.
func find(g *graph.Graph, query string) ([]string, error) {
	if g.Components[query] != nil {
		return []string{query}, nil
	}
	var keys []string
	for k, c := range g.Components {
		if c.Tag == query || graph.FileOf(k) == query {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("component or file not found: %s\nSearch with: souei ui search '%s'", query, query)
	}
	return set.Sorted(keys), nil
}

// ReadText prints the saved outline of what find selects.
func ReadText(g *graph.Graph, query string) (string, error) {
	keys, e := find(g, query)
	if e != nil {
		return "", e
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
	for _, k := range keys {
		c := g.Components[k]
		fmt.Fprintf(&buf, "# %s (L%d–L%d)\n", k, c.Source.Line, c.Source.EndLine)
		for _, part := range []struct {
			label string
			names []string
		}{{"Routes", routes[k]}, {"Uses", c.Entry().Uses}, {"Used by", usedBy[k]}} {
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
					label = "else: " + label
				}
				fmt.Fprintf(&buf, "%sL%d %s\n", strings.Repeat("  ", depth), n.Source.Line, label)
				show(n, depth+1)
			}
		}
		show(c, 0)
		for _, name := range slices.Sorted(maps.Keys(c.Data)) {
			var value bytes.Buffer
			if e := json.Indent(&value, c.Data[name], "", "  "); e != nil {
				return "", e
			}
			fmt.Fprintf(&buf, "\nData %s: %s\n", name, value.String())
		}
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
	return fmt.Sprintf("%s[output limited: %d of %d B. Use --max-bytes 0 to see everything]\n", s[:cut], cut, len(s))
}
