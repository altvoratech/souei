// Package web renders maps into self-contained HTML pages.
package web

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/altvoratech/souei/internal/diag"
	"github.com/altvoratech/souei/internal/files"
)

// Pages are complete offline documents. The only contract with Go is the JSON
// that replaces {{MAP_DATA}}.
//
//go:embed viewer.html
var Viewer []byte

//go:embed interface.html
var Interface []byte

// Fingerprint identifies the content of a map.
func Fingerprint(v any) string {
	b, _ := json.Marshal(v)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// StampDocument marks a document with the map it came from.
func StampDocument(doc, hash string) string { return "<!-- project-map:" + hash + " -->\n" + doc }

// Render writes page with data embedded, stamped with the hash of its source
// map. An empty dest prints it.
func Render(dest string, page []byte, data any, hash string) error {
	before, after, ok := bytes.Cut(page, []byte("{{MAP_DATA}}"))
	if !ok {
		return fmt.Errorf("template sem marcador")
	}
	b, e := json.Marshal(data)
	if e != nil {
		return e
	}
	return files.Stream(dest, io.MultiReader(bytes.NewReader([]byte(StampDocument("", hash))), bytes.NewReader(before), bytes.NewReader(b), bytes.NewReader(after)))
}

// Outdated reports the existing pages that were not generated from hash.
func Outdated(names []string, hash string) (diag.List, error) {
	var d diag.List
	for _, name := range names {
		f, e := os.Open(name)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return nil, e
		}
		buf := make([]byte, 128)
		n, _ := f.Read(buf)
		f.Close()
		if !bytes.Contains(buf[:n], []byte("project-map:"+hash)) {
			d.Add("WARNING", name, "STALE: exportação desatualizada")
		}
	}
	return d, nil
}
