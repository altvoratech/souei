package preview

import (
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/uitest"
)

func attachJSON(g *graph.Graph, name, kind string, root *graph.Node) {
	file := "content.json"
	key := file + "#" + name
	component := &graph.Node{Kind: "component", Tag: name}
	component.Add(root)
	component.Walk(func(n *graph.Node) { n.Source.File = file })
	g.Components[key] = component
	host := g.Components["app/page.tsx#Page"].Children[0]
	host.Add(&graph.Node{Kind: "instance", Tag: name, Target: key, Props: graph.Map{"$data": kind}})
}

func TestPreviewJSONInitialState(t *testing.T) {
	g := uitest.Graph(t, map[string]string{"app/page.tsx": `
		function Panel(){return <header>Before<Renderer/>After</header>}
		export default function Page(){return <Panel/>}`})
	attachJSON(g, "Spec", "spec", &graph.Node{Kind: "element", Tag: "Card", Props: graph.Map{"title": "Profile", "description": "Public name"}, Children: []*graph.Node{
		{Kind: "element", Tag: "Stack", Props: graph.Map{"direction": "horizontal", "justify": "between"}, Children: []*graph.Node{
			{Kind: "element", Tag: "Heading", Props: graph.Map{"level": "h3", "text": "Profile settings"}},
			{Kind: "element", Tag: "Badge", Props: graph.Map{"text": "Guest"}},
			{Kind: "element", Tag: "Link", Props: graph.Map{"label": "Help", "href": "javascript:run()"}},
		}},
		{Kind: "element", Tag: "Input", Props: graph.Map{"label": "Alias", "value": `A"><script>`, "$expr.value": `{"$bindState":"/alias"}`, "placeholder": `" autofocus="`}},
		{Kind: "element", Tag: "Text", Props: graph.Map{"text": "Hello <guest>", "$visible": "true", "$shown": "true"}},
		{Kind: "element", Tag: "Button", Props: graph.Map{"label": "Join", "$on": `{"press":"run()"}`}},
		{Kind: "element", Tag: "Stack", Props: graph.Map{"$shown": "false"}, Children: []*graph.Node{{Kind: "element", Tag: "Text", Props: graph.Map{"text": "Private"}}}},
	}})
	doc, err := HTML(g, "/", "", "reconstructed", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"flex-direction:row", "justify-content:space-between", "Before", ">Profile<", "Public name", "<h3 ", "Profile settings", "Guest", "Help", "Alias", `<input `, `disabled value="A&#34;&gt;&lt;script&gt;"`, "Hello &lt;guest&gt;", "Join", "After"} {
		if !strings.Contains(doc, want) {
			t.Errorf("missing %q in %s", want, doc)
		}
	}
	for _, bad := range []string{"Private", "href=", "javascript:", "run()", "$bindState", "<script>", ` autofocus="`} {
		if strings.Contains(doc, bad) {
			t.Errorf("unexpected %q in %s", bad, doc)
		}
	}
	if strings.Count(doc, "Public name") != 1 || strings.Index(doc, "Public name") > strings.Index(doc, "After") {
		t.Error(doc)
	}
}

func TestPreviewDocumentOutlet(t *testing.T) {
	g := uitest.Graph(t, map[string]string{"app/page.tsx": `
		function Editor({children}){return <main>{children}<section>Start<EditorContent/>End</section></main>}
		export default function Page(){return <Editor/>}`})
	attachJSON(g, "Document", "document", &graph.Node{Kind: "element", Tag: "doc", Children: []*graph.Node{
		{Kind: "element", Tag: "heading", Props: graph.Map{"level": "4"}, Children: []*graph.Node{{Kind: "text", Expression: "Field notes"}}},
		{Kind: "element", Tag: "paragraph", Children: []*graph.Node{{Kind: "text", Expression: "A & B"}, {Kind: "element", Tag: "hardBreak"}}},
		{Kind: "element", Tag: "jsonRenderBlock", Children: []*graph.Node{
			{Kind: "element", Tag: "block", Props: graph.Map{"title": "Water", "body": "Keep <cool>"}},
		}},
	}})
	doc, err := HTML(g, "/", "", "reconstructed", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	remaining := doc
	for _, want := range []string{"Start", "<article ", "<h4 ", "Field notes", "<p ", "A &amp; B", "<br ", "<aside ", "Water", "Keep &lt;cool&gt;", "End"} {
		var ok bool
		_, remaining, ok = strings.Cut(remaining, want)
		if !ok {
			t.Fatalf("missing or misplaced %q in %s", want, doc)
		}
	}
	if strings.Count(doc, "Field notes") != 1 {
		t.Error(doc)
	}
}

func TestPreviewDataFallback(t *testing.T) {
	for _, host := range []string{`<div>{children}{children}</div>`, `<div/>`} {
		g := uitest.Graph(t, map[string]string{"app/page.tsx": `function Frame({children}){return ` + host + `} export default function Page(){return <Frame/>}`})
		attachJSON(g, "Spec", "spec", &graph.Node{Kind: "element", Tag: "script", Props: graph.Map{"$visible": `{"unknown":true}`}, Children: []*graph.Node{
			{Kind: "element", Tag: "Text", Props: graph.Map{"text": "Nested"}},
		}})
		doc, err := HTML(g, "/", "", "reconstructed", nil, nil)
		if err != nil || strings.Count(doc, "Nested") != 1 || strings.Contains(doc, "<script") || !strings.Contains(doc, "unsupported JSON element") || !strings.Contains(doc, "unresolved visibility") {
			t.Fatal(err, doc)
		}
	}
}
