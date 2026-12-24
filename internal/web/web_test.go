package web

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportHTML(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "map.html")
	tpl := []byte("<script>{{MAP_DATA}}</script>")
	data := "</script><script>alert(1)</script>"
	if e := Render(dest, tpl, data, ""); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(dest)
	if e != nil || strings.Count(string(b), "</script>") != 1 {
		t.Fatal(e, string(b))
	}
	r, w, e := os.Pipe()
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	old := os.Stdout
	os.Stdout = w
	e = Render("", tpl, data, "")
	os.Stdout = old
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil || e != nil || string(b) != string(out) {
		t.Fatal(e, err)
	}
	if Render(dest, nil, data, "") == nil {
		t.Fatal("template")
	}
}
