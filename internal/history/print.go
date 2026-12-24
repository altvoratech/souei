package history

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/set"
)

// Print lists the visits recorded in the history saved at name.
func Print(name string) error {
	var h History
	if err := files.ReadJSON(name, &h); err != nil {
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

// PrintDiff compares the last two distinct versions or, with gitDiff, imported commits.
func PrintDiff(name string, gitDiff bool) error {
	var h History
	if err := files.ReadJSON(name, &h); err != nil {
		return err
	}
	versions := h.Snapshots
	if gitDiff {
		versions = h.Commits
		if len(versions) < 2 {
			return errors.New("importe pelo menos dois commits com souei scan --commits 2 .")
		}
	} else if len(versions) > 0 {
		// Match the viewer: skip identical trees, including a clean HEAD.
		current := versions[len(versions)-1]
		versions = slices.Concat(h.Commits, versions)
		for _, s := range slices.Backward(versions) {
			if s.Hash != current.Hash || (s.ContentHash != "" && current.ContentHash != "" && s.ContentHash != current.ContentHash) {
				versions = []Snapshot{s, current}
				break
			}
		}
	}
	n := len(versions)
	if n < 2 {
		return errors.New("faltam versões para comparar; use souei scan --commits 2 . ou faça outro scan após mudanças")
	}
	a, b := versions[n-2].Files, versions[n-1].Files
	for _, file := range set.Sorted(append(slices.Collect(maps.Keys(a)), slices.Collect(maps.Keys(b))...)) {
		before, exists := a[file]
		after, remains := b[file]
		eol := before.Digest != after.Digest && before.normalizedDigest() == after.normalizedDigest()
		before.LFDigest, after.LFDigest = "", ""
		if before.Digest == "" || after.Digest == "" {
			before.Digest, after.Digest = "", ""
		}
		switch {
		case !exists:
			fmt.Println("+", file)
		case !remains:
			fmt.Println("-", file)
		case eol:
			fmt.Println("~", file, "[conteúdo: só LF/CRLF]")
		case !before.Equal(after):
			fmt.Println("~", file)
		}
	}
	return nil
}
