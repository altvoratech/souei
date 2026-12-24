package query

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/ui/graph"
)

// IndexNames lists the indexes that can be written separately.
var IndexNames = []string{"assets", "components", "routes", "tokens"}

// Index returns one of IndexNames.
func Index(g *graph.Graph, name string) any {
	switch name {
	case "routes":
		return g.Routes
	case "components":
		// The trees are in the saved parts; repeating them here would double the output.
		out := make(map[string]graph.Entry, len(g.Components))
		for k, c := range g.Components {
			out[k] = c.Entry()
		}
		return out
	case "tokens":
		return g.TokensByOrigin()
	case "assets":
		return g.Assets
	}
	return nil
}

// WriteIndexes saves each index as a JSON file in dir.
func WriteIndexes(g *graph.Graph, dir string, names []string) error {
	if len(names) == 0 {
		return fmt.Errorf("selecione --routes, --assets, --components, --tokens ou --all")
	}
	if e := os.MkdirAll(dir, 0755); e != nil {
		return e
	}
	for _, name := range names {
		if e := files.EmitJSON(filepath.Join(dir, name+".json"), Index(g, name)); e != nil {
			return e
		}
	}
	return nil
}
