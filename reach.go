package main

import (
	"path"
	"slices"
	"strings"
)

// Use resolved external imports, never the name of a local wrapper.
func technologies(f *file) []string {
	var result []string
	for _, spec := range f.External {
		switch path.Ext(f.Path) {
		case ".py":
			base, _, _ := strings.Cut(spec, ".")
			switch base {
			case "fastapi", "sqlalchemy", "pydantic", "supabase":
				result = append(result, base)
			case "google":
				if spec == "google.adk" || strings.HasPrefix(spec, "google.adk.") {
					result = append(result, "google-adk")
				}
			}
		case ".ts", ".tsx", ".js", ".jsx", ".mts", ".mjs", ".cjs", ".cts", ".astro", ".mdx":
			base, _, _ := strings.Cut(spec, "/")
			switch base {
			case "next-intl", "zod", "@supabase", "@tiptap":
				result = append(result, strings.TrimPrefix(base, "@"))
			}
		}
	}
	return sorted(result)
}

func (f *file) orphanCandidate() bool {
	switch f.Role {
	case "python", "py-router":
		return !strings.HasPrefix(path.Base(f.Path), "__")
	case "module", "component":
		return true
	case "i18n":
		return path.Ext(f.Path) != ".json"
	}
	return false
}

// Configuration and build edges must be complete before resolving entries.
// A missing importer is independent of reachability: a disconnected cycle has
// consumers, while a public entry point may have none.
func (r *resolver) analyzeGraph() {
	direct := make(map[string][]string)
	roots := make(map[*webApp]bool)
	var queue []*file
	for _, f := range r.Files {
		app, rel := r.webFile(f.Path)
		if app != nil && f.Bytes <= parseLimit {
			app.classify(f, rel)
		}
		if tech := technologies(f); len(tech) > 0 {
			direct[f.Path] = tech
			f.Signals = append(f.Signals, tech...)
		}
		if f.Reach == "entry" {
			queue = append(queue, f)
			if app != nil && f.Role != "go" && f.Role != "py-app" {
				roots[app] = true
			}
		}
	}
	// Go builds whole packages. Visit siblings without inventing file imports.
	visitedPackages := make(map[string]bool)
	visit := func(name string) {
		if f := r.Files[name]; f != nil && f.Reach == "" {
			f.Reach = "reachable"
			queue = append(queue, f)
		}
	}
	for i := 0; i < len(queue); i++ {
		f := queue[i]
		for _, name := range f.Imports {
			visit(name)
		}
		if f.Role == "go" {
			dir := path.Dir(f.Path)
			if !visitedPackages[dir] {
				visitedPackages[dir] = true
				for _, name := range r.goFiles[dir] {
					visit(name)
				}
			}
		}
	}
	for _, f := range r.Files {
		for _, name := range f.Imports {
			for _, tech := range direct[name] {
				if !slices.Contains(direct[f.Path], tech) {
					f.Signals = append(f.Signals, "via import: "+tech)
				}
			}
		}
		if !f.orphanCandidate() || f.Reach == "entry" {
			continue
		}
		f.Orphan = len(f.UsedBy) == 0
		if f.Orphan && len(f.Imports)+len(f.External)+len(f.Unresolved) == 0 && f.Bytes <= parseLimit && !slices.Contains(f.Signals, "parse parcial") {
			f.Signals = append(f.Signals, "isolado")
		}
		if f.Reach == "" {
			f.Reach = "unknown"
			app, _ := r.webFile(f.Path)
			if roots[app] && path.Ext(f.Path) != ".py" && f.Bytes <= parseLimit && !slices.Contains(f.Signals, "parse parcial") {
				f.Reach = "unreachable"
			}
		}
	}
}
