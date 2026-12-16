package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tidwall/jsonc"
)

type project struct {
	Meta       metadata              `json:"meta"`
	Files      map[string]*file      `json:"files"`
	Workspaces map[string]*workspace `json:"workspaces"`
	History    *history              `json:"history,omitempty"`
}

type metadata struct {
	Project      string `json:"project"`
	Root         string `json:"root"`
	GeneratedAt  string `json:"generatedAt"`
	Commit       string `json:"commit,omitempty"`
	SnapshotHash string `json:"snapshotHash"`
	Totals       totals `json:"totals"`
}

type totals struct {
	Files      int   `json:"files"`
	Bytes      int64 `json:"bytes"`
	Lines      int   `json:"lines"`
	Unresolved int   `json:"unresolved"`
}

type file struct {
	Path       string   `json:"path"`
	Bytes      int64    `json:"bytes"`
	Workspace  string   `json:"workspace,omitempty"`
	Role       string   `json:"role"`
	Lines      int      `json:"lines"`
	Exports    []string `json:"exports"`
	Imports    []string `json:"importsInternal"`
	External   []string `json:"importsExternal"`
	Unresolved []string `json:"importsUnresolved"`
	UsedBy     []string `json:"importedBy"`
	Signals    []string `json:"signals"`
	Orphan     bool     `json:"orphan,omitempty"`
}

type workspace struct {
	Name       string              `json:"name"`
	Files      int                 `json:"files"`
	Bytes      int64               `json:"bytes"`
	Deps       map[string][]string `json:"dependencies"`
	UsedBy     []string            `json:"usedBy"`
	References []string            `json:"references"`
}

func sorted(items []string) []string {
	slices.Sort(items)
	if items == nil {
		return []string{}
	}
	return slices.Compact(items)
}

// Git includes edits and untracked work, respects project-specific ignores and
// avoids traversing the working copies under node_modules.
func inventory(root string) ([]string, error) {
	if _, err := os.Stat(filepath.Join(root, ".git")); err == nil {
		b, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
		if err != nil {
			return nil, fmt.Errorf("git ls-files: %w", err)
		}
		return sorted(strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")), nil
	}
	var names []string
	err := fs.WalkDir(os.DirFS(root), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "dist", "build", "out", ".turbo", ".next", ".astro", ".wrangler", ".venv", "__pycache__", "target", "coverage":
				return fs.SkipDir
			}
		} else {
			names = append(names, name)
		}
		return nil
	})
	return names, err
}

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
	case ".astro", ".tsx", ".jsx":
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

func scan(root, out string, status *progress) (*project, error) {
	names, err := inventory(root)
	if err != nil {
		return nil, err
	}
	p := &project{
		Meta:  metadata{Project: filepath.Base(root), Root: root, GeneratedAt: time.Now().UTC().Format(time.RFC3339)},
		Files: map[string]*file{}, Workspaces: map[string]*workspace{},
	}
	if hash, err := exec.Command("git", "-C", root, "rev-parse", "--short", "HEAD").Output(); err == nil {
		p.Meta.Commit = strings.TrimSpace(string(hash))
	}
	r := resolver{
		project: p, packages: map[string]manifest{}, dirs: map[string]string{},
		aliases: map[string]map[string][]string{}, goModules: map[string]string{}, goFiles: map[string][]string{},
	}
	links := map[string]string{}
	for _, name := range names {
		abs := filepath.Join(root, name)
		if name == "" || strings.HasPrefix(abs, out+string(filepath.Separator)) || strings.HasPrefix(name, "sessions/") || strings.HasPrefix(path.Base(name), ".env") {
			continue
		}
		info, err := os.Lstat(abs)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		f := &file{Path: name, Role: role(name), Bytes: info.Size()}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(abs)
			if err != nil {
				return nil, err
			}
			links[name] = filepath.ToSlash(target)
			f.Role = "link"
		} else if !info.Mode().IsRegular() {
			continue
		}
		p.Files[name] = f
		dir := path.Dir(name)
		if path.Ext(name) == ".go" && !strings.HasSuffix(name, "_test.go") {
			r.goFiles[dir] = append(r.goFiles[dir], name)
		}
		base := path.Base(name)
		if f.Role == "link" || (base != "package.json" && base != "tsconfig.json" && base != "go.mod") {
			continue
		}
		b, err := os.ReadFile(abs)
		if err != nil {
			return nil, err
		}
		switch base {
		case "package.json":
			var m manifest
			if err := json.Unmarshal(b, &m); err != nil {
				if name == "package.json" {
					return nil, fmt.Errorf("%s: %w", name, err)
				}
				f.Signals = append(f.Signals, "manifesto inválido")
				continue
			}
			r.packages[dir] = m
		case "tsconfig.json":
			var cfg struct {
				CompilerOptions struct {
					Paths   map[string][]string
					BaseURL string
				}
			}
			if json.Unmarshal(jsonc.ToJSON(b), &cfg) != nil {
				f.Signals = append(f.Signals, "configuração inválida")
				continue
			}
			for _, targets := range cfg.CompilerOptions.Paths {
				for i, t := range targets {
					targets[i] = path.Join(dir, cfg.CompilerOptions.BaseURL, t)
				}
			}
			r.aliases[dir] = cfg.CompilerOptions.Paths
		case "go.mod":
			for line := range strings.Lines(string(b)) {
				if parts := strings.Fields(line); len(parts) >= 2 && parts[0] == "module" {
					r.goModules[strings.Trim(parts[1], `"`)] = dir
				}
			}
		}
	}
	if err := r.initWorkspaces(); err != nil {
		return nil, err
	}
	parsers, err := newParsers()
	if err != nil {
		return nil, err
	}
	defer parsers.close()
	for i, name := range slices.Sorted(maps.Keys(p.Files)) {
		status.update("Arquivos", i+1, len(p.Files))
		f := p.Files[name]
		dir := r.owner(name)
		if w := p.Workspaces[dir]; w != nil {
			f.Workspace = dir
			w.Files++
			w.Bytes += f.Bytes
		}
		if target, ok := links[name]; ok {
			dest := path.Join(path.Dir(name), target)
			if p.Files[dest] == nil || filepath.IsAbs(target) {
				f.Signals = append(f.Signals, "destino fora do mapa")
				continue
			}
			r.connect(f, target, []string{dest})
			continue
		}
		if f.Bytes > 4<<20 {
			f.Signals = append(f.Signals, "acima de 4 MiB")
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return nil, err
		}
		if bytes.IndexByte(b, 0) >= 0 || !utf8.Valid(b) {
			continue
		}
		f.Lines = bytes.Count(b, []byte{'\n'})
		if len(b) > 0 && b[len(b)-1] != '\n' {
			f.Lines++
		}
		parsers.analyze(&r, f, b)
		r.findReferences(f, b)
	}
	status.update("Ligando dependências", 0, 0)
	for _, f := range p.Files {
		f.UsedBy = sorted(f.UsedBy)
		f.Imports = sorted(f.Imports)
		f.External = sorted(f.External)
		f.Unresolved = sorted(f.Unresolved)
		f.Exports = sorted(f.Exports)
		f.Signals = sorted(f.Signals)
		f.Orphan = len(f.UsedBy) == 0 && (f.Role == "module" || f.Role == "component" || f.Role == "python") && !slices.Contains(f.Signals, "entrada") && !strings.HasPrefix(path.Base(f.Path), "__")
		p.Meta.Totals.Files++
		p.Meta.Totals.Bytes += f.Bytes
		p.Meta.Totals.Lines += f.Lines
		p.Meta.Totals.Unresolved += len(f.Unresolved)
	}
	for dir, w := range p.Workspaces {
		manifest := p.Files[path.Join(dir, "package.json")]
		for target, kinds := range w.Deps {
			w.Deps[target] = sorted(kinds)
			manifest.Signals = append(manifest.Signals, target+" ("+strings.Join(w.Deps[target], ", ")+")")
			other := p.Workspaces[target]
			other.UsedBy = append(other.UsedBy, dir)
		}
		manifest.Signals = sorted(manifest.Signals)
		w.References = sorted(w.References)
	}
	for _, w := range p.Workspaces {
		w.UsedBy = sorted(w.UsedBy)
	}
	return p, nil
}
