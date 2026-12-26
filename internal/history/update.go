package history

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	"github.com/altvoratech/souei/internal/database"
	"github.com/altvoratech/souei/internal/progress"
	"github.com/altvoratech/souei/internal/scan"
)

// CommitMapper maps a commit, which the log lists with its date.
type CommitMapper func(id, date string) (Snapshot, error)

// Commits asks for the last commits of a repository.
type Commits struct {
	Root  string
	Count int
	Map   CommitMapper
}

// Update records s in the history saved at name and returns what the page compares.
func Update(name string, s Snapshot, commits Commits, status *progress.Progress) (h *History, err error) {
	db, err := create(name)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	var imported []Snapshot
	if commits.Count > 0 {
		// Mapping commits can take a while. It does not hold the database.
		if err := transaction(db, func(tx *sql.Tx) error {
			h, err = load(tx)
			return err
		}); err != nil {
			return nil, err
		}
		if imported, err = h.importCommits(commits, status); err != nil {
			return nil, err
		}
	}
	status.Update("Saving map", 0, 0)
	if err := transaction(db, func(tx *sql.Tx) error {
		if h, err = load(tx); err != nil {
			return err
		}
		h.recordScan(s)
		if commits.Count > 0 {
			h.Commits = imported
			h.recordCommits()
		} else if h.Status == "unchanged" {
			return nil
		}
		return save(tx, h)
	}); err != nil {
		return nil, err
	}
	return h, database.Compact(db)
}

// Load returns what the page compares, or nil when there is no history yet.
func Load(name string) (*History, error) {
	var h *History
	err := read(name, func(tx *sql.Tx) (err error) {
		h, err = load(tx)
		return err
	})
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return h, err
}

// importCommits selects the last commits and maps the new ones. They are kept separate:
// importing older trees must not evict scans or notes.
func (h *History) importCommits(c Commits, status *progress.Progress) ([]Snapshot, error) {
	log, err := scan.RecentCommits(c.Root, c.Count)
	if err != nil {
		return nil, err
	}
	saved := map[string]Snapshot{}
	for _, s := range h.Commits {
		if s.ContentHash != "" && s.Analyzer == analyzerVersion {
			saved[s.Commit] = s
		}
	}
	commits := make([]Snapshot, 0, len(log))
	for i, info := range log {
		status.Update("Git · "+info.ID[:8], i+1, len(log))
		s, ok := saved[info.ID]
		if !ok {
			if s, err = c.Map(info.ID, info.Date); err != nil {
				return nil, fmt.Errorf("commit %s: %w", info.ID[:8], err)
			}
		}
		s.Subject = info.Subject
		commits = append(commits, s)
	}
	return commits, nil
}

// missing explains how to create the history.
func missing(err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w (run souei scan first)", err)
	}
	return err
}
