package extract_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/ui/uitest"
)

func TestNuxtRoutes(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"nuxt.config.ts":             "",
		"app/app.vue":                "<template><UApp><NuxtLayout><NuxtPage/></NuxtLayout></UApp></template>",
		"app/error.vue":              "<template><NuxtLayout><p/></NuxtLayout><NuxtLayout name=\"admin\"/><NuxtLayout :name=\"x\"/></template>",
		"app/layouts/default.vue":    "<template><main><slot/></main></template>",
		"app/layouts/admin.vue":      "<template><aside><slot/></aside></template>",
		"app/pages/index.vue":        "<template><Hero/><img src=\"~/assets/a.png\"><img src=\"/b.png\"></template>",
		"app/pages/[type]/[id].vue":  "<script setup>definePageMeta({ title: 'x', layout: 'admin' })</script><template><p/></template>",
		"app/pages/person.vue":       "<script setup>definePageMeta({ layout: false })</script><template><div><NuxtPage/></div></template>",
		"app/pages/person/index.vue": "<template><ul/></template>",
		"app/pages/person/edit.vue":  "<script setup>definePageMeta({ layout: 'admin' })</script><template><ol/></template>",
		"app/pages/late.vue":         "<script setup>const n = 'a'; definePageMeta({ layout: n })</script><template><ul/></template>",
		"app/pages/typo.vue":         "<script setup>definePageMeta({ layout: 'adm' })</script><template><ul/></template>",
		"app/components/Hero.vue":    "<template><h1>oi</h1></template>",
		"app/page.vue":               "<template><i/></template>",
		"app/assets/a.png":           "a",
		"public/b.png":               "b",
	})
	const app, admin = "app/app.vue#app", "app/layouts/admin.vue#admin"
	want := map[string][]string{
		"/":            {app, "app/layouts/default.vue#default", "app/pages/index.vue#index"},
		"/[type]/[id]": {app, admin, "app/pages/[type]/[id].vue#[id]"},
		"/person":      {app, "app/pages/person.vue#person", "app/pages/person/index.vue#index"},
		"/person/edit": {app, admin, "app/pages/person.vue#person", "app/pages/person/edit.vue#edit"},
		"/late":        {app, "app/pages/late.vue#late"},
		"/typo":        {app, "app/pages/typo.vue#typo"},
	}
	if !reflect.DeepEqual(g.Routes, want) {
		t.Errorf("%v\nwant %v", g.Routes, want)
	}
	if !slices.Contains(g.Select("/"), "app/components/Hero.vue#Hero") {
		t.Error(g.Select("/"))
	}
	if !slices.Equal(g.Warnings, []string{"app/pages/late.vue: layout decided at run time", "app/pages/typo.vue: layout not found: adm"}) {
		t.Errorf("%q", g.Warnings)
	}
	for src, dest := range map[string]string{"~/assets/a.png": "app/assets/a.png", "/b.png": "public/b.png"} {
		if got := g.Assets["app/pages/index.vue → "+src]; !strings.HasPrefix(got, dest+" sha256:") {
			t.Errorf("%s: %s", src, got)
		}
	}
	for i, target := range []string{"app/layouts/default.vue#default", admin, ""} {
		if n := g.Components["app/error.vue#error"].Children[i]; n.Target != target {
			t.Errorf("%+v", n)
		}
	}
	for _, d := range g.Validate() {
		if d.Level == "ERROR" {
			t.Error(d)
		}
	}
}

func TestNuxtRootOnly(t *testing.T) {
	for name, c := range map[string]struct {
		files map[string]string
		want  map[string][]string
	}{
		"no pages": {
			map[string]string{"nuxt.config.ts": "", "app.vue": "<template><NuxtLayout><p/></NuxtLayout></template>", "layouts/default.vue": "<template><slot/></template>"},
			map[string][]string{"/": {"app.vue#app"}},
		},
		"root without layouts": {
			map[string]string{"nuxt.config.ts": "", "app.vue": "<template><NuxtPage/></template>", "layouts/default.vue": "<template><slot/></template>", "pages/a.vue": "<template><p/></template>"},
			map[string][]string{"/a": {"app.vue#app", "pages/a.vue#a"}},
		},
		"no root": {
			map[string]string{"web/nuxt.config.ts": "", "web/layouts/default.vue": "<template><slot/></template>", "web/pages/a.vue": "<template><p/></template>"},
			map[string][]string{"/a": {"web/layouts/default.vue#default", "web/pages/a.vue#a"}},
		},
		"Vue alone": {
			map[string]string{"app/page.vue": "<template><p/></template>", "app/pages/a.vue": "<template><p/></template>"},
			map[string][]string{},
		},
	} {
		if g := uitest.Graph(t, c.files); !reflect.DeepEqual(g.Routes, c.want) {
			t.Errorf("%s: %v, want %v", name, g.Routes, c.want)
		}
	}
	g := uitest.Graph(t, map[string]string{"nuxt.config.ts": "", "app.vue": "<template><NuxtLayout><p/></NuxtLayout></template>", "layouts/default.vue": "<template><slot/></template>"})
	if n := g.Components["app.vue#app"].Children[0]; n.Target != "layouts/default.vue#default" || n.Kind != "instance" {
		t.Errorf("%+v", n)
	}
}

func TestVueAssets(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"src/a.vue": "<template><p><img src=\"@/a.png\"><img src=\"~b.png\"><img src=\"./c.png\"><img src=\"./d.png\"></p></template>",
		"src/c.png": "c",
	})
	for src, want := range map[string]string{"@/a.png": "dynamic", "~b.png": "dynamic", "./d.png": "missing: src/d.png"} {
		if got := g.Assets["src/a.vue → "+src]; got != want {
			t.Errorf("%s: %s, want %s", src, got, want)
		}
	}
}

// Routes have no application in their name, so the first one keeps the route and the others
// are reported.
func TestRoutesOfManyApps(t *testing.T) {
	g := uitest.Graph(t, map[string]string{
		"apps/web/app/layout.tsx":           "export default function Layout({ children }) { return <main>{children}</main> }",
		"apps/web/app/page.tsx":             "export default function Page() { return <p/> }",
		"apps/docs/nuxt.config.ts":          "",
		"apps/docs/app/app.vue":             "<template><NuxtLayout><NuxtPage/></NuxtLayout></template>",
		"apps/docs/app/layouts/default.vue": "<template><slot/></template>",
		"apps/docs/app/pages/index.vue":     "<template><p/></template>",
		"apps/docs/app/pages/guide.vue":     "<template><p/></template>",
	})
	want := map[string][]string{
		"/":      {"apps/web/app/layout.tsx#Layout", "apps/web/app/page.tsx#Page"},
		"/guide": {"apps/docs/app/app.vue#app", "apps/docs/app/layouts/default.vue#default", "apps/docs/app/pages/guide.vue#guide"},
	}
	if !reflect.DeepEqual(g.Routes, want) {
		t.Errorf("got %v, want %v", g.Routes, want)
	}
	if w := "apps/docs/app/pages/index.vue: route / belongs to apps/web/app/page.tsx"; !slices.Contains(g.Warnings, w) {
		t.Errorf("%q not in %q", w, g.Warnings)
	}
}
