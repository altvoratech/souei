package extract_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/uitest"
)

var vueFiles = map[string]string{
	"src/App.vue": "<script setup>\nimport MyCard from './MyCard.vue'\n</script>\n<template>\n" +
		"  <my-card v-if=\"ok\" v-for=\"i in xs\" :key=\"i\" class=\"flex\" :class=\"c\"><b>oi</b><template #top>alto</template></my-card>\n" +
		"  <p v-else-if=\"wait\" style=\"color: red\">espere</p>\n  <p v-else>{{ msg }}</p>\n  <component :is=\"x\" />\n</template>\n" +
		"<style scoped>\n.a { color: blue }\n</style>\n",
	"src/MyCard.vue": "<template><section><header><slot name=\"top\"/></header><slot>vazio</slot></section></template>",
}

// only returns the single child of n.
func only(t *testing.T, n *graph.Node) *graph.Node {
	t.Helper()
	if len(n.Children) != 1 {
		t.Fatalf("%s %s: %d children, want 1", n.ID, n.Tag, len(n.Children))
	}
	return n.Children[0]
}

func TestVueTemplate(t *testing.T) {
	g := uitest.Graph(t, vueFiles)
	app := g.Components["src/App.vue#App"]
	if app == nil || len(app.Children) != 2 || app.Source.Line != 1 || app.Source.EndLine != 12 {
		t.Fatalf("%+v", app)
	}
	first := app.Children[0]
	if first.Kind != "condition" || first.Tag != "v-if" || first.Expression != "ok" || first.Source.Line != 5 || len(first.Children) != 2 {
		t.Fatalf("%+v", first)
	}
	loop, otherwise := first.Children[0], first.Children[1]
	if loop.Kind != "expression" || loop.Tag != "v-for" || loop.Expression != "i in xs" || loop.Props["branch"] != "consequence" {
		t.Errorf("%+v", loop)
	}
	card := only(t, loop)
	if card.Kind != "instance" || card.Tag != "my-card" || card.Target != "src/MyCard.vue#MyCard" ||
		!maps.Equal(card.Props, graph.Map{"className": "flex", ":class": "{c}", "key": "{i}"}) || card.Style["display"] != "flex" || card.Style["unresolved"] != "{c}" {
		t.Errorf("%+v", card)
	}
	if top := card.Children[1]; top.Tag != "template" || top.Expression != "#top" || top.FillsSlot() != "top" || card.Children[0].FillsSlot() != "default" {
		t.Errorf("%+v", top)
	}
	if otherwise.Tag != "v-if" || otherwise.Expression != "wait" || otherwise.Props["branch"] != "alternative" || len(otherwise.Children) != 2 {
		t.Fatalf("%+v", otherwise)
	}
	wait, last := otherwise.Children[0], otherwise.Children[1]
	if wait.Tag != "p" || wait.Props["branch"] != "consequence" || wait.Style["color"] != "red" || last.Props["branch"] != "alternative" {
		t.Errorf("%+v %+v", wait, last)
	}
	if msg := only(t, last); msg.Kind != "expression" || msg.Tag != "interpolation" || msg.Expression != "{{ msg }}" {
		t.Errorf("%+v", msg)
	}
	if len(g.CSS) != 1 || g.CSS[0].Line != 11 || g.CSS[0].Selector != ".a" {
		t.Errorf("%+v", g.CSS)
	}
	dynamic := 0
	for _, d := range g.Validate() {
		if d.Level == "ERROR" {
			t.Error(d)
		}
		if d.Message == "dynamic component: {x}" {
			dynamic++
		}
	}
	if dynamic != 1 {
		t.Error(g.Validate())
	}
	section := only(t, g.Components["src/MyCard.vue#MyCard"])
	if name, ok := only(t, section.Children[0]).Slot(); name != "top" || !ok {
		t.Error(name, ok)
	}
	if name, ok := section.Children[1].Slot(); name != "default" || !ok || section.Children[1].Expression != "<slot>" {
		t.Error(name, ok)
	}
}

func TestVueAttributes(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"a.vue": "<template><input :class=\"c\" :style=\"{ color: c }\" :value v-bind=\"o\" @click.stop=\"f\" v-model:open=\"x\" disabled v-on:blur=\"g\" v-bind:max=\"3\" v-once></template>",
	})
	n := only(t, g.Components["a.vue#a"])
	want := graph.Map{
		"className": "{c}", "style": "{{ color: c }}", "value": "{value}", "{...o}": "spread", "@click.stop": "{f}",
		"v-model:open": "{x}", "disabled": "true", "@blur": "{g}", "max": "{3}", "v-once": "true",
	}
	if !maps.Equal(n.Props, want) {
		t.Errorf("%v\nwant %v", n.Props, want)
	}
	// The value of a variable is not a color.
	if n.Style["color"] != "" || n.Style["inline-expression"] == "" || n.Style["unresolved"] != "{c}" {
		t.Error(n.Style)
	}
}

func TestVueTargets(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"nuxt.config.ts":          "",
		"app/app.vue":             "<template><Chip/><LazyTag/><button/><u-button/><Tree/></template>\n<script setup>\nimport Chip from './other/Chip.vue'\nimport { Button } from './other/Button'\nimport Tree from 'pkg'\n</script>",
		"app/other/Chip.vue":      "<template><b/></template>",
		"app/other/Button.tsx":    "export const Button = () => <b/>",
		"app/components/Chip.vue": "<template><i/></template>",
		"app/components/Tag.vue":  "<template><i/></template>",
		"app/components/Tree.vue": "<template><li><Tree/></li></template>",
		"app/components/Pug.vue":  "<template lang=\"pug\">\ndiv\n</template>",
		"app/components/Scss.vue": "<template><i/></template>\n<style lang=\"scss\">\n$a: 1;\n.b { .c { color: red } }\n</style>",
	})
	want := []string{"app/other/Chip.vue#Chip", "app/components/Tag.vue#Tag", "", "", ""}
	for i, n := range g.Components["app/app.vue#app"].Children {
		if n.Target != want[i] {
			t.Errorf("%s: %q, want %q", n.Tag, n.Target, want[i])
		}
	}
	if tree := only(t, only(t, g.Components["app/components/Tree.vue#Tree"])); tree.Target != "app/components/Tree.vue#Tree" {
		t.Errorf("%+v", tree)
	}
	if g.Components["app/components/Pug.vue#Pug"] != nil || len(g.CSS) != 0 {
		t.Error("pug and SCSS are not read")
	}
	if !strings.Contains(strings.Join(g.Warnings, "\n"), "app/components/Pug.vue: unsupported template") {
		t.Error(g.Warnings)
	}
	external := ""
	for _, d := range g.Validate() {
		if strings.HasPrefix(d.Message, "external component") {
			external += d.Message + "\n"
		}
	}
	if external != "external component: u-button\nexternal component: Tree\n" {
		t.Error(external)
	}
}

func TestVueTagNames(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"src/App.vue": "<script setup>\nimport Modal from './Modal.vue'\nimport card from './Modal.vue'\nimport Button from './Modal.vue'\n</script>\n" +
			"<template><modal/><Card/><card/><button/></template>",
		"src/Modal.vue": "<template><i/></template>",
	})
	var got []string
	for _, n := range g.Components["src/App.vue#App"].Children {
		got = append(got, n.Tag+" "+n.Target)
	}
	want := []string{"modal src/Modal.vue#Modal", "Card ", "card src/Modal.vue#Modal", "button "}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
