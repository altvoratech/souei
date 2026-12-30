package contract

import (
	"maps"
	"slices"
	"strings"

	"github.com/altvoratech/souei/internal/diag"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/tailwind"
)

// Compare returns what a requires and b does not meet.
func Compare(a, b Contract) []diag.Difference {
	var out []diag.Difference
	for _, k := range slices.Sorted(maps.Keys(a.Required)) {
		v, ok := b.Required[k]
		if ok && a.Required[k] == v {
			continue
		}
		if ok && strings.HasSuffix(k, ".className") && stylesExplain(k, a.Required, b.Required) {
			continue
		}
		level := "HIGH"
		if !ok || strings.HasSuffix(k, ".composition") {
			level = "CRITICAL"
		}
		if !ok {
			v = "<missing>"
		}
		out = append(out, diag.Difference{Severity: level, Key: k, Expected: a.Required[k], Observed: v})
	}
	return out
}

// Report a utility change once, under the property it changed. Keep the class
// difference if either side has a custom class or the style was overridden.
func stylesExplain(key string, a, b graph.Map) bool {
	left, right := strings.Fields(a[key]), strings.Fields(b[key])
	if len(left) != len(right) {
		return false
	}
	prefix := strings.TrimSuffix(key, "className")
	for i, old := range left {
		if old == right[i] {
			continue
		}
		variant, from := tailwind.Variant(old)
		next, to := tailwind.Variant(right[i])
		if variant != next {
			return false
		}
		before, after := tailwind.Utility(from), tailwind.Utility(to)
		if len(before) == 0 || len(before) != len(after) {
			return false
		}
		for prop, want := range before {
			style := prefix + variant + prop
			if got, ok := after[prop]; !ok || got == want || a[style] != want || b[style] != got {
				return false
			}
		}
	}
	return true
}
