package history

import (
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/altvoratech/souei/internal/set"
)

// Print lists the visits recorded in the history saved at name.
func Print(name string) error {
	return missing(read(name, func(tx *sql.Tx) error {
		log, err := readVersions(tx, nil, "ORDER BY id")
		if err != nil {
			return err
		}
		for _, entry := range log {
			source := "scan"
			if entry.Imported {
				source = "git "
			}
			digest := entry.ContentHash
			if digest == "" {
				digest = "no SHA-256"
			}
			fmt.Printf("#%d  %s  %s  %.12s", entry.ID, source, entry.Timestamp, digest)
			if entry.Commit != "" {
				fmt.Printf("  git:%.10s", entry.Commit)
			}
			if entry.ReturnTo != 0 {
				fmt.Printf("  ↩ return to #%d", entry.ReturnTo)
			}
			if entry.Subject != "" || entry.Note != "" {
				fmt.Print("  ", entry.Subject, entry.Note)
			}
			fmt.Println()
		}
		return nil
	}))
}

// PrintRecords compares two records of the log.
func PrintRecords(name string, from, to int) error {
	return missing(read(name, func(tx *sql.Tx) error {
		trees, err := newTreeReader(tx)
		if err != nil {
			return err
		}
		var pair [2]Snapshot
		for i, id := range []int{from, to} {
			found, err := readVersions(tx, trees, "WHERE id = ? AND root IS NOT NULL", id)
			if err != nil {
				return err
			}
			if len(found) == 0 {
				return fmt.Errorf("record #%d does not exist or no longer has its map. See souei history", id)
			}
			pair[i] = found[0]
		}
		printChanges(pair[0], pair[1])
		return nil
	}))
}

// PrintDiff compares the last two distinct versions or, with gitDiff, imported commits.
func PrintDiff(name string, gitDiff bool) error {
	return missing(read(name, func(tx *sql.Tx) error {
		h, err := load(tx)
		if err != nil {
			return err
		}
		a, b, err := h.lastPair(gitDiff)
		if err != nil {
			return err
		}
		printChanges(a, b)
		return nil
	}))
}

func (h *History) lastPair(gitDiff bool) (a, b Snapshot, err error) {
	if n := len(h.Commits); gitDiff {
		if n < 2 {
			return a, b, errors.New("import at least two commits with souei scan --commits 2 .")
		}
		return h.Commits[n-2], h.Commits[n-1], nil
	}
	versions := slices.Concat(h.Commits, h.Snapshots)
	n := len(versions)
	if n < 2 {
		return a, b, errors.New("not enough versions to compare; use souei scan --commits 2 . or scan again after a change")
	}
	// Match the page: skip identical trees, including a clean HEAD.
	current := versions[n-1]
	for _, s := range slices.Backward(versions) {
		if s.Hash != current.Hash || (s.ContentHash != "" && current.ContentHash != "" && s.ContentHash != current.ContentHash) {
			return s, current, nil
		}
	}
	return versions[n-2], current, nil
}

func names[V any](a, b map[string]V) []string {
	return set.Sorted(slices.AppendSeq(slices.Collect(maps.Keys(a)), maps.Keys(b)))
}

func printChanges(a, b Snapshot) {
	for _, file := range names(a.Files, b.Files) {
		before, existed := a.Files[file]
		after, remains := b.Files[file]
		eol := before.Digest != after.Digest && before.normalizedDigest() == after.normalizedDigest()
		before.LFDigest, after.LFDigest = "", ""
		if before.Digest == "" || after.Digest == "" {
			before.Digest, after.Digest = "", ""
		}
		switch {
		case !existed:
			fmt.Println("+", file)
		case !remains:
			fmt.Println("-", file)
		case eol:
			fmt.Println("~", file, "[content: only LF/CRLF]")
		case !before.Equal(after):
			fmt.Println("~", file)
		}
	}
	// Versions saved up to 0.1.1 do not have the interface.
	if a.Interface == nil || b.Interface == nil {
		return
	}
	for _, key := range names(a.Interface, b.Interface) {
		before, existed := a.Interface[key]
		after, remains := b.Interface[key]
		switch {
		case !existed:
			fmt.Printf("+ %s [%s]\n", key, after.Kind)
		case !remains:
			fmt.Printf("- %s [%s]\n", key, before.Kind)
		case !before.Equal(after):
			fmt.Printf("~ %s [%s]\n", key, after.Kind)
		}
	}
}
