package scan

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"github.com/altvoratech/souei/internal/project"
)

func git(root string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GIT_NO_LAZY_FETCH=1")
	return cmd
}

// Commit maps a commit. It reads the original blobs, including symlink targets, without a checkout.
// ls-tree keeps paths relative to the selected project even in a subdirectory. A visitor is optional.
func Commit(root, out, id, date string, v Visitor) (*project.Project, error) {
	tree, err := git(root, "ls-tree", "-rlz", id, "--", ".").Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-tree: %w", err)
	}
	files := map[string]*project.File{}
	objects := map[string]string{}
	for row := range bytes.SplitSeq(tree, []byte{0}) {
		header, raw, ok := bytes.Cut(row, []byte{'\t'})
		if !ok {
			continue
		}
		fields := strings.Fields(string(header))
		name := string(raw)
		if len(fields) != 4 || fields[1] != "blob" || Excluded(root, out, name) {
			continue
		}
		size, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil {
			return nil, err
		}
		f := &project.File{Path: name, Bytes: size, Role: role(name)}
		if fields[0] == "120000" {
			f.Role = "link"
		}
		files[name], objects[name] = f, fields[2]
	}

	// One process per tree, one blob in memory at a time.
	cmd := git(root, "cat-file", "--batch=%(objectname)")
	input, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	defer input.Close()
	output, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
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
			return nil, fmt.Errorf("git cat-file: object unavailable for %s", name)
		}
		b, err := readContent(files[name], reader)
		if err != nil {
			return nil, err
		}
		if end, err := reader.ReadByte(); err != nil || end != '\n' {
			return nil, fmt.Errorf("git cat-file: incomplete response for %s", name)
		}
		return b, nil
	}
	p, err := analyze(project.Metadata{Commit: id, GeneratedAt: date}, files, readBlob, nil, v)
	input.Close()
	output.Close()
	waitErr := cmd.Wait()
	if err != nil {
		return nil, err
	}
	if waitErr != nil {
		return nil, fmt.Errorf("git cat-file: %w", waitErr)
	}
	return p, nil
}

// CommitInfo identifies a commit in the log.
type CommitInfo struct{ ID, Date, Subject string }

// RecentCommits lists the last commits of HEAD, oldest first, following first parents.
func RecentCommits(root string, count int) ([]CommitInfo, error) {
	log, err := git(root, "log", "--first-parent", "--no-show-signature", "--format=%H%x09%cI%x09%s", "-n", strconv.Itoa(count), "HEAD").Output()
	if err != nil {
		return nil, fmt.Errorf("git log: %w", err)
	}
	var out []CommitInfo
	for entry := range strings.SplitSeq(strings.TrimSuffix(string(log), "\n"), "\n") {
		id, rest, _ := strings.Cut(entry, "\t")
		date, subject, ok := strings.Cut(rest, "\t")
		if !ok || len(id) < 8 {
			return nil, fmt.Errorf("unexpected record in git log: %q", entry)
		}
		out = append(out, CommitInfo{id, date, subject})
	}
	slices.Reverse(out)
	return out, nil
}
