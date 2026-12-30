// Package preview rebuilds an approximate page from the interface map.
package preview

import (
	"encoding/base64"
	"fmt"
	"html"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/tailwind"
)

var safeProp = regexp.MustCompile(`^(--[a-zA-Z0-9_-]+|[a-z][a-z-]*)$`)

var safeValue = regexp.MustCompile(`^[a-zA-Z0-9 ,.#()/%_+'"-]+$`)

// HTML renders a route as wireframe, reconstructed or captured, which shows shot.
func HTML(g *graph.Graph, route, region, mode string, images graph.Map, shot []byte) (string, error) {
	head := `<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; font-src data:; style-src 'unsafe-inline'"><title>Souei · ` + html.EscapeString(mode) + `</title>`
	if mode == "captured" {
		if len(shot) == 0 {
			return "", fmt.Errorf("missing snapshot")
		}
		return head + `<body style="margin:0"><img style="max-width:100%" src="data:image/png;base64,` + base64.StdEncoding.EncodeToString(shot) + `">`, nil
	}
	if mode != "wireframe" && mode != "reconstructed" {
		return "", fmt.Errorf("invalid mode: %s", mode)
	}
	nodes, warnings, e := expandRoute(g, route, region)
	if e != nil {
		return "", e
	}
	var css, body strings.Builder
	css.WriteString("*{box-sizing:border-box;margin:0}img{display:block}body{font-family:sans-serif}")
	var render func(*element)
	i := 0
	render = func(n *element) {
		if n.Tag == "" {
			body.WriteString(html.EscapeString(n.Text))
			return
		}
		tag := n.Tag
		if !slices.Contains(strings.Fields("div main section article header footer nav aside p h1 h2 h3 h4 h5 h6 ul li ol span img strong em small a button label input figure figcaption br"), tag) {
			tag = "div"
		}
		i++
		id := fmt.Sprintf("n%d", i)
		body.WriteString("<" + tag + " id=" + id + " data-node=\"" + html.EscapeString(n.ID) + "\"")
		if tag == "img" && images[n.Asset] != "" {
			body.WriteString(` src="` + html.EscapeString(images[n.Asset]) + `"`)
		}
		if tag == "input" {
			body.WriteString(` disabled value="` + html.EscapeString(n.Text) + `" placeholder="` + html.EscapeString(n.placeholder) + `"`)
		}
		body.WriteString(">")
		for _, variant := range []string{"", "sm:", "md:", "lg:", "xl:", "2xl:"} {
			var rule strings.Builder
			for _, key := range slices.Sorted(maps.Keys(n.Style)) {
				prefix, prop := tailwind.Variant(key)
				v := n.Style[key]
				if prefix != variant || !safeProp.MatchString(prop) || !safeValue.MatchString(v) || strings.Contains(strings.ToLower(v), "url(") || prop == "columns" {
					continue
				}
				if mode == "wireframe" && (strings.Contains(prop, "background") || prop == "color") {
					continue
				}
				rule.WriteString(prop + ":" + v + ";")
			}
			if rule.Len() == 0 {
				continue
			}
			if variant != "" {
				css.WriteString("@media(min-width:" + graph.Map{"sm:": "640", "md:": "768", "lg:": "1024", "xl:": "1280", "2xl:": "1536"}[variant] + "px){")
			}
			css.WriteString("#" + id + "{" + rule.String() + "}")
			if variant != "" {
				css.WriteString("}")
			}
		}
		if tag != "img" && tag != "br" && tag != "input" {
			for _, c := range n.Children {
				render(c)
			}
			body.WriteString("</" + tag + ">")
		}
	}
	for _, n := range nodes {
		render(n)
	}
	if mode == "wireframe" {
		css.WriteString("[data-node]{outline:1px dashed #386998;color:#335;background:#91b4dd22}img{opacity:.15}")
	}
	return head + "<style>" + css.String() + "</style><body>" + body.String() + "<template id=unresolved>" + html.EscapeString(strings.Join(warnings, "\n")) + "</template>", nil
}

// FileName names the preview of a route.
func FileName(route string) string {
	name := strings.Trim(route, "/")
	if name == "" {
		name = "home"
	}
	return filepath.Base(strings.ReplaceAll(name, "/", "-")) + ".html"
}
