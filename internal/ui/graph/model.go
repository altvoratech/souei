// Package graph is the map of an interface: routes, components, styles and assets.
package graph

import (
	"encoding/json"
	"fmt"

	"github.com/altvoratech/souei/internal/ui/css"
)

// Source is the range of a node in its file, counted from 1.
type Source struct {
	File                             string
	Line, Column, EndLine, EndColumn uint
}

// Map holds attributes by name.
type Map map[string]string

// Graph is a complete interface map. Component keys look like "a/b.tsx#Card".
type Graph struct {
	Version    int
	Components map[string]*Node
	Routes     map[string][]string
	CSS        []css.Rule
	Assets     Map
	Warnings   []string
	Sources    Map
}

// New returns an empty graph in the current version.
func New() *Graph {
	return &Graph{Version: Version, Components: map[string]*Node{}, Routes: map[string][]string{}, Assets: Map{}}
}

// Node is a component or something it renders.
type Node struct {
	ID, Parent, Tag, Kind                           string
	Source                                          Source
	Props, Style                                    Map
	Expression, Target, InferredRegion, Composition string
	Children                                        []*Node
	// Data holds, by name, what the scripts of an HTML page declare for this component.
	Data map[string]json.RawMessage `json:",omitempty"`
	// Resources are what an HTML page loads, in order. Only its Page has them.
	Resources []Resource `json:",omitempty"`
}

// Resource is a script or a stylesheet of an HTML page. The rules of <style> are in CSS.
// Head matters because those scripts run before the page has any element.
type Resource struct {
	Kind  string // "script" or "stylesheet".
	Head  bool   `json:",omitempty"`
	Props Map    `json:",omitempty"`
	Text  string `json:",omitempty"`
}

// Add appends a child.
func (n *Node) Add(c *Node) { c.Parent = n.ID; n.Children = append(n.Children, c) }

// Renders tells components from functions that only have conditions.
func (n *Node) Renders() bool {
	found := false
	n.Walk(func(c *Node) { found = found || c.Kind != "component" && c.Kind != "condition" })
	return found
}

// Walk visits n and its descendants, parents first.
func (n *Node) Walk(fn func(*Node)) {
	fn(n)
	for _, c := range n.Children {
		c.Walk(fn)
	}
}

// Version changes when saved maps become incompatible.
const Version = 3

// Position identifies a node by where it starts.
func (s Source) Position() string { return fmt.Sprintf("%s:%d:%d", s.File, s.Line, s.Column) }
