package graph

import (
	"strings"

	"github.com/altvoratech/souei/internal/set"
)

// Entry summarizes a component: its lines and the components it uses.
type Entry struct {
	Lines [2]uint
	Uses  []string `json:",omitempty"`
}

// Entry returns the summary of a component.
func (n *Node) Entry() Entry {
	uses := []string{}
	n.Walk(func(c *Node) {
		if c.Target != "" {
			uses = append(uses, c.Target)
		}
	})
	return Entry{[2]uint{n.Source.Line, n.Source.EndLine}, set.Sorted(uses)}
}

// FileOf returns the source file of a component key such as "a/b.tsx#Card".
func FileOf(key string) string {
	if i := strings.LastIndex(key, "#"); i >= 0 {
		return key[:i]
	}
	return key
}
