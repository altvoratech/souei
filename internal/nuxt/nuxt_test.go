package nuxt

import (
	"maps"
	"reflect"
	"slices"
	"testing"
)

var app = App{Dir: ".", Src: "app"}

func TestFind(t *testing.T) {
	for _, c := range []struct {
		name  string
		files []string
		want  []App
	}{
		{"sources in app", []string{"nuxt.config.ts", "app/app.vue"}, []App{{".", "app"}}},
		{"sources next to the config", []string{"web/nuxt.config.ts", "web/pages/index.vue", "web/app/router.options.ts"}, []App{{"web", "web"}}},
		{"nested, deepest first", []string{"nuxt.config.js", "docs/nuxt.config.mjs", "docs/app/app.vue"}, []App{{"docs", "docs/app"}, {".", "."}}},
		{"no Nuxt", []string{"src/App.vue", "nuxt.config.ts.bak"}, nil},
	} {
		if got := Find(c.files); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	apps := []App{{"docs", "docs/app"}, {".", "."}}
	if a, ok := Of(apps, "docs/app/pages/a.vue"); !ok || a != apps[0] {
		t.Error(a, ok)
	}
	if a, ok := Of(apps, "docs-old/a.vue"); !ok || a != apps[1] {
		t.Error(a, ok)
	}
	if a, ok := Of(apps[:1], "src/a.vue"); ok {
		t.Error(a)
	}
}

func TestComponents(t *testing.T) {
	got := app.Components([]string{
		"app/components/MediaCard.vue",
		"app/components/base/BaseButton.vue",
		"app/components/base/foo/Button.vue",
		"app/components/user/index.vue",
		"app/components/(x)/global/Tip.vue",
		"app/components/global/Toast.vue",
		"app/components/Map.server.vue",
		"app/components/Map.client.vue",
		"app/components/z/Chip.vue",
		"app/components/ZChip.tsx",
		"app/components/MediaCard.nuxt.test.ts",
		"app/other/Lost.vue",
	})
	want := map[string][]string{
		"MediaCard":     {"app/components/MediaCard.vue"},
		"BaseButton":    {"app/components/base/BaseButton.vue"},
		"BaseFooButton": {"app/components/base/foo/Button.vue"},
		"User":          {"app/components/user/index.vue"},
		"GlobalTip":     {"app/components/(x)/global/Tip.vue"},
		"Toast":         {"app/components/global/Toast.vue"},
		"Map":           {"app/components/Map.server.vue", "app/components/Map.client.vue"},
		"ZChip":         {"app/components/ZChip.tsx"}, // The first one, as in Nuxt.
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v\nwant %v", got, want)
	}
}

func TestConventions(t *testing.T) {
	for file, want := range map[string]string{
		"app/pages/index.vue":              "/",
		"app/pages/[type]/[id].vue":        "/[type]/[id]",
		"app/pages/(site)/sobre/index.vue": "/sobre",
		"app/pages/person.vue":             "/person",
		"app/pages/index.nuxt.test.ts":     "",
		"app/components/index.vue":         "",
	} {
		if got, ok := app.Route(file); got != want || ok != (want != "") {
			t.Errorf("route of %s: %q %t", file, got, ok)
		}
	}
	for file, want := range map[string]string{
		"app/layouts/default.vue":     "default",
		"app/layouts/MyShell.vue":     "my-shell",
		"app/layouts/admin/index.vue": "admin",
		"app/pages/default.vue":       "",
	} {
		if got, ok := app.Layout(file); got != want || ok != (want != "") {
			t.Errorf("layout of %s: %q %t", file, got, ok)
		}
	}
	for url, want := range map[string]string{
		"~/assets/a.png": "app/assets/a.png", "@/a.png": "app/a.png", "~~/x.png": "x.png", "@@/x.png": "x.png",
		"/a.png": "", "a.png": "", "@nuxt/ui": "",
	} {
		if got := app.Resolve(url); got != want {
			t.Errorf("%s: %q, want %q", url, got, want)
		}
	}
	for file, want := range map[string]bool{
		"app/app.vue": true, "app/error.vue": true, "app/layouts/default.vue": true, "app/plugins/a.ts": true,
		"app/middleware/auth.ts": true, "server/api/[...path].ts": true, "server/routes/a.ts": true,
		"server/utils/errors.ts": false, "app/utils/media.ts": false, "app/components/app.vue": false, "layouts/default.vue": false,
	} {
		if got := app.Entry(file); got != want {
			t.Errorf("entry %s: %t", file, got)
		}
	}
	aliases := App{Dir: "web", Src: "web/app"}.Aliases()
	if !slices.Equal(aliases["~/*"], []string{"web/app/*"}) || !slices.Equal(aliases["@@"], []string{"web"}) || !slices.Equal(aliases["#shared/*"], []string{"web/shared/*"}) || len(aliases) != 12 {
		t.Error(slices.Sorted(maps.Keys(aliases)), aliases)
	}
}
