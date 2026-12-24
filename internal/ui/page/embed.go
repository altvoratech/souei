package page

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/altvoratech/souei/internal/files"
	"github.com/altvoratech/souei/internal/project"
	"github.com/altvoratech/souei/internal/ui/capture"
	"github.com/altvoratech/souei/internal/ui/graph"
)

// Embed adds local images, source code and captures, so the page works anywhere.
func (p *Page) Embed(root, shots, views string, assets, code, snapshots bool) error {
	remaining := int64(96 << 20)
	cache := graph.Map{}
	if assets {
		for _, key := range slices.Sorted(maps.Keys(p.Graph.Assets)) {
			name, digest, ok := strings.Cut(p.Graph.Assets[key], " sha256:")
			if !ok {
				continue
			}
			if cache[digest] == "" {
				b, e := files.ReadVerified(root, name, digest, min(remaining, 24<<20))
				if e != nil {
					return e
				}
				remaining -= int64(len(b))
				mime := http.DetectContentType(b)
				if len(b) > 4 {
					switch string(b[:4]) {
					case "wOFF":
						mime = "font/woff"
					case "wOF2":
						mime = "font/woff2"
					}
				}
				if !slices.Contains([]string{"image/png", "image/jpeg", "image/gif", "image/webp", "font/woff", "font/woff2"}, mime) {
					p.Issues.Add("WARNING", name, "formato não incorporado")
					continue
				}
				cache[digest] = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)
			}
			p.Images[key] = cache[digest]
		}
	}
	if code {
		sources := graph.Map{}
		for _, c := range p.Graph.Components {
			file := c.Source.File
			if _, ok := sources[file]; !ok {
				b, e := files.ReadVerified(root, file, p.Graph.Sources[file], min(remaining, project.ParseLimit))
				if e != nil {
					return e
				}
				sources[file] = string(b)
				remaining -= int64(len(b))
			}
			lines := strings.Split(sources[file], "\n")
			if int(c.Source.EndLine) > len(lines) {
				return fmt.Errorf("intervalo inválido: %s", file)
			}
			p.Code[c.ID] = strings.Join(lines[c.Source.Line-1:c.Source.EndLine], "\n")
		}
	}
	if snapshots {
		for _, v := range strings.Split(views, ",") {
			w, h, e := capture.Size(v)
			if e != nil {
				return e
			}
			st, e := os.Stat(filepath.Join(shots, v+".json"))
			if e != nil {
				return e
			}
			remaining -= st.Size()
			if remaining < 0 {
				return fmt.Errorf("limite de snapshots excedido")
			}
			s, e := capture.Read(shots, v)
			if e != nil {
				return e
			}
			cfg, e := png.DecodeConfig(bytes.NewReader(s.PNG))
			if e != nil || int64(cfg.Width) != w || int64(cfg.Height) != h {
				return fmt.Errorf("PNG incompatível: %s", v)
			}
			p.Shots[v] = s
		}
	}
	return nil
}
