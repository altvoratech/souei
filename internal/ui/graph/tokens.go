package graph

import (
	"maps"
	"strings"

	"github.com/altvoratech/souei/internal/ui/css"
)

// Tokens keeps only custom properties and font families, with their conditions.
func (g *Graph) Tokens() []css.Rule {
	var out []css.Rule
	for _, r := range g.CSS {
		rules := Map{}
		for k, v := range r.Rules {
			if strings.HasPrefix(k, "--") || k == "font-family" {
				rules[k] = v
			}
		}
		if len(rules) > 0 {
			r.Rules = rules
			out = append(out, r)
		}
	}
	return out
}

// TokensByOrigin groups the tokens by where they are declared.
func (g *Graph) TokensByOrigin() map[string]Map {
	out := map[string]Map{}
	for _, r := range g.Tokens() {
		// Minified files can repeat a selector on the same line.
		if key := r.Origin(); out[key] == nil {
			out[key] = r.Rules
		} else {
			maps.Copy(out[key], r.Rules)
		}
	}
	return out
}
