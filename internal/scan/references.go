package scan

import (
	"path"
	"regexp"
	"strings"

	"github.com/altvoratech/souei/internal/project"
)

// These are path references, not imports. Keep them separate so a deploy
// workflow never looks like a runtime consumer.
var pathToken = regexp.MustCompile(`[a-zA-Z0-9_.@-]+(?:/[a-zA-Z0-9_.@-]+)+`)

var buildPath = regexp.MustCompile(`(?:resolve|join)\(\s*(?:import\.meta\.dirname|__dirname)\s*,\s*['"](\.\./[^'"]+)['"]`)

func (r *resolver) findReferences(f *project.File, b []byte) {
	if f.Role == "script" || f.Role == "config" {
		for _, m := range buildPath.FindAllSubmatch(b, -1) {
			p := path.Join(path.Dir(f.Path), string(m[1]))
			if dir := r.owner(path.Join(p, "_")); dir != "" && dir != f.Workspace {
				w := r.Workspaces[dir]
				w.References = append(w.References, f.Path)
				if source := r.Workspaces[f.Workspace]; source != nil {
					source.Deps[dir] = append(source.Deps[dir], "build")
				}
			}
		}
	}
	switch {
	case path.Base(f.Path) == "package.json":
		b = nil
		for _, cmd := range r.packages[path.Dir(f.Path)].Scripts {
			b = append(b, ("\n" + cmd)...)
		}
	case strings.HasPrefix(f.Path, ".github/workflows/"), strings.HasPrefix(f.Path, "infra/"), strings.HasPrefix(f.Path, "script/"):
	default:
		return
	}
	for _, p := range pathToken.FindAllString(string(b), -1) {
		if strings.HasPrefix(p, "../") {
			p = path.Join(path.Dir(f.Path), p)
		}
		if dir := r.owner(path.Join(p, "_")); dir != "" && dir != f.Workspace {
			w := r.Workspaces[dir]
			w.References = append(w.References, f.Path)
		}
	}
}
