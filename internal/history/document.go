package history

import (
	"encoding/json"

	"github.com/altvoratech/souei/internal/project"
)

// Document is the map together with its history, as embedded in the offline page.
type Document struct {
	Project *project.Project
	History *History
	// Interface is the data of the interface map, or nil.
	Interface any
}

func (d Document) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(d.Project)
	if err != nil {
		return nil, err
	}
	if d.Interface != nil {
		if b, err = attach(b, "interface", d.Interface); err != nil {
			return nil, err
		}
	}
	if d.History == nil {
		return b, nil
	}
	w := d.History.wire()
	if n := len(w.Snapshots); n > 0 && w.Snapshots[n-1].Hash == d.Project.Meta.SnapshotHash {
		// The files of the current version are already in the map.
		w.Snapshots[n-1].Current = true
		w.Snapshots[n-1].Files = shorten(w.Snapshots[n-1].Files, true)
	}
	for i := range w.Snapshots {
		if !w.Snapshots[i].Current {
			w.Snapshots[i].Files = shorten(w.Snapshots[i].Files, false)
		}
	}
	for i := range w.Commits {
		w.Commits[i].Files = shorten(w.Commits[i].Files, false)
	}
	return attach(b, "history", w)
}

// attach adds a field to an encoded object.
func attach(object []byte, name string, v any) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	object = append(object[:len(object)-1], `,"`+name+`":`...)
	return append(append(object, data...), '}'), nil
}

// shorten keeps a prefix of each digest, enough to tell versions apart in the page.
func shorten(files map[string]Structure, digestsOnly bool) map[string]Structure {
	const size = 16
	out := make(map[string]Structure, len(files))
	for name, f := range files {
		if digestsOnly {
			f = Structure{Digest: f.Digest, LFDigest: f.LFDigest}
		}
		f.Digest, f.LFDigest = f.Digest[:min(size, len(f.Digest))], f.LFDigest[:min(size, len(f.LFDigest))]
		out[name] = f
	}
	return out
}
