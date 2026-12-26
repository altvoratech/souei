package history

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/altvoratech/souei/internal/database"
	"github.com/altvoratech/souei/internal/files"
)

const (
	// keepScans is how many scans keep their full map. The log keeps every one.
	keepScans = 50
	// pageScans is how many of them the page compares.
	pageScans = 10

	schemaVersion = 1
	schema        = `
CREATE TABLE IF NOT EXISTS objects(id INTEGER PRIMARY KEY, key BLOB NOT NULL UNIQUE, data TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS versions(
  id INTEGER PRIMARY KEY, imported INTEGER NOT NULL, created TEXT NOT NULL,
  hash TEXT NOT NULL, content_hash TEXT NOT NULL, return_to INTEGER NOT NULL,
  commit_id TEXT NOT NULL, subject TEXT NOT NULL, note TEXT NOT NULL,
  analyzer INTEGER NOT NULL, totals TEXT NOT NULL,
  position INTEGER,                      -- order among the imported commits in use
  root INTEGER REFERENCES objects(id)    -- NULL after the map expires
);`
)

const versionColumns = "SELECT id, imported, created, hash, content_hash, return_to, commit_id, subject, note, analyzer, totals, root FROM versions "

func scanVersion(rows *sql.Rows) (Snapshot, sql.NullInt64, error) {
	var s Snapshot
	var totals string
	var root sql.NullInt64
	err := rows.Scan(&s.ID, &s.Imported, &s.Timestamp, &s.Hash, &s.ContentHash, &s.ReturnTo, &s.Commit, &s.Subject, &s.Note, &s.Analyzer, &totals, &root)
	if err == nil {
		err = json.Unmarshal([]byte(totals), &s.Totals)
	}
	return s, root, err
}

// readVersions runs a query on versions and, with trees, loads their maps.
func readVersions(tx *sql.Tx, trees *treeReader, where string, args ...any) ([]Snapshot, error) {
	rows, err := tx.Query(versionColumns+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var versions []Snapshot
	var roots []int64
	for rows.Next() {
		s, root, err := scanVersion(rows)
		if err != nil {
			return nil, err
		}
		versions, roots = append(versions, s), append(roots, root.Int64)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil || trees == nil {
		return versions, err
	}
	for i := range versions {
		if err := trees.version(roots[i], &versions[i]); err != nil {
			return nil, err
		}
	}
	return versions, nil
}

// load reads the whole log and the maps that the page compares.
func load(tx *sql.Tx) (*History, error) {
	h := new(History)
	log, err := readVersions(tx, nil, "ORDER BY id")
	if err != nil {
		return nil, err
	}
	for _, s := range log {
		h.Journal = append(h.Journal, s.Stamp)
	}
	trees, err := newTreeReader(tx)
	if err != nil {
		return nil, err
	}
	if h.Snapshots, err = readVersions(tx, trees, "WHERE id IN (SELECT id FROM versions WHERE NOT imported AND root IS NOT NULL ORDER BY id DESC LIMIT ?) ORDER BY id", pageScans); err != nil {
		return nil, err
	}
	h.Commits, err = readVersions(tx, trees, "WHERE position IS NOT NULL ORDER BY position")
	return h, err
}

// save adds the versions that the database does not have, updates the selection of
// commits and frees the maps that expired.
func save(tx *sql.Tx, h *History) error {
	detailed := map[int]Snapshot{}
	for _, list := range [][]Snapshot{h.Snapshots, h.Commits} {
		for _, s := range list {
			detailed[s.ID] = s
		}
	}
	var last int
	if err := tx.QueryRow("SELECT coalesce(max(id), 0) FROM versions").Scan(&last); err != nil {
		return err
	}
	trees, err := newTreeWriter(tx)
	if err != nil {
		return err
	}
	for _, stamp := range h.Journal {
		if stamp.ID <= last {
			continue
		}
		var root sql.NullInt64
		s, ok := detailed[stamp.ID]
		if ok {
			id, err := trees.version(s)
			if err != nil {
				return err
			}
			root = sql.NullInt64{Int64: id, Valid: true}
		}
		totals, err := json.Marshal(s.Totals)
		if err != nil {
			return err
		}
		if _, err := tx.Exec("INSERT INTO versions(id, imported, created, hash, content_hash, return_to, commit_id, subject, note, analyzer, totals, root) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
			stamp.ID, stamp.Imported, stamp.Timestamp, stamp.Hash, stamp.ContentHash, stamp.ReturnTo, stamp.Commit, stamp.Subject, stamp.Note, s.Analyzer, string(totals), root); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("UPDATE versions SET position = NULL WHERE position IS NOT NULL"); err != nil {
		return err
	}
	for i, s := range h.Commits {
		if s.ID <= last {
			if err := refresh(tx, trees, s); err != nil {
				return err
			}
		}
		if _, err := tx.Exec("UPDATE versions SET position = ? WHERE id = ?", i, s.ID); err != nil {
			return err
		}
	}
	return expire(tx)
}

// refresh stores the map of a commit already in the log, when it expired or comes from
// another version of the analyzer.
func refresh(tx *sql.Tx, trees *treeWriter, s Snapshot) error {
	var current bool
	if err := tx.QueryRow("SELECT root IS NOT NULL AND analyzer = ? FROM versions WHERE id = ?", s.Analyzer, s.ID).Scan(&current); err != nil || current {
		return err
	}
	root, err := trees.version(s)
	if err != nil {
		return err
	}
	totals, err := json.Marshal(s.Totals)
	if err != nil {
		return err
	}
	_, err = tx.Exec("UPDATE versions SET root = ?, analyzer = ?, totals = ? WHERE id = ?", root, s.Analyzer, string(totals), s.ID)
	return err
}

func expire(tx *sql.Tx) error {
	result, err := tx.Exec(`UPDATE versions SET root = NULL WHERE root IS NOT NULL AND position IS NULL AND (imported OR id NOT IN
		(SELECT id FROM versions WHERE NOT imported AND root IS NOT NULL ORDER BY id DESC LIMIT ?))`, keepScans)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return err
	}
	trees, err := newTreeReader(tx)
	if err != nil {
		return err
	}
	roots, err := column(tx, "SELECT DISTINCT root FROM versions WHERE root IS NOT NULL")
	if err != nil {
		return err
	}
	live := map[int64]bool{}
	for _, root := range roots {
		if err := trees.reachable(root, live); err != nil {
			return err
		}
	}
	objects, err := column(tx, "SELECT id FROM objects")
	if err != nil {
		return err
	}
	remove, err := tx.Prepare("DELETE FROM objects WHERE id = ?")
	if err != nil {
		return err
	}
	for _, id := range objects {
		if !live[id] {
			if _, err := remove.Exec(id); err != nil {
				return err
			}
		}
	}
	return nil
}

func column(tx *sql.Tx, query string) ([]int64, error) {
	rows, err := tx.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// transaction runs fn and commits, or leaves the database as it was.
func transaction(db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// create opens the history for writing. The history.json of versions up to 0.1.1 is
// converted once and only then removed.
func create(name string) (*sql.DB, error) {
	db, err := database.Create(name, schema, schemaVersion)
	if err != nil {
		return nil, err
	}
	if err := convertFormer(db, filepath.Join(filepath.Dir(name), files.FormerHistoryFile)); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}

// Convert brings the history of a former version, if there is one, without recording a scan.
func Convert(name string) error {
	if _, err := os.Stat(filepath.Join(filepath.Dir(name), files.FormerHistoryFile)); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	db, err := create(name)
	if err != nil {
		return err
	}
	return db.Close()
}

func convertFormer(db *sql.DB, name string) error {
	h := new(History)
	if err := files.ReadJSON(name, h); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	h.indexLegacy()
	err := transaction(db, func(tx *sql.Tx) error {
		var used bool
		if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM versions)").Scan(&used); err != nil || used {
			return err
		}
		return save(tx, h)
	})
	if err != nil {
		return fmt.Errorf("convert %s: %w", name, err)
	}
	return os.Remove(name)
}

// read opens a saved history. The error of a missing one satisfies os.ErrNotExist.
func read(name string, fn func(*sql.Tx) error) error {
	db, err := database.Read(name, schemaVersion)
	if err != nil {
		return err
	}
	return errors.Join(transaction(db, fn), db.Close())
}
