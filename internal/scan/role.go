package scan

import (
	"path"
	"strings"
)

func role(name string) string {
	base := path.Base(name)
	p := "/" + name
	switch {
	case base == "package.json" || base == "go.mod" || strings.HasPrefix(base, "tsconfig") || strings.Contains(base, ".config."):
		return "config"
	case strings.Contains(p, "/test/"), strings.Contains(p, "/tests/"), strings.Contains(p, "/e2e/"),
		strings.Contains(p, "/component-tests/"), strings.Contains(p, "/test-browser/"),
		strings.Contains(base, ".test."), strings.Contains(base, ".spec."), strings.HasSuffix(base, "_test.go"), strings.HasPrefix(base, "test_"):
		return "test"
	case strings.HasPrefix(name, ".github/") || strings.Contains(p, "/script/") || strings.Contains(p, "/scripts/"):
		return "script"
	case strings.Contains(p, "/i18n/"):
		return "i18n"
	case strings.Contains(p, "/generated/") || strings.HasSuffix(name, ".d.ts"):
		return "generated"
	case strings.Contains(p, "/pages/") || base == "page.tsx" || base == "route.ts":
		return "route-page"
	case strings.Contains(p, "/agents/"):
		return "py-agent"
	case strings.Contains(p, "/routers/"):
		return "py-router"
	case strings.Contains(p, "/services/") && strings.HasSuffix(name, ".py"):
		return "py-service"
	}
	switch path.Ext(name) {
	case ".ts", ".js", ".cts", ".cjs", ".mts", ".mjs":
		return "module"
	case ".astro", ".vue", ".tsx", ".jsx":
		return "component"
	case ".py":
		return "python"
	case ".go":
		return "go"
	case ".rs":
		return "rust"
	case ".md", ".mdx":
		return "docs"
	case ".css", ".scss":
		return "styles"
	case ".sql":
		return "database"
	case ".toml", ".yaml", ".yml", ".json", ".jsonc":
		return "config"
	case ".sh":
		return "script"
	default:
		return "asset"
	}
}
