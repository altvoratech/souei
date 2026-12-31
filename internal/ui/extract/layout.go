package extract

import (
	"github.com/altvoratech/souei/internal/ui/graph"
)

func layout(n *graph.Node) {
	if len(graph.Layers(n)) >= 2 && n.Style["position"] == "relative" {
		n.Composition = "layered"
	} else if n.Style["columns"] == "2" && n.Style["display"] == "grid" || n.Style["display"] == "flex" && n.Style["flex-direction"] != "column" && len(n.Children) == 2 {
		n.Composition = "two-column"
	}
}

func region(n *graph.Node) {
	switch n.Tag {
	case "header", "aside", "main", "nav", "footer":
		n.InferredRegion = n.Tag
	case "section", "article", "div":
		heading, image := false, false
		n.Walk(func(c *graph.Node) {
			heading = heading || c.Tag == "h1"
			image = image || c.Tag == "img" || c.Tag == "Image" || c.Tag == "NuxtImg"
		})
		if heading && image && (n.Tag == "section" || n.Composition != "") {
			n.InferredRegion = "hero"
		}
	}
}
