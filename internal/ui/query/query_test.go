package query

import (
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/ui/extract"
	"github.com/altvoratech/souei/internal/ui/uitest"
)

func TestEarlyReturns(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"a.tsx": `export function Guard({ ok, user }) {
  const ready = ok && user;
  const save = () => { if (!ok) return null; };
  if (!user) return null;
  if (!ok) {
    return <p>Bloqueado</p>;
  }
  return <main onClick={save}>Conteúdo</main>;
}
export const Chain = ({ n }) => {
  if (n > 2) return <b>muitos</b>;
  else if (n > 1) return <i>dois</i>;
  else return <u>um</u>;
}
export function Assigned({ a }) {
  let body = <b/>;
  if (a) body = <i/>;
  return <div>{body}</div>;
}
export function Pick({ kind }) {
  switch (kind) {
    case "a":
    case "b":
      return <b/>;
    case "none": return null;
    default: return <i/>;
  }
}
export function Helper(x) { if (!x) return null; return x && x.y }`,
	})
	for name, want := range map[string]string{
		"Guard": `L4 se !user [não mostra nada]
L5 senão: se !ok [retorna aqui]
  L6 <p>
    L6 "Bloqueado"
L8 senão: <main onClick={save}> [main]
  L8 "Conteúdo"`,
		"Chain": `L11 se n > 2 [retorna aqui]
  L11 <b>
    L11 "muitos"
  L12 senão: se n > 1 [retorna aqui]
    L12 <i>
      L12 "dois"
    L13 senão: <u>
      L13 "um"`,
		"Assigned": `L16 <b>
L17 se a
  L17 <i>
L18 <div>
  L18 {body}`,
		"Pick": `L23 se kind === "a" || kind === "b"
  L24 <b>
L26 se nenhum outro caso de kind
  L26 <i>`,
	} {
		text, e := ReadText(g, name)
		if e != nil {
			t.Fatal(name, e)
		}
		_, body, _ := strings.Cut(text, "\n\n")
		if got := strings.TrimSpace(body); got != want {
			t.Errorf("%s:\n got\n%s\nwant\n%s", name, got, want)
		}
	}
	if g.Components["a.tsx#Helper"] != nil {
		t.Error("função sem JSX virou componente")
	}
}

func TestCapBytes(t *testing.T) {
	text := "primeira\nsegunda é\nterceira\n"
	for limit, want := range map[int]string{0: text, len(text): text, 12: "primeira\n[", 3: "["} {
		if got := Cap(text, limit); !strings.HasPrefix(got, want) || limit > 0 && limit < len(text) && !strings.Contains(got, "saída limitada") {
			t.Fatalf("%d: %q", limit, got)
		}
	}
}

func TestUISearchAndRead(t *testing.T) {
	root, out := uitest.Project(t)
	g, e := extract.Scan(root, out)
	if e != nil {
		t.Fatal(e)
	}
	if hits := search(g, "card"); len(hits) != 2 || hits[0].Key != "ui/card.tsx#Card" {
		t.Fatal(hits)
	}
	if hits := search(g, "mundo"); len(hits) != 1 || hits[0].Key != "app/page.tsx#default" && hits[0].Key != "app/page.tsx#Page" || !strings.HasPrefix(hits[0].Snippets[0], "L4 <Card") {
		t.Fatal(hits)
	}
	if text := SearchText(g, "inexistente", 5); !strings.Contains(text, "Nenhum resultado") {
		t.Fatal(text)
	}
	if text := SearchText(g, "tsx", 1); !strings.Contains(text, "1 de 4 resultados") {
		t.Fatal(text)
	}
	text, e := ReadText(g, "Card")
	if e != nil || !strings.Contains(text, "# ui/card.tsx#Card (L1–L1)") || !strings.Contains(text, "Rotas: /\n") || !strings.Contains(text, "Usado por: app/page.tsx#Page") || !strings.Contains(text, `L1 <section className="flex gap-4">`) {
		t.Fatal(text, e)
	}
	page, e := ReadText(g, "app/page.tsx")
	if e != nil || !strings.Contains(page, `L3 <main className={open ? "a" : "b"}>`) || strings.Count(page, "se open\n") != 2 || !strings.Contains(page, `L4 <Card title="Olá <mundo>"> → ui/card.tsx#Card`) {
		t.Fatal(page, e)
	}
	if byFile, e := ReadText(g, "ui/card.tsx"); e != nil || byFile != text {
		t.Fatal(byFile, e)
	}
	if _, e = ReadText(g, "Nada"); e == nil {
		t.Fatal("alvo inexistente")
	}
}
