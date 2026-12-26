package history

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/altvoratech/souei/internal/project"
)

// A version is a tree of objects, as in Git. Each file, component or folder is stored
// once and shared by every version that has it, so a scan only adds what changed.

// folder is the stored form of a folder. Its objects point to other objects by ID.
type folder struct {
	Folders map[string]int64 `json:"d,omitempty"`
	Items   map[string]int64 `json:"f,omitempty"`
}

// The two maps of a version, at the top of its tree.
const (
	filesFolder     = "files"
	interfaceFolder = "interface"
)

type treeWriter struct {
	insert, find *sql.Stmt
}

func newTreeWriter(tx *sql.Tx) (*treeWriter, error) {
	insert, err := tx.Prepare("INSERT INTO objects(key, data) VALUES(?, ?) ON CONFLICT(key) DO NOTHING")
	if err != nil {
		return nil, err
	}
	find, err := tx.Prepare("SELECT id FROM objects WHERE key = ?")
	if err != nil {
		return nil, err
	}
	return &treeWriter{insert, find}, nil
}

func (w *treeWriter) put(v any) (int64, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return 0, err
	}
	key := sha256.Sum256(data)
	result, err := w.insert.Exec(key[:], string(data))
	if err != nil {
		return 0, err
	}
	if added, err := result.RowsAffected(); err != nil {
		return 0, err
	} else if added > 0 {
		return result.LastInsertId()
	}
	var id int64
	err = w.find.QueryRow(key[:]).Scan(&id)
	return id, err
}

// putFolder stores the items whose keys start with prefix. Keys must be sorted.
func putFolder[V any](w *treeWriter, items map[string]V, keys []string, prefix string) (int64, error) {
	f := folder{Folders: map[string]int64{}, Items: map[string]int64{}}
	for i := 0; i < len(keys); {
		name, _, nested := strings.Cut(keys[i][len(prefix):], "/")
		if !nested {
			id, err := w.put(items[keys[i]])
			if err != nil {
				return 0, err
			}
			f.Items[name] = id
			i++
			continue
		}
		inside := prefix + name + "/"
		end := i + 1
		for end < len(keys) && strings.HasPrefix(keys[end], inside) {
			end++
		}
		id, err := putFolder(w, items, keys[i:end], inside)
		if err != nil {
			return 0, err
		}
		f.Folders[name] = id
		i = end
	}
	return w.put(f)
}

func (w *treeWriter) version(s Snapshot) (int64, error) {
	root := folder{Folders: map[string]int64{}}
	var err error
	if root.Folders[filesFolder], err = putFolder(w, s.Files, sortedPaths(s.Files), ""); err != nil {
		return 0, err
	}
	if s.Interface != nil {
		if root.Folders[interfaceFolder], err = putFolder(w, s.Interface, sortedPaths(s.Interface), ""); err != nil {
			return 0, err
		}
	}
	return w.put(root)
}

// sortedPaths keeps the content of each folder together: "a/b" comes before "a-b".
func sortedPaths[V any](items map[string]V) []string {
	return slices.SortedFunc(maps.Keys(items), func(a, b string) int {
		return slices.Compare(strings.Split(a, "/"), strings.Split(b, "/"))
	})
}

// treeReader keeps what it decoded, because versions share most of it.
type treeReader struct {
	find     *sql.Stmt
	folders  map[int64]folder
	files    map[int64]Structure
	elements map[int64]project.Element
}

func newTreeReader(tx *sql.Tx) (*treeReader, error) {
	find, err := tx.Prepare("SELECT data FROM objects WHERE id = ?")
	return &treeReader{find, map[int64]folder{}, map[int64]Structure{}, map[int64]project.Element{}}, err
}

func readObject[V any](r *treeReader, known map[int64]V, id int64) (V, error) {
	v, ok := known[id]
	if ok {
		return v, nil
	}
	var data string
	if err := r.find.QueryRow(id).Scan(&data); err != nil {
		return v, fmt.Errorf("damaged history, object %d: %w", id, err)
	}
	if err := json.Unmarshal([]byte(data), &v); err != nil {
		return v, fmt.Errorf("damaged history, object %d: %w", id, err)
	}
	known[id] = v
	return v, nil
}

func readFolder[V any](r *treeReader, into map[string]V, objects map[int64]V, id int64, prefix string) error {
	f, err := readObject(r, r.folders, id)
	if err != nil {
		return err
	}
	for name, child := range f.Folders {
		if err := readFolder(r, into, objects, child, prefix+name+"/"); err != nil {
			return err
		}
	}
	for name, item := range f.Items {
		if into[prefix+name], err = readObject(r, objects, item); err != nil {
			return err
		}
	}
	return nil
}

func (r *treeReader) version(root int64, s *Snapshot) error {
	top, err := readObject(r, r.folders, root)
	if err != nil {
		return err
	}
	s.Files = map[string]Structure{}
	if err := readFolder(r, s.Files, r.files, top.Folders[filesFolder], ""); err != nil {
		return err
	}
	if id, ok := top.Folders[interfaceFolder]; ok {
		s.Interface = project.Interface{}
		return readFolder(r, s.Interface, r.elements, id, "")
	}
	return nil
}

// reachable adds to live every object of the tree at id.
func (r *treeReader) reachable(id int64, live map[int64]bool) error {
	if live[id] {
		return nil
	}
	live[id] = true
	f, err := readObject(r, r.folders, id)
	if err != nil {
		return err
	}
	for _, child := range f.Folders {
		if err := r.reachable(child, live); err != nil {
			return err
		}
	}
	for _, item := range f.Items {
		live[item] = true
	}
	return nil
}
