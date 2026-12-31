package contract

import (
	"strconv"
	"strings"

	"github.com/altvoratech/souei/internal/ui/graph"
)

func (c *Contract) rules(prefix string, n *graph.Node) {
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
	i := 0
	for _, child := range n.Children {
		if child.Kind == "text" {
			continue
		}
		if child.Kind == "element" || child.Kind == "instance" {
			i++
			key := prefix + "/" + strconv.Itoa(i)
			c.Required[key] = child.Tag
			c.rules(key, child)
		} else {
			c.rules(prefix+"?", child)
		}
	}
}
