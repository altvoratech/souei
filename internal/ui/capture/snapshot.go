package capture

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/altvoratech/souei/internal/ui/graph"
)

// Box is a rendered element, its position and computed style.
type Box struct {
	Tag, Path string
	Rect      [4]float64
	Style     graph.Map
}

// Snapshot is a page rendered in one view.
type Snapshot struct {
	Version  int
	Viewport string
	DOM      []Box
	PNG      []byte
}

// Read loads the capture of view v from dir.
func Read(dir, v string) (Snapshot, error) {
	var s Snapshot
	b, e := os.ReadFile(filepath.Join(dir, v+".json"))
	if e != nil {
		return s, e
	}
	if e = json.Unmarshal(b, &s); e != nil {
		return s, e
	}
	if s.Version != 1 || s.Viewport != v {
		return s, fmt.Errorf("snapshot incompatível: %s", v)
	}
	return s, nil
}
