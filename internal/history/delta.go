package history

import (
	"encoding/json"
	"maps"
	"slices"

	"github.com/altvoratech/souei/internal/project"
)

type wireSnapshot struct {
	Stamp
	Analyzer  int                  `json:"analyzer,omitempty"`
	Totals    project.Totals       `json:"totals"`
	Delta     bool                 `json:"delta,omitempty"`
	Current   bool                 `json:"current,omitempty"` // In pages: files only have digests.
	Absent    []string             `json:"absent,omitempty"`
	Files     map[string]Structure `json:"files,omitempty"`
	Interface *wireInterface       `json:"interface,omitempty"`
}

type wireInterface struct {
	Absent   []string                   `json:"absent,omitempty"`
	Elements map[string]project.Element `json:"elements,omitempty"`
}

type wireHistory struct {
	Snapshots []wireSnapshot `json:"snapshots"`
	Commits   []wireSnapshot `json:"commits,omitempty"`
	Journal   []Stamp        `json:"journal,omitempty"`
	Status    string         `json:"status"`
}

// encodeDelta returns what turns newer into older: entries to set and names to remove.
func encodeDelta[V interface{ Equal(V) bool }](older, newer map[string]V) (map[string]V, []string) {
	var entries map[string]V
	for name, entry := range older {
		if base, ok := newer[name]; !ok || !entry.Equal(base) {
			if entries == nil {
				entries = map[string]V{}
			}
			entries[name] = entry
		}
	}
	var absent []string
	for name := range newer {
		if _, ok := older[name]; !ok {
			absent = append(absent, name)
		}
	}
	slices.Sort(absent)
	return entries, absent
}

func decodeDelta[V any](entries map[string]V, absent []string, newer map[string]V) map[string]V {
	out := maps.Clone(newer)
	if out == nil {
		out = map[string]V{}
	}
	for _, name := range absent {
		delete(out, name)
	}
	maps.Copy(out, entries)
	return out
}

// wire encodes s relative to newer, the version saved after it, if any.
func (s Snapshot) wire(newer *Snapshot) wireSnapshot {
	w := wireSnapshot{Stamp: s.Stamp, Analyzer: s.Analyzer, Totals: s.Totals, Files: s.Files}
	var base Snapshot
	if newer != nil {
		w.Delta, base = true, *newer
		w.Files, w.Absent = encodeDelta(s.Files, base.Files)
	}
	if s.Interface != nil {
		w.Interface = new(wireInterface)
		w.Interface.Elements, w.Interface.Absent = encodeDelta(s.Interface, base.Interface)
	}
	return w
}

func (w wireSnapshot) snapshot(newer Snapshot) Snapshot {
	s := Snapshot{Stamp: w.Stamp, Analyzer: w.Analyzer, Totals: w.Totals}
	if !w.Delta {
		newer = Snapshot{}
	}
	s.Files = decodeDelta(w.Files, w.Absent, newer.Files)
	if w.Interface != nil {
		s.Interface = decodeDelta(w.Interface.Elements, w.Interface.Absent, newer.Interface)
	}
	return s
}

func (h History) wire() wireHistory {
	w := wireHistory{Snapshots: make([]wireSnapshot, len(h.Snapshots)), Journal: h.Journal, Status: h.Status}
	var newer *Snapshot
	for i := len(h.Snapshots) - 1; i >= 0; i-- {
		w.Snapshots[i] = h.Snapshots[i].wire(newer)
		newer = &h.Snapshots[i]
	}
	// Commits end where the scans are now.
	newer = nil
	if n := len(h.Snapshots); n > 0 {
		newer = &h.Snapshots[n-1]
	}
	if len(h.Commits) > 0 {
		w.Commits = make([]wireSnapshot, len(h.Commits))
	}
	for i := len(h.Commits) - 1; i >= 0; i-- {
		w.Commits[i] = h.Commits[i].wire(newer)
		newer = &h.Commits[i]
	}
	return w
}

func (h History) MarshalJSON() ([]byte, error) { return json.Marshal(h.wire()) }

// UnmarshalJSON also reads the history.json of versions up to 0.1.1.
func (h *History) UnmarshalJSON(b []byte) error {
	var w wireHistory
	if err := json.Unmarshal(b, &w); err != nil {
		return err
	}
	*h = History{Journal: w.Journal, Status: w.Status}
	if w.Snapshots != nil {
		h.Snapshots = make([]Snapshot, len(w.Snapshots))
	}
	var newer Snapshot
	for i := len(w.Snapshots) - 1; i >= 0; i-- {
		h.Snapshots[i] = w.Snapshots[i].snapshot(newer)
		newer = h.Snapshots[i]
	}
	newer = Snapshot{}
	if n := len(h.Snapshots); n > 0 {
		newer = h.Snapshots[n-1]
	}
	if len(w.Commits) > 0 {
		h.Commits = make([]Snapshot, len(w.Commits))
	}
	for i := len(w.Commits) - 1; i >= 0; i-- {
		h.Commits[i] = w.Commits[i].snapshot(newer)
		newer = h.Commits[i]
	}
	return h.renameSignals()
}

// renameSignals updates versions saved with the former signal names, along with their
// hashes. Otherwise the next scan would report a change that did not happen.
func (h *History) renameSignals() error {
	for _, versions := range [][]Snapshot{h.Snapshots, h.Commits} {
		for i := range versions {
			s, found := &versions[i], false
			for name, entry := range s.Files {
				if signals, renamed := project.RenameSignals(entry.Signals); renamed {
					entry.Signals, found = signals, true
					s.Files[name] = entry
				}
			}
			if !found {
				continue
			}
			hash, err := structuralHash(s.Files)
			if err != nil {
				return err
			}
			s.Hash = hash
			for j := range h.Journal {
				if h.Journal[j].ID == s.ID {
					h.Journal[j].Hash = hash
				}
			}
		}
	}
	return nil
}
