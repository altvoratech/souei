package scan

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"strconv"
	"strings"

	"github.com/altvoratech/souei/internal/project"
)

func (r *resolver) parseGo(f *project.File, b []byte) {
	doc, err := parser.ParseFile(token.NewFileSet(), f.Path, b, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		f.Signals = append(f.Signals, "partial parse")
	}
	if doc == nil {
		return
	}
	for _, item := range doc.Imports {
		s, _ := strconv.Unquote(item.Path.Value)
		best := ""
		for m := range r.goModules {
			if len(m) > len(best) && (s == m || strings.HasPrefix(s, m+"/")) {
				best = m
			}
		}
		if best == "" {
			f.External = append(f.External, s)
			continue
		}
		r.connect(f, s, r.goFiles[path.Join(r.goModules[best], strings.TrimPrefix(s, best))])
	}
	for _, group := range doc.Comments {
		for _, c := range group.List {
			if rest, ok := strings.CutPrefix(c.Text, "//go:embed "); ok {
				for pattern := range strings.FieldsSeq(rest) {
					var hits []string
					for name := range r.Files {
						if ok, _ := path.Match(path.Join(path.Dir(f.Path), strings.Trim(pattern, "\"`")), name); ok {
							hits = append(hits, name)
						}
					}
					r.connect(f, pattern, hits)
				}
			}
		}
	}
	for _, d := range doc.Decls {
		switch v := d.(type) {
		case *ast.FuncDecl:
			if v.Name.IsExported() {
				f.Exports = append(f.Exports, v.Name.Name)
			}
		case *ast.GenDecl:
			for _, s := range v.Specs {
				if t, ok := s.(*ast.TypeSpec); ok && t.Name.IsExported() {
					f.Exports = append(f.Exports, t.Name.Name)
				}
			}
		}
	}
}
