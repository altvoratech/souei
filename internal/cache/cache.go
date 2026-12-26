// Package cache saves what a scan read from each file, so the next one only parses what
// changed. It is disposable: a damaged or missing file only makes a scan slower.
package cache

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/altvoratech/souei/internal/database"
)

const schema = "CREATE TABLE IF NOT EXISTS files(path TEXT PRIMARY KEY, version TEXT NOT NULL, data TEXT NOT NULL) WITHOUT ROWID"

type entry struct {
	version string // Content of the file and program that read it.
	data    string
}

// Cache holds the entries in memory until Save.
type Cache struct {
	name, program string
	saved         map[string]entry

	mu    sync.Mutex
	used  map[string]entry
	fresh map[string]entry
}

// Open reads the cache saved at name. A problem with the file only empties it.
func Open(name string) *Cache {
	c := &Cache{name: name, program: program(), used: map[string]entry{}, fresh: map[string]entry{}}
	var err error
	if c.saved, err = load(name); err != nil {
		c.saved = map[string]entry{}
		if !errors.Is(err, os.ErrNotExist) {
			os.Remove(name)
		}
	}
	return c
}

// program identifies the binary. A new one may read files in another way, so it does not
// use what another one saved.
func program() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	info, err := os.Stat(exe)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%d-%d", info.Size(), info.ModTime().UnixNano())
}

func load(name string) (map[string]entry, error) {
	db, err := database.Read(name, 1)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT path, version, data FROM files")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	saved := map[string]entry{}
	for rows.Next() {
		var path string
		var e entry
		if err := rows.Scan(&path, &e.version, &e.data); err != nil {
			return nil, err
		}
		saved[path] = e
	}
	return saved, rows.Err()
}

// Get returns what was saved for this path and content, or nil.
func (c *Cache) Get(path, digest string) []byte {
	version := digest + " " + c.program
	e, ok := c.saved[path]
	c.mu.Lock()
	defer c.mu.Unlock()
	if !ok || e.version != version {
		if e, ok = c.fresh[path]; !ok || e.version != version {
			return nil
		}
	}
	c.used[path] = e
	return []byte(e.data)
}

// Put keeps data for this path and content.
func (c *Cache) Put(path, digest string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := entry{digest + " " + c.program, string(data)}
	c.used[path], c.fresh[path] = e, e
}

// Save writes the entries used since Open and forgets the others, so the file never holds
// more than the current version of the project.
func (c *Cache) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.fresh) == 0 && len(c.used) == len(c.saved) {
		return nil
	}
	db, err := database.Create(c.name, schema, 1)
	if err != nil {
		return err
	}
	return errors.Join(c.write(db), database.Compact(db), db.Close())
}

func (c *Cache) write(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	put, err := tx.Prepare("INSERT INTO files VALUES(?, ?, ?) ON CONFLICT(path) DO UPDATE SET version = excluded.version, data = excluded.data")
	if err != nil {
		return err
	}
	remove, err := tx.Prepare("DELETE FROM files WHERE path = ?")
	if err != nil {
		return err
	}
	for path, e := range c.fresh {
		if _, err := put.Exec(path, e.version, e.data); err != nil {
			return err
		}
	}
	for path := range c.saved {
		if _, ok := c.used[path]; !ok {
			if _, err := remove.Exec(path); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
