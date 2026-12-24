// Package tailwind translates the utility classes that affect layout.
package tailwind

import (
	"strings"
)

// Variant splits "md:hover:p-3" into "md:hover:" and "p-3".
func Variant(c string) (string, string) {
	prefix, _, _ := strings.Cut(c, "[")
	i := strings.LastIndex(prefix, ":") + 1
	return c[:i], c[i:]
}

var utilities = map[string]string{"absolute": "position", "relative": "position", "fixed": "position", "sticky": "position", "grid": "display", "flex": "display", "hidden": "display", "flex-col": "flex-direction", "font-extrabold": "font-weight", "justify-between": "justify-content", "object-cover": "object-fit", "overflow-hidden": "overflow", "inset-0": "inset"}

// Utility returns the CSS of a class, or nil. Values that depend on the theme keep the
// class name after "utility:".
func Utility(c string) map[string]string {
	if k := utilities[c]; k != "" {
		v := map[string]string{"flex-col": "column", "hidden": "none", "font-extrabold": "800", "justify-between": "space-between", "object-cover": "cover", "overflow-hidden": "hidden", "inset-0": "0"}[c]
		if v == "" {
			v = c
		}
		return map[string]string{k: v}
	}
	if c == "size-full" {
		return map[string]string{"width": "100%", "height": "100%"}
	}
	for _, p := range []string{"max-w", "min-h", "grid-cols", "h", "w", "text", "tracking", "leading", "bg", "object", "p", "pl", "pt", "gap", "z", "top", "left"} {
		if !strings.HasPrefix(c, p+"-") {
			continue
		}
		v := strings.TrimPrefix(c, p+"-")
		k := map[string]string{"max-w": "max-width", "min-h": "min-height", "grid-cols": "columns", "h": "height", "w": "width", "text": "color", "tracking": "letter-spacing", "leading": "line-height", "bg": "background", "object": "object-position", "p": "padding", "pl": "padding-left", "pt": "padding-top", "gap": "gap", "z": "z-index", "top": "top", "left": "left"}[p]
		if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
			v = strings.ReplaceAll(v[1:len(v)-1], "_", " ")
			if p == "text" && !strings.HasPrefix(v, "#") && !strings.HasPrefix(v, "rgb") {
				k = "font-size"
			}
		} else if v == "full" {
			v = "100%"
		} else if p != "grid-cols" {
			v = "utility:" + c
		}
		return map[string]string{k: v}
	}
	return nil
}
