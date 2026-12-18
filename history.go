package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// The journal retains identity and provenance after detailed file maps expire.
// IDs identify visits; the same content can occur at different points in time.
type stamp struct {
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

func (a structure) equal(b structure) bool {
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

type wireSnapshot struct {
	stamp
	Analyzer int                  `json:"analyzer,omitempty"`
	Totals   totals               `json:"totals"`
	Delta    bool                 `json:"delta,omitempty"`
	Absent   []string             `json:"absent,omitempty"`
	Files    map[string]structure `json:"files,omitempty"`
}

type wireHistory struct {
	Snapshots []wireSnapshot `json:"snapshots"`
	Commits   []wireSnapshot `json:"commits,omitempty"`
	Journal   []stamp        `json:"journal,omitempty"`
	Status    string         `json:"status"`
}

func encodeDelta(older, newer map[string]structure) (map[string]structure, []string) {
	var files map[string]structure
	for name, entry := range older {
		if base, ok := newer[name]; !ok || !entry.equal(base) {
			if files == nil {
				files = map[string]structure{}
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

func decodeDelta(ws wireSnapshot, newer map[string]structure) map[string]structure {
	if !ws.Delta {
		if ws.Files == nil {
			return map[string]structure{}
		}
		return ws.Files
	}
	out := maps.Clone(newer)
	if out == nil {
		out = map[string]structure{}
	}
	for _, name := range ws.Absent {
		delete(out, name)
	}
	for name, entry := range ws.Files {
		out[name] = entry
	}
	return out
}

func toWireSnapshot(s snapshot, delta bool, files map[string]structure, absent []string) wireSnapshot {
	return wireSnapshot{
		stamp:    s.stamp,
		Analyzer: s.Analyzer,
		Totals:   s.Totals,
		Delta:    delta,
		Absent:   absent,
		Files:    files,
	}
}

func (h history) MarshalJSON() ([]byte, error) {
	wh := wireHistory{
		Snapshots: make([]wireSnapshot, len(h.Snapshots)),
		Journal:   h.Journal,
		Status:    h.Status,
	}
	var anchor map[string]structure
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

func (h *history) UnmarshalJSON(b []byte) error {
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
		h.Snapshots = make([]snapshot, len(wh.Snapshots))
		for i := len(wh.Snapshots) - 1; i >= 0; i-- {
			ws := wh.Snapshots[i]
			var base map[string]structure
			if i+1 < len(h.Snapshots) {
				base = h.Snapshots[i+1].Files
			}
			h.Snapshots[i] = snapshot{
				stamp:    ws.stamp,
				Analyzer: ws.Analyzer,
				Totals:   ws.Totals,
				Files:    decodeDelta(ws, base),
			}
		}
	} else {
		h.Snapshots = nil
	}
	if len(wh.Commits) > 0 {
		h.Commits = make([]snapshot, len(wh.Commits))
		for i := len(wh.Commits) - 1; i >= 0; i-- {
			ws := wh.Commits[i]
			var base map[string]structure
			if i+1 < len(h.Commits) {
				base = h.Commits[i+1].Files
			} else if len(h.Snapshots) > 0 {
				base = h.Snapshots[len(h.Snapshots)-1].Files
			}
			h.Commits[i] = snapshot{
				stamp:    ws.stamp,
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
	return nil
}

func (h *history) nextID() int {
	maxID := 0
	for _, entry := range h.Journal {
		if entry.ID > maxID {
			maxID = entry.ID
		}
	}
	for _, s := range h.Snapshots {
		if s.ID > maxID {
			maxID = s.ID
		}
	}
	for _, s := range h.Commits {
		if s.ID > maxID {
			maxID = s.ID
		}
	}
	return maxID + 1
}

func (h *history) indexLegacy() {
	if len(h.Journal) != 0 || (len(h.Snapshots) == 0 && len(h.Commits) == 0) {
		return
	}
	// Older maps only prove structure; never infer their bytes from today's files.
	for i := range h.Snapshots {
		h.Snapshots[i].ID = h.nextID()
		h.Journal = append(h.Journal, h.Snapshots[i].stamp)
	}
	h.recordCommits()
	h.needsSave = true
}

func (h *history) recordCommits() {
	known := map[stamp]int{}
	for _, entry := range h.Journal {
		if entry.Imported {
			id := entry.ID
			entry.ID = 0
			known[entry] = id
		}
	}
	for i := range h.Commits {
		s := &h.Commits[i]
		s.Imported = true
		s.ID = 0
		if id := known[s.stamp]; id != 0 {
			s.ID = id
			continue
		}
		s.ID = h.nextID()
		h.Journal = append(h.Journal, s.stamp)
	}
}

func (h *history) recordScan(s snapshot) {
	if n := len(h.Snapshots); n > 0 {
		last := h.Snapshots[n-1]
		sameCheckout := s.ContentHash != "" && s.ContentHash == last.ContentHash && s.Commit == last.Commit
		if sameCheckout && s.Hash == last.Hash && s.Analyzer == last.Analyzer && (s.Note == "" || s.Note == last.Note) {
			h.Status = "unchanged"
			return
		}
		// A new analysis or note is a new visit, not a return to old content.
		if !sameCheckout {
			s.ReturnTo = h.returnTo(s, last)
		}
	}
	h.Status = "created"
	s.ID = h.nextID()
	h.Journal = append(h.Journal, s.stamp)
	h.Snapshots = append(h.Snapshots, s)
	if len(h.Snapshots) > 10 {
		h.Snapshots = h.Snapshots[len(h.Snapshots)-10:]
	}
}

func (h *history) returnTo(s, last snapshot) int {
	if s.ContentHash == "" {
		return 0
	}
	id := 0
	for _, prev := range slices.Backward(h.Journal) {
		if prev.ContentHash != s.ContentHash {
			continue
		}
		if s.ContentHash == last.ContentHash && (prev.Imported || prev.Commit != s.Commit) {
			continue
		}
		if !prev.Imported {
			return prev.ID
		}
		if id == 0 || prev.Commit == s.Commit {
			id = prev.ID
		}
	}
	return id
}

func showHistory(name string) error {
	var h history
	if err := read(name, &h); err != nil {
		return err
	}
	h.indexLegacy()
	for _, entry := range h.Journal {
		source := "scan"
		if entry.Imported {
			source = "git "
		}
		digest := entry.ContentHash
		if digest == "" {
			digest = "sem SHA-256"
		}
		fmt.Printf("#%d  %s  %s  %.12s", entry.ID, source, entry.Timestamp, digest)
		if entry.Commit != "" {
			fmt.Printf("  git:%.10s", entry.Commit)
		}
		if entry.ReturnTo != 0 {
			fmt.Printf("  ↩ retorno a #%d", entry.ReturnTo)
		}
		if entry.Subject != "" || entry.Note != "" {
			fmt.Print("  ", entry.Subject, entry.Note)
		}
		fmt.Println()
	}
	return nil
}
