package project

import (
	"encoding/json"
)

func nonNilStrings(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}

func (p Project) MarshalJSON() ([]byte, error) {
	files := make(map[string]File, len(p.Files))
	for name, f := range p.Files {
		if f == nil {
			continue
		}
		cp := *f
		cp.Path = ""
		files[name] = cp
	}
	return json.Marshal(struct {
		Meta       Metadata              `json:"meta"`
		Files      map[string]File       `json:"files"`
		Workspaces map[string]*Workspace `json:"workspaces"`
	}{
		Meta:       p.Meta,
		Files:      files,
		Workspaces: p.Workspaces,
	})
}

func (p *Project) UnmarshalJSON(b []byte) error {
	type alias Project
	var raw alias
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	*p = Project(raw)
	for name, f := range p.Files {
		if f == nil {
			continue
		}
		f.Path = name
		f.Exports = nonNilStrings(f.Exports)
		f.Imports = nonNilStrings(f.Imports)
		f.External = nonNilStrings(f.External)
		f.Unresolved = nonNilStrings(f.Unresolved)
		f.UsedBy = nonNilStrings(f.UsedBy)
		f.Signals = nonNilStrings(f.Signals)
	}
	for _, w := range p.Workspaces {
		if w == nil {
			continue
		}
		if w.Deps == nil {
			w.Deps = map[string][]string{}
		}
		w.UsedBy = nonNilStrings(w.UsedBy)
		w.References = nonNilStrings(w.References)
	}
	return nil
}
