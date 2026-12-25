package page

import (
	"fmt"
	"strings"

	"github.com/altvoratech/souei/internal/ui/capture"
	"github.com/altvoratech/souei/internal/ui/contract"
	"github.com/altvoratech/souei/internal/ui/graph"
	"github.com/altvoratech/souei/internal/ui/store"
)

// Compare prepares a page with two projects side by side or, with visual, two captures.
func Compare(ref, target, route, region, views string, visual bool) (*Page, error) {
	if ref == "" || target == "" {
		return nil, fmt.Errorf("--reference and --target are required")
	}
	if visual {
		a, _ := New(graph.New(), "", "")
		b, _ := New(graph.New(), "", "")
		for _, v := range strings.Split(views, ",") {
			if _, _, e := capture.Size(v); e != nil {
				return nil, e
			}
		}
		if e := a.Embed("", ref, views, false, false, true); e != nil {
			return nil, e
		}
		if e := b.Embed("", target, views, false, false, true); e != nil {
			return nil, e
		}
		d, e := capture.Diff(ref, target, views)
		if e != nil {
			return nil, e
		}
		a.Other = b
		a.Diff = d
		return a, nil
	}
	ga, e := store.Load(ref)
	if e != nil {
		return nil, e
	}
	gb, e := store.Load(target)
	if e != nil {
		return nil, e
	}
	a, e := New(ga, route, region)
	if e != nil {
		return nil, e
	}
	b, e := New(gb, route, region)
	if e != nil {
		return nil, e
	}
	ca, e := contract.Of(ga, route, region)
	if e != nil {
		return nil, e
	}
	cb, e := contract.Of(gb, route, region)
	if e != nil {
		return nil, e
	}
	a.Other = b
	a.Diff = contract.Compare(ca, cb)
	return a, nil
}
