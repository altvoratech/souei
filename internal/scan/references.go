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

// readReferences keeps the paths that the content mentions, for the files where they matter.
func (f *facts) readReferences(name, role string, b []byte) {
	if role == "script" || role == "config" {
		for _, m := range buildPath.FindAllSubmatch(b, -1) {
			f.BuildPaths = append(f.BuildPaths, string(m[1]))
		}
	}
	if path.Base(name) != "package.json" && (strings.HasPrefix(name, ".github/workflows/") || strings.HasPrefix(name, "infra/") || strings.HasPrefix(name, "script/")) {
		f.Mentions = pathToken.FindAllString(string(b), -1)
	}
}

func (r *resolver) references(f *project.File, read *facts) {
	for _, p := range read.BuildPaths {
		if dir := r.owner(path.Join(path.Dir(f.Path), p, "_")); dir != "" && dir != f.Workspace {
			w := r.Workspaces[dir]
			w.References = append(w.References, f.Path)
			if source := r.Workspaces[f.Workspace]; source != nil {
				source.Deps[dir] = append(source.Deps[dir], "build")
			}
		}
	}
	mentions := read.Mentions
	if path.Base(f.Path) == "package.json" {
		for _, cmd := range r.packages[path.Dir(f.Path)].Scripts {
			mentions = append(mentions, pathToken.FindAllString(cmd, -1)...)
		}
	}
	for _, p := range mentions {
		if strings.HasPrefix(p, "../") {
			p = path.Join(path.Dir(f.Path), p)
		}
		if dir := r.owner(path.Join(p, "_")); dir != "" && dir != f.Workspace {
			w := r.Workspaces[dir]
			w.References = append(w.References, f.Path)
		}
	}
}
