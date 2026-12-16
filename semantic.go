package main

import (
	"path"
	"slices"
	"strings"

	"github.com/tree-sitter/go-tree-sitter"
)

// A nested manifest is a boundary even outside a declared workspace.
type webApp struct {
	next, astro              bool
	appDir, pagesDir, srcDir string
	pageExtensions           []string
}

func (r *resolver) webRoot(dir string) *webApp {
	if r.web[dir] == nil {
		r.web[dir] = &webApp{
			appDir: "src/app/", pagesDir: "src/pages/", srcDir: "src",
			pageExtensions: []string{"js", "jsx", "ts", "tsx"},
		}
	}
	return r.web[dir]
}

func (r *resolver) webFile(name string) (*webApp, string) {
	for dir := path.Dir(name); ; dir = path.Dir(dir) {
		if app := r.web[dir]; app != nil {
			return app, strings.TrimPrefix(name, dir+"/")
		}
		if dir == "." {
			return nil, name
		}
	}
}

func (r *resolver) discoverApps() {
	for dir, m := range r.packages {
		app := r.webRoot(dir)
		for _, deps := range []map[string]string{m.Dependencies, m.DevDependencies, m.OptionalDependencies, m.PeerDependencies} {
			app.next = app.next || deps["next"] != ""
			app.astro = app.astro || deps["astro"] != ""
		}
		for _, cmd := range m.Scripts {
			args := strings.Fields(cmd)
			if len(args) < 2 || (args[0] != "node" && args[0] != "bun" && args[0] != "tsx") {
				continue
			}
			target := strings.Trim(args[1], `"'`)
			if strings.HasPrefix(target, "-") || path.IsAbs(target) {
				continue
			}
			if f := r.Files[path.Join(dir, target)]; f != nil && (f.Role == "module" || f.Role == "script" || f.Role == "component") {
				f.Role = "script"
				f.entry("package.json scripts")
			}
		}
	}
	// Inherit root dependencies only in declared workspaces without their own framework.
	root := r.packages["."]
	for dir, app := range r.web {
		if dir != "." && r.Workspaces[dir] != nil && len(root.Workspaces) != 0 && !app.next && !app.astro {
			app.next = root.Dependencies["next"] != "" || root.DevDependencies["next"] != ""
			app.astro = root.Dependencies["astro"] != "" || root.DevDependencies["astro"] != ""
		}
	}
	// Next prefers app/ over src/app/ and pages/ over src/pages/ independently.
	for name := range r.Files {
		app, rel := r.webFile(name)
		if app != nil && app.next {
			if strings.HasPrefix(rel, "app/") {
				app.appDir = "app/"
			}
			if strings.HasPrefix(rel, "pages/") {
				app.pagesDir = "pages/"
			}
		}
	}
}

func configKind(base string) string {
	switch base {
	case "next.config.js", "next.config.mjs", "next.config.ts", "next.config.mts", "next.config.cjs":
		return "next"
	case "astro.config.js", "astro.config.mjs", "astro.config.ts", "astro.config.mts", "astro.config.cjs":
		return "astro"
	}
	return ""
}

// Follow literal objects and const bindings without executing project code.
func (app *webApp) readConfig(kind string, root *tree_sitter.Node, src []byte) {
	b := buildPaths{src: src}
	for i := uint(0); i < root.NamedChildCount(); i++ {
		stmt := root.NamedChild(i)
		var obj *tree_sitter.Node
		switch stmt.Kind() {
		case "export_statement":
			obj = stmt.ChildByFieldName("value")
		case "expression_statement":
			if expr := stmt.NamedChild(0); expr != nil && expr.Kind() == "assignment_expression" {
				if left := expr.ChildByFieldName("left"); left != nil && left.Utf8Text(src) == "module.exports" {
					obj = expr.ChildByFieldName("right")
				}
			}
		}
		if obj != nil && obj.Kind() == "call_expression" {
			if args := obj.ChildByFieldName("arguments"); args != nil {
				obj = args.NamedChild(0)
			}
		}
		if obj != nil && obj.Kind() == "identifier" {
			obj = b.binding(obj)
		}
		if obj == nil || obj.Kind() != "object" {
			continue
		}
		for j := uint(0); j < obj.NamedChildCount(); j++ {
			pair := obj.NamedChild(j)
			key, value := pair.ChildByFieldName("key"), pair.ChildByFieldName("value")
			if key == nil || value == nil {
				continue
			}
			switch strings.Trim(key.Utf8Text(src), `"'`) {
			case "srcDir":
				if dir := b.literal(value); kind == "astro" && dir != "" && !path.IsAbs(dir) {
					app.srcDir = path.Clean(dir)
				}
			case "pageExtensions":
				if kind != "next" || value.Kind() != "array" {
					continue
				}
				var extensions []string
				for k := uint(0); k < value.NamedChildCount(); k++ {
					child := value.NamedChild(k)
					if child.Kind() == "comment" {
						continue
					}
					ext := b.literal(child)
					if ext == "" {
						return // A dynamic list cannot replace the defaults reliably.
					}
					extensions = append(extensions, ext)
				}
				app.pageExtensions = extensions
			}
		}
	}
}

func directive(root *tree_sitter.Node, src []byte) string {
	for i := uint(0); i < root.NamedChildCount(); i++ {
		stmt := root.NamedChild(i)
		if stmt.Kind() == "comment" || stmt.Kind() == "hash_bang_line" {
			continue
		}
		value := stmt.NamedChild(0)
		if stmt.Kind() != "expression_statement" || value == nil || value.Kind() != "string" {
			break
		}
		if d := (buildPaths{src: src}).literal(value); d == "use client" || d == "use server" {
			return d
		}
	}
	return ""
}

func (f *file) entry(source string) {
	f.Reach = "entry"
	f.Signals = append(f.Signals, "entrada", source)
}

func (app *webApp) classify(f *file, rel string) {
	switch f.Role {
	case "component", "module", "docs", "i18n":
	default:
		return
	}
	if name, ok := strings.CutPrefix(rel, path.Join(app.srcDir, "pages")+"/"); app.astro && ok {
		for part := range strings.SplitSeq(name, "/") {
			if strings.HasPrefix(part, "_") {
				return
			}
		}
		switch ext := path.Ext(name); ext {
		case ".ts", ".js", ".md", ".mdx", ".astro":
			f.pageRoute(strings.TrimSuffix(name, ext), "Astro", ext == ".ts" || ext == ".js")
			return
		}
	}
	if !app.next {
		return
	}
	if name, ok := strings.CutPrefix(rel, app.appDir); ok {
		app.appRoute(f, name)
		return
	}
	for _, ext := range app.pageExtensions {
		name, ok := strings.CutSuffix(rel, "."+ext)
		if !ok {
			continue
		}
		if page, ok := strings.CutPrefix(name, app.pagesDir); ok {
			switch page {
			case "_app", "_document", "_error":
				f.Role = "route-boundary"
				f.entry("Next.js")
			default:
				f.pageRoute(page, "Next.js", strings.HasPrefix(page, "api/"))
			}
			return
		}
		switch strings.TrimPrefix(name, "src/") {
		case "proxy", "middleware":
			f.Role = "proxy"
			f.entry("Next.js")
		case "instrumentation", "instrumentation-client":
			f.entry("Next.js")
		}
	}
}

func (app *webApp) appRoute(f *file, name string) {
	dir, base := path.Split(name)
	var segments []string
	for s := range strings.SplitSeq(dir, "/") {
		if strings.HasPrefix(s, "_") {
			return
		}
		if s == "" || strings.HasPrefix(s, "@") || strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
			continue
		}
		segments = append(segments, s)
	}
	switch base {
	case "robots.ts", "robots.js":
		if len(segments) != 0 {
			return
		}
		f.Role = "route-seo"
		segments = append(segments, "robots.txt")
	case "sitemap.ts", "sitemap.js":
		f.Role = "route-seo"
		segments = append(segments, "sitemap.xml")
	default:
		stem, ext, ok := strings.Cut(base, ".")
		if !ok || !slices.Contains(app.pageExtensions, ext) {
			return
		}
		switch stem {
		case "page":
			f.Role = "route-page"
		case "route":
			f.Role = "route-api"
		case "layout", "template":
			f.Role = "route-layout"
		case "not-found", "error", "global-error", "global-not-found", "loading", "default", "forbidden", "unauthorized":
			f.Role = "route-boundary"
		default:
			return
		}
	}
	f.Route = "/" + strings.Join(segments, "/")
	f.entry("Next.js")
}

func (f *file) pageRoute(name, framework string, api bool) {
	f.Role = "route-page"
	if api {
		f.Role = "route-api"
	}
	f.Route = strings.TrimSuffix("/"+name, "/index")
	if f.Route == "" {
		f.Route = "/"
	}
	f.entry(framework)
}
