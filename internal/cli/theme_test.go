package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"

	"github.com/altvoratech/souei/internal/ui/store"
	"github.com/altvoratech/souei/internal/ui/uitest"
)

// The pages follow the system until the reader picks a theme, which stays after a reload.
func TestThemeButton(t *testing.T) {
	if os.Getenv("UI_BROWSER") == "" {
		t.Skip("UI_BROWSER=1")
	}
	root, out := uitest.Project(t)
	mustRun(t, "scan", root)
	mustRun(t, "ui", "export", "--input", store.IndexPath(out))
	for _, page := range []string{"souei.html", "souei-ui.html"} {
		ctx, cancel := chromedp.NewContext(context.Background())
		defer cancel()
		ctx, end := context.WithTimeout(ctx, 20*time.Second)
		defer end()
		dark := emulation.SetEmulatedMedia().WithFeatures([]*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: "dark"}})
		if e := chromedp.Run(ctx, dark, chromedp.Navigate("file://"+filepath.Join(out, page)), chromedp.Evaluate(`localStorage.clear()`, nil), chromedp.Reload()); e != nil {
			t.Fatal(e)
		}
		// The scroll bars and the native controls follow color-scheme, not the colors.
		look := `(()=>{const s=getComputedStyle(document.documentElement);return document.getElementById('theme').textContent+' '+getComputedStyle(document.body).backgroundColor+' '+s.colorScheme})()`
		for i, want := range []string{
			"Theme: system rgb(15, 19, 38) light dark",
			"Theme: light rgb(250, 249, 245) light",
			"Theme: dark rgb(15, 19, 38) dark",
			"Theme: system rgb(15, 19, 38) light dark",
		} {
			for _, step := range []chromedp.Action{chromedp.Tasks{}, chromedp.Reload()} {
				var got string
				if e := chromedp.Run(ctx, step, chromedp.Evaluate(look, &got)); e != nil || got != want {
					t.Fatalf("%s, step %d:\n got %s\nwant %s\n%v", page, i, got, want, e)
				}
			}
			if e := chromedp.Run(ctx, chromedp.Evaluate(`document.getElementById('theme').click()`, nil)); e != nil {
				t.Fatal(e)
			}
		}
	}
}
