package extract

import (
	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/altvoratech/souei/internal/ui/graph"
)

func nodeAt(file, tag, kind string, n *ts.Node) *graph.Node {
	a, z := n.StartPosition(), n.EndPosition()
	s := graph.Source{File: file, Line: a.Row + 1, Column: a.Column + 1, EndLine: z.Row + 1, EndColumn: z.Column + 1}
	return &graph.Node{ID: s.Position(), Tag: tag, Kind: kind, Source: s, Props: graph.Map{}, Style: graph.Map{}}
}

func field(n *ts.Node, key string, b []byte) string {
	if v := n.ChildByFieldName(key); v != nil {
		return v.Utf8Text(b)
	}
	return ""
}
