// Package project is the map of a project: files, packages and how they connect.
package project

// BuildEdge links files through a build step. The graph only contains files in the inventory. For a missing generated
// import, retain the output name on the edge to its producer.
type BuildEdge struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Output string `json:"output,omitempty"`
}

// Project is a complete map, as saved in project-map.json.
type Project struct {
	Meta       Metadata              `json:"meta"`
	Files      map[string]*File      `json:"files"`
	Workspaces map[string]*Workspace `json:"workspaces"`
}

// Metadata identifies what was mapped and when.
type Metadata struct {
	Version      int    `json:"version,omitempty"`
	Project      string `json:"project"`
	Root         string `json:"root"`
	GeneratedAt  string `json:"generatedAt"`
	Commit       string `json:"commit,omitempty"`
	SnapshotHash string `json:"snapshotHash"`
	ContentHash  string `json:"contentHash"`
	Totals       Totals `json:"totals"`
}

// Totals sums the mapped files.
type Totals struct {
	Files      int   `json:"files"`
	Bytes      int64 `json:"bytes"`
	Lines      int   `json:"lines"`
	Unresolved int   `json:"unresolved"`
}

// File is a mapped file and its connections, by path relative to the root.
type File struct {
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
	Build      []BuildEdge `json:"buildEdges,omitempty"`
	Signals    []string    `json:"signals,omitempty"`
	Orphan     bool        `json:"orphan,omitempty"`
	Digest     string      `json:"-"` // SHA-256 of the raw bytes
	LFDigest   string      `json:"-"` // the same after CRLF → LF, when it differs
}

// Workspace is a local package and the packages it depends on, with the reasons.
type Workspace struct {
	Name       string              `json:"name"`
	Files      int                 `json:"files"`
	Bytes      int64               `json:"bytes"`
	Deps       map[string][]string `json:"dependencies"`
	UsedBy     []string            `json:"usedBy"`
	References []string            `json:"references"`
}

// ParseLimit is the largest file whose content is analyzed.
const ParseLimit = 4 << 20
