package files

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Names inside a reports folder.
const (
	MapFile        = "souei.json"
	MapPage        = "souei.html"
	HistoryFile    = "souei.db"
	CacheFile      = "cache.db"
	InterfacePage  = "souei-ui.html"
	ValidationPage = "souei-validation.html"
	ComparisonPage = "souei-comparison.html"

	// FormerHistoryFile held the whole history up to 0.1.1.
	FormerHistoryFile = "history.json"
)

const (
	ignoreRules = "/.gitignore\n/souei.html\n/souei.json\n/souei.db*\n/cache.db*\n/ui/\n/souei-*.html\n"

	// Versions up to 0.1.1 used the former name of the project.
	formerName        = "project-map"
	formerIgnoreRules = "/.gitignore\n/project-map.html\n/project-map.json\n/history.json\n/ui/\n/project-map-*.html\n"
)

// ReportsDir is where a project keeps its maps unless --out says otherwise.
func ReportsDir(root string) string { return filepath.Join(root, "souei", "out") }

// FormerReportsDir is where versions up to 0.1.1 kept them.
func FormerReportsDir(root string) string { return filepath.Join(root, formerName, "out") }

// PrepareReports creates dest and keeps it out of Git when it is inside root.
// Reports of a former version are renamed, so that the history continues.
func PrepareReports(root, dest string) error {
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if dest, err = filepath.Abs(dest); err != nil {
		return err
	}
	if dest == ReportsDir(root) {
		if err := adoptFormerDir(root, dest); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(dest, 0755); err != nil {
		return err
	}
	// The page of the interface became part of the main one.
	if err := os.Remove(filepath.Join(dest, formerName+"-ui.html")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, name := range []string{MapFile, MapPage, ValidationPage, ComparisonPage} {
		former := filepath.Join(dest, formerName+strings.TrimPrefix(name, "souei"))
		if err := renameIfFree(former, filepath.Join(dest, name)); err != nil {
			return err
		}
	}
	if !strings.HasPrefix(dest, root+string(filepath.Separator)) {
		return nil
	}
	return ignoreReports(filepath.Join(dest, ".gitignore"))
}

// NeedsConversion says whether the reports of root are still those of a former version.
func NeedsConversion(root, dest string) bool {
	if dest == ReportsDir(root) && !exists(dest) {
		return HoldsFormerReports(FormerReportsDir(root))
	}
	return exists(filepath.Join(dest, formerName+".json")) && !exists(filepath.Join(dest, MapFile)) ||
		exists(filepath.Join(dest, FormerHistoryFile)) && !exists(filepath.Join(dest, HistoryFile))
}

// HoldsFormerReports says whether dir has reports, and not only something with its name.
func HoldsFormerReports(dir string) bool {
	for _, name := range []string{FormerHistoryFile, formerName + ".json", "ui/index.json"} {
		if exists(filepath.Join(dir, name)) {
			return true
		}
	}
	return false
}

func exists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

// adoptFormerDir moves the whole former folder, unless it holds no reports.
func adoptFormerDir(root, dest string) error {
	former := FormerReportsDir(root)
	if !HoldsFormerReports(former) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	if err := renameIfFree(former, dest); err != nil {
		return err
	}
	os.Remove(filepath.Dir(former)) // Only when nothing else is in it.
	return nil
}

func renameIfFree(from, to string) error {
	if _, err := os.Lstat(to); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(from, to); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// ignoreReports hides only our own files and keeps rules written by someone else.
func ignoreReports(name string) error {
	rules := ignoreRules
	b, err := os.ReadFile(name)
	if err == nil {
		saved := string(b)
		if !strings.Contains(saved, "/"+formerName) {
			return nil
		}
		// The first versions wrote only the beginning of the list.
		if !strings.HasPrefix(formerIgnoreRules, saved) {
			rules = strings.ReplaceAll(saved, "/"+formerName, "/souei")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.WriteFile(name, []byte(rules), 0644)
}
