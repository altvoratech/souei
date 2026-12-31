package preview

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/altvoratech/souei/internal/ui/css"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/tailwind"
)

var minWidth = regexp.MustCompile(`^@media (?:(?:only )?screen and )?\( ?(?:min-width ?: ?|width ?>= ?)([\d.]+)(px|rem|em) ?\)$`)

// cssVariant maps the conditions around a rule to a preview breakpoint. Themes,
// print, hover and other widths cannot be decided statically and return false.
func cssVariant(context []string) (string, bool) {
	variant := ""
	for _, c := range context {
		if strings.HasPrefix(c, "@layer") {
			continue
		}
		m := minWidth.FindStringSubmatch(c)
		if m == nil || variant != "" {
			return "", false
		}
		width, _ := strconv.ParseFloat(m[1], 64)
		if m[2] != "px" {
			width *= 16
		}
		variant = map[float64]string{640: "sm:", 768: "md:", 1024: "lg:", 1280: "xl:", 1536: "2xl:"}[width]
		if variant == "" {
			return "", false
		}
	}
	return variant, true
}

func resolvedStyle(g *graph.Graph, n *graph.Node) graph.Map {
	out := graph.Map{}
	classes := strings.Fields(n.Props["className"])
	byTag := func(sel string) bool {
		return sel == n.Tag || n.Tag == "body" && (sel == ":root" || strings.HasPrefix(sel, "@theme"))
	}
	byClass := func(sel string) bool { return strings.HasPrefix(sel, ".") && slices.Contains(classes, sel[1:]) }
	// Classes win over tags whatever the order; within each, the last rule wins.
	for _, matches := range []func(string) bool{byTag, byClass} {
		for _, r := range g.CSS {
			variant, ok := cssVariant(r.Context)
			if !ok || r.Scoped && r.File != n.Source.File || !slices.ContainsFunc(css.Split(r.Selector), matches) {
				continue
			}
			for k, v := range r.Rules {
				out[variant+k] = v
			}
		}
	}
	for k, v := range n.Style {
		if !strings.HasPrefix(v, "utility:") {
			out[k] = v
		}
	}
	for _, c := range classes {
		prefix, u := tailwind.Variant(c)
		if k, v, ok := strings.Cut(u, "-"); ok {
			if a, e := strconv.ParseFloat(v, 64); e == nil && a >= 0 && a < 10000 {
				prop := graph.Map{"p": "padding", "px": "padding-inline", "py": "padding-block", "pl": "padding-left", "pt": "padding-top", "m": "margin", "mb": "margin-bottom", "mt": "margin-top", "gap": "gap", "size": "width", "w": "width", "h": "height"}[k]
				if prop != "" {
					out[prefix+prop] = fmt.Sprintf("%grem", a/4)
					if k == "size" {
						out[prefix+"height"] = out[prefix+prop]
					}
				}
			}
			if (k == "bg" || k == "text") && !strings.ContainsAny(v, "[/") {
				prop := "color"
				if k == "bg" {
					prop = "background"
				}
				if v == "white" || v == "black" {
					out[prefix+prop] = v
				} else if v == "background" || v == "foreground" || v == "surface" {
					out[prefix+prop] = "var(--color-" + v + ")"
				}
			}
		}
		switch u {
		case "flex-row":
			out[prefix+"flex-direction"] = "row"
		case "items-center":
			out[prefix+"align-items"] = "center"
		case "object-center":
			out[prefix+"object-position"] = "center"
		case "grid-cols-2":
			out[prefix+"grid-template-columns"] = "repeat(2,minmax(0,1fr))"
		case "block":
			out[prefix+"display"] = "block"
		case "inset-x-0":
			out[prefix+"left"] = "0"
			out[prefix+"right"] = "0"
		case "left-0", "top-0", "bottom-0", "right-0":
			out[prefix+strings.TrimSuffix(u, "-0")] = "0"
		}
	}
	return out
}
