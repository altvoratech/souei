package graph

import "strings"

// Slot names the slot that n renders: {children} in JSX, <slot> in Vue. Its children, if
// any, are what it shows when nothing fills it.
func (n *Node) Slot() (name string, ok bool) {
	if n.Kind != "expression" {
		return "", false
	}
	switch n.Tag {
	case "slot":
		if name := n.Props["name"]; name != "" {
			return name, true
		}
		return "default", true
	case "interpolation":
		return "", false // In Vue, {{ children }} is a value.
	}
	expr := strings.Trim(n.Expression, "{} ")
	if len(n.Children) == 0 && (expr == "children" || expr == "props.children") {
		return "default", true
	}
	return "", false
}

// FillsSlot names the slot of the parent component that n goes to: "default", unless it is
// a <template #name>, also inside a v-if or v-for.
func (n *Node) FillsSlot() string {
	switch n.Tag {
	case "template":
		if name := n.Props["slot"]; n.Kind == "expression" && name != "" {
			return name
		}
	case "v-if", "v-for":
		name := ""
		for _, c := range n.Children {
			filled := c.FillsSlot()
			if name != "" && filled != name {
				return "default"
			}
			name = filled
		}
		if name != "" {
			return name
		}
	}
	return "default"
}
