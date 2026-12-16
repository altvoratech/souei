package main

import (
	"fmt"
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

func (h *history) indexLegacy() {
	if len(h.Journal) != 0 {
		return
	}
	// Older maps only prove structure; never infer their bytes from today's files.
	for i := range h.Snapshots {
		h.Snapshots[i].ID = len(h.Journal) + 1
		h.Journal = append(h.Journal, h.Snapshots[i].stamp)
	}
	h.recordCommits()
}

func (h *history) recordCommits() {
	known := map[string]int{}
	for _, entry := range h.Journal {
		if entry.Imported {
			known[entry.Commit] = entry.ID
		}
	}
	for i := range h.Commits {
		s := &h.Commits[i]
		s.Imported = true
		if id := known[s.Commit]; id != 0 {
			s.ID = id
			h.Journal[id-1] = s.stamp
			continue
		}
		s.ID = len(h.Journal) + 1
		h.Journal = append(h.Journal, s.stamp)
	}
}

func (h *history) recordScan(s snapshot) {
	if n := len(h.Snapshots); n > 0 {
		last := &h.Snapshots[n-1]
		if s.ContentHash != "" && s.ContentHash == last.ContentHash && s.Commit == last.Commit {
			h.Status = "unchanged"
			// New resolver rules can discover edges without any project edits.
			if s.Hash != last.Hash || last.Analyzer != s.Analyzer {
				last.Analyzer = s.Analyzer
				last.Hash, last.Files, last.Totals = s.Hash, s.Files, s.Totals
				h.Journal[last.ID-1].Hash = s.Hash
				h.Status = "reanalyzed"
			}
			if s.Note != "" && s.Note != last.Note {
				last.Note = s.Note
				h.Journal[last.ID-1].Note = s.Note
				h.Status = "noted"
			}
			return
		}
		for _, prev := range slices.Backward(h.Journal) {
			if prev.ContentHash != s.ContentHash {
				continue
			}
			if s.ContentHash == last.ContentHash && (prev.Imported || prev.Commit != s.Commit) {
				continue
			}
			if !prev.Imported {
				s.ReturnTo = prev.ID
				break
			}
			if s.ReturnTo == 0 || prev.Commit == s.Commit {
				s.ReturnTo = prev.ID
			}
		}
	}
	h.Status = "created"
	s.ID = len(h.Journal) + 1
	h.Journal = append(h.Journal, s.stamp)
	h.Snapshots = append(h.Snapshots, s)
	if len(h.Snapshots) > 10 {
		h.Snapshots = h.Snapshots[len(h.Snapshots)-10:]
	}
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
