package history

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/altvoratech/souei/internal/project"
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
		p, err := scan.Run(root, out, scan.Options{})
		if err != nil {
			t.Fatal(err)
		}
		s, err := Of(p, nil)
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

func TestConvertsFormerHistory(t *testing.T) {
	modules := map[string]string{}
	for i := 0; i < 60; i++ {
		modules[fmt.Sprintf("lib/f-%02d.ts", i)] = fmt.Sprintf("export const x%d = %d\n", i, i)
	}
	root := testkit.Dir(t, modules)
	out := t.TempDir()

	p, err := scan.Run(root, out, scan.Options{})
	if err != nil {
		t.Fatal(err)
	}
	cur, err := Of(p, nil)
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
	former := filepath.Join(out, "history.json")
	if err := os.WriteFile(former, legacyBytes, 0600); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(out, "souei.db")
	for range 2 {
		h, err := Update(name, cur, Commits{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(h.Snapshots) != 6 || !slices.Equal(h.Journal, journal) || h.Status != "unchanged" {
			t.Fatalf("status %s, snapshots %d, log %+v", h.Status, len(h.Snapshots), h.Journal)
		}
		f0 := h.Snapshots[0].Files["lib/f-00.ts"]
		if f0.Route != "/home" || f0.Directive != "use client" || !f0.Orphan || f0.Reach != "unknown" {
			t.Fatalf("lost former fields: %+v", f0)
		}
		if _, err := os.Stat(former); !os.IsNotExist(err) {
			t.Fatal("the former file is still there:", err)
		}
	}
}

func TestKeepsFormerHistoryThatCannotBeRead(t *testing.T) {
	out := t.TempDir()
	former := filepath.Join(out, "history.json")
	if err := os.WriteFile(former, []byte(`{"snapshots":[{`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Update(filepath.Join(out, "souei.db"), Snapshot{}, Commits{}, nil); err == nil {
		t.Fatal("ignored a damaged history")
	}
	if b, err := os.ReadFile(former); err != nil || len(b) != 15 {
		t.Fatal("changed the damaged file:", string(b), err)
	}
}

// numbered is a version with one file that changes, one that never does and one that
// comes back every other time.
func numbered(i int) Snapshot {
	s := Snapshot{
		Stamp: Stamp{Hash: fmt.Sprint("h", i), ContentHash: fmt.Sprint("c", i)}, Analyzer: analyzerVersion,
		Files:     map[string]Structure{"src/a/changes.ts": {Role: "module", Digest: fmt.Sprint(i)}, "src/a-b.ts": {Role: "module"}, "src/a/same.ts": {Role: "module"}},
		Interface: project.Interface{"/": {Kind: "route", Uses: []string{"src/a/same.ts#A"}}, "src/a/same.ts#A": {Kind: "component", Hash: fmt.Sprint(i / 2)}},
	}
	if i%2 == 0 {
		s.Files["old/again.ts"] = Structure{Role: "module"}
	}
	return s
}

func TestExpiredMapsFreeOnlyWhatNoVersionUses(t *testing.T) {
	name := filepath.Join(t.TempDir(), "souei.db")
	if keepScans != 10 {
		t.Fatal("the limit is a decision of the project: see AGENTS.md")
	}
	total := keepScans + 7
	var h *History
	for i := range total {
		var err error
		if h, err = Update(name, numbered(i), Commits{}, nil); err != nil {
			t.Fatal(err)
		}
	}
	if len(h.Journal) != total || len(h.Snapshots) != keepScans {
		t.Fatalf("log %d, page %d", len(h.Journal), len(h.Snapshots))
	}
	err := read(name, func(tx *sql.Tx) error {
		trees, err := newTreeReader(tx)
		if err != nil {
			return err
		}
		saved, err := readVersions(tx, trees, "WHERE root IS NOT NULL ORDER BY id")
		if err != nil {
			return err
		}
		if len(saved) != keepScans {
			t.Fatalf("%d maps", len(saved))
		}
		for k, s := range saved {
			want := numbered(total - keepScans + k)
			if !maps.EqualFunc(s.Files, want.Files, Structure.Equal) || !maps.EqualFunc(s.Interface, want.Interface, project.Element.Equal) {
				t.Fatalf("record #%d: %+v", s.ID, s)
			}
		}
		objects, err := column(tx, "SELECT id FROM objects")
		live := map[int64]bool{}
		roots, _ := column(tx, "SELECT root FROM versions WHERE root IS NOT NULL")
		for _, root := range roots {
			if err := trees.reachable(root, live); err != nil {
				return err
			}
		}
		if len(objects) != len(live) {
			t.Fatalf("%d objects, %d in use", len(objects), len(live))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReimportMapsWhatChangedInTheAnalysis(t *testing.T) {
	root := testkit.Dir(t, map[string]string{"a.ts": "export const a = 1"})
	testkit.Git(t, root, "init", "-q")
	testkit.Git(t, root, "add", ".")
	testkit.Git(t, root, "commit", "-qm", "first")
	name := filepath.Join(t.TempDir(), "souei.db")
	mapped := 0
	commits := Commits{Root: root, Count: 1}
	version := Snapshot{Stamp: Stamp{Hash: "h", ContentHash: "c"}}
	commits.Map = func(id, date string) (Snapshot, error) {
		mapped++
		s := version
		s.Commit = id
		return s, nil
	}
	for _, c := range []struct {
		analyzer int
		file     string
		mapped   int
	}{{1, "old.ts", 1}, {analyzerVersion, "a.ts", 2}, {analyzerVersion, "a.ts", 2}} {
		version.Analyzer, version.Files = c.analyzer, map[string]Structure{c.file: {Role: "module"}}
		h, err := Update(name, numbered(0), commits, nil)
		if err != nil {
			t.Fatal(err)
		}
		if mapped != c.mapped || len(h.Commits) != 1 || len(h.Commits[0].Files) != 1 || h.Commits[0].Files[c.file].Role == "" {
			t.Fatalf("%+v: mapped %d times, %+v", c, mapped, h.Commits)
		}
	}
	if h, err := Load(name); err != nil || h.Commits[0].Files["a.ts"].Role == "" {
		t.Fatal("the new map of the commit was not saved:", h, err)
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
