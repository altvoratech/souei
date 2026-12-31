package preview

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/store"
	"github.com/altvoratech/souei/internal/ui/uitest"
)

func FuzzPreview(f *testing.F) {
	f.Add("</style><script>alert(1)</script>")
	f.Add("linear-gradient(red,blue)")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 4096 {
			t.Skip()
		}
		g := graph.New()
		g.Routes["/"] = []string{"k"}
		g.Components["k"] = &graph.Node{Tag: s, Kind: "element", Style: graph.Map{s: s, "background": s}, Children: []*graph.Node{{Kind: "text", Expression: s}}}
		doc, e := HTML(g, "/", "", "reconstructed", nil, nil)
		if e != nil || strings.Contains(strings.ToLower(doc), "<script") {
			t.Fatal(e)
		}
	})
}

func TestCSSPreviewConditions(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"app/page.tsx": `export default function Page(){return <main className="a"/>}`,
		"app/a.css": `.a{color:red;margin:0}
			main{color:black;padding:1px}
			@media (min-width: 48rem){.a{color:blue}}
			@media (width >= 1024px){.x, .a{color:green}}
			@media (prefers-color-scheme: dark){.a{margin:9px}}
			@media (min-width: 900px){.a{padding:9px}}
			@layer base{.a{gap:2px}}`,
	})
	got := resolvedStyle(g, g.Components["app/page.tsx#Page"].Children[0])
	for k, want := range (graph.Map{"color": "red", "margin": "0", "padding": "1px", "gap": "2px", "md:color": "blue", "lg:color": "green"}) {
		if got[k] != want {
			t.Errorf("%s: %q, want %q", k, got[k], want)
		}
	}
	if len(got) != 6 {
		t.Error(got)
	}
}

func TestUIExpand(t *testing.T) {
	g := uitest.Graph(t, map[string]string{"app/layout.tsx": "export default function L(){return <body>{children}</body>}", "app/page.tsx": `function Card(){return <section className="cover">{children}</section>} export default function Page(){return <Card>{false ? <b>no</b>:<h1>yes</h1>}</Card>}`, "x.css": ":root{--accent:red} .cover{color:var(--accent)}"})
	ns, _, e := expandRoute(g, "/", "")
	b, _ := json.Marshal(ns)
	if e != nil || !strings.Contains(string(b), "yes") || strings.Contains(string(b), "no") || !strings.Contains(string(b), "var(--accent)") || !strings.Contains(string(b), "red") {
		t.Fatal(e, string(b))
	}
}

func TestBlenseExpand(t *testing.T) {
	p := os.Getenv("BLENSE_MANIFEST")
	if p == "" {
		t.Skip()
	}
	g, e := store.Load(p)
	if e != nil {
		t.Fatal(e)
	}
	ns, _, e := expandRoute(g, "/", "")
	b, _ := json.Marshal(ns)
	if e != nil || !strings.Contains(string(b), "78svh") || !strings.Contains(string(b), "tech-hero.png") {
		t.Fatal(e, len(b))
	}
}

func TestUIPreview(t *testing.T) {
	g := uitest.SampleGraph(t, "overlay")
	for _, m := range []string{"wireframe", "reconstructed", "captured"} {
		doc, e := HTML(g, "/", "hero", m, nil, []byte("abc"))
		if e != nil || m != "captured" && strings.Count(doc, "position:absolute") != 3 || m == "captured" && !strings.Contains(doc, "base64,YWJj") {
			t.Fatal(e, doc)
		}
	}
}

func TestPreviewSkipsEarlyReturn(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"app/page.tsx":      `export default function Page({ok}){ if (!ok) return <p>bloqueado</p>; return <main>principal</main> }`,
		"app/only/page.tsx": `export default function Only({a}){ if (a) return <p>primeiro</p>; if (!a) return <b>segundo</b>; }`,
	})
	for route, want := range map[string][2]string{"/": {"principal", "bloqueado"}, "/only": {"primeiro", "segundo"}} {
		nodes, warnings, e := expandRoute(g, route, "")
		b, _ := json.Marshal(nodes)
		if e != nil || !strings.Contains(string(b), want[0]) || strings.Contains(string(b), want[1]) || !strings.Contains(strings.Join(warnings, "\n"), "assumed false") {
			t.Error(route, string(b), warnings, e)
		}
	}
}

func TestVueSlots(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"App.vue": "<script setup>\nimport Card from './Card.vue'\n</script>\n<template><Card title=\"Olá\"><b>oi</b><template v-if=\"x\" #top>alto</template></Card>" +
			"<p v-if=\"a\">sim</p><p v-else>nunca</p></template>",
		"Empty.vue": "<script setup>\nimport Card from './Card.vue'\n</script>\n<template><Card/></template>",
		"Card.vue":  "<template><section><header>{{ title }}<slot name=\"top\"/></header><slot>vazio</slot></section></template>",
	})
	for query, want := range map[string]string{
		"App.vue#App":     "section(header(Olá alto) b(oi)) p(sim)",
		"Empty.vue#Empty": "section(header() vazio)",
	} {
		ns, _, e := expandRoute(g, query, "")
		if e != nil {
			t.Fatal(e)
		}
		if got := outline(ns); got != want {
			t.Errorf("%s: %s, want %s", query, got, want)
		}
	}
}

func outline(list []*element) string {
	var out []string
	for _, n := range list {
		if n.Tag == "" {
			out = append(out, n.Text)
		} else {
			out = append(out, n.Tag+"("+outline(n.Children)+")")
		}
	}
	return strings.Join(out, " ")
}

func TestSlotOnComponentTag(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"App.vue":   "<script setup>\nimport Table from './Table.vue'\n</script>\n<template><Table #row=\"{ row }\"><em>x</em></Table><Table v-slot:row><b>y</b></Table><Table v-slot=\"{ z }\"><u>z</u></Table></template>",
		"Table.vue": "<template><ul><slot name=\"row\">none</slot></ul><slot/></template>",
	})
	ns, _, e := expandRoute(g, "App.vue#App", "")
	if e != nil {
		t.Fatal(e)
	}
	if got, want := outline(ns), "ul(em(x)) ul(b(y)) ul(none) u(z)"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestScopedStyles(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"A.vue": "<template><p class=\"title\"/></template>\n<style scoped>\n.title { color: red }\n</style>\n<style>\n.title { margin: 1px }\n</style>",
		"B.vue": "<template><p class=\"title\"/></template>",
	})
	for key, want := range map[string][2]string{"A.vue#A": {"red", "1px"}, "B.vue#B": {"", "1px"}} {
		style := resolvedStyle(g, g.Components[key].Children[0])
		if got := [2]string{style["color"], style["margin"]}; got != want {
			t.Errorf("%s: got %q, want %q", key, got, want)
		}
	}
}
