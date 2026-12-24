// Package page prepares the data of the interface page.
package page

import (
	"github.com/altvoratech/souei/internal/diag"
	"github.com/altvoratech/souei/internal/ui/capture"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/web"
)

// Page is what interface.html receives.
type Page struct {
	Graph        *graph.Graph
	Issues       diag.List
	Hash         string
	Images, Code graph.Map
	Shots        map[string]capture.Snapshot
	Other        *Page
	Diff         []diag.Difference
	Mode         string
}

// New prepares a page for the whole graph or for a route or region of it.
func New(g *graph.Graph, route, region string) (*Page, error) {
	selected, e := g.Subset(route, region)
	if e != nil {
		return nil, e
	}
	return &Page{Hash: web.Fingerprint(g), Graph: selected, Issues: g.Validate(), Images: graph.Map{}, Code: graph.Map{}, Shots: map[string]capture.Snapshot{}}, nil
}
