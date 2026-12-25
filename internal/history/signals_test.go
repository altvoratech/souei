package history

import (
	"encoding/json"
	"testing"

	"github.com/altvoratech/souei/internal/project"
)

// Up to 0.1.0, signals were saved in Portuguese. Updating Souei must not look like a
// change in the project.
func TestFormerSignalsAreNotAChange(t *testing.T) {
	version := func(signals ...string) Snapshot {
		s, e := Of(&project.Project{Meta: project.Metadata{ContentHash: "same"}, Files: map[string]*project.File{
			"main.ts": {Role: "module", Digest: "d", Signals: signals},
		}})
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	var h History
	h.recordScan(version("entrada", "parse parcial"))
	h.Commits = []Snapshot{version("entrada", "parse parcial")}
	h.recordCommits()
	saved, e := json.Marshal(h)
	if e != nil {
		t.Fatal(e)
	}

	var loaded History
	if e := json.Unmarshal(saved, &loaded); e != nil {
		t.Fatal(e)
	}
	loaded.recordScan(version("entry point", "partial parse"))
	loaded.recordCommits()
	if loaded.Status != "unchanged" || len(loaded.Journal) != 2 {
		t.Fatalf("status %s, journal %+v", loaded.Status, loaded.Journal)
	}
	if !loaded.needsSave {
		t.Fatal("the converted history would not be saved")
	}
}
