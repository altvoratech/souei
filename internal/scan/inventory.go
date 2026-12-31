package scan

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/altvoratech/souei/internal/set"
)

func ignoredDir(name string) bool {
	switch name {
	case ".git", ".agents", ".claude", "node_modules", ".venv", "__pycache__", ".turbo", ".next", ".astro", ".nuxt", ".output", ".wrangler":
		return true
	}
	return false
}

func ignoredPath(name string) bool {
	for part := range strings.SplitSeq(name, "/") {
		if ignoredDir(part) {
			return true
		}
	}
	return false
}

// Git includes edits and untracked work, respects project-specific ignores and
// avoids traversing the working copies under node_modules.
func inventory(root string) ([]string, error) {
	if _, err := os.Stat(filepath.Join(root, ".git")); err == nil {
		b, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
		if err != nil {
			return nil, fmt.Errorf("git ls-files: %w", err)
		}
		return set.Sorted(strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")), nil
	}
	var names []string
	err := fs.WalkDir(os.DirFS(root), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if ignoredDir(d.Name()) {
				return fs.SkipDir
			}
			switch d.Name() {
			case "dist", "build", "out", "target", "coverage":
				return fs.SkipDir
			}
		} else {
			names = append(names, name)
		}
		return nil
	})
	return names, err
}

// Excluded tells the files that never enter a map: caches, secrets and our own reports.
func Excluded(root, out, name string) bool {
	return name == "" || ignoredPath(name) ||
		strings.HasPrefix(name, "souei/out/") || strings.HasPrefix(name, "project-map/out/") ||
		(out != "" && strings.HasPrefix(filepath.Join(root, name), out+string(filepath.Separator))) ||
		strings.HasPrefix(name, "sessions/") || strings.HasPrefix(path.Base(name), ".env")
}
