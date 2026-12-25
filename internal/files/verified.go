package files

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ReadVerified reads a file inside root only if it still has the recorded SHA-256.
func ReadVerified(root, name, digest string, limit int64) ([]byte, error) {
	if digest == "" || !filepath.IsLocal(name) {
		return nil, fmt.Errorf("source invalid or without hash: %s; run ui scan", name)
	}
	r, e := os.OpenRoot(root)
	if e != nil {
		return nil, e
	}
	defer r.Close()
	f, e := r.Open(name)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Size() > limit {
		return nil, fmt.Errorf("asset invalid or too large: %s", name)
	}
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil {
		return nil, e
	}
	if int64(len(b)) > limit || fmt.Sprintf("%x", sha256.Sum256(b)) != digest {
		return nil, fmt.Errorf("source changed: %s; run ui scan", name)
	}
	return b, nil
}
