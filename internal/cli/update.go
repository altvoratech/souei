package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/history"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/skills"
)

// update brings what a former version saved to this one. The npm launcher updates the
// package before calling it with --no-install.
func (o *coreOptions) update() error {
	if !o.noInstall {
		fmt.Println("The program was not updated, because it was not installed by a package manager.\nSee https://github.com/altvoratech/souei#build-from-source")
	}
	if err := adoptReports(o.dir, o.dest); err != nil {
		return err
	}
	if _, err := os.Stat(o.jsonPath); errors.Is(err, fs.ErrNotExist) {
		if _, err := os.Stat(o.historyPath); errors.Is(err, fs.ErrNotExist) {
			fmt.Printf("There is no map of %s yet. Create it with: souei scan .\n", o.dir)
			return nil
		}
	}
	a := o.analysis()
	a.mapOnly = true
	if err := a.run(nil); err != nil {
		return err
	}
	h, err := history.Load(o.historyPath)
	if err != nil {
		return err
	}
	if err := writePage(o.htmlPath(), a.project, a.graph, h); err != nil {
		return err
	}
	fmt.Printf("Reports updated by Souei %s: %s\n", Version, o.htmlPath())
	if former := files.FormerReportsDir(o.dir); o.dest == files.ReportsDir(o.dir) && files.HoldsFormerReports(former) {
		fmt.Printf("\n%s was left as it is, because souei/out already existed. Delete it if you do not need it.\n", former)
	}
	showFormerNames(o.dir, a.project)
	showOldSkills(o.dir)
	return nil
}

// adoptReports converts the reports of a former version, if there are any.
func adoptReports(root, dest string) error {
	if !files.NeedsConversion(root, dest) {
		return nil
	}
	if err := errors.Join(files.PrepareReports(root, dest), history.Convert(filepath.Join(dest, files.HistoryFile))); err != nil {
		return fmt.Errorf("could not convert the reports of a former version: %w", err)
	}
	// Queries print data on the standard output.
	fmt.Fprintf(os.Stderr, "souei: converted the reports of a former version, now in %s\n", dest)
	return nil
}

// A folder of the project or an import path may have the same name, so a bare
// "project-map" does not count.
var formerNames = regexp.MustCompile(`(^|[^\w-])project-map(/out\b|/(\*|["'\s,)]|$)|(-ui|-validation|-comparison)?\.(html|json)\b)`)

const maxFormerNames = 20

// showFormerNames lists the lines that still use the names of versions up to 0.1.1.
// These files belong to the user, so nothing here changes them.
func showFormerNames(root string, p *project.Project) {
	var found []string
	for _, name := range slices.Sorted(maps.Keys(p.Files)) {
		if p.Files[name].Bytes > 1<<20 {
			continue
		}
		text, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil || !bytes.Contains(text, []byte("project-map")) || bytes.IndexByte(text, 0) >= 0 {
			continue
		}
		for i, line := range strings.Split(string(text), "\n") {
			line = strings.TrimSpace(line)
			if formerNames.MatchString(line) {
				found = append(found, fmt.Sprintf("  %s:%d  %s", name, i+1, shorten(line, 100)))
			}
		}
	}
	if len(found) == 0 {
		return
	}
	fmt.Println("\nThese lines use the former names. Souei does not change your files, so review them:")
	for _, line := range found[:min(len(found), maxFormerNames)] {
		fmt.Println(line)
	}
	if more := len(found) - maxFormerNames; more > 0 {
		fmt.Printf("  and %d more\n", more)
	}
	fmt.Println("The folder is now souei/out/, with souei.html, souei.json and souei.db.")
}

func shorten(line string, limit int) string {
	if r := []rune(line); len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return line
}

// showOldSkills lists copies of the skill from another version. A link into the package
// already follows the installed one.
func showOldSkills(root string) {
	dirs, err := fs.Glob(os.DirFS(root), ".*/skills/souei")
	if err != nil {
		return
	}
	var old []string
	for _, dir := range dirs {
		full := filepath.Join(root, filepath.FromSlash(dir))
		if info, err := os.Lstat(full); err != nil || !info.IsDir() {
			continue
		}
		text, err := os.ReadFile(filepath.Join(full, "SKILL.md"))
		if err == nil && strings.ReplaceAll(string(text), "\r\n", "\n") != strings.ReplaceAll(skills.Souei, "\r\n", "\n") {
			old = append(old, "  "+dir)
		}
	}
	if len(old) > 0 {
		fmt.Printf("\nThese copies of the skill for agents are from another version:\n%s\nUpdate them with: npx skills update souei\n", strings.Join(old, "\n"))
	}
}
