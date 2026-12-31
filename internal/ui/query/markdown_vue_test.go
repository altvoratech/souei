package query

import (
	"testing"

	"github.com/altvoratech/souei/internal/ui/uitest"
)

// What a use passes replaces the default content of the slot, in its place.
func TestMarkdownSlots(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"App.vue": `<script setup>import Card from './Card.vue'</script>
<template><main><Card><template #title>Título</template><p>corpo</p></Card><Card/><NuxtLink to="/filmes">Ver</NuxtLink></main></template>`,
		"Card.vue": `<template><section><h2><slot name="title">Sem título</slot></h2><slot><p>vazio</p></slot><p>fim</p></section></template>`,
	})
	got, e := Markdown(g, "App.vue")
	if want := "## Título\n\ncorpo\n\nfim\n\n## Sem título\n\nvazio\n\nfim\n\n[Ver](/filmes)\n"; e != nil || got != want {
		t.Fatalf("%q %v", got, e)
	}
}

// Vue joins the lines of a text, except in <pre>, and decodes entities.
func TestMarkdownVueSpaces(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"a.vue": "<template><p>\n  um\n    dois &copy; <b>três</b>\n  quatro<i>!</i>\n</p><pre>a\n  b</pre></template>",
	})
	got, e := Markdown(g, "a.vue")
	if want := "um dois © **três** quatro*!*\n\n```\na\n  b\n```\n"; e != nil || got != want {
		t.Fatalf("%q %v", got, e)
	}
}
