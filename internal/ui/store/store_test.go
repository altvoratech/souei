package store

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/altvoratech/souei/internal/testkit"
	"github.com/altvoratech/souei/internal/ui/extract"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/uitest"
	"github.com/altvoratech/souei/internal/web"
)

func FuzzManifest(f *testing.F) {
	f.Add([]byte(`{"Version":1,"Routes":{},"Components":{"x":null}}`))
	f.Add([]byte(`{"Components":{"X":{"Tag":"div","Children":[null]}}}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 8192 {
			t.Skip()
		}
		var g graph.Graph
		if json.Unmarshal(b, &g) == nil {
			g.Validate()
		}
	})
}

func TestUIReport(t *testing.T) {
	root, out := testkit.Dir(t, uitest.Sample(t, "overlay")), t.TempDir()
	var first []byte
	for range 2 {
		_, g, e := extract.Run(root, out, nil, nil)
		if e != nil {
			t.Fatal(e)
		}
		if e = Save(g, out); e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(out, "ui/index.json"))
		if e != nil || !bytes.Contains(b, []byte(`"Version":3`)) || first != nil && !bytes.Equal(first, b) {
			t.Fatal(e)
		}
		first = b
	}
}

func TestUIStoreRoundTrip(t *testing.T) {
	root, out := uitest.Project(t)
	_, g, e := extract.Run(root, out, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	if e = Save(g, out); e != nil {
		t.Fatal(e)
	}
	got, e := Load(IndexPath(out))
	if e != nil {
		t.Fatal(e)
	}
	if len(g.Components) != 4 || !reflect.DeepEqual(g.Components, got.Components) || !reflect.DeepEqual(g.Routes, got.Routes) || !reflect.DeepEqual(g.CSS, got.CSS) || !reflect.DeepEqual(g.Assets, got.Assets) || !reflect.DeepEqual(g.Sources, got.Sources) || !reflect.DeepEqual(g.Warnings, got.Warnings) {
		t.Fatal("o mapa salvo difere do original")
	}
	if web.Fingerprint(g) != web.Fingerprint(got) {
		t.Fatal("fingerprint changed after saving")
	}
}

func TestInvalidUI(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "map.json")
	if e := os.WriteFile(file, []byte("{"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := Load(file); e == nil {
		t.Fatal("invalid JSON")
	}
	for _, change := range []func(*graph.Node){func(n *graph.Node) { n.Children[0] = nil }, func(n *graph.Node) { n.Children[0].Parent = "wrong" }} {
		g := uitest.SampleGraph(t, "overlay")
		change(g.Components["app/page.tsx#Page"])
		if g.Validate().Result(false) == nil {
			t.Fatal("accepted an invalid tree")
		}
	}
	for _, change := range []func(*graph.Node){func(n *graph.Node) { n.Children[0].ID = n.ID }, func(n *graph.Node) { n.Target = "missing" }, func(n *graph.Node) { n.Source.Line = 0 }} {
		g := uitest.SampleGraph(t, "overlay")
		change(g.Components["app/page.tsx#Page"])
		if e := Save(g, dir); e != nil {
			t.Fatal(e)
		}
		if _, e := Load(IndexPath(dir)); e == nil {
			t.Fatal("accepted an invalid map")
		}
	}
	g := uitest.SampleGraph(t, "overlay")
	d := g.Validate()
	if d.Result(false) != nil || d.Result(true) == nil {
		t.Fatal(d)
	}
}
