package capture

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUIBrowser(t *testing.T) {
	if os.Getenv("UI_BROWSER") == "" {
		t.Skip("UI_BROWSER=1")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<main style='width:240px;color:red'>Test</main>")
	}))
	defer server.Close()
	var prev []byte
	for range 2 {
		dir := t.TempDir()
		if e := Capture(server.URL, "390x844", dir); e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(dir, "390x844.json"))
		var s Snapshot
		if e != nil || json.Unmarshal(b, &s) != nil || len(s.DOM) != 1 || s.DOM[0].Rect[2] != 240 || s.DOM[0].Style["color"] != "rgb(255, 0, 0)" || len(s.PNG) == 0 || prev != nil && !bytes.Equal(prev, b) {
			t.Fatal(e, s.DOM, len(s.PNG))
		}
		prev = b
	}
}
