// Package database opens SQLite files without requiring SQLite in the system.
package database

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite" // Registers the driver.
)

// Create opens the file for writing and applies the schema, creating what is missing.
// Transactions take the write lock when they begin, so two scans never interleave.
func Create(name, schema string, version int) (*sql.DB, error) {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err == nil {
		if err := file.Close(); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	db, err := open(name, "_txlock=immediate&_pragma=busy_timeout(10000)&_pragma=foreign_keys(1)", version)
	if err != nil {
		return nil, err
	}
	// auto_vacuum only takes effect before the first table.
	for _, statement := range []string{"PRAGMA auto_vacuum=INCREMENTAL", schema, fmt.Sprintf("PRAGMA user_version=%d", version)} {
		if _, err := db.Exec(statement); err != nil {
			return nil, errors.Join(fmt.Errorf("%s: %w", name, err), db.Close())
		}
	}
	return db, nil
}

// Read opens an existing file without changing it. The error of a missing file
// satisfies os.ErrNotExist.
func Read(name string, version int) (*sql.DB, error) {
	return open(name, "mode=ro&_pragma=busy_timeout(10000)", version)
}

func open(name, options string, version int) (*sql.DB, error) {
	// A link could lead to the database of another project.
	info, err := os.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: expected a regular file", name)
	}
	abs, err := filepath.Abs(name)
	if err != nil {
		return nil, err
	}
	abs = filepath.ToSlash(abs)
	if !strings.HasPrefix(abs, "/") {
		abs = "/" + abs // Windows drive
	}
	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: abs, RawQuery: options}).String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	var saved int
	if err := db.QueryRow("PRAGMA user_version").Scan(&saved); err != nil {
		return nil, errors.Join(fmt.Errorf("%s: %w", name, err), db.Close())
	}
	if saved > version {
		return nil, errors.Join(fmt.Errorf("%s was saved by a newer version of Souei. Update it", name), db.Close())
	}
	return db, nil
}

// Compact returns free pages to the system once they exceed a quarter of the file.
// Call it outside of a transaction, after deleting rows.
func Compact(db *sql.DB) error {
	var pages, free int
	if err := db.QueryRow("SELECT page_count, freelist_count FROM pragma_page_count, pragma_freelist_count").Scan(&pages, &free); err != nil {
		return err
	}
	if free*4 <= pages {
		return nil
	}
	_, err := db.Exec("PRAGMA incremental_vacuum")
	return err
}
