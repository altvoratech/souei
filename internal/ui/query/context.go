// Package query answers questions about a saved interface map as text.
package query

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/ui/graph"
)

// Tree prints nodes as an indented outline.
func Tree(nodes []*graph.Node, details bool) string {
	var buf strings.Builder
	var show func(*graph.Node, int)
	show = func(n *graph.Node, depth int) {
		fmt.Fprintf(&buf, "%s%s %s:%d", strings.Repeat("  ", depth), n.Tag, n.Source.File, n.Source.Line)
		for _, v := range []string{n.Target, n.InferredRegion, n.Composition} {
			if v != "" {
				fmt.Fprint(&buf, " ", v)
			}
		}
		if n.Kind == "condition" {
			fmt.Fprint(&buf, " if ", n.Expression)
		}
		if details && len(n.Props) > 0 {
			b, _ := json.Marshal(n.Props)
			fmt.Fprintf(&buf, " %s", b)
		}
		buf.WriteByte('\n')
		for _, c := range n.Children {
			show(c, depth+1)
		}
	}
	for _, n := range nodes {
		show(n, 0)
	}
	return buf.String()
}

// PrintContext prints outline, verified source, tokens and assets for a language model.
func PrintContext(g *graph.Graph, root string, nodes []*graph.Node, budget int) error {
	var buf strings.Builder
	buf.WriteString("# UI\n" + Tree(nodes, true))
	for _, n := range nodes {
		s := n.Source
		b, e := files.ReadVerified(root, s.File, g.Sources[s.File], project.ParseLimit)
		if e != nil {
			return e
		}
		lines := strings.Split(string(b), "\n")
		if s.Line == 0 || s.Line > s.EndLine || int(s.EndLine) > len(lines) {
			return fmt.Errorf("source changed: %s", s.File)
		}
		language := "tsx"
		switch path.Ext(s.File) {
		case ".html", ".htm":
			language = "html"
		case ".json":
			language = "json"
		}
		fmt.Fprintf(&buf, "\n## %s:%d\n~~~%s\n%s\n~~~\n", s.File, s.Line, language, strings.Join(lines[s.Line-1:s.EndLine], "\n"))
	}
	b, _ := json.MarshalIndent([]any{g.TokensByOrigin(), g.Assets}, "", "  ")
	buf.Write(b)
	r := []rune(buf.String())
	if budget > 0 && len(r) > budget {
		fmt.Println(string(r[:budget]), "\n[truncated]")
	} else {
		fmt.Println(buf.String())
	}
	return nil
}
