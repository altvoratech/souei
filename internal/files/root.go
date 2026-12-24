package files

import (
	"os"
	"path/filepath"
)

// ProjectRoot returns the nearest ancestor holding .git (a file in worktrees and
// submodules), or the directory itself outside Git. Paths that are not existing
// directories are returned unchanged so a typo never selects the enclosing project.
func ProjectRoot(name string) (string, error) {
	dir, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return dir, nil
	}
	for root := dir; ; root = filepath.Dir(root) {
		if _, err := os.Stat(filepath.Join(root, ".git")); err == nil {
			return root, nil
		}
		if root == filepath.Dir(root) {
			return dir, nil
		}
	}
}

// ReportsDir is where a project keeps its maps unless --out says otherwise.
func ReportsDir(root string) string { return filepath.Join(root, "project-map", "out") }
