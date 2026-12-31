// Package nuxt knows where Nuxt looks for components, pages and layouts. It reads only the
// paths of the project: what nuxt.config changes about them is not seen.
package nuxt

import (
	"cmp"
	"path"
	"slices"
	"strings"
)

// App is a Nuxt application. The folders are relative to the root of the project.
type App struct {
	Dir string // Where nuxt.config is.
	Src string // Where the pages and components are: Dir or Dir/app.
}

// Find returns the applications among files, the deepest ones first.
func Find(files []string) []App {
	var apps []App
	for _, file := range files {
		switch path.Base(file) {
		case "nuxt.config.ts", "nuxt.config.js", "nuxt.config.mjs":
			if dir := path.Dir(file); !slices.ContainsFunc(apps, func(a App) bool { return a.Dir == dir }) {
				apps = append(apps, App{Dir: dir, Src: source(dir, files)})
			}
		}
	}
	slices.SortFunc(apps, func(a, b App) int {
		return cmp.Or(cmp.Compare(depth(b.Dir), depth(a.Dir)), cmp.Compare(a.Dir, b.Dir))
	})
	return apps
}

func depth(dir string) int {
	if dir == "." {
		return 0
	}
	return 1 + strings.Count(dir, "/")
}

// source follows the default of Nuxt 4, where app/ holds the sources if it has any.
func source(dir string, files []string) string {
	src := path.Join(dir, "app")
	for _, file := range files {
		if rest, ok := within(src, file); ok && rest != "spa-loading-template.html" && !strings.HasPrefix(rest, "router.options") {
			return src
		}
	}
	return dir
}

// within returns the path of file relative to dir, if it is inside.
func within(dir, file string) (string, bool) {
	if dir == "." {
		return file, true
	}
	return strings.CutPrefix(file, dir+"/")
}

// Of returns the application of a file, given the result of Find.
func Of(apps []App, file string) (App, bool) {
	for _, a := range apps {
		if _, ok := within(a.Dir, file); ok {
			return a, true
		}
	}
	return App{}, false
}

func (a App) roots() map[string]string {
	return map[string]string{
		"~": a.Src, "@": a.Src, "~~": a.Dir, "@@": a.Dir,
		"#shared": path.Join(a.Dir, "shared"), "#server": path.Join(a.Dir, "server"),
	}
}

// Aliases returns the aliases that Nuxt writes in .nuxt/, in the form of "paths" of a tsconfig.
func (a App) Aliases() map[string][]string {
	out := map[string][]string{}
	for alias, dir := range a.roots() {
		out[alias] = []string{dir}
		out[alias+"/*"] = []string{path.Join(dir, "*")}
	}
	return out
}

// Resolve returns the file of a URL that starts with an alias, such as "~/logo.png", or "".
func (a App) Resolve(url string) string {
	alias, rest, _ := strings.Cut(url, "/")
	if dir := a.roots()[alias]; dir != "" && rest != "" {
		return path.Join(dir, rest)
	}
	return ""
}

func isGroup(folder string) bool {
	return strings.HasPrefix(folder, "(") && strings.HasSuffix(folder, ")")
}

// Route returns the route of a page. Parameters stay as in the path: "/[type]/[id]".
func (a App) Route(file string) (string, bool) {
	rest, ok := within(path.Join(a.Src, "pages"), file)
	if !ok || path.Ext(rest) != ".vue" {
		return "", false
	}
	parts := strings.Split(strings.TrimSuffix(rest, ".vue"), "/")
	if parts[len(parts)-1] == "index" {
		parts = parts[:len(parts)-1]
	}
	return "/" + strings.Join(slices.DeleteFunc(parts, isGroup), "/"), true
}

// Layout returns the name that pages use for a layout.
func (a App) Layout(file string) (string, bool) {
	rest, ok := within(path.Join(a.Src, "layouts"), file)
	if !ok || path.Ext(rest) != ".vue" {
		return "", false
	}
	name := strings.ToLower(strings.Join(segments(path.Dir(rest), strings.TrimSuffix(path.Base(rest), ".vue")), "-"))
	return name, name != ""
}

// Entry tells the files that Nuxt loads by name, so nothing imports them.
func (a App) Entry(file string) bool {
	if rest, ok := within(a.Src, file); ok {
		switch rest {
		case "app.vue", "App.vue", "error.vue":
			return true
		}
		if first, _, nested := strings.Cut(rest, "/"); nested && (first == "layouts" || first == "plugins" || first == "middleware") {
			return true
		}
	}
	if rest, ok := within(path.Join(a.Dir, "server"), file); ok {
		switch first, _, nested := strings.Cut(rest, "/"); first {
		case "api", "routes", "middleware", "plugins":
			return nested
		}
	}
	return false
}
