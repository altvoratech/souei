package graph

import (
	"encoding/json"

	"github.com/altvoratech/souei/internal/ui/css"
)

// Wire is the saved form of Node. It leaves out what the tree already says:
// the parent, the file inherited from the parent and IDs that match the position.
type Wire struct {
	ID             string `json:",omitempty"`
	Tag, Kind      string
	File           string `json:",omitempty"`
	At             [4]uint
	Props, Style   Map    `json:",omitempty"`
	Expression     string `json:",omitempty"`
	Target         string `json:",omitempty"`
	InferredRegion string `json:",omitempty"`
	Composition    string `json:",omitempty"`
	Children       []Wire `json:",omitempty"`

	Data      map[string]json.RawMessage `json:",omitempty"`
	Resources []Resource                 `json:",omitempty"`
}

// Pack returns the saved form of n, relative to the file of its parent.
func (n *Node) Pack(file string) Wire {
	s := n.Source
	w := Wire{Tag: n.Tag, Kind: n.Kind, At: [4]uint{s.Line, s.Column, s.EndLine, s.EndColumn}, Props: n.Props, Style: n.Style, Expression: n.Expression, Target: n.Target, InferredRegion: n.InferredRegion, Composition: n.Composition, Data: n.Data, Resources: n.Resources}
	if n.ID != s.Position() {
		w.ID = n.ID
	}
	if s.File != file {
		w.File = s.File
	}
	for _, c := range n.Children {
		w.Children = append(w.Children, c.Pack(s.File))
	}
	return w
}

// Unpack restores a node and what Pack left out.
func (w Wire) Unpack(parent, file string) *Node {
	if w.File != "" {
		file = w.File
	}
	n := &Node{ID: w.ID, Parent: parent, Tag: w.Tag, Kind: w.Kind, Source: Source{file, w.At[0], w.At[1], w.At[2], w.At[3]}, Props: w.Props, Style: w.Style, Expression: w.Expression, Target: w.Target, InferredRegion: w.InferredRegion, Composition: w.Composition, Data: w.Data, Resources: w.Resources}
	if n.ID == "" {
		n.ID = n.Source.Position()
	}
	if n.Props == nil {
		n.Props = Map{}
	}
	if n.Style == nil {
		n.Style = Map{}
	}
	for _, c := range w.Children {
		n.Children = append(n.Children, c.Unpack(n.ID, file))
	}
	return n
}

// MarshalJSON embeds the compact form in the HTML and in the fingerprints.
func (g *Graph) MarshalJSON() ([]byte, error) {
	components := make(map[string]Wire, len(g.Components))
	for k, n := range g.Components {
		components[k] = n.Pack("")
	}
	return json.Marshal(struct {
		Version    int
		Components map[string]Wire
		Routes     map[string][]string
		CSS        []css.Rule
		Assets     Map
		Warnings   []string
		Sources    Map
	}{g.Version, components, g.Routes, g.CSS, g.Assets, g.Warnings, g.Sources})
}
