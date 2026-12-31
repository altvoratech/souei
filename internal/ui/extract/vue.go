package extract

import (
	"encoding/json"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/altvoratech/souei/internal/vue"
)

// Component runs in parallel with the other files, so it does not touch the graph.
func (x *extractor) Component(file string, sfc *vue.File, script *ts.Node, src []byte) json.RawMessage {
	d := fileData{}
	if script != nil {
		for i := uint(0); i < script.NamedChildCount(); i++ {
			if n := script.NamedChild(i); n.Kind() == "import_statement" {
				d.bind(n, src)
			}
		}
	}
	return d.encode()
}
