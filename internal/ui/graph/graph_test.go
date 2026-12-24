package graph_test

import (
	"testing"

	"project-map/internal/ui/css"
	"project-map/internal/ui/graph"
	"project-map/internal/ui/tailwind"
	"project-map/internal/ui/uitest"
)

func TestUIFilters(t *testing.T) {
	g := uitest.SampleGraph(t, "overlay")
	g.Assets["other → /x"] = "external"
	g.CSS = append(g.CSS, css.Parse("x", "body{font-family:Manrope}.theme{--unused:red}")...)
	s, e := g.Subset("/", "hero")
	if e != nil || len(s.Assets) != 1 || len(s.Tokens()) != 1 || len(s.Components) != 1 || len(s.Routes) != 1 {
		t.Fatal(s, e)
	}
	if _, e = g.Subset("/unknown", "hero"); e == nil {
		t.Fatal("invalid route")
	}
}

func TestUITokens(t *testing.T) {
	g := graph.New()
	g.CSS = append(g.CSS, css.Parse("x", "@theme inline { --accent:var(--main); } .dark {--main:black;} body{font-family:Manrope;}")...)
	v, k := tailwind.Variant("sm:hover:bg-[url(https://a)]")
	if len(g.Tokens()) != 3 || v != "sm:hover:" || k != "bg-[url(https://a)]" {
		t.Fatal(g.Tokens(), v, k)
	}
}
