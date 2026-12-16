package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/tree-sitter/go-tree-sitter"
	"github.com/tree-sitter/tree-sitter-python/bindings/go"
	"github.com/tree-sitter/tree-sitter-typescript/bindings/go"
)

type grammar struct {
	parser *tree_sitter.Parser
	query  *tree_sitter.Query
}
type parsers map[string]grammar

const jsQuery = `
(import_statement source: (string) @source)
(export_statement source: (string) @source)
(export_statement) @export
(call_expression function: (import) arguments: (arguments . [(string) (template_string)] @source))
(call_expression function: (identifier) @fn arguments: (arguments . [(string) (template_string)] @require)
 (#eq? @fn "require"))
(call_expression function: (member_expression
  object: (identifier) @api
  property: (property_identifier) @method)
  arguments: (arguments) @io
  (#match? @api "^(Bun|fs)$")
  (#match? @method "^(file|build|write|readFile|readFileSync|writeFile|writeFileSync)$"))
`
const pyQuery = `
(import_statement) @module
(import_from_statement) @module
(module (function_definition name: (identifier) @symbol))
(module (class_definition name: (identifier) @symbol))
(call function: [(identifier) (attribute)] @constructor)
`

func newParsers() (parsers, error) {
	p := parsers{}
	for name, lang := range map[string]*tree_sitter.Language{
		"ts":  tree_sitter.NewLanguage(tree_sitter_typescript.LanguageTypescript()),
		"tsx": tree_sitter.NewLanguage(tree_sitter_typescript.LanguageTSX()),
		"py":  tree_sitter.NewLanguage(tree_sitter_python.Language()),
	} {
		parser := tree_sitter.NewParser()
		if err := parser.SetLanguage(lang); err != nil {
			parser.Close()
			p.close()
			return nil, err
		}
		source := jsQuery
		if name == "py" {
			source = pyQuery
		}
		query, err := tree_sitter.NewQuery(lang, source)
		if err != nil {
			parser.Close()
			p.close()
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		p[name] = grammar{parser, query}
	}
	return p, nil
}
func (p parsers) close() {
	for _, g := range p {
		g.query.Close()
		g.parser.Close()
	}
}

var frontmatter = regexp.MustCompile(`(?ms)^---[ \t]*\r?\n(.*?)^---[ \t]*\r?$`)
var astroScript = regexp.MustCompile(`(?s)<script(?:\s[^>]*)?>(.*?)</script>`)
var mdxImport = regexp.MustCompile(`(?m)^(?:import|export)[ \t]+(?:[^'"\n]*?from[ \t]*)?['"]([^'"]+)['"]`)
var fence = regexp.MustCompile("(?ms)^(?:```|~~~).*?^(?:```|~~~)[ \\t]*\\r?$")

func (p parsers) analyze(r *resolver, f *file, b []byte) {
	switch path.Ext(f.Path) {
	case ".js", ".mjs", ".cjs", ".ts", ".mts", ".cts":
		p["ts"].parse(r, f, b)
	case ".tsx", ".jsx":
		p["tsx"].parse(r, f, b)
	case ".py":
		p["py"].parse(r, f, b)
	case ".go":
		r.parseGo(f, b)
	case ".astro":
		if head := frontmatter.FindSubmatch(b); head != nil {
			p["ts"].parse(r, f, head[1])
		}
		for _, script := range astroScript.FindAllSubmatch(b, -1) {
			p["ts"].parse(r, f, script[1])
		}
	case ".mdx":
		for _, m := range mdxImport.FindAllSubmatch(fence.ReplaceAll(b, nil), -1) {
			r.js(f, string(m[1]))
		}
	}
}

func (g grammar) parse(r *resolver, f *file, b []byte) {
	tree := g.parser.Parse(b, nil)
	defer tree.Close()
	root := tree.RootNode()
	if root.Kind() == "program" && path.Ext(f.Path) != ".astro" {
		f.Directive = directive(root, b)
		if kind := configKind(path.Base(f.Path)); kind != "" && f.Role == "config" {
			r.webRoot(path.Dir(f.Path)).readConfig(kind, root, b)
		}
	}
	if root.HasError() {
		f.Signals = append(f.Signals, "parse parcial")
	}
	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(g.query, root, b)
	names := g.query.CaptureNames()
	var fastapi map[string]string
	for m := matches.Next(); m != nil; m = matches.Next() {
		for _, c := range m.Captures {
			n := &c.Node
			switch names[c.Index] {
			case "constructor":
				if fastapi != nil && f.Role == "python" {
					switch fastapi[n.Utf8Text(b)] {
					case "FastAPI":
						f.Role = "py-app"
						f.entry("FastAPI")
					case "APIRouter":
						f.Role = "py-router"
					}
				}
			case "io":
				r.buildCall(f, b, n)
			case "source", "require":
				if n.Kind() == "template_string" && strings.Contains(n.Utf8Text(b), "${") {
					continue
				}
				spec := strings.Trim(n.Utf8Text(b), "'\"`")
				r.js(f, spec)
			case "export":
				if bytes.HasPrefix(b[n.StartByte():], []byte("export default")) {
					f.Exports = append(f.Exports, "default")
				}
				if decl := n.ChildByFieldName("declaration"); decl != nil {
					if name := decl.ChildByFieldName("name"); name != nil {
						f.Exports = append(f.Exports, name.Utf8Text(b))
					}
					for i := uint(0); i < decl.NamedChildCount(); i++ {
						child := decl.NamedChild(i)
						if child.Kind() == "variable_declarator" {
							if name := child.ChildByFieldName("name"); name != nil {
								f.Exports = append(f.Exports, name.Utf8Text(b))
							}
						}
					}
				}
				if list := n.NamedChild(0); list != nil && list.Kind() == "export_clause" {
					for i := uint(0); i < list.NamedChildCount(); i++ {
						item := list.NamedChild(i)
						name := item.ChildByFieldName("alias")
						if name == nil {
							name = item.ChildByFieldName("name")
						}
						if name != nil {
							f.Exports = append(f.Exports, name.Utf8Text(b))
						}
					}
				}
			case "module":
				prefix := ""
				if mod := n.ChildByFieldName("module_name"); mod != nil {
					prefix = mod.Utf8Text(b)
				}
				cur := n.Walk()
				names := n.ChildrenByFieldName("name", cur)
				cur.Close()
				if len(names) == 0 && prefix != "" {
					r.python(f, prefix, "")
				}
				for i := range names {
					item := &names[i]
					alias := item.ChildByFieldName("alias")
					if v := item.ChildByFieldName("name"); v != nil {
						item = v
					}
					mod, symbol := prefix, item.Utf8Text(b)
					if prefix == "" {
						mod, symbol = symbol, ""
					}
					external := len(f.External)
					r.python(f, mod, symbol)
					if mod == "fastapi" && len(f.External) > external {
						if fastapi == nil {
							fastapi = map[string]string{}
						}
						local := item.Utf8Text(b)
						if alias != nil {
							local = alias.Utf8Text(b)
						}
						if symbol == "" {
							fastapi[local+".FastAPI"] = "FastAPI"
							fastapi[local+".APIRouter"] = "APIRouter"
						} else {
							fastapi[local] = symbol
						}
					}
				}
			case "symbol":
				if s := n.Utf8Text(b); !strings.HasPrefix(s, "_") {
					f.Exports = append(f.Exports, s)
				}
			}
		}
	}
}

func (r *resolver) python(f *file, mod, symbol string) {
	spec := mod
	var roots []string
	if strings.HasPrefix(mod, ".") {
		d := path.Dir(f.Path)
		for strings.HasPrefix(mod, "..") {
			d = path.Dir(d)
			mod = mod[1:]
		}
		roots = []string{d}
		mod = mod[1:]
	} else {
		roots = []string{".", "src"}
		if prefix, _, ok := strings.Cut(f.Path, "/src/"); ok {
			roots = append([]string{prefix + "/src"}, roots...)
		}
	}
	for _, root := range roots {
		base := path.Join(root, strings.ReplaceAll(mod, ".", "/"))
		for _, candidate := range []string{path.Join(base, symbol), base} {
			for _, name := range []string{candidate + ".py", path.Join(candidate, "__init__.py")} {
				if r.Files[name] != nil {
					r.connect(f, spec, []string{name})
					return
				}
			}
		}
	}
	if strings.HasPrefix(spec, ".") {
		f.Unresolved = append(f.Unresolved, spec+":"+symbol)
	} else {
		f.External = append(f.External, spec)
	}
}

func (r *resolver) parseGo(f *file, b []byte) {
	doc, err := parser.ParseFile(token.NewFileSet(), f.Path, b, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		f.Signals = append(f.Signals, "parse parcial")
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
			if doc.Name.Name == "main" && v.Recv == nil && v.Name.Name == "main" && f.Role == "go" {
				f.entry("Go main")
			}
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
