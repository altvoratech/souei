package contract

import (
	"strconv"
	"strings"

	"github.com/altvoratech/souei/internal/ui/graph"
)

type builder struct {
	*Contract
	graph    *graph.Graph
	expanded map[string]bool
}

func (c *builder) rules(prefix string, n *graph.Node, inComponent bool) {
	// A selected region already has its own requirements, even in a recursive component.
	if inComponent && n.InferredRegion != "" && (c.Region == "" || n.InferredRegion == c.Region) {
		return
	}
	// A JSON tree is defined by stable IDs, order, layout and declarative
	// behavior. Copy (including the resolved label of a template) may change.
	if strings.HasSuffix(n.Source.File, ".json") {
		for k, v := range n.Props {
			switch k {
			case "$id", "$visible", "$shown", "$on", "blockId", "kind", "direction", "gap", "align", "justify", "maxWidth", "centered", "level", "variant", "disabled", "type":
				c.Required[prefix+"."+k] = v
			default:
				if strings.HasPrefix(k, "$expr.") {
					c.Required[prefix+"."+k] = v
				}
			}
		}
	}
	if v := n.Props["className"]; v != "" {
		if strings.HasPrefix(v, "{") {
			c.Unresolved = append(c.Unresolved, prefix+".className")
		} else {
			c.Required[prefix+".className"] = strings.Join(strings.Fields(v), " ")
		}
	}
	if n.Props[":class"] != "" {
		c.Unresolved = append(c.Unresolved, prefix+".:class")
	}
	for k, v := range n.Style {
		if k != "unresolved" {
			c.Required[prefix+"."+k] = v
		}
	}
	// Check the definition once, separately from the children passed at each use.
	if n.Target != "" && !c.expanded[n.Target] {
		c.expanded[n.Target] = true
		c.rules(prefix+"@"+n.Tag, c.graph.Components[n.Target], true)
	}
	i := 0
	for _, child := range n.Children {
		if child.Kind == "text" {
			continue
		}
		if child.Kind == "element" || child.Kind == "instance" {
			i++
			key := prefix + "/" + strconv.Itoa(i)
			c.Required[key] = child.Tag
			c.rules(key, child, inComponent)
		} else {
			c.rules(prefix+"?", child, inComponent)
		}
	}
}
