package cli

import (
	"github.com/altvoratech/souei/internal/files"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/altvoratech/souei/internal/history"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/testkit"
)

func assertSnapshotFilesEqual(t *testing.T, label string, got, want map[string]history.Structure) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: file count got=%d want=%d", label, len(got), len(want))
	}
	for name, w := range want {
		g, ok := got[name]
		if !ok {
			t.Fatalf("%s: missing file %s", label, name)
		}
		if !g.Equal(w) {
			t.Fatalf("%s: file %s mismatch:\ngot:  %+v\nwant: %+v", label, name, g, w)
		}
	}
}

func captureRunStdout(t *testing.T, args []string) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	runErr := Run(args)
	w.Close()
	out, readErr := io.ReadAll(r)
	r.Close()
	if runErr != nil {
		t.Fatalf("run %v: %v", args, runErr)
	}
	if readErr != nil {
		t.Fatal(readErr)
	}
	return string(out)
}

func mustRun(t *testing.T, args ...string) {
	t.Helper()
	if e := Run(args); e != nil {
		t.Fatal(args, e)
	}
}

func testStore(t *testing.T) (string, string) {
	root := testkit.Dir(t, map[string]string{"app/page.tsx": "export default function Page(){return <main>Hello</main>}"})
	return root, filepath.Join(root, "souei/out")
}

// savedDocument is the payload embedded in souei.html.
type savedDocument struct {
	Files   map[string]*project.File
	History *history.History
}

// savedHistory reads the history of a reports folder.
func savedHistory(t *testing.T, out string) *history.History {
	t.Helper()
	h, e := history.Load(filepath.Join(out, files.HistoryFile))
	if e != nil || h == nil {
		t.Fatal("no history: ", e)
	}
	return h
}
