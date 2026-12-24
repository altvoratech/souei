package extract

import (
	"strings"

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
	inline := n.Props["style"]
	if strings.HasPrefix(inline, "{{") {
		for _, p := range strings.Split(strings.Trim(inline, "{}"), ",") {
			k, v, ok := strings.Cut(p, ":")
			if ok {
				n.Style[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), "\"'")
			}
		}
	} else if inline != "" {
		n.Style["inline-expression"] = inline
	}
}
