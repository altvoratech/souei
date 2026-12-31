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

func TestUIDiff(t *testing.T) {
	const css = `:root { --color: #0f766e; }`
	shop := func(t *testing.T, style, gap string) Contract {
		t.Helper()
		g := uitest.Graph(t, map[string]string{
			"app/page.tsx": `import "./globals.css"; import { Card } from "../ui/card";
				export default function Page() { return <main><h1>Shop</h1><Card/><Card/></main> }`,
			"app/globals.css": style,
			"ui/card.tsx":     `export function Card() { return <div className="flex ` + gap + `"><b>Offer</b><i>10</i></div> }`,
		})
		c, err := Of(g, "/", "")
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	ref := shop(t, css, "gap-4")
	for _, tc := range []struct {
		name, style, gap, suffix, expected, observed string
	}{
		{"identical", css, "gap-4", "", "", ""},
		{"moved rule", "\n" + css, "gap-4", "", "", ""},
		{"changed token", "\n:root { --color: #ff0000; }", "gap-4", ".--color", "#0f766e", "#ff0000"},
		{"inside shared Card", css, "gap-8", ".gap", "utility:gap-4", "utility:gap-8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := Compare(ref, shop(t, tc.style, tc.gap))
			if tc.suffix == "" {
				if len(d) != 0 {
					t.Fatal(d)
				}
				return
			}
			if len(d) != 1 || !strings.HasSuffix(d[0].Key, tc.suffix) || d[0].Expected != tc.expected || d[0].Observed != tc.observed || d[0].Severity != "HIGH" {
				t.Fatal(d)
			}
		})
	}
}

func TestUIClassAndUtilityChange(t *testing.T) {
	page := func(classes string) Contract {
		g := uitest.Graph(t, map[string]string{"app/page.tsx": `export default function Page() { return <main className="` + classes + `"/> }`})
		c, err := Of(g, "/", "")
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	d := Compare(page("compact gap-4"), page("wide gap-8"))
	if len(d) != 2 || !strings.HasSuffix(d[0].Key, ".className") || !strings.HasSuffix(d[1].Key, ".gap") {
		t.Fatal("a style change must not hide a custom class change:", d)
	}
}

func TestUIRegionFollowsInstances(t *testing.T) {
	page := func(class string) *graph.Graph {
		return uitest.Graph(t, map[string]string{
			"app/page.tsx": `import { Card } from "../ui/card";
				export default function Page() { return <><nav/><main><Card><i className="slot"/></Card></main></> }`,
			"ui/card.tsx": `import { Body } from "./body";
				export function Card({children}) { return <Body>{children}</Body> }`,
			"ui/body.tsx": `export function Body({children}) { return <div className="` + class + `">{children}</div> }`,
		})
	}
	a, b := page("compact"), page("wide")
	for _, region := range []string{"main", "nav"} {
		x, e := Of(a, "/", region)
		if e != nil {
			t.Fatal(e)
		}
		y, e := Of(b, "/", region)
		if e != nil {
			t.Fatal(e)
		}
		d := Compare(x, y)
		if region == "nav" {
			if len(d) != 0 {
				t.Fatal("outside the selected region:", d)
			}
		} else if len(d) != 1 || d[0].Expected != "compact" || d[0].Observed != "wide" {
			t.Fatal("nested component:", d)
		}
	}
}

func TestUINoRegions(t *testing.T) {
	g := uitest.Graph(t, map[string]string{"app/page.tsx": `export default function Page() { return <div className="p-4"/> }`})
	if _, err := Of(g, "/", ""); err == nil || err.Error() != "no regions to check" {
		t.Fatal("a page without regions cannot pass a comparison:", err)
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
