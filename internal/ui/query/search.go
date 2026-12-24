package query

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/altvoratech/souei/internal/set"
	"github.com/altvoratech/souei/internal/ui/graph"
)

// brief describes a node in one line, without the file it shares with its component.
func brief(n *graph.Node) string {
	text := strings.Join(strings.Fields(n.Expression), " ")
	switch n.Kind {
	case "text":
		return fmt.Sprintf("%q", text)
	case "condition":
		switch n.Props["return"] {
		case "null":
			text += " [não mostra nada]"
		case "value":
			text += " [retorna aqui]"
		}
		return "se " + text
	case "expression":
		return text
	}
	var buf strings.Builder
	buf.WriteString("<" + n.Tag)
	for _, k := range slices.Sorted(maps.Keys(n.Props)) {
		v := strings.Join(strings.Fields(n.Props[k]), " ")
		if k == "branch" {
			continue
		}
		if !strings.HasPrefix(v, "{") {
			v = `"` + v + `"`
		}
		buf.WriteString(" " + k + "=" + v)
	}
	buf.WriteString(">")
	for _, s := range []string{n.InferredRegion, n.Composition} {
		if s != "" {
			buf.WriteString(" [" + s + "]")
		}
	}
	if n.Target != "" {
		buf.WriteString(" → " + n.Target)
	}
	return buf.String()
}

func clip(s string, limit int) string {
	if r := []rune(s); len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return s
}

type hit struct {
	Key      string
	Score    int
	Snippets []string
}

// search ranks components by name and path first, then by tags, props and text.
func search(g *graph.Graph, query string) []hit {
	phrase := strings.ToLower(strings.TrimSpace(query))
	terms := set.Sorted(strings.Fields(phrase))
	var hits []hit
	for _, key := range slices.Sorted(maps.Keys(g.Components)) {
		h := hit{Key: key}
		name := strings.ToLower(key)
		if strings.Contains(name, phrase) {
			h.Score += 20
		}
		counts := make([]int, len(terms))
		for _, term := range terms {
			if strings.Contains(name, term) {
				h.Score += 5
			}
		}
		for _, c := range g.Components[key].Children {
			c.Walk(func(n *graph.Node) {
				line := brief(n)
				lower := strings.ToLower(line)
				found := false
				for i, term := range terms {
					if strings.Contains(lower, term) {
						counts[i]++
						found = true
					}
				}
				// Expressions that wrap JSX repeat the text of the nodes inside them.
				if found && len(h.Snippets) < 3 && (n.Kind != "expression" || len(n.Children) == 0) {
					h.Snippets = append(h.Snippets, fmt.Sprintf("L%d %s", n.Source.Line, clip(line, 140)))
				}
			})
		}
		for _, n := range counts {
			if n > 0 {
				h.Score += 1 + min(n, 6)
			}
		}
		if h.Score > 0 {
			hits = append(hits, h)
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(b.Score, a.Score) })
	return hits
}

// SearchText prints the best matches and where they are.
func SearchText(g *graph.Graph, query string, limit int) string {
	hits := search(g, query)
	if len(hits) == 0 {
		return "Nenhum resultado encontrado.\n"
	}
	var buf strings.Builder
	for i, h := range hits[:min(limit, len(hits))] {
		s := g.Components[h.Key].Source
		fmt.Fprintf(&buf, "[%d] %s (L%d–L%d · %d pontos)\n", i+1, h.Key, s.Line, s.EndLine, h.Score)
		for _, line := range h.Snippets {
			buf.WriteString("    " + line + "\n")
		}
	}
	if len(hits) > limit {
		fmt.Fprintf(&buf, "%d de %d resultados. Use --limit para ver mais.\n", limit, len(hits))
	}
	buf.WriteString("Abra um deles com: souei ui read '<componente>'\n")
	return buf.String()
}
