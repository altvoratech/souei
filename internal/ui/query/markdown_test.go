package query

import (
	"testing"

	"github.com/altvoratech/souei/internal/ui/uitest"
)

func TestMarkdown(t *testing.T) {
	for source, want := range map[string]string{
		`<section id="a"><span>Capítulo 1</span><h2>Um <strong>dois</strong></h2><p>1. Use <code>a|b</code>, <a href="/x y">aqui</a> e &lt;ng-content&gt; em snake_case.</p></section>`: "Capítulo 1\n\n## Um **dois**\n\n1\\. Use `a|b`, [aqui](</x y>) e \\<ng-content> em snake\\_case.\n",
		"<p><b>a</b> <i>b</i><b>c </b>d<br>e</p>":                                  "**a** *b***c** d\\\ne\n",
		"<div><span>um</span><span>dois</span></div>":                              "um\n\ndois\n",
		"<ol start=3><li>a<ul><li>b</ul><li><p>c</p><p>d</p></ol>":                 "3. a\n\n   - b\n4. c\n\n   d\n",
		"<table><tr><th>A<th>B<tr><td><code>x|y</code><tr><td>1<td>2<td>3</table>": "| A | B |\n|---|---|\n| `x\\|y` |  |\n| 1 | 2 3 |\n",
		`<pre><code class="language-ts">a

` + "```" + `</code></pre><blockquote><p>x</p><p>y</p></blockquote>`: "````ts\na\n\n```\n````\n\n> x\n>\n> y\n",
		`<p><span class="material-symbols-outlined">home</span>Início</p><svg><text>x</text></svg>`:                    "Início\n",
		`<nav id="n"><h3>N</h3></nav><script>const D = {b: "<1>", a: 2}; document.getElementById("n").x = D;</script>`: "### N\n\n```json\n{\n  \"D\": {\n    \"b\": \"<1>\",\n    \"a\": 2\n  }\n}\n```\n",
	} {
		got, e := Markdown(uitest.Graph(t, map[string]string{"a.html": source}), "a.html")
		if e != nil || got != want {
			t.Errorf("%s\ngot  %q\nwant %q %v", source, got, want, e)
		}
	}
}

// A component appears where it is used, once, and recursion ends.
func TestMarkdownReact(t *testing.T) {
	g := uitest.Graph(t, map[string]string{"a.tsx": `export function Item({ name }) { return <li>Um <b>item</b>, {name}<Tree/></li> }
export function Tree() { return <ul><Item name="x"/></ul> }
export default function Page() { return <main><h1>Título</h1>{ok && <Tree/>}</main> }`})
	got, e := Markdown(g, "a.tsx")
	if want := "# Título\n\n- Um **item**,\n"; e != nil || got != want {
		t.Fatalf("%q %v", got, e)
	}
}
