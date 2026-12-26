package cli

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/testkit"
	"github.com/altvoratech/souei/internal/ui/capture"
	"github.com/altvoratech/souei/internal/ui/store"
	"github.com/altvoratech/souei/internal/ui/uitest"
)

func TestUIComparison(t *testing.T) {
	if os.Getenv("UI_BROWSER") == "" {
		t.Skip()
	}
	a, b := t.TempDir(), t.TempDir()
	for dir, name := range map[string]string{a: "overlay", b: "split"} {
		mustRun(t, "ui", "scan", testkit.Dir(t, uitest.Sample(t, name)), "--out", dir)
		var buf bytes.Buffer
		img := image.NewRGBA(image.Rect(0, 0, 1, 1))
		if dir == a {
			img.Set(0, 0, color.White)
		}
		png.Encode(&buf, img)
		if e := files.EmitJSON(filepath.Join(dir, "1x1.json"), capture.Snapshot{Version: 1, Viewport: "1x1", PNG: buf.Bytes()}); e != nil {
			t.Fatal(e)
		}
	}
	for _, visual := range []bool{false, true} {
		file := filepath.Join(t.TempDir(), "compare.html")
		args := []string{"ui", "export", "--out", file}
		js := `(()=>{Array.from(tree.children).find(b=>b.textContent.includes('hero.1.composition')).click();return info.textContent.includes("CRITICAL")&&info.textContent.includes("two-column")})()`
		if visual {
			args = append(args, "--visual", "--reference", a, "--target", b, "--views", "1x1")
			js = `(()=>{tree.firstChild.click();document.querySelector('nav button').click();return info.textContent.includes("pixels")&&canvas.querySelectorAll("img").length===2&&canvas.lastChild.style.clipPath!==""})()`
		} else {
			args = append(args, "--reference", store.IndexPath(a), "--target", store.IndexPath(b))
		}
		mustRun(t, args...)
		ctx, cancel := chromedp.NewContext(context.Background())
		defer cancel()
		var ok bool
		if e := chromedp.Run(ctx, chromedp.Navigate("file://"+file), chromedp.Evaluate(js, &ok)); e != nil || !ok {
			t.Fatal(e, ok)
		}
	}
}

func TestPreviewChrome(t *testing.T) {
	if os.Getenv("UI_BROWSER") == "" {
		t.Skip()
	}
	out := t.TempDir()
	mustRun(t, "ui", "scan", testkit.Dir(t, uitest.Sample(t, "overlay")), "--out", out)
	for _, m := range []string{"wireframe", "reconstructed"} {
		mustRun(t, "ui", "preview", "/", "--mode", m, "--input", store.IndexPath(out))
		ctx, cancel := chromedp.NewContext(context.Background())
		defer cancel()
		var ok bool
		if e := chromedp.Run(ctx, chromedp.Navigate("file://"+filepath.Join(out, "ui/previews/home.html")), chromedp.Evaluate(`Array.from(document.querySelectorAll('section>*')).filter(n=>getComputedStyle(n).position==='absolute'&&n.getBoundingClientRect().x===0).length===3`, &ok)); e != nil || !ok {
			t.Fatal(e, ok)
		}
	}
}

func TestUIVerify(t *testing.T) {
	if os.Getenv("UI_BROWSER") == "" {
		t.Skip()
	}
	a := "<main style='width:100px;font-size:12px;color:red'>Text</main>"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(a))
	}))
	defer srv.Close()
	d := t.TempDir()
	file := filepath.Join(d, "preview.html")
	if e := os.WriteFile(file, []byte(a), 0600); e != nil {
		t.Fatal(e)
	}
	mustRun(t, "ui", "verify", "--url", srv.URL, "--preview", file, "--views", "390x844")
	if e := capture.Capture(srv.URL, "390x844", d); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(file, []byte("<main style='width:220px;font-size:28px;color:blue'>Text</main>"), 0600); e != nil {
		t.Fatal(e)
	}
	out := filepath.Join(d, "diff.json")
	if runUI([]string{"verify", "--reference", d, "--preview", file, "--views", "390x844", "--out", out}) == nil {
		t.Fatal("false pass")
	}
	b, e := os.ReadFile(out)
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"geometry", "typography", "style", "pixels"} {
		if !strings.Contains(string(b), k) {
			t.Fatal(k, string(b))
		}
	}
}

func TestUIViewerNavigation(t *testing.T) {
	if os.Getenv("UI_BROWSER") == "" {
		t.Skip("UI_BROWSER=1")
	}
	root, out := uitest.Project(t)
	loop := filepath.Join(root, "app/loop")
	if e := os.Mkdir(loop, 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(loop, "page.tsx"), []byte(`export default function Loop({ ok }) { if (!ok) return <p>Vazio</p>; return <div>{/* nota interna */}<Loop/></div> }`), 0600); e != nil {
		t.Fatal(e)
	}
	mustRun(t, "ui", "scan", root)
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, end := context.WithTimeout(ctx, 20*time.Second)
	defer end()
	if e := chromedp.Run(ctx, chromedp.Navigate("file://"+filepath.Join(out, "souei.html")), chromedp.Evaluate(`document.getElementById('tab-btn-interface').click()`, nil)); e != nil {
		t.Fatal(e)
	}
	// The page opens on "/", with the page inside the layout and the card opened around its JSX.
	outline := `[...canvas.querySelectorAll('.node-row')].map(r=>r.dataset.path.split('.').length+r.querySelector('.name').textContent).join('|')`
	for _, c := range []struct{ name, js, want string }{
		{"first route", `canvas.querySelector('h2').textContent`, "/"},
		{"layout, page and slot", outline, `1Layout|2<body>|3<nav>|3Page|4<main>|5if open|6<Card>|7<section>|8<h2>|9{title}|8“Texto interno”|5if open|6<b>|7“sim”|6<i>|7“não”|5for each item of items|6<Card>|7<section>|8<h2>|9{title}`},
		{"text filter", `(()=>{[...canvas.querySelectorAll('.chips button')][0].click();const s=canvas.textContent;[...canvas.querySelectorAll('.chips button')][0].click();return String(s.includes('Texto interno'))+canvas.textContent.includes('Texto interno')})()`, "falsetrue"},
		{"text search", `(()=>{search.value='texto interno';search.dispatchEvent(new Event('input'));return [...tree.querySelectorAll('[data-key]')].map(b=>b.dataset.key).join()})()`, "app/page.tsx#Page"},
		{"open a result", `(()=>{tree.querySelector('.hit').click();return canvas.querySelector('h2').textContent+' '+canvas.querySelector('.chosen .name').textContent})()`, "app/page.tsx#Page “Texto interno”"},
		{"no route filter", `(()=>{search.value='';[...document.querySelectorAll('#scope button')].find(b=>b.textContent==='No route').click();return [...tree.querySelectorAll('[data-key]')].map(b=>b.dataset.key).join()})()`, "ui/old/gone.tsx#Gone"},
		{"recursion and comment", `(()=>{[...document.querySelectorAll('#scope button')].find(b=>b.textContent==='All').click();tree.querySelector('[data-key="/loop"]').click();return ` + outline + `+canvas.querySelectorAll('.b-red').length+canvas.textContent.includes('nota interna')})()`, "1Layout|2<body>|3<nav>|3Loop|4if !ok|5<p>|6“Vazio”|4<div>|5<Loop>1false"},
		{"early return", `[...canvas.querySelectorAll('.node-row')].filter(r=>r.querySelector('.b-amber')).map(r=>r.querySelector('.name').textContent+' '+[...r.querySelectorAll('.b-amber')].map(b=>b.textContent).join()).join('|')`, "if !ok returns here|<p> then|<div> else"},
		{"used by", `(()=>{tree.querySelector('[data-key="ui/card.tsx#Card"]').click();return String(info.textContent.includes('Used byapp/page.tsx#Page'))})()`, "true"},
		{"diagnostic leads to node", `(()=>{document.querySelector('[data-tab=issues]').click();const d=[...canvas.querySelectorAll('details')].find(d=>d.textContent.startsWith('run-time condition'));d.open=true;d.ontoggle();d.querySelector('.link').click();return canvas.querySelector('.chosen .name').textContent})()`, "if !ok"},
		// Both maps are one page: a component leads to its file, and the file back to it.
		{"component to file", `(()=>{tree.querySelector('[data-key="ui/card.tsx#Card"]').click();info.querySelector('.link').click();return location.hash+' '+document.querySelector('.node-row.selected .name').textContent})()`, "#tree card.tsx"},
		{"file to component", `(()=>{info.querySelector('[data-component]').click();return String(document.body.classList.contains('tab-interface'))+' '+canvas.querySelector('h2').textContent+' '+info.querySelector('h2').textContent})()`, "true ui/card.tsx#Card Card"},
		{"same search", `(()=>{search.value='card.tsx';search.dispatchEvent(new Event('input'));const n=tree.querySelectorAll('[data-key]').length;document.getElementById('tab-btn-tree').click();return n+' '+document.querySelectorAll('#tree-root .caret').length})()`, "1 5"},
	} {
		var got string
		if e := chromedp.Run(ctx, chromedp.Evaluate(c.js, &got)); e != nil || got != c.want {
			t.Fatalf("%s:\n got %s\nwant %s\n%v", c.name, got, c.want, e)
		}
	}
}

func TestUIViewer(t *testing.T) {
	if os.Getenv("UI_BROWSER") == "" {
		t.Skip("UI_BROWSER=1")
	}
	out := t.TempDir()
	mustRun(t, "ui", "scan", testkit.Dir(t, uitest.Sample(t, "overlay")), "--out", out)
	mustRun(t, "ui", "export", "--input", store.IndexPath(out))
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, end := context.WithTimeout(ctx, 15*time.Second)
	defer end()
	var info string
	if e := chromedp.Run(ctx, chromedp.Navigate("file://"+filepath.Join(out, "souei-ui.html")), chromedp.Evaluate(`document.querySelector('#canvas .badge.b-purple').closest('.node-row').click()`, nil), chromedp.Text("#info", &info, chromedp.ByQuery)); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(info, "app/page.tsx:1") || !strings.Contains(info, "layered") {
		t.Fatal(info)
	}
	var ok bool
	if e := chromedp.Run(ctx, chromedp.Evaluate(`(()=>{const tab=id=>document.querySelector('[data-tab='+id+']').click();if(!document.querySelector('#canvas .chosen')||!info.textContent.includes('Layers'))return false;tab('blocks');document.querySelector('#canvas .box .box .box').click();if(!info.textContent.includes('<img>'))return false;tab('tokens');if(!canvas.textContent.includes('No CSS tokens'))return false;tab('issues');return canvas.textContent.includes('missing')&&canvas.textContent.includes('/cover.png')})()`, &ok)); e != nil || !ok {
		t.Fatal(e, ok)
	}
}

func TestUIVisual(t *testing.T) {
	if os.Getenv("UI_BROWSER") == "" {
		t.Skip("UI_BROWSER=1")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.URL.Path == "/b" {
			fmt.Fprint(w, "<div style='width:300px;background:blue'>Test</div>")
			return
		}
		fmt.Fprint(w, "<main style='width:240px;background:red'>Test</main>")
	}))
	defer server.Close()
	a, b := t.TempDir(), t.TempDir()
	views := "390x844,1366x768"
	for dir, path := range map[string]string{a: "/a", b: "/b"} {
		if e := runUI([]string{"capture", "--url", server.URL + path, "--views", views, "--out", dir}); e != nil {
			t.Fatal(e)
		}
	}
	d, e := capture.Diff(a, b, views)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range strings.Split(views, ",") {
		for _, key := range []string{"structure", "geometry", "style", "pixels"} {
			found := false
			for _, item := range d {
				found = found || strings.HasPrefix(item.Key, v+"."+key)
			}
			if !found {
				t.Fatal(v, key, d)
			}
		}
	}
	if e = runUI([]string{"check", "--visual", "--reference", a, "--target", a, "--views", views}); e != nil {
		t.Fatal(e)
	}
	if e = runUI([]string{"check", "--visual", "--reference", a, "--target", b, "--views", views}); e == nil {
		t.Fatal("false pass")
	}
}
