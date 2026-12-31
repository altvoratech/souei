package extract

import (
	"maps"
	"path"
	"strings"

	"github.com/altvoratech/souei/internal/ui/css"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/tailwind"
)

func styles(n *graph.Node) {
	raw := n.Props["className"]
	if strings.HasPrefix(raw, "{") {
		n.Style["unresolved"] = raw
	} else {
		for _, c := range strings.Fields(raw) {
			variant, base := tailwind.Variant(c)
			for k, v := range tailwind.Utility(base) {
				n.Style[variant+k] = v
			}
		}
	}
	if raw := n.Props[":class"]; raw != "" {
		n.Style["unresolved"] = raw
	}
	if raw := n.Props[":style"]; raw != "" {
		n.Style["inline-expression"] = raw
	}
	inline, sfc := n.Props["style"], path.Ext(n.Source.File) == ".vue"
	if inline == "" {
		return
	}
	if isHTML(n.Source.File) || sfc && !strings.HasPrefix(inline, "{") {
		for _, r := range css.Parse("", "x{"+inline+"}") {
			maps.Copy(n.Style, r.Rules)
		}
	} else if !sfc && strings.HasPrefix(inline, "{{") {
		for _, p := range strings.Split(strings.Trim(inline, "{}"), ",") {
			k, v, ok := strings.Cut(p, ":")
			if ok {
				n.Style[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), "\"'")
			}
		}
	} else {
		n.Style["inline-expression"] = inline
	}
}
