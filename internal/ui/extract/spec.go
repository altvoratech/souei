package extract

import (
	"fmt"
	"strconv"

	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/ui/graph"
)

func (d *fileData) warn(at graph.Source, msg string) {
	if len(d.Warnings) < 50 {
		d.Warnings = append(d.Warnings, at.Position()+": "+msg)
	} else if len(d.Warnings) == 50 {
		d.Warnings = append(d.Warnings, at.File+": further diagnostics omitted")
	}
}

func dataNode(o *jsonObject, tag, kind string) *graph.Node {
	return &graph.Node{ID: o.at.Position(), Source: o.at, Tag: tag, Kind: kind, Props: graph.Map{}, Style: graph.Map{}}
}

// Child IDs form a graph, not necessarily a tree. A repeated definition is
// another occurrence; only a back edge on the current path is a cycle.
func (d *fileData) spec(root, defs *jsonObject) *graph.Node {
	component := dataNode(root, "Spec", "component")
	state, _ := root.fields["state"].(map[string]any)
	active := map[string]bool{}
	uses := map[string]int{}
	remaining := project.ParseLimit
	var add func(*graph.Node, string, int)
	add = func(parent *graph.Node, id string, depth int) {
		remaining -= 128 + len(id)
		if remaining < 0 {
			d.warn(parent.Source, "json-render expansion limit exceeded")
			return
		}
		def, _ := defs.fields[id].(*jsonObject)
		switch {
		case depth > 256:
			d.warn(parent.Source, "excessive json-render depth")
			return
		case id == "" || def == nil:
			d.warn(parent.Source, fmt.Sprintf("missing json-render element %q", id))
			return
		case active[id]:
			d.warn(parent.Source, fmt.Sprintf("cyclic json-render reference to %q", id))
			return
		case def.text("type") == "":
			d.warn(def.at, fmt.Sprintf("missing type for json-render element %q", id))
			return
		}
		n := dataNode(def, def.text("type"), "element")
		uses[id]++
		if uses[id] > 1 {
			n.ID += "@" + strconv.Itoa(uses[id])
		}
		n.Props["$id"] = id
		specProps(n, def.fields, state, func(msg string) { d.warn(def.at, msg) })
		// A small DAG can have exponentially many paths, or a state value
		// can be interpolated into thousands of otherwise tiny labels.
		remaining -= len(n.Tag)
		for k, v := range n.Props {
			remaining -= len(k) + len(v)
		}
		if remaining < 0 {
			d.warn(def.at, "json-render expansion limit exceeded")
			return
		}
		parent.Add(n)
		active[id] = true
		children, ok := def.fields["children"].([]any)
		if !ok && def.fields["children"] != nil {
			d.warn(def.at, "expected an array of json-render child IDs")
		}
		for _, value := range children {
			child, _ := value.(string)
			add(n, child, depth+1)
			if remaining < 0 {
				break
			}
		}
		delete(active, id)
	}
	add(component, root.text("root"), 1)
	return component
}
