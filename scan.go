package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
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
	ContentHash  string `json:"contentHash"`
	Totals       totals `json:"totals"`
}

type totals struct {
	Files      int   `json:"files"`
	Bytes      int64 `json:"bytes"`
	Lines      int   `json:"lines"`
	Unresolved int   `json:"unresolved"`
}

type file struct {
	Path       string      `json:"path,omitempty"`
	Bytes      int64       `json:"bytes"`
	Workspace  string      `json:"workspace,omitempty"`
	Role       string      `json:"role"`
	Lines      int         `json:"lines"`
	Exports    []string    `json:"exports,omitempty"`
	Imports    []string    `json:"importsInternal,omitempty"`
	External   []string    `json:"importsExternal,omitempty"`
	Unresolved []string    `json:"importsUnresolved,omitempty"`
	UsedBy     []string    `json:"importedBy,omitempty"`
	Build      []buildEdge `json:"buildEdges,omitempty"`
	Signals    []string    `json:"signals,omitempty"`
	Orphan     bool        `json:"orphan,omitempty"`
	digest     string
	lfDigest   string
}

func nonNilStrings(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}

func (p project) MarshalJSON() ([]byte, error) {
	files := make(map[string]file, len(p.Files))
	for name, f := range p.Files {
		if f == nil {
			continue
		}
		cp := *f
		cp.Path = ""
		files[name] = cp
	}
	return json.Marshal(struct {
		Meta       metadata              `json:"meta"`
		Files      map[string]file       `json:"files"`
		Workspaces map[string]*workspace `json:"workspaces"`
		History    *history              `json:"history,omitempty"`
	}{
		Meta:       p.Meta,
		Files:      files,
		Workspaces: p.Workspaces,
		History:    p.History,
	})
}

func (p *project) UnmarshalJSON(b []byte) error {
	type alias project
	var raw alias
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	*p = project(raw)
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

func ignoredDir(name string) bool {
	switch name {
	case ".git", ".agents", ".claude", "node_modules", ".venv", "__pycache__", ".turbo", ".next", ".astro", ".wrangler":
		return true
	}
	return false
}

func ignoredPath(name string) bool {
	for part := range strings.SplitSeq(name, "/") {
		if ignoredDir(part) {
			return true
		}
	}
	return false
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
			if ignoredDir(d.Name()) {
				return fs.SkipDir
			}
			switch d.Name() {
			case "dist", "build", "out", "target", "coverage":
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

func excluded(root, out, name string) bool {
	return name == "" || ignoredPath(name) ||
		strings.HasPrefix(name, "project-map/out/") ||
		(out != "" && strings.HasPrefix(filepath.Join(root, name), out+string(filepath.Separator))) ||
		strings.HasPrefix(name, "sessions/") || strings.HasPrefix(path.Base(name), ".env")
}

func scan(root, out string, status *progress) (*project, error) {
	names, err := inventory(root)
	if err != nil {
		return nil, err
	}
	meta := metadata{Project: filepath.Base(root), Root: root, GeneratedAt: time.Now().UTC().Format(time.RFC3339)}
	if hash, err := exec.Command("git", "-C", root, "rev-parse", "--verify", "HEAD").Output(); err == nil {
		meta.Commit = strings.TrimSpace(string(hash))
	}
	files := map[string]*file{}
	for _, name := range names {
		if excluded(root, out, name) {
			continue
		}
		info, err := os.Lstat(filepath.Join(root, name))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		f := &file{Path: name, Role: role(name), Bytes: info.Size()}
		if info.Mode()&os.ModeSymlink != 0 {
			f.Role = "link"
		} else if !info.Mode().IsRegular() {
			continue
		}
		files[name] = f
	}
	return analyze(meta, files, func(name string) ([]byte, error) {
		abs := filepath.Join(root, name)
		if files[name].Role == "link" {
			target, err := os.Readlink(abs)
			return []byte(target), err
		}
		src, err := os.Open(abs)
		if err != nil {
			return nil, err
		}
		defer src.Close()
		return readContent(files[name], src)
	}, status)
}

const parseLimit = 4 << 20

// Big assets still participate in the fingerprint, without buffering them.
func readContent(f *file, src io.Reader) ([]byte, error) {
	if f.Bytes <= parseLimit {
		b := make([]byte, f.Bytes)
		_, err := io.ReadFull(src, b)
		return b, err
	}
	h := sha256.New()
	if _, err := io.CopyN(h, src, f.Bytes); err != nil {
		return nil, err
	}
	f.digest = fmt.Sprintf("%x", h.Sum(nil))
	return nil, nil
}

// A Git tree and the working directory must go through the same resolver.
func analyze(meta metadata, files map[string]*file, readFile func(string) ([]byte, error), status *progress) (*project, error) {
	p := &project{Meta: meta, Files: files, Workspaces: map[string]*workspace{}}
	r := resolver{
		project: p, packages: map[string]manifest{}, dirs: map[string]string{}, producers: map[string]string{},
		aliases: map[string]map[string][]string{}, goModules: map[string]string{}, goFiles: map[string][]string{},
	}
	names := slices.Sorted(maps.Keys(files))
	for _, name := range names {
		f := files[name]
		dir := path.Dir(name)
		if path.Ext(name) == ".go" && !strings.HasSuffix(name, "_test.go") {
			r.goFiles[dir] = append(r.goFiles[dir], name)
		}
		base := path.Base(name)
		if f.Role == "link" || f.Bytes > parseLimit || (base != "package.json" && base != "tsconfig.json" && base != "go.mod") {
			continue
		}
		b, err := readFile(name)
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
	content := sha256.New()
	for i, name := range names {
		status.update("Arquivos", i+1, len(p.Files))
		f := p.Files[name]
		dir := r.owner(name)
		if w := p.Workspaces[dir]; w != nil {
			f.Workspace = dir
			w.Files++
			w.Bytes += f.Bytes
		}
		b, err := readFile(name)
		if err != nil {
			return nil, err
		}
		if f.digest == "" {
			f.digest = fmt.Sprintf("%x", sha256.Sum256(b))
		}
		// Sorted relative paths, entry kind and raw bytes, independent of Git and time.
		fmt.Fprintf(content, "%s\x00%t\x00%s\n", name, f.Role == "link", f.digest)
		if f.Bytes > parseLimit {
			f.Signals = append(f.Signals, "acima de 4 MiB")
			continue
		}
		if f.Role == "link" {
			target := filepath.ToSlash(string(b))
			dest := path.Join(path.Dir(name), target)
			if p.Files[dest] == nil || filepath.IsAbs(target) {
				f.Signals = append(f.Signals, "destino fora do mapa")
				continue
			}
			r.connect(f, target, []string{dest})
			continue
		}
		if bytes.IndexByte(b, 0) >= 0 || !utf8.Valid(b) {
			continue
		}
		if bytes.Contains(b, []byte("\r\n")) {
			f.lfDigest = fmt.Sprintf("%x", sha256.Sum256(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))))
		}
		f.Lines = bytes.Count(b, []byte{'\n'})
		if len(b) > 0 && b[len(b)-1] != '\n' {
			f.Lines++
		}
		parsers.analyze(&r, f, b)
		r.findReferences(f, b)
	}
	p.Meta.ContentHash = fmt.Sprintf("%x", content.Sum(nil))
	status.update("Ligando dependências", 0, 0)
	r.linkGenerated()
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
