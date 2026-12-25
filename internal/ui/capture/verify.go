package capture

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	"github.com/altvoratech/souei/internal/diag"
)

// Verify compares a preview with a captured reference, or with address, in Chromium.
func Verify(original, address, file, views string) ([]diag.Difference, error) {
	tmp, e := os.MkdirTemp("", "souei-verify-*")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(tmp)
	if address != "" {
		if original != "" {
			return nil, fmt.Errorf("choose --reference or --url")
		}
		original = filepath.Join(tmp, "reference")
		if e = Capture(address, views, original); e != nil {
			return nil, e
		}
	}
	if original == "" {
		return nil, fmt.Errorf("--reference or --url is required")
	}
	doc, e := os.ReadFile(file)
	if e != nil {
		return nil, e
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src data:; font-src data:; style-src 'unsafe-inline'; script-src 'none'; base-uri 'none'; form-action 'none'")
		w.Write(doc)
	}))
	defer server.Close()
	if e = Capture(server.URL, views, tmp); e != nil {
		return nil, e
	}
	d, e := Diff(original, tmp, views)
	if e != nil {
		return nil, e
	}
	for i, x := range d {
		if strings.Contains(x.Key, ".style.") && (strings.Contains(x.Key, ".font") || strings.HasSuffix(x.Key, "lineHeight") || strings.HasSuffix(x.Key, "letterSpacing")) {
			d[i].Key = strings.Replace(x.Key, ".style.", ".typography.", 1)
		}
	}
	return d, nil
}
