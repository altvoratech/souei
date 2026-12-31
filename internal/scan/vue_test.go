package scan

import (
	"slices"
	"testing"

	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/testkit"
)

func mapped(t *testing.T, files map[string]string) *project.Project {
	t.Helper()
	p, err := Run(testkit.Dir(t, files), t.TempDir(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestNuxtFiles(t *testing.T) {
	p := mapped(t, map[string]string{
		"package.json":                 `{"name":"cine"}`,
		"nuxt.config.ts":               "",
		"tsconfig.json":                `{"files":[]}`,
		"shared/types/media.ts":        "export interface Item {}",
		"app/app.vue":                  "<template><NuxtPage /></template>",
		"app/components/MediaCard.vue": "<script setup lang=\"ts\">\r\nimport type { Item } from '~~/shared/types/media'\r\nimport { x } from '#app'\r\n</script>\r\n<template><UIcon /></template>",
		"app/components/Chip.vue":      "<template><i/></template>",
		"app/components/Tag.vue":       "<template><i/></template>",
		"app/components/Late.vue":      "<template><i/></template>",
		"app/other/Chip.vue":           "<template><b/></template>",
		"app/pages/index.vue": "<script setup>\nimport Chip from '../other/Chip.vue'\nimport { LazyLate } from '#components'\nconst Tag = 'b'\n</script>\n" +
			"<template><media-card/><LazyMediaCard/><Chip/><Tag/><component :is=\"LazyLate\"/></template>",
		"app/utils/media.ts": "import type { Item } from '#shared/types/media'",
		".nuxt/imports.d.ts": "",
	})
	index := p.Files["app/pages/index.vue"]
	if !slices.Equal(index.Imports, []string{"app/components/Late.vue", "app/components/MediaCard.vue", "app/other/Chip.vue"}) ||
		!slices.Equal(index.Build, []project.BuildEdge{{Path: "app/components/Late.vue", Kind: "component"}, {Path: "app/components/MediaCard.vue", Kind: "component"}}) ||
		index.Role != "route-page" || len(index.Unresolved) != 0 {
		t.Errorf("index: %+v", index)
	}
	card := p.Files["app/components/MediaCard.vue"]
	if card.Role != "component" || !slices.Equal(card.Imports, []string{"shared/types/media.ts"}) || !slices.Equal(card.External, []string{"#app"}) ||
		len(card.Unresolved) != 0 || !slices.Equal(card.UsedBy, []string{"app/pages/index.vue"}) || !slices.Equal(card.Exports, []string{"default"}) || len(card.Signals) != 0 {
		t.Errorf("card: %+v", card)
	}
	media := p.Files["shared/types/media.ts"]
	if !slices.Equal(media.UsedBy, []string{"app/components/MediaCard.vue", "app/utils/media.ts"}) || media.Orphan {
		t.Errorf("media: %+v", media)
	}
	if p.Files["app/app.vue"].Orphan || !p.Files["app/components/Chip.vue"].Orphan || !p.Files["app/components/Tag.vue"].Orphan || p.Files[".nuxt/imports.d.ts"] != nil {
		t.Errorf("app: %+v", p.Files["app/app.vue"])
	}
}

// Aliases written by the user win over the ones of Nuxt, also in a nested application.
func TestNuxtAliases(t *testing.T) {
	p := mapped(t, map[string]string{
		"web/package.json":   `{"name":"web"}`,
		"web/nuxt.config.ts": "",
		"web/tsconfig.json":  `{"compilerOptions":{"paths":{"@/*":["./lib/*"]}}}`,
		"web/lib/a.ts":       "",
		"web/app/a.ts":       "",
		"web/app/b.vue":      "<script>\nimport '@/a'\nimport '~/a'\nimport '~/lost'\n</script>",
		"cli/a.ts":           "import '#app'",
	})
	b := p.Files["web/app/b.vue"]
	if !slices.Equal(b.Imports, []string{"web/app/a.ts", "web/lib/a.ts"}) || !slices.Equal(b.Unresolved, []string{"~/lost"}) {
		t.Errorf("%+v", b)
	}
	if a := p.Files["cli/a.ts"]; !slices.Equal(a.Unresolved, []string{"#app"}) {
		t.Errorf("%+v", a)
	}
}

func TestVueWithoutNuxt(t *testing.T) {
	p := mapped(t, map[string]string{
		"src/App.vue":          "<script lang=\"tsx\">\nimport Card from './Card'\nexport default { render: () => <Card/> }\n</script>\n<style src=\"./app.css\"></style>",
		"src/Card.vue":         "<script src=\"./card.ts\"></script>\n<template><Chip/></template>",
		"src/card.ts":          "",
		"src/app.css":          "",
		"components/Chip.vue":  "<template><i/></template>",
		"a.vue":                "<template><div></template>",
		"b.vue":                "<template lang=\"pug\">\ndiv\n</template>",
		"src/views/Broken.vue": "<script>\nconst = \n</script>",
	})
	for name, want := range map[string][]string{
		"src/App.vue":  {"src/Card.vue", "src/app.css"},
		"src/Card.vue": {"src/card.ts"},
	} {
		if f := p.Files[name]; !slices.Equal(f.Imports, want) || len(f.Signals) != 0 {
			t.Errorf("%s: %+v", name, f)
		}
	}
	for name, want := range map[string]string{"a.vue": "partial parse", "b.vue": "unsupported template", "src/views/Broken.vue": "partial parse"} {
		if f := p.Files[name]; !slices.Equal(f.Signals, []string{want}) {
			t.Errorf("%s: %v", name, f.Signals)
		}
	}
}

// Vue looks for a tag as written, in camelCase and in PascalCase. A variable such as "card"
// is not the component of <Card>, and a tag that is not of HTML can be a component.
func TestVueNames(t *testing.T) {
	p := mapped(t, map[string]string{
		"nuxt.config.ts":              "",
		"app/components/Card.vue":     "<template><i/></template>",
		"app/components/Hero.vue":     "<template><i/></template>",
		"app/components/Tabs.vue":     "<template><i/></template>",
		"app/components/UserCard.vue": "<template><i/></template>",
		"app/components/Button.vue":   "<template><i/></template>",
		"app/pages/index.vue": "<script setup>\nimport { hero as tabs } from './x'\nconst card = useCard()\nconst userCard = 'b'\n</script>\n" +
			"<template><Card :card=\"card\"/><hero/><Tabs/><user-card/><button/></template>",
	})
	want := []string{"app/components/Card.vue", "app/components/Hero.vue", "app/components/Tabs.vue"}
	if got := p.Files["app/pages/index.vue"].Imports; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// create-vue keeps the aliases in tsconfig.app.json, or in jsconfig.json without TypeScript.
func TestSplitConfig(t *testing.T) {
	p := mapped(t, map[string]string{
		"ts/tsconfig.json":      `{"files":[],"references":[{"path":"./tsconfig.node.json"},{"path":"./tsconfig.app.json"},{"path":"./lost.json"},{"path":"../js"}]}`,
		"ts/tsconfig.node.json": `{"compilerOptions":{}}`,
		"ts/tsconfig.app.json":  "{\n  // Comment\n  \"compilerOptions\": {\"paths\": {\"@/*\": [\"./src/*\"]}},\n}",
		"ts/src/App.vue":        "<script setup>\nimport Bar from '@/Bar.vue'\n</script>\n<template><Bar/></template>",
		"ts/src/Bar.vue":        "<template><i/></template>",
		"js/jsconfig.json":      `{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}`,
		"js/src/App.vue":        "<script setup>\nimport Bar from '@/Bar.vue'\n</script>\n<template><Bar/></template>",
		"js/src/Bar.vue":        "<template><i/></template>",
	})
	for _, dir := range []string{"ts", "js"} {
		if f := p.Files[dir+"/src/App.vue"]; !slices.Equal(f.Imports, []string{dir + "/src/Bar.vue"}) || len(f.External) != 0 {
			t.Errorf("%s: %+v", dir, f)
		}
	}
}
