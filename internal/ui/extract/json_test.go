package extract_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/query"
	"github.com/altvoratech/souei/internal/ui/uitest"
)

func TestJSONReferences(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"app/page.tsx": `import view from './view.json'; import example from './manual.json';
			export default function Page(){return <main><Renderer spec={view}/><pre>{JSON.stringify(example)}</pre></main>}`,
		"app/manual.json": `{"root":"demo","elements":{"demo":{"type":"Text","props":{"text":"Docs only"}}}}`,
		"app/view.json": `{
			"root":"row", "elements":{
			"info":{"type":"Text","props":{"text":"Visible twice"}},
			"row":{"type":"Stack","children":["info","oops","row","info"]}
		}}`,
		"unrelated.json": `{"metadata":{"root":"payload","elements":{}}}`,
	})
	if got := g.Select("/"); !slices.Contains(got, "app/view.json#Spec") || slices.Contains(got, "app/manual.json#Spec") || g.Components["unrelated.json#Spec"] != nil {
		t.Fatal(got)
	}
	if err := g.Validate().Result(false); err != nil {
		t.Fatal(err)
	}
	text, err := query.ReadText(g, "app/view.json")
	if err != nil || strings.Count(text, "L3 <Text") != 2 || !strings.Contains(text, "L4 <Stack") || !strings.Contains(text, "Routes: /") {
		t.Fatal(err, text)
	}
	for _, msg := range []string{`app/view.json:4:`, `missing json-render element "oops"`, `cyclic json-render reference to "row"`} {
		if !strings.Contains(strings.Join(g.Warnings, "\n"), msg) {
			t.Error(g.Warnings)
		}
	}
}

func TestJSONDocumentReferences(t *testing.T) {
	const article = `{"blocks":[{"id":"a","kind":"note","title":"Alpha"},{"id":"b","kind":"link","title":"Beta"}],
		"content":{"type":"doc","content":[{"type":"jsonRenderBlock","attrs":{"blockId":"b"}},
		{"type":"paragraph","content":[{"type":"text","text":"Between"}]},
		{"type":"jsonRenderBlock","attrs":{"blockId":"a"}},{"type":"jsonRenderBlock","attrs":{"blockId":"b"}}]}}`
	files := map[string]string{
		"app/page.tsx":   `import {load} from './db';import {Editor} from './editor';export default async function Page(){const post=await load(); return <main><Editor data={post}/></main>}`,
		"app/editor.tsx": `import {EditorContent} from '@tiptap/react'; export function Editor({data}){return <EditorContent editor={data.editor}/>}`,
		"app/db.ts":      `import seed from './a.json';export function load(){return seed}`,
		"app/a.json":     article,
	}
	g := uitest.Graph(t, files)
	if !slices.Contains(g.Select("/"), "app/a.json#Document") {
		t.Fatal(g.Select("/"))
	}
	var sequence []string
	g.Components["app/a.json#Document"].Walk(func(n *graph.Node) {
		if n.Kind == "text" {
			sequence = append(sequence, n.Expression)
		}
		if n.Tag == "block" {
			sequence = append(sequence, n.Props["title"])
		}
	})
	if strings.Join(sequence, ",") != "Beta,Between,Alpha,Beta" || g.Validate().Result(false) != nil {
		t.Fatal(sequence, g.Validate())
	}
	text, e := query.ReadText(g, "Page")
	if e != nil || !strings.Contains(text, "inferred from load") {
		t.Fatal(e, text)
	}
	files["app/a.json"] = strings.Replace(article, `"id":"a"`, `"id":"b"`, 1)
	files["app/b.json"] = article
	files["app/db.ts"] += `;import other from './b.json'`
	g = uitest.Graph(t, files)
	for _, k := range g.Select("/") {
		if strings.HasSuffix(k, "#Document") {
			t.Fatal("ambiguous source guessed:", k)
		}
	}
	for _, what := range []string{"duplicate block ID", "missing record for blockId", "ambiguous Tiptap documents"} {
		if !strings.Contains(strings.Join(g.Warnings, "\n"), what) {
			t.Error(what, g.Warnings)
		}
	}
}

func TestJSONMalformed(t *testing.T) {
	for _, data := range []string{`{"root":"a","elements":{`, `{"root":"a","elements":{}} true`, `{"root":"a","elements":{"a":{},"a":{}}}`} {
		g := uitest.Graph(t, map[string]string{"bad.json": data, "app/page.tsx": `export default function Page(){return <main/>}`})
		if len(g.Warnings) == 0 || g.Components["bad.json#Spec"] != nil || len(g.Routes["/"]) != 1 {
			t.Fatal(data, g.Warnings)
		}
	}
}
