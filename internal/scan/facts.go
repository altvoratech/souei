package scan

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"unicode/utf8"

	"github.com/altvoratech/souei/internal/progress"
	"github.com/altvoratech/souei/internal/project"
)

// facts is what a file says on its own, before anything is resolved against the others.
// It depends only on the path and the content, so it can be saved for the next scan.
type facts struct {
	JS         []string            `json:",omitempty"` // Import specifiers.
	Links      []string            `json:",omitempty"` // Scripts and stylesheets of an HTML file.
	Go         []string            `json:",omitempty"`
	Python     [][2]string         `json:",omitempty"` // Module and symbol.
	Embed      []string            `json:",omitempty"`
	Exports    []string            `json:",omitempty"`
	Signals    []string            `json:",omitempty"`
	Build      []project.BuildEdge `json:",omitempty"`
	Outputs    []string            `json:",omitempty"` // Files that it generates.
	BuildPaths []string            `json:",omitempty"`
	Mentions   []string            `json:",omitempty"`
	Components []string            `json:",omitempty"` // Tags of a template without a written import, in PascalCase.
	Extra      json.RawMessage     `json:",omitempty"` // From the visitor.
}

// Cache keeps the facts of each file between scans. It must be safe for concurrent use.
type Cache interface {
	// Get returns what was saved for this path and content.
	Get(name, digest string) []byte
	Put(name, digest string, data []byte)
}

// content is a file ready to be resolved.
type content struct {
	facts
	link string
	text bool
	err  error
}

// readAll reads the files in order and parses them in parallel.
func readAll(names []string, files map[string]*project.File, readFile func(string) ([]byte, error), status *progress.Progress, v Visitor, cache Cache) ([]content, error) {
	type job struct {
		index int
		b     []byte
	}
	out := make([]content, len(names))
	jobs := make(chan job)
	done := make(chan struct{})
	var workers sync.WaitGroup
	var failed error
	for range min(runtime.GOMAXPROCS(0), max(len(names), 1)) {
		workers.Go(func() {
			parsers := parsers{}
			defer parsers.close()
			for j := range jobs {
				name := names[j.index]
				out[j.index].read(files[name], name, j.b, parsers, v, cache)
				done <- struct{}{}
			}
		})
	}
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		n := 0
		for range done {
			n++
			status.Update("Files", n, len(names))
		}
	}()
	for i, name := range names {
		b, err := readFile(name)
		if err != nil {
			failed = err
			break
		}
		jobs <- job{i, b}
	}
	close(jobs)
	workers.Wait()
	close(done)
	<-finished
	if failed != nil {
		return nil, failed
	}
	for i := range out {
		if out[i].err != nil {
			return nil, fmt.Errorf("%s: %w", names[i], out[i].err)
		}
	}
	return out, nil
}

func (c *content) read(f *project.File, name string, b []byte, p parsers, v Visitor, cache Cache) {
	if f.Digest == "" {
		f.Digest = fmt.Sprintf("%x", sha256.Sum256(b))
	}
	if f.Bytes > project.ParseLimit {
		return
	}
	if f.Role == "link" {
		c.link = string(b)
		return
	}
	if bytes.IndexByte(b, 0) >= 0 || !utf8.Valid(b) {
		return
	}
	c.text = true
	if bytes.Contains(b, []byte("\r\n")) {
		f.LFDigest = fmt.Sprintf("%x", sha256.Sum256(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))))
	}
	f.Lines = bytes.Count(b, []byte{'\n'})
	if len(b) > 0 && b[len(b)-1] != '\n' {
		f.Lines++
	}
	if cache != nil {
		if saved := cache.Get(name, f.Digest); saved != nil && json.Unmarshal(saved, &c.facts) == nil {
			return
		}
		c.facts = facts{}
	}
	if c.err = p.read(&c.facts, name, b, v); c.err != nil {
		return
	}
	c.readReferences(name, f.Role, b)
	if cache != nil {
		var saved []byte
		if saved, c.err = json.Marshal(c.facts); c.err == nil {
			cache.Put(name, f.Digest, saved)
		}
	}
}
