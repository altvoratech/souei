package history

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/progress"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/scan"
)

// Update records p in the history saved at name and returns it. It also sets the
// structural hash of p. With disabled, nothing is read or saved and it returns nil.
func Update(p *project.Project, name, note string, disabled bool, commits int, status *progress.Progress) (*History, error) {
	status.Update("Preparando histórico", 0, 0)
	s, err := Of(p)
	if err != nil {
		return nil, err
	}
	s.Note = note
	p.Meta.SnapshotHash = s.Hash
	if disabled {
		status.Update("Gravando mapa", 0, 0)
		return nil, nil
	}
	h, err := Load(name)
	if err != nil {
		return nil, err
	}
	if h == nil {
		h = new(History)
	}
	h.indexLegacy()
	h.recordScan(s)
	if commits > 0 {
		if err := h.ImportCommits(p.Meta.Root, filepath.Dir(name), commits, status); err != nil {
			return nil, err
		}
		h.recordCommits()
	}
	status.Update("Gravando mapa", 0, 0)
	if h.Status == "unchanged" && commits == 0 && !h.needsSave {
		return h, nil
	}
	data, err := json.Marshal(h)
	if err != nil {
		return nil, err
	}
	if err := files.Write(name, data); err != nil {
		return nil, err
	}
	h.needsSave = false
	return h, nil
}

// Load returns nil when there is no history yet.
func Load(name string) (*History, error) {
	h := new(History)
	if err := files.ReadJSON(name, h); os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return h, nil
}

// ImportCommits selects the last commits and maps the new ones. They are kept separate: importing older trees must not evict scans or notes.
func (h *History) ImportCommits(root, out string, count int, status *progress.Progress) error {
	log, err := scan.RecentCommits(root, count)
	if err != nil {
		return err
	}
	cached := map[string]Snapshot{}
	for _, s := range h.Commits {
		// Early v1 maps included agent or cache directories. Reimport those trees.
		if containsExcludedFiles(root, out, s) {
			continue
		}
		cached[s.Commit] = s
	}
	commits := make([]Snapshot, 0, len(log))
	for i, c := range log {
		status.Update("Git · "+c.ID[:8], i+1, len(log))
		s, ok := cached[c.ID]
		if !ok || s.ContentHash == "" || s.Analyzer != analyzerVersion {
			p, err := scan.Commit(root, out, c.ID, c.Date)
			if err == nil {
				s, err = Of(p)
			}
			if err != nil {
				return fmt.Errorf("commit %s: %w", c.ID[:8], err)
			}
		}
		s.Subject = c.Subject
		commits = append(commits, s)
	}
	h.Commits = commits
	return nil
}

func containsExcludedFiles(root, out string, s Snapshot) bool {
	for name := range s.Files {
		if scan.Excluded(root, out, name) {
			return true
		}
	}
	return false
}
