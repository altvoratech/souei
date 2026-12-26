package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/altvoratech/souei/internal/cache"
	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/history"
	"github.com/altvoratech/souei/internal/progress"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/ui/extract"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/page"
	"github.com/altvoratech/souei/internal/ui/store"
	"github.com/altvoratech/souei/internal/web"
)

// analysis is one pass over a project, which gives both of its maps.
type analysis struct {
	root, out string
	note      string
	commits   int
	noHistory bool
	// mapOnly updates the maps for a query. Recording each one would push the scans that
	// someone asked for out of the history.
	mapOnly bool
	// ui saves the interface map even when the project has none.
	ui bool

	project *project.Project
	graph   *graph.Graph
	history *history.History
	cache   *cache.Cache
}

// run analyzes the project and saves the maps and the history, without the page.
func (a *analysis) run(status *progress.Progress) error {
	var err error
	if a.noHistory {
		// A one-off scan leaves nothing for the next one.
		a.project, a.graph, err = extract.Run(a.root, a.out, status, nil)
	} else {
		a.cache = cache.Open(filepath.Join(a.out, files.CacheFile))
		a.project, a.graph, err = extract.Run(a.root, a.out, status, a.cache)
	}
	if err != nil {
		return err
	}
	if a.commits > 0 && a.project.Meta.Commit == "" {
		return errors.New("--commits requires a Git repository with at least one local commit")
	}
	if err := files.PrepareReports(a.root, a.out); err != nil {
		return err
	}
	version, err := history.Of(a.project, a.graph.Summary())
	if err != nil {
		return err
	}
	a.project.Meta.SnapshotHash = version.Hash
	if !a.noHistory {
		if err := a.cache.Save(); err != nil {
			return err
		}
		if a.mapOnly {
			return errors.Join(history.Convert(filepath.Join(a.out, files.HistoryFile)), a.saveMaps())
		}
		version.Note = a.note
		commits := history.Commits{Root: a.root, Count: a.commits, Map: a.mapCommit}
		if a.history, err = history.Update(filepath.Join(a.out, files.HistoryFile), version, commits, status); err != nil {
			return err
		}
	}
	return a.saveMaps()
}

func (a *analysis) saveMaps() error {
	data, err := json.Marshal(a.project)
	if err != nil {
		return err
	}
	if err := files.Write(filepath.Join(a.out, files.MapFile), data); err != nil {
		return err
	}
	if _, err := os.Stat(store.IndexPath(a.out)); err != nil && !a.ui && !hasInterface(a.graph) {
		return nil
	}
	return store.Save(a.graph, a.out)
}

func (a *analysis) mapCommit(id, date string) (history.Snapshot, error) {
	p, g, err := extract.Commit(a.root, a.out, id, date, a.cache)
	if err != nil {
		return history.Snapshot{}, err
	}
	return history.Of(p, g.Summary())
}

func hasInterface(g *graph.Graph) bool { return len(g.Components) > 0 || len(g.CSS) > 0 }

// writePage writes the page with both maps and the history. An empty dest prints it.
func writePage(dest string, p *project.Project, g *graph.Graph, h *history.History) error {
	doc := history.Document{Project: p, History: h}
	if g != nil && hasInterface(g) {
		data, err := page.New(g, "", "")
		if err != nil {
			return err
		}
		doc.Interface = data
	}
	return web.Render(dest, web.Viewer, doc, web.Fingerprint(p))
}
