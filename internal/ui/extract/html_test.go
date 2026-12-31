package extract_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/uitest"
)

func texts(n *graph.Node) []string {
	var out []string
	n.Walk(func(c *graph.Node) {
		if c.Kind == "text" {
			out = append(out, c.Expression)
		}
	})
	return out
}

// A map with errors cannot be saved and read again.
func valid(t *testing.T, g *graph.Graph) {
	t.Helper()
	for _, d := range g.Validate() {
		if d.Level == "ERROR" {
			t.Fatal(d)
		}
	}
}

func TestHTMLComponents(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"guide.html": `<!DOCTYPE html>
<html class="dark"><head><title>Guia &amp; mais</title>
<style>
.fold { color: red }
</style><link rel="stylesheet" href="css/site.css"><link rel="canonical" href="/x"></head>
<body>
<header class="flex"><h1>Olá</h1><img src="/logo.png"><img src="data:image/png;base64,AAAA"></header>
<div id="lab-one" class="fold"><h2>Lab</h2><table id="t"><tr><td>1</table></div>
<div id="no-heading"><p>x</p></div>
<details class="flex fold"><summary>a</summary></details>
<details class="fold"><summary>b</summary></details>
<script type="module" src="a.js"></script><script>if (a < b) run()</script>
</body></html>`,
		"part.html":       `<p style="margin: 0; color: red">só um pedaço</p>`,
		"css/site.css":    "",
		"public/logo.png": "png",
	})
	valid(t, g)
	var names []string
	for k := range g.Components {
		names = append(names, k)
	}
	slices.Sort(names)
	want := []string{"guide.html#Fold", "guide.html#Fold2", "guide.html#Header", "guide.html#LabOne", "guide.html#Page", "guide.html#T", "part.html#Template"}
	if !slices.Equal(names, want) {
		t.Fatal(names)
	}
	if len(g.Routes) != 1 || !slices.Equal(g.Routes["/guide.html"], []string{"guide.html#Page"}) {
		t.Fatal(g.Routes)
	}
	if uses := g.Components["guide.html#Page"].Entry().Uses; len(uses) != 4 || g.Components["guide.html#Page"].Props["title"] != "Guia & mais" || g.Components["guide.html#Page"].Props["className"] != "dark" {
		t.Fatal(uses, g.Components["guide.html#Page"].Props)
	}
	if s := g.Components["part.html#Template"].Children[0].Style; s["margin"] != "0" || s["color"] != "red" {
		t.Fatal(s)
	}
	if loads := g.Components["guide.html#Page"].Resources; !reflect.DeepEqual(loads, []graph.Resource{
		{Kind: "stylesheet", Head: true, Props: graph.Map{"rel": "stylesheet", "href": "css/site.css"}},
		{Kind: "script", Props: graph.Map{"type": "module", "src": "a.js"}},
		{Kind: "script", Text: "if (a < b) run()"},
	}) {
		t.Fatalf("%+v", loads)
	}
	if len(g.CSS) != 1 || g.CSS[0].Line != 4 {
		t.Fatal(g.CSS)
	}
	if len(g.Assets) != 3 || !strings.HasPrefix(g.Assets["guide.html → /logo.png"], "public/logo.png sha256:") || !strings.HasPrefix(g.Assets["guide.html → css/site.css"], "css/site.css sha256:") {
		t.Fatal(g.Assets)
	}
}

func TestHTMLText(t *testing.T) {
	for source, want := range map[string][]string{
		"<p>Rede & HTTP &amp; mais</p>":                           {"Rede & HTTP & mais"},
		"<p>\n  Use <code>input()</code>\n  ou <b>x </b>y.\n</p>": {"Use ", "input()", " ou ", "x ", "y."},
		"<ul><li>a<li>b</ul>":                                     {"a", "b"},
		`<p>d<br>e <img src="data:,"> f<br/>g</p>`:                {"d", "e ", " f", "g"},
		"<pre>\n  a &lt;b&gt;\r\n    c</pre>":                     {"  a <b>\n    c"},
		"<P>&amp;lt; &nbsp;fim</P>":                               {"&lt; \u00a0fim"},
	} {
		g := uitest.Graph(t, map[string]string{"a.html": source})
		valid(t, g)
		if got := texts(g.Components["a.html#Template"]); !slices.Equal(got, want) {
			t.Errorf("%q: %q", source, got)
		}
	}
}

func TestHTMLUnclosedTags(t *testing.T) {
	valid(t, uitest.Graph(t, map[string]string{"a.html": strings.Repeat("<span>a", 2000), "empty.html": ""}))
}

func TestHTMLData(t *testing.T) {
	g := uitest.Graph(t, map[string]string{"a.html": `<body>
<section id="tabs"><h2>Abas</h2><div id="tab-list"></div><aside id="side"><p id="note"></p></aside></section>
<section id="steps"><ol id="step-list"></ol></section>
<script id="config" type="application/json">{"b": 1, "a": "<x>"}</script>
<script>
tailwind.config = { theme: { colors: { primary: '#fff' } } };
const list = document.getElementById("step-list");
document.addEventListener("DOMContentLoaded", () => {
  const TABS = [
    // comment
    { z: "a" + 'b', 'k-1': ` + "`x\\n\\u{1F600}\\uD83D\\uDE00 <b> \\\\u003c`" + `, n: -0x10, ok: true, when: Date.now(), t: ` + "`${n}`" + ` },
  ];
  function render() {
    document.querySelector('#tab-list .item').innerHTML = TABS[0].z;
    document.getElementById("note").textContent = TABS[0].n;
  }
});
const STEPS = ["um"];
const draw = () => { list.innerHTML = STEPS.join(""); };
const app = { name: "x", init() {} };
const sizes = [1, 2];
throw new Error("never runs");
</script></body>`})
	valid(t, g)
	for key, want := range map[string]map[string]string{
		"a.html#Page":  {"config": `{"b":1,"a":"<x>"}`, "tailwind.config": `{"theme":{"colors":{"primary":"#fff"}}}`},
		"a.html#Tabs":  {"TABS": `[{"z":"ab","k-1":"x\n😀😀 <b> \\u003c","n":-16,"ok":true,"when":{"$expression":"Date.now()"},"t":{"$expression":"` + "`${n}`" + `"}}]`},
		"a.html#Steps": {"STEPS": `["um"]`},
		"a.html#Side":  {},
	} {
		data := g.Components[key].Data
		if len(data) != len(want) {
			t.Errorf("%s: %s", key, data)
		}
		for name, value := range want {
			if string(data[name]) != value {
				t.Errorf("%s %s: %s", key, name, data[name])
			}
		}
	}
}
