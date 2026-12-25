package project

import (
	"fmt"
	"path/filepath"

	"github.com/altvoratech/souei/internal/files"
)

// Load reads and checks a saved map.
func Load(name string) (*Project, error) {
	var p Project
	if e := files.ReadJSON(name, &p); e != nil {
		return nil, fmt.Errorf("%w (run souei scan first)", e)
	}
	if p.Meta.Version < 0 || p.Meta.Version > 1 || p.Files == nil || p.Workspaces == nil {
		return nil, fmt.Errorf("%s: incompatible map", name)
	}
	for k, f := range p.Files {
		if f == nil || !filepath.IsLocal(k) {
			return nil, fmt.Errorf("invalid file: %q", k)
		}
		f.Signals, _ = RenameSignals(f.Signals)
	}
	for k, w := range p.Workspaces {
		if w == nil {
			return nil, fmt.Errorf("invalid package: %q", k)
		}
	}
	return &p, nil
}
