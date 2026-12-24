// Package store saves interface maps as an index and one part per source file.
package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/ui/graph"
)

// Index is the entry point of a saved UI map. Component trees live in one part
// per source file; the hashes keep parts of different scans from being mixed.
type Index struct {
	Version  int
	Routes   map[string][]string
	Files    map[string]Part
	Styles   string
	Assets   graph.Map
	Warnings []string `json:",omitempty"`
}

// Part describes a saved file. Source is the hash of the original, Hash of the part.
type Part struct {
	Source, Hash string
	Components   map[string]graph.Entry
}

type partFile struct {
	File       string
	Components map[string]graph.Wire
}

// IndexPath returns the index inside a reports directory.
func IndexPath(dir string) string { return filepath.Join(dir, "ui", "index.json") }

// PartPath receives the directory of index.json.
func PartPath(dir, file string) string {
	return filepath.Join(dir, "components", filepath.FromSlash(file)+".json")
}

// Locate accepts an index or a project directory and returns the index.
func Locate(name string) string {
	if st, e := os.Stat(name); e == nil && st.IsDir() {
		if root, e := files.ProjectRoot(name); e == nil {
			name = root
		}
		return IndexPath(files.ReportsDir(name))
	}
	return name
}

// writePart saves compact JSON without HTML escapes and returns its hash.
func writePart(name string, v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if e := enc.Encode(v); e != nil {
		return "", e
	}
	if e := os.MkdirAll(filepath.Dir(name), 0755); e != nil {
		return "", e
	}
	return fmt.Sprintf("%x", sha256.Sum256(buf.Bytes())), files.Write(name, buf.Bytes())
}

func readPart(name, hash string, v any) error {
	b, e := os.ReadFile(name)
	if e != nil {
		return e
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != hash {
		return fmt.Errorf("%s não corresponde ao índice", name)
	}
	return json.Unmarshal(b, v)
}

// Save writes the parts first and the index last, then drops what only the
// previous index referenced. Files it did not list are never removed.
func Save(g *graph.Graph, out string) error {
	name := IndexPath(out)
	dir := filepath.Dir(name)
	var old Index
	// Every index since version 2 lists its parts the same way.
	if e := files.ReadJSON(name, &old); e != nil || old.Version < 2 || old.Version > graph.Version {
		old = Index{}
	}
	idx := Index{Version: graph.Version, Routes: g.Routes, Files: map[string]Part{}, Assets: g.Assets, Warnings: g.Warnings}
	parts := map[string]partFile{}
	for _, c := range g.Components {
		file := c.Source.File
		if parts[file].Components == nil {
			parts[file] = partFile{file, map[string]graph.Wire{}}
			idx.Files[file] = Part{Source: g.Sources[file], Components: map[string]graph.Entry{}}
		}
		parts[file].Components[c.Tag] = c.Pack(file)
		idx.Files[file].Components[c.Tag] = c.Entry()
	}
	for file, part := range parts {
		hash, e := writePart(PartPath(dir, file), part)
		if e != nil {
			return e
		}
		p := idx.Files[file]
		p.Hash = hash
		idx.Files[file] = p
	}
	var e error
	if idx.Styles, e = writePart(filepath.Join(dir, "styles.json"), g.CSS); e != nil {
		return e
	}
	if _, e = writePart(name, idx); e != nil {
		return e
	}
	for file := range old.Files {
		if _, kept := idx.Files[file]; !kept && filepath.IsLocal(file) {
			stale := PartPath(dir, file)
			// Remove also clears directories left empty and stops at the first that is not.
			for e := os.Remove(stale); e == nil && filepath.Dir(stale) != dir; e = os.Remove(stale) {
				stale = filepath.Dir(stale)
			}
		}
	}
	return removeLegacyManifest(filepath.Join(dir, "manifest.json"))
}

// removeLegacyManifest drops the single-file map that index.json replaces.
func removeLegacyManifest(name string) error {
	var v struct {
		Version            int
		Components, Routes map[string]json.RawMessage
	}
	if e := files.ReadJSON(name, &v); e != nil || v.Version != 1 || v.Components == nil || v.Routes == nil {
		return nil
	}
	return os.Remove(name)
}

// Load reads a saved map and checks that its parts belong together.
func Load(name string) (*graph.Graph, error) {
	g, e := loadParts(Locate(name))
	if e != nil {
		return nil, fmt.Errorf("%w (execute souei ui scan .)", e)
	}
	for route, keys := range g.Routes {
		for _, k := range keys {
			if g.Components[k] == nil {
				return nil, fmt.Errorf("rota %s: componente ausente %s", route, k)
			}
		}
	}
	if e := g.Validate().Result(false); e != nil {
		return nil, e
	}
	return g, nil
}

func loadParts(name string) (*graph.Graph, error) {
	var idx Index
	if e := files.ReadJSON(name, &idx); e != nil {
		return nil, e
	}
	if idx.Version != graph.Version || idx.Routes == nil || idx.Files == nil || idx.Assets == nil {
		return nil, fmt.Errorf("%s: índice inválido ou versão incompatível", name)
	}
	dir := filepath.Dir(name)
	g := graph.New()
	g.Routes, g.Assets, g.Warnings, g.Sources = idx.Routes, idx.Assets, idx.Warnings, graph.Map{}
	for _, file := range slices.Sorted(maps.Keys(idx.Files)) {
		if !filepath.IsLocal(file) {
			return nil, fmt.Errorf("arquivo inválido: %q", file)
		}
		var part partFile
		if e := readPart(PartPath(dir, file), idx.Files[file].Hash, &part); e != nil {
			return nil, e
		}
		g.Sources[file] = idx.Files[file].Source
		for tag, w := range part.Components {
			g.Components[file+"#"+tag] = w.Unpack("", file)
		}
	}
	if e := readPart(filepath.Join(dir, "styles.json"), idx.Styles, &g.CSS); e != nil {
		return nil, e
	}
	return g, nil
}
