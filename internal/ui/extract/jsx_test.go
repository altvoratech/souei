package extract

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_typescript "github.com/tree-sitter/tree-sitter-typescript/bindings/go"

	"github.com/altvoratech/souei/internal/ui/css"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/tailwind"
)

func newTSX(t testing.TB) *tree_sitter.Parser {
	t.Helper()
	p := tree_sitter.NewParser()
	if e := p.SetLanguage(tree_sitter.NewLanguage(tree_sitter_typescript.LanguageTSX())); e != nil {
		t.Fatal(e)
	}
	return p
}

func TestUIJSX(t *testing.T) {
	p := newTSX(t)
	defer p.Close()
	b := []byte("<>{ok && <div><X a={v}/></div>}</>")
	tree := p.Parse(b, nil)
	defer tree.Close()
	n := &graph.Node{}
	jsx(n, tree.RootNode(), b)
	f := n.Children[0]
	c := f.Children[0].Children[0]
	if f.Tag != "Fragment" || c.Expression != "ok" || c.Children[0].Children[0].Props["a"] != "{v}" {
		t.Fatal(f, c)
	}
}

func TestUIOrigin(t *testing.T) {
	p := newTSX(t)
	defer p.Close()
	tree := p.Parse([]byte("\nconst A=1"), nil)
	defer tree.Close()
	a := nodeAt("x", "A", "component", tree.RootNode())
	b := nodeAt("x", "v", "value", tree.RootNode().NamedChild(0).NamedChild(0))
	a.Add(b)
	if a.ID != "x:2:1" || b.ID != "x:2:7" || b.Parent != a.ID || a.Source.EndColumn != 10 {
		t.Fatal(a, b)
	}
}

func FuzzUIStyles(f *testing.F) {
	for _, s := range []string{"md:text-[clamp(3rem,7vw,6rem)]", "bg-[url(https://localhost)]", "@theme{--a:var(--b)}", "{x?y:z}", "sm:hover:p-3"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 8192 {
			t.Skip()
		}
		prefix, base := tailwind.Variant(s)
		if prefix+base != s {
			t.Fatal(s)
		}
		n := &graph.Node{Props: graph.Map{"className": s, "style": s}, Style: graph.Map{}}
		styles(n)
		g := graph.New()
		g.CSS = append(g.CSS, css.Parse("a.css", s)...)
		g.Tokens()
	})
}

func FuzzUIJSX(f *testing.F) {
	p := newTSX(f)
	defer p.Close()
	for _, s := range []string{"<X/>", "<>{a && <b/>}</>", "<div", "<section>{xs.map(x=><Card/>)}</section>"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 4096 {
			t.Skip()
		}
		b := []byte("export default function Page(){return " + s + "}")
		tree := p.Parse(b, nil)
		defer tree.Close()
		x := newExtractor()
		x.Tree("app/page.tsx", tree.RootNode(), b)
		x.link()
		x.routes()
		for _, n := range x.graph.Components {
			n.Walk(func(x *graph.Node) {
				for _, c := range x.Children {
					if c.Parent != x.ID {
						t.Fatal(c.ID)
					}
				}
			})
		}
	})
}

func BenchmarkUIStyles(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		styles(&graph.Node{Props: graph.Map{"className": "relative h-[78svh] min-h-[560px] overflow-hidden bg-[#09111c] text-white"}, Style: graph.Map{}})
	}
}

func TestUIStyles(t *testing.T) {
	n := &graph.Node{Style: graph.Map{}, Props: graph.Map{"style": "{{opacity: 0.5}}", "className": "bg-[linear-gradient(90deg,red,blue)] text-[clamp(3rem,7vw,6rem)] md:p-12"}}
	styles(n)
	if n.Style["opacity"] != "0.5" || n.Style["background"] != "linear-gradient(90deg,red,blue)" || n.Style["font-size"] != "clamp(3rem,7vw,6rem)" || n.Style["md:padding"] != "utility:p-12" {
		t.Fatal(n.Style)
	}
	g := graph.New()
	g.CSS = append(g.CSS, css.Parse("a", ".x { color:red; }")...)
	if len(g.CSS) != 1 || g.CSS[0].Origin() != "a:1 .x" || g.CSS[0].Rules["color"] != "red" {
		t.Fatal(g.CSS)
	}
}
