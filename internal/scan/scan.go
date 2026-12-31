// Package scan inventories a project and resolves how its files connect. It knows nothing
// about interfaces: other maps plug in as visitors.
package scan

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/tidwall/jsonc"
	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/altvoratech/souei/internal/progress"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/set"
	"github.com/altvoratech/souei/internal/vue"
)

// Visitor builds another map from the same pass, so no file is read or parsed twice. The
// core never depends on what a visitor builds.
type Visitor interface {
	// JSON, Stylesheet and Tree return the visitor's facts from a file. They run in
	// parallel, and the result may come from an earlier scan. The syntax tree of a JS, TS or
	// HTML file is freed when the call returns.
	JSON(file string, src []byte) json.RawMessage
	Stylesheet(file string, src []byte) json.RawMessage
	Tree(file string, root *tree_sitter.Node, src []byte) json.RawMessage
	// Component is Tree for a Vue component. script holds all of its scripts, with the
	// positions of the file, and is nil without one.
	Component(file string, sfc *vue.File, script *tree_sitter.Node, src []byte) json.RawMessage
	// File receives those results, one file at a time and in order.
	File(file string, data json.RawMessage) error
	// Import reports that spec, written in file, resolves to target. A component that the
	// framework imports by itself has its name as spec, such as "<MediaCard>".
	Import(file, spec, target string)
}

// Options are the optional parts of a scan.
type Options struct {
	Status  *progress.Progress
	Visitor Visitor
	Cache   Cache
}

// Run maps the project at root. Files under out are its own reports and are skipped.
func Run(root, out string, o Options) (*project.Project, error) {
	names, err := inventory(root)
	if err != nil {
		return nil, err
	}
	meta := project.Metadata{Version: 1, Project: filepath.Base(root), Root: root, GeneratedAt: time.Now().UTC().Format(time.RFC3339)}
	if hash, err := exec.Command("git", "-C", root, "rev-parse", "--verify", "HEAD").Output(); err == nil {
		meta.Commit = strings.TrimSpace(string(hash))
	}
	files := map[string]*project.File{}
	for _, name := range names {
		if Excluded(root, out, name) {
			continue
		}
		info, err := os.Lstat(filepath.Join(root, name))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		f := &project.File{Path: name, Role: role(name), Bytes: info.Size()}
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
	}, o)
}

// Big assets still participate in the fingerprint, without buffering them.
func readContent(f *project.File, src io.Reader) ([]byte, error) {
	if f.Bytes <= project.ParseLimit {
		b := make([]byte, f.Bytes)
		_, err := io.ReadFull(src, b)
		return b, err
	}
	h := sha256.New()
	if _, err := io.CopyN(h, src, f.Bytes); err != nil {
		return nil, err
	}
	f.Digest = fmt.Sprintf("%x", h.Sum(nil))
	return nil, nil
}

// resolve connects a file to the others.
func (r *resolver) resolve(f *project.File, read *facts) error {
	f.Exports = append(f.Exports, read.Exports...)
	f.Signals = append(f.Signals, read.Signals...)
	if r.visitor != nil && read.Extra != nil {
		if err := r.visitor.File(f.Path, read.Extra); err != nil {
			return fmt.Errorf("%s: %w", f.Path, err)
		}
	}
	for _, spec := range read.JS {
		r.js(f, spec)
	}
	r.autoImports(f, read.Components)
	for _, link := range read.Links {
		r.html(f, link)
	}
	for _, spec := range read.Python {
		r.python(f, spec[0], spec[1])
	}
	for _, spec := range read.Go {
		r.golang(f, spec)
	}
	for _, pattern := range read.Embed {
		r.embed(f, pattern)
	}
	for _, edge := range read.Build {
		r.buildLink(f, edge)
	}
	for _, output := range read.Outputs {
		if prev, ok := r.producers[output]; ok && prev != f.Path {
			r.producers[output] = "" // Multiple writers: leave the import unresolved.
		} else {
			r.producers[output] = f.Path
		}
	}
	r.references(f, read)
	return nil
}

// A Git tree and the working directory must go through the same resolver.
func analyze(meta project.Metadata, files map[string]*project.File, readFile func(string) ([]byte, error), o Options) (*project.Project, error) {
	p := &project.Project{Meta: meta, Files: files, Workspaces: map[string]*project.Workspace{}}
	r := resolver{
		Project: p, visitor: o.Visitor, packages: map[string]manifest{}, dirs: map[string]string{}, producers: map[string]string{},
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
		if f.Role == "link" || f.Bytes > project.ParseLimit || (base != "package.json" && base != "tsconfig.json" && base != "go.mod") {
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
				f.Signals = append(f.Signals, "invalid manifest")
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
				f.Signals = append(f.Signals, "invalid config")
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
	r.initNuxt(names)
	inputs, err := readAll(names, files, readFile, o.Status, o.Visitor, o.Cache)
	if err != nil {
		return nil, err
	}
	fingerprint := sha256.New()
	for i, name := range names {
		f, read := files[name], &inputs[i]
		if w := p.Workspaces[r.owner(name)]; w != nil {
			f.Workspace = r.owner(name)
			w.Files++
			w.Bytes += f.Bytes
		}
		// Sorted relative paths, entry kind and raw bytes, independent of Git and time.
		fmt.Fprintf(fingerprint, "%s\x00%t\x00%s\n", name, f.Role == "link", f.Digest)
		if f.Bytes > project.ParseLimit {
			f.Signals = append(f.Signals, "over 4 MiB")
		} else if f.Role == "link" {
			target := filepath.ToSlash(read.link)
			dest := path.Join(path.Dir(name), target)
			if p.Files[dest] == nil || filepath.IsAbs(target) {
				f.Signals = append(f.Signals, "target outside the map")
				continue
			}
			r.connect(f, target, []string{dest})
		} else if read.text {
			if err := r.resolve(f, &read.facts); err != nil {
				return nil, err
			}
		}
	}
	p.Meta.ContentHash = fmt.Sprintf("%x", fingerprint.Sum(nil))
	o.Status.Update("Linking dependencies", 0, 0)
	r.linkGenerated()
	for _, f := range p.Files {
		f.UsedBy = set.Sorted(f.UsedBy)
		f.Imports = set.Sorted(f.Imports)
		f.External = set.Sorted(f.External)
		f.Unresolved = set.Sorted(f.Unresolved)
		f.Exports = set.Sorted(f.Exports)
		f.Signals = set.Sorted(f.Signals)
		f.Orphan = len(f.UsedBy) == 0 && (f.Role == "module" || f.Role == "component" || f.Role == "python") && !slices.Contains(f.Signals, "entry point") && !strings.HasPrefix(path.Base(f.Path), "__")
		p.Meta.Totals.Files++
		p.Meta.Totals.Bytes += f.Bytes
		p.Meta.Totals.Lines += f.Lines
		p.Meta.Totals.Unresolved += len(f.Unresolved)
	}
	for dir, w := range p.Workspaces {
		manifest := p.Files[path.Join(dir, "package.json")]
		for target, kinds := range w.Deps {
			w.Deps[target] = set.Sorted(kinds)
			manifest.Signals = append(manifest.Signals, target+" ("+strings.Join(w.Deps[target], ", ")+")")
			other := p.Workspaces[target]
			other.UsedBy = append(other.UsedBy, dir)
		}
		manifest.Signals = set.Sorted(manifest.Signals)
		w.References = set.Sorted(w.References)
	}
	for _, w := range p.Workspaces {
		w.UsedBy = set.Sorted(w.UsedBy)
	}
	return p, nil
}
