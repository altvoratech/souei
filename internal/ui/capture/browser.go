// Package capture renders pages in Chromium and compares the results.
package capture

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"

	"github.com/altvoratech/souei/internal/files"
)

// DefaultViews are the screen sizes used without --views.
const DefaultViews = "390x844,768x1024,1366x768,1440x900,1920x1080"

// Size parses a view such as 390x844.
func Size(v string) (int64, int64, error) {
	a, b, _ := strings.Cut(v, "x")
	w, _ := strconv.ParseInt(a, 10, 32)
	h, _ := strconv.ParseInt(b, 10, 32)
	if w < 1 || w > 4096 || h < 1 || h > 4096 || fmt.Sprintf("%dx%d", w, h) != v {
		return 0, 0, fmt.Errorf("viewport inválida: %s", v)
	}
	return w, h, nil
}

// Capture saves an image and the computed boxes of address for each view in dir.
func Capture(address, views, dir string) error {
	u, e := url.Parse(address)
	if e != nil || u.Host == "" || u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("use --url http(s)://...")
	}
	if e = os.MkdirAll(dir, 0755); e != nil {
		return e
	}
	for _, v := range strings.Split(views, ",") {
		w, h, e := Size(v)
		if e != nil {
			return e
		}
		s := Snapshot{Version: 1, Viewport: v}
		ctx, cancel := chromedp.NewContext(context.Background())
		ctx, end := context.WithTimeout(ctx, 40*time.Second)
		e = chromedp.Run(ctx, chromedp.EmulateViewport(w, h), chromedp.Navigate(address), chromedp.WaitReady("body", chromedp.ByQuery),
			chromedp.Evaluate(`(async()=>{let style=document.createElement('style');style.textContent='*,*::before,*::after{animation:none!important;transition:none!important;caret-color:transparent!important}';document.head.append(style);await document.fonts.ready;await Promise.all(Array.from(document.images,i=>i.loading==='lazy'?null:i.decode().catch(()=>null)));await new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)));return true})()`, nil, func(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) }),
			chromedp.Evaluate(domScript, &s.DOM), chromedp.CaptureScreenshot(&s.PNG))
		end()
		cancel()
		if e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(dir, v+".png"), s.PNG, 0644); e != nil {
			return e
		}
		if e = files.EmitJSON(filepath.Join(dir, v+".json"), s); e != nil {
			return e
		}
	}
	return nil
}

const domScript = `Array.from(document.body.querySelectorAll('*')).filter(el=>el.getClientRects().length).map(el=>{
 let r=el.getBoundingClientRect(),s=getComputedStyle(el), Style={}, Path=[];
 for(let p=el;p!==document.body;p=p.parentElement)Path.unshift(Array.prototype.indexOf.call(p.parentElement.children,p));
 for(let k of ['display','position','backgroundColor','backgroundImage','color','fontFamily','fontSize','fontWeight','lineHeight','letterSpacing','objectFit','overflow','opacity','zIndex','padding','gap','transform','visibility'])Style[k]=s[k];
 return {Tag:el.localName,Path:Path.join('.'),Rect:[r.x,r.y,r.width,r.height],Style}
})`
