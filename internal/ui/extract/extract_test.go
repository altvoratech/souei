package extract_test

import (
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/ui/uitest"
)

func TestUIAssets(t *testing.T) {
	g := uitest.Graph(t, map[string]string{"app/page.tsx": `export default function Page(){return <img src="/tech-hero.png"/>}`, "public/tech-hero.png": "abc", "src/index.css": `@import url("https://fonts.googleapis.com/css2?family=Manrope"); body {font-family:Manrope;}`})
	if !strings.HasPrefix(g.Assets["app/page.tsx → /tech-hero.png"], "public/tech-hero.png sha256:") || g.Assets["src/index.css → https://fonts.googleapis.com/css2?family=Manrope"] != "external" {
		t.Fatal(g.Assets)
	}
}

func TestUIComponents(t *testing.T) {
	g := uitest.Graph(t, map[string]string{"a.tsx": `import { B as Card } from "./b";const Local=()=> <div/>;export default function A(){return <Local><Card title="hi"/></Local>}`, "b.tsx": "export const B=()=> <main/>"})
	n := g.Components["a.tsx#A"].Children[0]
	if n.Target != "a.tsx#Local" || n.Children[0].Target != "b.tsx#B" || n.Children[0].Props["title"] != "hi" {
		t.Fatal(n, n.Children[0])
	}
}

func TestCSSResources(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"app/page.tsx":    `export default function Page(){return <main/>}`,
		"app/a.css":       "/* url(/antigo.png) */ .a{background:url(/novo.png)}",
		"public/novo.png": "x",
	})
	if len(g.Assets) != 1 || !strings.HasPrefix(g.Assets["app/a.css → /novo.png"], "public/novo.png") {
		t.Fatal(g.Assets)
	}
}

func TestUILayout(t *testing.T) {
	for name, want := range map[string]string{"overlay": "layered", "split": "two-column"} {
		g := uitest.SampleGraph(t, name)
		n := g.Components["app/page.tsx#Page"].Children[0]
		if n.Composition != want || n.InferredRegion != "hero" || n.Kind != "element" || len(g.Components) != 1 {
			t.Fatal(n)
		}
	}
}

func TestUIRoutes(t *testing.T) {
	g := uitest.Graph(t, map[string]string{"app/layout.tsx": "export default function Root(){return <body>{children}</body>}", "app/(site)/page.tsx": `import Home from "../../Home";export default function Page(){return <Home/>}`, "Home.tsx": "export default function Home(){return <main/>}"})
	ks := g.Select("/")
	if len(ks) != 3 || ks[0] != "app/layout.tsx#Root" || ks[2] != "Home.tsx#Home" {
		t.Fatal(ks)
	}
}

func TestSubpathImports(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"package.json": `{"name":"a","imports":{"#ui/*":"./ui/*.tsx"}}`,
		"a.tsx":        `import Card from "#ui/card"; import { Tag } from "#ui/card"; export const A = () => <p><Card/><Tag/></p>`,
		"ui/card.tsx":  `export const Tag = () => <b/>; export default function Card() { return <i/> }`,
	})
	p := g.Components["a.tsx#A"].Children[0]
	if p.Children[0].Target != "ui/card.tsx#Card" || p.Children[1].Target != "ui/card.tsx#Tag" {
		t.Fatalf("%+v %+v", p.Children[0], p.Children[1])
	}
}
