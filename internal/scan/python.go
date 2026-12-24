package scan

import (
	"path"
	"strings"

	"github.com/altvoratech/souei/internal/project"
)

func (r *resolver) python(f *project.File, mod, symbol string) {
	spec := mod
	var roots []string
	if strings.HasPrefix(mod, ".") {
		d := path.Dir(f.Path)
		for strings.HasPrefix(mod, "..") {
			d = path.Dir(d)
			mod = mod[1:]
		}
		roots = []string{d}
		mod = mod[1:]
	} else {
		roots = []string{".", "src"}
		if prefix, _, ok := strings.Cut(f.Path, "/src/"); ok {
			roots = append([]string{prefix + "/src"}, roots...)
		}
	}
	for _, root := range roots {
		base := path.Join(root, strings.ReplaceAll(mod, ".", "/"))
		for _, candidate := range []string{path.Join(base, symbol), base} {
			for _, name := range []string{candidate + ".py", path.Join(candidate, "__init__.py")} {
				if r.Files[name] != nil {
					r.connect(f, spec, []string{name})
					return
				}
			}
		}
	}
	if strings.HasPrefix(spec, ".") {
		f.Unresolved = append(f.Unresolved, spec+":"+symbol)
	} else {
		f.External = append(f.External, spec)
	}
}
