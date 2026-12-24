// Package contract states what an interface must keep and checks other projects against it.
package contract

import (
	"fmt"
	"strconv"

	"github.com/altvoratech/souei/internal/ui/graph"
)

// Contract lists the required structure, styles and tokens of a route or region.
type Contract struct {
	Version       int
	Route, Region string
	Required      graph.Map
	Unresolved    []string
}

// Of derives the contract of a route or region.
func Of(g *graph.Graph, route, region string) (Contract, error) {
	c := Contract{Version: 1, Route: route, Region: region, Required: graph.Map{}}
	ns, e := g.Nodes(route, region)
	if e != nil {
		return c, e
	}
	counts := map[string]int{}
	for _, root := range ns {
		root.Walk(func(n *graph.Node) {
			if n.InferredRegion == "" {
				return
			}
			role := n.InferredRegion
			counts[role]++
			prefix := role + "." + strconv.Itoa(counts[role])
			c.Required[prefix] = n.Tag
			c.Required[prefix+".composition"] = n.Composition
			c.Required[prefix+".layers"] = strconv.Itoa(len(graph.Layers(n)))
			c.rules(prefix, n)
		})
	}
	if len(c.Required) == 0 {
		return c, fmt.Errorf("sem regiões verificáveis")
	}
	for origin, m := range g.TokensByOrigin() {
		for k, v := range m {
			c.Required["theme."+origin+"."+k] = v
		}
	}
	return c, nil
}
