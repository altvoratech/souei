package extract

import (
	"encoding/json"
	"fmt"

	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/ui/graph"
)

// A Tiptap node determines placement. The independent record supplies the
// content; its array index is never a substitute for a block ID.
func (d *fileData) document(root, doc *jsonObject, blocks []any) *graph.Node {
	component := dataNode(root, "Document", "component")
	records := map[string]*jsonObject{}
	for _, item := range blocks {
		record, _ := item.(*jsonObject)
		if record == nil || record.text("id") == "" {
			d.warn(root.at, "missing block record ID")
			continue
		}
		id := record.text("id")
		if _, exists := records[id]; exists {
			d.warn(record.at, fmt.Sprintf("duplicate block ID %q", id))
			records[id] = nil
			continue
		}
		records[id] = record
	}
	remaining := project.ParseLimit
	var add func(*graph.Node, *jsonObject)
	add = func(parent *graph.Node, obj *jsonObject) {
		if obj == nil || obj.text("type") == "" {
			d.warn(parent.Source, "invalid Tiptap node")
			return
		}
		n := dataNode(obj, obj.text("type"), "element")
		parent.Add(n)
		attrs, _ := obj.fields["attrs"].(map[string]any)
		switch n.Tag {
		case "text":
			n.Kind, n.Expression = "text", obj.text("text")
			if marks := obj.fields["marks"]; marks != nil {
				b, _ := json.Marshal(marks)
				n.Props["marks"] = string(b)
			}
		case "heading":
			if level, ok := attrs["level"].(json.Number); ok {
				n.Props["level"] = level.String()
			}
		case "jsonRenderBlock":
			id, _ := attrs["blockId"].(string)
			n.Props["blockId"] = id
			record, exists := records[id]
			if !exists {
				d.warn(obj.at, fmt.Sprintf("missing record for blockId %q", id))
			} else if record != nil {
				block := dataNode(record, "block", "element")
				// The same record can occur at several document positions.
				block.ID += fmt.Sprintf("@%d:%d", obj.at.Line, obj.at.Column)
				for _, k := range []string{"id", "kind", "title", "body"} {
					if value, ok := record.fields[k].(string); ok {
						remaining -= len(value)
						block.Props[k] = value
					}
				}
				if remaining < 0 {
					d.warn(obj.at, "Tiptap block expansion limit exceeded")
					return
				}
				n.Add(block)
			}
		}
		children, ok := obj.fields["content"].([]any)
		if !ok && obj.fields["content"] != nil {
			d.warn(obj.at, "invalid Tiptap content")
		}
		for _, item := range children {
			if remaining < 0 {
				break
			}
			child, _ := item.(*jsonObject)
			add(n, child)
		}
	}
	add(component, doc)
	return component
}
