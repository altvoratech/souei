package scan

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	tree_sitter_typescript "github.com/tree-sitter/tree-sitter-typescript/bindings/go"

	"github.com/altvoratech/souei/internal/project"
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

func (p parsers) analyze(r *resolver, f *project.File, b []byte) {
	switch path.Ext(f.Path) {
	case ".css":
		if r.visitor != nil {
			r.visitor.Stylesheet(f.Path, b)
		}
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

func (g grammar) parse(r *resolver, f *project.File, b []byte) {
	tree := g.parser.Parse(b, nil)
	defer tree.Close()
	root := tree.RootNode()
	if r.visitor != nil && path.Ext(f.Path) != ".py" {
		r.visitor.Tree(f.Path, root, b)
	}
	if root.HasError() {
		f.Signals = append(f.Signals, "partial parse")
	}
	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(g.query, root, b)
	names := g.query.CaptureNames()
	for m := matches.Next(); m != nil; m = matches.Next() {
		for _, c := range m.Captures {
			n := &c.Node
			switch names[c.Index] {
			case "io":
				r.buildCall(f, b, n)
			case "source", "require":
				if n.Kind() == "template_string" && strings.Contains(n.Utf8Text(b), "${") {
					continue
				}
				r.js(f, strings.Trim(n.Utf8Text(b), "'\"`"))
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
					if v := item.ChildByFieldName("name"); v != nil {
						item = v
					}
					if prefix == "" {
						r.python(f, item.Utf8Text(b), "")
					} else {
						r.python(f, prefix, item.Utf8Text(b))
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
