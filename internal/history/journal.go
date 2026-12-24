package history

import (
	"slices"
)

func (h *History) nextID() int {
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

func (h *History) indexLegacy() {
	if len(h.Journal) != 0 || (len(h.Snapshots) == 0 && len(h.Commits) == 0) {
		return
	}
	// Older maps only prove structure; never infer their bytes from today's files.
	for i := range h.Snapshots {
		h.Snapshots[i].ID = h.nextID()
		h.Journal = append(h.Journal, h.Snapshots[i].Stamp)
	}
	h.recordCommits()
	h.needsSave = true
}

func (h *History) recordCommits() {
	known := map[Stamp]int{}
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
		if id := known[s.Stamp]; id != 0 {
			s.ID = id
			continue
		}
		s.ID = h.nextID()
		h.Journal = append(h.Journal, s.Stamp)
	}
}

func (h *History) recordScan(s Snapshot) {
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
	h.Journal = append(h.Journal, s.Stamp)
	h.Snapshots = append(h.Snapshots, s)
	if len(h.Snapshots) > 10 {
		h.Snapshots = h.Snapshots[len(h.Snapshots)-10:]
	}
}

func (h *History) returnTo(s, last Snapshot) int {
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
