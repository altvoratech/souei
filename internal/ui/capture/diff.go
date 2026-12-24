package capture

import (
	"bytes"
	"fmt"
	"image/png"
	"maps"
	"strings"

	"github.com/altvoratech/souei/internal/diag"
)

// Diff compares two capture directories. Any different pixel counts.
func Diff(ref, target, views string) ([]diag.Difference, error) {
	var d []diag.Difference
	for _, v := range strings.Split(views, ",") {
		w, h, e := Size(v)
		if e != nil {
			return nil, e
		}
		a, e := Read(ref, v)
		if e != nil {
			return nil, e
		}
		b, e := Read(target, v)
		if e != nil {
			return nil, e
		}
		add := func(key string, x, y any) {
			d = append(d, diag.Difference{Severity: "HIGH", Key: v + "." + key, Expected: fmt.Sprint(x), Observed: fmt.Sprint(y)})
		}
		if len(a.DOM) != len(b.DOM) {
			add("structure.count", len(a.DOM), len(b.DOM))
		}
		for i, x := range a.DOM[:min(len(a.DOM), len(b.DOM))] {
			y := b.DOM[i]
			if x.Path != y.Path || x.Tag != y.Tag {
				add("structure."+x.Path, x.Tag+x.Path, y.Tag+y.Path)
			}
			if x.Rect != y.Rect {
				add("geometry."+x.Path, x.Rect, y.Rect)
			}
			if !maps.Equal(x.Style, y.Style) {
				for k, val := range x.Style {
					if val != y.Style[k] {
						add("style."+x.Path+"."+k, val, y.Style[k])
					}
				}
			}
		}
		x, e := png.Decode(bytes.NewReader(a.PNG))
		if e != nil {
			return nil, e
		}
		y, e := png.Decode(bytes.NewReader(b.PNG))
		if e != nil {
			return nil, e
		}
		if x.Bounds() != y.Bounds() || int64(x.Bounds().Dx()) != w || int64(x.Bounds().Dy()) != h {
			return nil, fmt.Errorf("imagem incompatível: %s", v)
		}
		count := 0
		for row := 0; row < int(h); row++ {
			for col := 0; col < int(w); col++ {
				if x.At(col, row) != y.At(col, row) {
					count++
				}
			}
		}
		if count > 0 {
			add("pixels", 0, count)
		}
	}
	return d, nil
}
