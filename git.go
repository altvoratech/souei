package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

func git(root string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GIT_NO_LAZY_FETCH=1")
	return cmd
}

// Keep commits separate: importing older trees must not evict scans or notes.
func (h *history) importCommits(root, out string, count int, status *progress) error {
	log, err := git(root, "log", "--first-parent", "--no-show-signature", "--format=%H%x09%cI%x09%s", "-n", strconv.Itoa(count), "HEAD").Output()
	if err != nil {
		return fmt.Errorf("git log: %w", err)
	}
	entries := strings.Split(strings.TrimSuffix(string(log), "\n"), "\n")
	slices.Reverse(entries)
	cached := map[string]snapshot{}
	for _, s := range h.Commits {
		// Early v1 maps included agent or cache directories. Reimport those trees.
		if containsExcludedFiles(root, out, s) {
			continue
		}
		cached[s.Commit] = s
	}
	commits := make([]snapshot, 0, len(entries))
	for i, entry := range entries {
		id, rest, _ := strings.Cut(entry, "\t")
		date, subject, ok := strings.Cut(rest, "\t")
		if !ok || len(id) < 8 {
			return fmt.Errorf("registro inesperado em git log: %q", entry)
		}
		status.update("Git · "+id[:8], i+1, len(entries))
		s, ok := cached[id]
		if !ok || s.ContentHash == "" || s.Analyzer != analyzerVersion {
			s, err = scanCommit(root, out, id, date)
			if err != nil {
				return fmt.Errorf("commit %s: %w", id[:8], err)
			}
		}
		s.Subject = subject
		commits = append(commits, s)
	}
	h.Commits = commits
	return nil
}

func containsExcludedFiles(root, out string, s snapshot) bool {
	for name := range s.Files {
		if excluded(root, out, name) {
			return true
		}
	}
	return false
}

// Read the original blobs, including symlink targets, without a checkout.
// ls-tree keeps paths relative to the selected project even in a subdirectory.
func scanCommit(root, out, id, date string) (snapshot, error) {
	tree, err := git(root, "ls-tree", "-rlz", id, "--", ".").Output()
	if err != nil {
		return snapshot{}, fmt.Errorf("git ls-tree: %w", err)
	}
	files := map[string]*file{}
	objects := map[string]string{}
	for row := range bytes.SplitSeq(tree, []byte{0}) {
		header, raw, ok := bytes.Cut(row, []byte{'\t'})
		if !ok {
			continue
		}
		fields := strings.Fields(string(header))
		name := string(raw)
		if len(fields) != 4 || fields[1] != "blob" || excluded(root, out, name) {
			continue
		}
		size, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil {
			return snapshot{}, err
		}
		f := &file{Path: name, Bytes: size, Role: role(name)}
		if fields[0] == "120000" {
			f.Role = "link"
		}
		files[name], objects[name] = f, fields[2]
	}

	// One process per tree, one blob in memory at a time.
	cmd := git(root, "cat-file", "--batch=%(objectname)")
	input, err := cmd.StdinPipe()
	if err != nil {
		return snapshot{}, err
	}
	defer input.Close()
	output, err := cmd.StdoutPipe()
	if err != nil {
		return snapshot{}, err
	}
	if err := cmd.Start(); err != nil {
		return snapshot{}, err
	}
	reader := bufio.NewReader(output)
	readBlob := func(name string) ([]byte, error) {
		oid := objects[name]
		if _, err := io.WriteString(input, oid+"\n"); err != nil {
			return nil, err
		}
		header, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		if header != oid+"\n" {
			return nil, fmt.Errorf("git cat-file: objeto indisponível para %s", name)
		}
		b, err := readContent(files[name], reader)
		if err != nil {
			return nil, err
		}
		if end, err := reader.ReadByte(); err != nil || end != '\n' {
			return nil, fmt.Errorf("git cat-file: resposta incompleta para %s", name)
		}
		return b, nil
	}
	p, err := analyze(metadata{Commit: id, GeneratedAt: date}, files, readBlob, nil)
	input.Close()
	output.Close()
	waitErr := cmd.Wait()
	if err != nil {
		return snapshot{}, err
	}
	if waitErr != nil {
		return snapshot{}, fmt.Errorf("git cat-file: %w", waitErr)
	}
	return p.structure()
}
