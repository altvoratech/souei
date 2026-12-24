package contract

import (
	"maps"
	"slices"
	"strings"

	"github.com/altvoratech/souei/internal/diag"
)

// Compare returns what a requires and b does not meet.
func Compare(a, b Contract) []diag.Difference {
	var out []diag.Difference
	for _, k := range slices.Sorted(maps.Keys(a.Required)) {
		v, ok := b.Required[k]
		if ok && a.Required[k] == v {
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
