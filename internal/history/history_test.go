package history

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/scan"
	"github.com/altvoratech/souei/internal/testkit"
)

func TestScansNeverReplacePreviousVisits(t *testing.T) {
	h := History{}
	s := Snapshot{Stamp: Stamp{ContentHash: "same", Commit: "abc", Hash: "old", Note: "initial"}, Analyzer: 1}
	h.recordScan(s)
	s.Hash, s.Note = "new", ""
	h.recordScan(s)
	s.Analyzer = 2
	h.recordScan(s)
	s.Note = "review"
	h.recordScan(s)
	h.recordScan(s)
	s.Note = ""
	h.recordScan(s)
	if len(h.Snapshots) != 4 || len(h.Journal) != 4 || h.Status != "unchanged" {
		t.Fatalf("expected four distinct snapshots: %+v", h)
	}
	for i, want := range []struct {
		hash, note string
		analyzer   int
	}{{"old", "initial", 1}, {"new", "", 1}, {"new", "", 2}, {"new", "review", 2}} {
		got := h.Snapshots[i]
		if got.ID != i+1 || got.Hash != want.hash || got.Note != want.note || got.Analyzer != want.analyzer ||
			got.ReturnTo != 0 || got.Stamp != h.Journal[i] {
			t.Fatalf("snapshot #%d changed: %+v", i+1, got)
		}
	}
}

func TestReimportKeepsOriginalJournalEntry(t *testing.T) {
	h := History{Commits: []Snapshot{{Stamp: Stamp{Commit: "abc", ContentHash: "same", Hash: "old"}}}}
	h.recordCommits()
	h.Commits[0].Hash = "new"
	h.recordCommits()
	h.recordCommits()
	if len(h.Journal) != 2 || h.Journal[0].Hash != "old" || h.Journal[1].Hash != "new" || h.Commits[0].ID != 2 {
		t.Fatalf("unexpected imported history: %+v", h)
	}
}

func TestLineEndingsKeepRawIdentity(t *testing.T) {
	root := testkit.Dir(t, map[string]string{"demo.cmd": "first\nsecond\n"})
	out := t.TempDir()
	var states []Snapshot
	for _, text := range []string{"first\nsecond\n", "first\r\nsecond\r\n", "first\r\nedited\r\n"} {
		if err := os.WriteFile(filepath.Join(root, "demo.cmd"), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
		p, err := scan.Run(root, out, nil)
		if err != nil {
			t.Fatal(err)
		}
		s, err := Of(p)
		if err != nil {
			t.Fatal(err)
		}
		states = append(states, s)
	}
	a, b, c := states[0], states[1], states[2]
	if a.ContentHash == b.ContentHash || a.Hash != b.Hash || a.Files["demo.cmd"].normalizedDigest() != b.Files["demo.cmd"].normalizedDigest() ||
		b.Files["demo.cmd"].normalizedDigest() == c.Files["demo.cmd"].normalizedDigest() {
		t.Fatal("line endings must keep raw identity and distinguish real edits")
	}
}

func TestLegacyHistoryAutoCompactsOnUnchangedScan(t *testing.T) {
	modules := map[string]string{}
	for i := 0; i < 60; i++ {
		modules[fmt.Sprintf("lib/f-%02d.ts", i)] = fmt.Sprintf("export const x%d = %d\n", i, i)
	}
	root := testkit.Dir(t, modules)
	out := t.TempDir()

	p, err := scan.Run(root, out, nil)
	if err != nil {
		t.Fatal(err)
	}
	cur, err := Of(p)
	if err != nil {
		t.Fatal(err)
	}

	var legacySnaps []wireSnapshot
	var journal []Stamp
	for i := 0; i < 6; i++ {
		snapFiles := make(map[string]Structure, len(cur.Files))
		for k, v := range cur.Files {
			snapFiles[k] = v
		}
		st := Stamp{
			ID:          i + 1,
			Hash:        fmt.Sprintf("legacyhash%06d", i),
			ContentHash: fmt.Sprintf("legacycontent%051d", i),
			Timestamp:   fmt.Sprintf("2026-12-16T10:0%d:00Z", i),
		}
		if i == 0 {
			f := snapFiles["lib/f-00.ts"]
			f.Route = "/home"
			f.Directive = "use client"
			f.Orphan = true
			f.Reach = "unknown"
			snapFiles["lib/f-00.ts"] = f
		}
		if i == 5 {
			st = cur.Stamp
			st.ID = 6
		}
		legacySnaps = append(legacySnaps, wireSnapshot{
			Stamp:    st,
			Analyzer: analyzerVersion,
			Totals:   cur.Totals,
			Files:    snapFiles,
		})
		journal = append(journal, st)
	}
	legacyBytes, err := json.Marshal(wireHistory{
		Snapshots: legacySnaps,
		Journal:   journal,
		Status:    "created",
	})
	if err != nil {
		t.Fatal(err)
	}
	histPath := filepath.Join(out, "history.json")
	if err := os.WriteFile(histPath, legacyBytes, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := Update(p, histPath, "", false, 0, nil); err != nil {
		t.Fatal(err)
	}
	compactedBytes, err := os.ReadFile(histPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(compactedBytes) >= len(legacyBytes)/2 {
		t.Fatalf("legacy history did not compact on unchanged scan: before=%d after=%d", len(legacyBytes), len(compactedBytes))
	}
	if !bytes.Contains(compactedBytes, []byte(`"delta":true`)) {
		t.Fatal("expected compacted history.json to contain delta entries")
	}
	var h History
	if err := files.ReadJSON(histPath, &h); err != nil {
		t.Fatal(err)
	}
	if len(h.Snapshots) != 6 {
		t.Fatalf("snapshots=%d want=6", len(h.Snapshots))
	}
	f0 := h.Snapshots[0].Files["lib/f-00.ts"]
	if f0.Route != "/home" || f0.Directive != "use client" || !f0.Orphan || f0.Reach != "unknown" {
		t.Fatalf("lost legacy fields after compaction: %+v", f0)
	}
	info1, err := os.Stat(histPath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := Update(p, histPath, "", false, 0, nil); err != nil {
		t.Fatal(err)
	}
	info2, err := os.Stat(histPath)
	if err != nil {
		t.Fatal(err)
	}
	if !info1.ModTime().Equal(info2.ModTime()) {
		t.Fatal("expected second unchanged scan not to rewrite already-compacted history.json")
	}
}

func TestHistoryNextIDAndEmptyContentHashReturn(t *testing.T) {
	h := History{
		Journal: []Stamp{
			{ID: 10, Hash: "h1", ContentHash: ""},
		},
		Snapshots: []Snapshot{
			{Stamp: Stamp{ID: 10, Hash: "h1", ContentHash: ""}},
		},
	}
	if got := h.nextID(); got != 11 {
		t.Fatalf("nextID=%d want=11", got)
	}
	h.Commits = []Snapshot{{Stamp: Stamp{ID: 25, Hash: "c1"}}}
	if got := h.nextID(); got != 26 {
		t.Fatalf("nextID=%d want=26", got)
	}
	if got := h.returnTo(Snapshot{Stamp: Stamp{ContentHash: ""}}, h.Snapshots[0]); got != 0 {
		t.Fatalf("returnTo for empty ContentHash=%d want=0", got)
	}
	h.recordScan(Snapshot{Stamp: Stamp{Hash: "h2", ContentHash: ""}})
	if h.Snapshots[1].ID != 26 || h.Snapshots[1].ReturnTo != 0 {
		t.Fatalf("unexpected recorded snapshot: %+v", h.Snapshots[1])
	}
}
