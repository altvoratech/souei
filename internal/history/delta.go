package history

import (
	"encoding/json"
	"maps"
	"slices"

	"github.com/altvoratech/souei/internal/project"
)

type wireSnapshot struct {
	Stamp
	Analyzer int                  `json:"analyzer,omitempty"`
	Totals   project.Totals       `json:"totals"`
	Delta    bool                 `json:"delta,omitempty"`
	Absent   []string             `json:"absent,omitempty"`
	Files    map[string]Structure `json:"files,omitempty"`
}

type wireHistory struct {
	Snapshots []wireSnapshot `json:"snapshots"`
	Commits   []wireSnapshot `json:"commits,omitempty"`
	Journal   []Stamp        `json:"journal,omitempty"`
	Status    string         `json:"status"`
}

func encodeDelta(older, newer map[string]Structure) (map[string]Structure, []string) {
	var files map[string]Structure
	for name, entry := range older {
		if base, ok := newer[name]; !ok || !entry.Equal(base) {
			if files == nil {
				files = map[string]Structure{}
			}
			files[name] = entry
		}
	}
	var absent []string
	for name := range newer {
		if _, ok := older[name]; !ok {
			absent = append(absent, name)
		}
	}
	slices.Sort(absent)
	return files, absent
}

func decodeDelta(ws wireSnapshot, newer map[string]Structure) map[string]Structure {
	if !ws.Delta {
		if ws.Files == nil {
			return map[string]Structure{}
		}
		return ws.Files
	}
	out := maps.Clone(newer)
	if out == nil {
		out = map[string]Structure{}
	}
	for _, name := range ws.Absent {
		delete(out, name)
	}
	for name, entry := range ws.Files {
		out[name] = entry
	}
	return out
}

func toWireSnapshot(s Snapshot, delta bool, files map[string]Structure, absent []string) wireSnapshot {
	return wireSnapshot{
		Stamp:    s.Stamp,
		Analyzer: s.Analyzer,
		Totals:   s.Totals,
		Delta:    delta,
		Absent:   absent,
		Files:    files,
	}
}

func (h History) MarshalJSON() ([]byte, error) {
	wh := wireHistory{
		Snapshots: make([]wireSnapshot, len(h.Snapshots)),
		Journal:   h.Journal,
		Status:    h.Status,
	}
	var anchor map[string]Structure
	if len(h.Snapshots) > 0 {
		last := len(h.Snapshots) - 1
		anchor = h.Snapshots[last].Files
		wh.Snapshots[last] = toWireSnapshot(h.Snapshots[last], false, anchor, nil)
		for i := last - 1; i >= 0; i-- {
			files, absent := encodeDelta(h.Snapshots[i].Files, h.Snapshots[i+1].Files)
			wh.Snapshots[i] = toWireSnapshot(h.Snapshots[i], true, files, absent)
		}
	}
	if len(h.Commits) > 0 {
		wh.Commits = make([]wireSnapshot, len(h.Commits))
		cLast := len(h.Commits) - 1
		if len(h.Snapshots) > 0 {
			files, absent := encodeDelta(h.Commits[cLast].Files, anchor)
			wh.Commits[cLast] = toWireSnapshot(h.Commits[cLast], true, files, absent)
		} else {
			wh.Commits[cLast] = toWireSnapshot(h.Commits[cLast], false, h.Commits[cLast].Files, nil)
		}
		for i := cLast - 1; i >= 0; i-- {
			files, absent := encodeDelta(h.Commits[i].Files, h.Commits[i+1].Files)
			wh.Commits[i] = toWireSnapshot(h.Commits[i], true, files, absent)
		}
	}
	return json.Marshal(wh)
}

func (h *History) UnmarshalJSON(b []byte) error {
	var wh wireHistory
	if err := json.Unmarshal(b, &wh); err != nil {
		return err
	}
	fullCount := 0
	for _, ws := range wh.Snapshots {
		if !ws.Delta {
			fullCount++
		}
	}
	for _, ws := range wh.Commits {
		if !ws.Delta {
			fullCount++
		}
	}
	if wh.Snapshots != nil {
		h.Snapshots = make([]Snapshot, len(wh.Snapshots))
		for i := len(wh.Snapshots) - 1; i >= 0; i-- {
			ws := wh.Snapshots[i]
			var base map[string]Structure
			if i+1 < len(h.Snapshots) {
				base = h.Snapshots[i+1].Files
			}
			h.Snapshots[i] = Snapshot{
				Stamp:    ws.Stamp,
				Analyzer: ws.Analyzer,
				Totals:   ws.Totals,
				Files:    decodeDelta(ws, base),
			}
		}
	} else {
		h.Snapshots = nil
	}
	if len(wh.Commits) > 0 {
		h.Commits = make([]Snapshot, len(wh.Commits))
		for i := len(wh.Commits) - 1; i >= 0; i-- {
			ws := wh.Commits[i]
			var base map[string]Structure
			if i+1 < len(h.Commits) {
				base = h.Commits[i+1].Files
			} else if len(h.Snapshots) > 0 {
				base = h.Snapshots[len(h.Snapshots)-1].Files
			}
			h.Commits[i] = Snapshot{
				Stamp:    ws.Stamp,
				Analyzer: ws.Analyzer,
				Totals:   ws.Totals,
				Files:    decodeDelta(ws, base),
			}
		}
	} else {
		h.Commits = nil
	}
	h.Journal = wh.Journal
	h.Status = wh.Status
	h.needsSave = fullCount > 1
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
			s.Hash, h.needsSave = hash, true
			for j := range h.Journal {
				if h.Journal[j].ID == s.ID {
					h.Journal[j].Hash = hash
				}
			}
		}
	}
	return nil
}
