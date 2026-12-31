package contract

import (
	"reflect"
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/uitest"
)

func TestUICompare(t *testing.T) {
	a, _ := Of(uitest.SampleGraph(t, "overlay"), "/", "hero")
	b, _ := Of(uitest.SampleGraph(t, "split"), "/", "hero")
	for _, d := range Compare(a, b) {
		if d.Key == "hero.1.composition" && d.Severity == "CRITICAL" && d.Observed == "two-column" {
			return
		}
	}
	t.Fatal(a, b)
}

func TestUIContract(t *testing.T) {
	g := uitest.SampleGraph(t, "overlay")
	a, e := Of(g, "/", "hero")
	if e != nil {
		t.Fatal(e)
	}
	g.Components["app/page.tsx#Page"].Walk(func(n *graph.Node) {
		if n.Kind == "text" {
			n.Expression = "new title"
		}
		if n.Tag == "img" {
			n.Props["src"] = "/new.png"
		}
	})
	b, e := Of(g, "/", "hero")
	if e != nil || !reflect.DeepEqual(a, b) || a.Required["hero.1.composition"] != "layered" || a.Required["hero.1.height"] != "78svh" {
		t.Fatal(b, e)
	}
}

func TestUIRegression(t *testing.T) {
	for _, s := range []string{"font-bold", "h-[20px]", "sm:px-4", "bg-[linear-gradient(red,blue)]"} {
		g := uitest.SampleGraph(t, "overlay")
		a, _ := Of(g, "/", "hero")
		n := g.Components["app/page.tsx#Page"].Children[0]
		n.Props["className"] += " " + s
		c, _ := Of(g, "/", "hero")
		if len(Compare(a, c)) == 0 {
			t.Fatal(s)
		}
	}
	g := uitest.SampleGraph(t, "overlay")
	if !strings.HasPrefix(g.Assets["app/page.tsx → /cover.png"], "missing:") {
		t.Fatal(g.Assets)
	}
}

func TestUIRecursive(t *testing.T) {
	g := uitest.Graph(t, map[string]string{"app/page.tsx": "export default function Page(){return <main className={theme}><Page/></main>}"})
	if !reflect.DeepEqual(g.Select("/"), []string{"app/page.tsx#Page"}) {
		t.Fatal(g.Routes)
	}
	c, e := Of(g, "/", "")
	if e != nil || len(c.Unresolved) != 1 {
		t.Fatal(e, c)
	}
}

// A Vue element can have fixed and computed classes: only the fixed ones are required.
func TestVueClasses(t *testing.T) {
	g := uitest.Graph(t, map[string]string{"A.vue": `<template><nav class="flex" :class="c"/></template>`})
	c, e := Of(g, "A.vue#A", "")
	if e != nil || len(c.Unresolved) != 1 || !strings.HasSuffix(c.Unresolved[0], ".:class") {
		t.Fatalf("%+v %v", c, e)
	}
	for k, v := range c.Required {
		if strings.HasSuffix(k, ".className") && v == "flex" {
			return
		}
	}
	t.Fatal(c.Required)
}
