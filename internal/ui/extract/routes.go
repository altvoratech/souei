package extract

import (
	"maps"
	"path"
	"slices"
	"strings"
)

// routes adds the ones of the App Router of Next.js.
func (x *extractor) routes() {
	for _, file := range slices.Sorted(maps.Keys(x.defaults)) {
		dir := path.Dir(file)
		if base := path.Base(file); base != "page.tsx" && base != "page.jsx" {
			continue
		}
		parts := strings.Split(dir, "/")
		i := slices.Index(parts, "app")
		if i < 0 {
			continue
		}
		var chain, segments []string
		for j := i; j < len(parts); j++ {
			if j > i && !strings.HasPrefix(parts[j], "(") {
				segments = append(segments, parts[j])
			}
			for _, ext := range []string{".tsx", ".jsx"} {
				if k := x.defaults[strings.Join(parts[:j+1], "/")+"/layout"+ext]; k != "" {
					chain = append(chain, k)
				}
			}
		}
		route := "/" + strings.Join(segments, "/")
		x.graph.Routes[route] = append(chain, x.defaults[file])
	}
}
