package project

import (
	"maps"
	"slices"
)

// Element is what a version keeps of a route, a component or a group of CSS tokens.
type Element struct {
	Kind string `json:"kind"` // "route", "component" or "tokens"
	// Components that a component renders, or the layouts and the page of a route.
	Uses   []string          `json:"uses,omitempty"`
	Nodes  int               `json:"nodes,omitempty"`
	Tokens map[string]string `json:"tokens,omitempty"`
	// Hash of the structure, without positions: moving code is not a change.
	Hash string `json:"hash,omitempty"`
}

// Interface holds the elements by key: "/route", "file.tsx#Component" or the origin of
// the tokens. It is nil when the interface was not analyzed.
type Interface map[string]Element

// Equal compares two elements.
func (a Element) Equal(b Element) bool {
	return a.Kind == b.Kind && a.Nodes == b.Nodes && a.Hash == b.Hash && slices.Equal(a.Uses, b.Uses) && maps.Equal(a.Tokens, b.Tokens)
}
