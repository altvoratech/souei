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
		"Guard": `L4 if !user [renders nothing]
L5 else: if !ok [returns here]
  L6 <p>
    L6 "Bloqueado"
L8 else: <main onClick={save}> [main]
  L8 "Conteúdo"`,
		"Chain": `L11 if n > 2 [returns here]
  L11 <b>
    L11 "muitos"
  L12 else: if n > 1 [returns here]
    L12 <i>
      L12 "dois"
    L13 else: <u>
      L13 "um"`,
		"Assigned": `L16 <b>
L17 if a
  L17 <i>
L18 <div>
  L18 {body}`,
		"Pick": `L23 if kind === "a" || kind === "b"
  L24 <b>
L26 if no other case of kind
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
		t.Error("function without JSX became a component")
	}
}

func TestCapBytes(t *testing.T) {
	text := "primeira\nsegunda é\nterceira\n"
	for limit, want := range map[int]string{0: text, len(text): text, 12: "primeira\n[", 3: "["} {
		if got := Cap(text, limit); !strings.HasPrefix(got, want) || limit > 0 && limit < len(text) && !strings.Contains(got, "output limited") {
			t.Fatalf("%d: %q", limit, got)
		}
	}
}

func TestUISearchAndRead(t *testing.T) {
	root, out := uitest.Project(t)
	_, g, e := extract.Run(root, out, nil, nil)
	if e != nil {
		t.Fatal(e)
	}
	if hits := search(g, "card"); len(hits) != 2 || hits[0].Key != "ui/card.tsx#Card" {
		t.Fatal(hits)
	}
	if hits := search(g, "mundo"); len(hits) != 1 || hits[0].Key != "app/page.tsx#default" && hits[0].Key != "app/page.tsx#Page" || !strings.HasPrefix(hits[0].Snippets[0], "L4 <Card") {
		t.Fatal(hits)
	}
	if text := SearchText(g, "inexistente", 5); !strings.Contains(text, "No results") {
		t.Fatal(text)
	}
	if text := SearchText(g, "tsx", 1); !strings.Contains(text, "1 of 4 results") {
		t.Fatal(text)
	}
	text, e := ReadText(g, "Card")
	if e != nil || !strings.Contains(text, "# ui/card.tsx#Card (L1–L1)") || !strings.Contains(text, "Routes: /\n") || !strings.Contains(text, "Used by: app/page.tsx#Page") || !strings.Contains(text, `L1 <section className="flex gap-4">`) {
		t.Fatal(text, e)
	}
	page, e := ReadText(g, "app/page.tsx")
	if e != nil || !strings.Contains(page, `L3 <main className={open ? "a" : "b"}>`) || strings.Count(page, "if open\n") != 2 || !strings.Contains(page, `L4 <Card title="Olá <mundo>"> → ui/card.tsx#Card`) {
		t.Fatal(page, e)
	}
	if byFile, e := ReadText(g, "ui/card.tsx"); e != nil || byFile != text {
		t.Fatal(byFile, e)
	}
	if _, e = ReadText(g, "Nada"); e == nil {
		t.Fatal("missing target")
	}
}

func TestReadVue(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"Card.vue": `<template>
  <UCard>
    <template #header="{ close }">
      <h2 v-if="title">{{ title }}</h2>
      <slot v-else name="title">Sem título</slot>
    </template>
    <li v-for="i in items" :key="i.id" @click="close">{{ i.name }}</li>
  </UCard>
</template>`,
	})
	text, e := ReadText(g, "Card")
	want := `L2 <UCard>
  L3 #header
    L4 if title
      L4 <h2>
        L4 {{ title }}
      L5 else: <slot name="title">
        L5 "Sem título"
  L7 for i in items
    L7 <li @click={close} key={i.id}>
      L7 {{ i.name }}`
	if e != nil || !strings.Contains(text, want) {
		t.Fatalf("%v\n%s\nwant\n%s", e, text, want)
	}
}
