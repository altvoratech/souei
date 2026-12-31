package extract_test

import (
	"slices"
	"testing"

	"github.com/altvoratech/souei/internal/ui/uitest"
)

// A Vue component can render a json-render spec, also through a "#" path.
func TestVueRendersSpec(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"package.json":    `{"name":"app","imports":{"#data/*":"./data/*"}}`,
		"nuxt.config.ts":  "",
		"app/app.vue":     "<template><NuxtPage/></template>",
		"data/view.json":  `{"root":"a","elements":{"a":{"type":"Text","props":{"text":"Oi"}}}}`,
		"app/pages/a.vue": "<script setup>\nimport view from '#data/view.json'\nimport { Renderer } from '@json-render/vue'\n</script>\n<template><Renderer :spec=\"view\"/></template>",
	})
	if got := g.Select("/a"); !slices.Contains(got, "data/view.json#Spec") {
		t.Fatal(got)
	}
}
