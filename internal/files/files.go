// Package files reads and writes reports and finds where they belong.
package files

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Stream copies src to dest atomically, creating its directory. An empty dest prints it.
func Stream(dest string, src io.Reader) error {
	if dest == "" {
		_, e := io.Copy(os.Stdout, src)
		return e
	}
	dir := filepath.Dir(dest)
	if e := os.MkdirAll(dir, 0755); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".export-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = io.Copy(f, src)
	if e = errors.Join(e, f.Close()); e != nil {
		return e
	}
	return os.Rename(f.Name(), dest)
}

// ReadJSON decodes a JSON file into v.
func ReadJSON(name string, v any) error {
	b, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// Write replaces a file atomically. Its directory must exist.
func Write(name string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(name), ".map-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), name)
}

// EmitJSON writes v as indented JSON to dest. An empty dest prints it.
func EmitJSON(dest string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	if dest == "" {
		_, e = fmt.Println(string(b))
		return e
	}
	return Write(dest, append(b, '\n'))
}
