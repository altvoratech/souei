package project

import (
	"maps"
	"slices"

	"github.com/altvoratech/souei/internal/diag"
)

// Validate reports broken references and unresolved imports.
func Validate(p *Project) diag.List {
	d := diag.List{}
	for _, k := range slices.Sorted(maps.Keys(p.Files)) {
		f := p.Files[k]
		for _, dep := range slices.Concat(f.Imports, f.UsedBy) {
			if p.Files[dep] == nil {
				d.Add("ERROR", k, "referência ausente: "+dep)
			}
		}
		for _, s := range f.Unresolved {
			d.Add("UNRESOLVED", k, s)
		}
	}
	return d
}
