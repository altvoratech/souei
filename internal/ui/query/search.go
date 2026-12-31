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
			text += " [renders nothing]"
		case "value":
			text += " [returns here]"
		}
		return "if " + text
	case "expression":
		if n.Tag == "v-for" {
			return "for " + text
		}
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

// wraps tells an expression that only repeats the text of the nodes inside it. The ones of
// Vue have a text of their own.
func wraps(n *graph.Node) bool {
	return n.Kind == "expression" && len(n.Children) > 0 && n.Tag != "v-for" && n.Tag != "template" && n.Tag != "slot"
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
				// A control's own label is stronger evidence than a mention in
				// prose. Long action objects can otherwise push it past the clip.
				if found && phrase != "" && strings.EqualFold(n.Props["label"], phrase) {
					h.Score += 10
					line = fmt.Sprintf("<%s label=%q>", n.Tag, n.Props["label"])
				}
				// Expressions that wrap JSX repeat the text of the nodes inside them.
				if found && len(h.Snippets) < 3 && !wraps(n) {
					h.Snippets = append(h.Snippets, fmt.Sprintf("L%d %s", n.Source.Line, clip(line, 140)))
				}
			})
		}
		for _, name := range slices.Sorted(maps.Keys(g.Components[key].Data)) {
			line := string(g.Components[key].Data[name])
			lower := strings.ToLower(line)
			if len(lower) != len(line) {
				line = lower // Some letters change size, and with them the positions.
			}
			for i, term := range terms {
				at := strings.Index(lower, term)
				if at < 0 {
					continue
				}
				counts[i]++
				if len(h.Snippets) < 3 {
					h.Snippets = append(h.Snippets, "data "+name+": …"+clip(strings.ToValidUTF8(line[max(at-40, 0):], ""), 140))
				}
			}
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
		return "No results found.\n"
	}
	var buf strings.Builder
	for i, h := range hits[:min(limit, len(hits))] {
		s := g.Components[h.Key].Source
		fmt.Fprintf(&buf, "[%d] %s (L%d–L%d · score %d)\n", i+1, h.Key, s.Line, s.EndLine, h.Score)
		for _, line := range h.Snippets {
			buf.WriteString("    " + line + "\n")
		}
	}
	if len(hits) > limit {
		fmt.Fprintf(&buf, "%d of %d results. Use --limit to see more.\n", limit, len(hits))
	}
	buf.WriteString("Open one of them with: souei ui read '<component>'\n")
	return buf.String()
}
