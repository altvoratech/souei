// Package history records the versions of a map and compares them.
package history

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/altvoratech/souei/internal/project"
)

// Stamp identifies a visit. The journal retains identity and provenance after detailed file maps expire.
// IDs identify visits; the same content can occur at different points in time.
type Stamp struct {
	ID          int    `json:"id"`
	ReturnTo    int    `json:"returnTo,omitempty"`
	Imported    bool   `json:"imported,omitempty"`
	Hash        string `json:"hash"`
	ContentHash string `json:"contentHash,omitempty"`
	Note        string `json:"note,omitempty"`
	Timestamp   string `json:"timestamp"`
	Commit      string `json:"commit,omitempty"`
	Subject     string `json:"subject,omitempty"`
}

// Equal compares structure and content.
func (a Structure) Equal(b Structure) bool {
	return a.Role == b.Role &&
		a.Route == b.Route &&
		a.Directive == b.Directive &&
		a.Orphan == b.Orphan &&
		a.Reach == b.Reach &&
		a.Lines == b.Lines &&
		a.Digest == b.Digest &&
		a.LFDigest == b.LFDigest &&
		slices.Equal(a.Exports, b.Exports) &&
		slices.Equal(a.Imports, b.Imports) &&
		slices.Equal(a.Signals, b.Signals)
}

// Structure is what the history keeps of a file, including
// route, directive, orphan and reach from maps produced by newer analyzers.
type Structure struct {
	Role      string   `json:"role,omitempty"`
	Route     string   `json:"route,omitempty"`
	Directive string   `json:"directive,omitempty"`
	Orphan    bool     `json:"orphan,omitempty"`
	Reach     string   `json:"reach,omitempty"`
	Lines     int      `json:"lines"`
	Exports   []string `json:"exports,omitempty"`
	Imports   []string `json:"importsInternal,omitempty"`
	Signals   []string `json:"signals,omitempty"`
	Digest    string   `json:"digest,omitempty"`
	LFDigest  string   `json:"lfDigest,omitempty"`
}

// Snapshot is the structure of the project, and of its interface, in one scan or commit.
type Snapshot struct {
	Stamp
	Analyzer int                  `json:"analyzer,omitempty"`
	Totals   project.Totals       `json:"totals"`
	Files    map[string]Structure `json:"files,omitempty"`
	// Interface is nil in versions saved up to 0.1.1.
	Interface project.Interface `json:"interface,omitempty"`
}

// History keeps the last detailed versions and a journal of every visit.
type History struct {
	Snapshots []Snapshot `json:"snapshots"`
	Commits   []Snapshot `json:"commits,omitempty"`
	Journal   []Stamp    `json:"journal,omitempty"`
	Status    string     `json:"status"`
}

// analyzerVersion changes when the same content gives a different map.
const analyzerVersion = 2

func nonEmpty(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	return items
}

// Of reduces a map to what the history keeps of each version.
func Of(p *project.Project, interfaces project.Interface) (Snapshot, error) {
	s := Snapshot{
		Analyzer: analyzerVersion,
		Stamp:    Stamp{Timestamp: p.Meta.GeneratedAt, Commit: p.Meta.Commit, ContentHash: p.Meta.ContentHash},
		Totals:   p.Meta.Totals, Files: map[string]Structure{}, Interface: interfaces,
	}
	for k, f := range p.Files {
		s.Files[k] = Structure{Role: f.Role, Lines: f.Lines, Exports: nonEmpty(f.Exports), Imports: nonEmpty(f.Imports), Signals: nonEmpty(f.Signals)}
	}
	var err error
	if s.Hash, err = structuralHash(s.Files); err != nil {
		return Snapshot{}, err
	}
	for name, entry := range s.Files {
		entry.Digest = p.Files[name].Digest
		entry.LFDigest = p.Files[name].LFDigest
		s.Files[name] = entry
	}
	return s, nil
}

// structuralHash leaves the content digests out, to stay comparable with maps created
// before content tracking.
func structuralHash(files map[string]Structure) (string, error) {
	bare := make(map[string]Structure, len(files))
	for name, entry := range files {
		entry.Digest, entry.LFDigest = "", ""
		bare[name] = entry
	}
	data, err := json.Marshal(bare)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))[:16], nil
}

func (s Structure) normalizedDigest() string {
	if s.LFDigest != "" {
		return s.LFDigest
	}
	return s.Digest
}
