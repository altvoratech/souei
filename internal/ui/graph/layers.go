package graph

func fills(n *Node) bool { return n.Style["position"] == "absolute" && n.Style["inset"] == "0" }

// Layers returns the children that cover n entirely, one over the other.
func Layers(n *Node) []string {
	var ids []string
	for _, c := range n.Children {
		if c != nil && fills(c) {
			ids = append(ids, c.ID)
		}
	}
	return ids
}
