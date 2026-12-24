package css

import (
	"fmt"
	"strings"
	"testing"
)

// cssLines writes each rule as "line context › selector {k:v}" to compare in order.
func cssLines(src string) string {
	var out []string
	for _, r := range Parse("a.css", src) {
		out = append(out, strings.TrimPrefix(r.Origin(), "a.css:")+" "+strings.TrimPrefix(fmt.Sprint(r.Rules), "map"))
	}
	return strings.Join(out, "\n")
}

func TestCSSRules(t *testing.T) {
	for name, c := range map[string]struct{ src, want string }{
		"media keeps its condition": {
			".a{color:red}\n@media (min-width: 768px) {\n  .a { color: blue }\n}\n.b{color:green}",
			"1 .a [color:red]\n3 @media (min-width: 768px) › .a [color:blue]\n5 .b [color:green]",
		},
		"conditions stack": {
			"@layer base { @supports (display: grid) { @media print { h1 { margin: 0 } } } }",
			"1 @layer base › @supports (display: grid) › @media print › h1 [margin:0]",
		},
		"nesting": {
			".card, .box { color: red; &:hover { color: blue } p { margin: 0 } @media print { display: none } }",
			"1 .card, .box [color:red]\n1 :is(.card, .box):hover [color:blue]\n1 :is(.card, .box) p [margin:0]\n1 @media print › .card, .box [display:none]",
		},
		"imports and comments stay out of selectors": {
			"@import \"tailwindcss\";\n@custom-variant dark (&:is(.dark *));\n/* tokens { --no: 1 } */\n@theme inline {\n  /* c */ --a: var(--b);\n}",
			"4 @theme inline [--a:var(--b)]",
		},
		"strings and urls hide punctuation": {
			`.a::before { content: "};{/*"; background: url(data:image/png;base64,a/*b); --q: '\''; color: red }`,
			`1 .a::before [--q:'\'' background:url(data:image/png;base64,a/*b) color:red content:"};{/*"]`,
		},
		"custom property with braces": {
			":root { --set: { a: b; c: d }; --empty:; color: red }",
			"1 :root [--empty: --set:{ a: b; c: d } color:red]",
		},
		"apply": {
			"@utility page { @apply mx-auto sm:px-8; @apply w-full; }",
			"1 @utility page [@apply:mx-auto sm:px-8 w-full]",
		},
		"last rule wins and order is kept": {
			"\n\n\n\n\n\n\n\n.x{color:a}\n.x{color:b;color:c}",
			"9 .x [color:a]\n10 .x [color:c]",
		},
		"unclosed": {".a { color: red; .b { margin: 0", "1 .a [color:red]\n1 .a .b [margin:0]"},
		"stray":    {"} } .a{color:red} }", "1 .a [color:red]"},
		"empty":    {".a{} @media print{} /* só comentário", ""},
	} {
		if got := cssLines(c.src); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", name, got, c.want)
		}
	}
	deep := strings.Repeat("a{", 100000)
	if got := cssLines(deep + "color:red" + strings.Repeat("}", 100000) + ".z{color:red}"); got != "1 .z [color:red]" {
		t.Error("aninhamento extremo:", got[:min(len(got), 200)])
	}
}

func FuzzCSS(f *testing.F) {
	for _, s := range []string{"a{b:c}", "@media x{a{b:c}}", "--a:{", "url(", `"\`, "/*", "a{&{}}}", "[;{(", "url(\\"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(blankComments(s)) != len(s) {
			t.Fatal("deslocou posições")
		}
		for _, r := range Parse("a.css", s) {
			if len(r.Rules) == 0 || r.Selector == "" || r.Line < 1 || r.Line > 1+strings.Count(s, "\n") {
				t.Fatal(r)
			}
		}
	})
}
