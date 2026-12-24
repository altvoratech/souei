package project

import (
	"maps"
	"slices"
)

// Trace returns a shortest dependency path between two files, or nil.
func (p *Project) Trace(start, end string) []string {
	prev := p.walk(start, end, false, true)
	if _, ok := prev[end]; !ok {
		return nil
	}
	var steps []string
	for name := end; name != ""; name = prev[name] {
		steps = append(steps, name)
	}
	slices.Reverse(steps)
	return steps
}

// Relations lists what start depends on or, with reverse, what depends on it. With all,
// it follows indirect relations too.
func (p *Project) Relations(start string, reverse, all bool) []string {
	seen := p.walk(start, "", reverse, all)
	delete(seen, start)
	return slices.Sorted(maps.Keys(seen))
}

// Breadth-first: the first predecessor gives a shortest path, even in cycles.
func (p *Project) walk(start, end string, reverse, all bool) map[string]string {
	seen := map[string]string{start: ""}
	queue := []string{start}
	for len(queue) > 0 {
		name := queue[0]
		if name == end {
			break
		}
		queue = queue[1:]
		var next []string
		if w := p.Workspaces[name]; w != nil {
			if reverse {
				next = w.UsedBy
			} else {
				next = slices.Collect(maps.Keys(w.Deps))
			}
		} else {
			f := p.Files[name]
			if reverse {
				next = f.UsedBy
			} else {
				next = f.Imports
			}
		}
		for _, n := range next {
			if _, ok := seen[n]; ok {
				continue
			}
			seen[n] = name
			if all {
				queue = append(queue, n)
			}
		}
	}
	return seen
}
