package scan

import (
	"bytes"
	"fmt"
	"html"
	"path"
	"regexp"
	"strings"
	"unsafe"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_html "github.com/tree-sitter/tree-sitter-html/bindings/go"
	tree_sitter_python "github.com/tree-sitter/tree-sitter-python/bindings/go"
	tree_sitter_typescript "github.com/tree-sitter/tree-sitter-typescript/bindings/go"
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

const htmlQuery = `
(script_element (start_tag (attribute (attribute_name) @name
  [(attribute_value) @link (quoted_attribute_value (attribute_value) @link)]))
 (#eq? @name "src"))
(start_tag (tag_name) @tag (attribute (attribute_name) @name
  [(attribute_value) @link (quoted_attribute_value (attribute_value) @link)])
 (#eq? @tag "link") (#eq? @name "href"))
(self_closing_tag (tag_name) @tag (attribute (attribute_name) @name
  [(attribute_value) @link (quoted_attribute_value (attribute_value) @link)])
 (#eq? @tag "link") (#eq? @name "href"))
(script_element (start_tag (attribute (attribute_name) @name
  (quoted_attribute_value (attribute_value) @type))) (raw_text) @inline
 (#eq? @name "type") (#eq? @type "module"))
`

var languages = map[string]struct {
	language func() unsafe.Pointer
	query    string
}{
	"ts":   {tree_sitter_typescript.LanguageTypescript, jsQuery},
	"tsx":  {tree_sitter_typescript.LanguageTSX, jsQuery},
	"py":   {tree_sitter_python.Language, pyQuery},
	"html": {tree_sitter_html.Language, htmlQuery},
}

// use prepares a parser the first time a file needs it, because that takes longer than
// reading most files.
func (p parsers) use(name string) (grammar, error) {
	if g, ok := p[name]; ok {
		return g, nil
	}
	lang := tree_sitter.NewLanguage(languages[name].language())
	parser := tree_sitter.NewParser()
	if err := parser.SetLanguage(lang); err != nil {
		parser.Close()
		return grammar{}, err
	}
	query, err := tree_sitter.NewQuery(lang, languages[name].query)
	if err != nil {
		parser.Close()
		return grammar{}, fmt.Errorf("%s: %w", name, err)
	}
	p[name] = grammar{parser, query}
	return p[name], nil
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

func (p parsers) read(f *facts, name string, b []byte, v Visitor) error {
	visit := func(root *tree_sitter.Node) {
		if v != nil {
			f.Extra = v.Tree(name, root, b)
		}
	}
	switch path.Ext(name) {
	case ".json":
		if v != nil {
			f.Extra = v.JSON(name, b)
		}
	case ".css":
		if v != nil {
			f.Extra = v.Stylesheet(name, b)
		}
	case ".js", ".mjs", ".cjs", ".ts", ".mts", ".cts":
		return p.parse("ts", f, name, b, visit)
	case ".tsx", ".jsx":
		return p.parse("tsx", f, name, b, visit)
	case ".html", ".htm":
		return p.parse("html", f, name, b, visit)
	case ".py":
		return p.parse("py", f, name, b, nil)
	case ".go":
		f.readGo(name, b)
	case ".vue":
		return p.readVue(f, name, b, v)
	case ".astro":
		if head := frontmatter.FindSubmatch(b); head != nil {
			if err := p.parse("ts", f, name, head[1], nil); err != nil {
				return err
			}
		}
		for _, script := range astroScript.FindAllSubmatch(b, -1) {
			if err := p.parse("ts", f, name, script[1], nil); err != nil {
				return err
			}
		}
	case ".mdx":
		for _, m := range mdxImport.FindAllSubmatch(fence.ReplaceAll(b, nil), -1) {
			f.JS = append(f.JS, string(m[1]))
		}
	}
	return nil
}

// parse reads the imports, exports and builds of a file. If any, visit gets its syntax tree.
func (p parsers) parse(language string, f *facts, name string, b []byte, visit func(*tree_sitter.Node)) error {
	g, err := p.use(language)
	if err != nil {
		return err
	}
	tree := g.parser.Parse(b, nil)
	defer tree.Close()
	root := tree.RootNode()
	if visit != nil {
		visit(root)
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
				f.buildCall(name, b, n)
			case "link":
				f.Links = append(f.Links, html.UnescapeString(n.Utf8Text(b)))
			case "inline":
				if err := p.parse("ts", f, name, b[n.StartByte():n.EndByte()], nil); err != nil {
					return err
				}
			case "source", "require":
				if n.Kind() == "template_string" && strings.Contains(n.Utf8Text(b), "${") {
					continue
				}
				f.JS = append(f.JS, strings.Trim(n.Utf8Text(b), "'\"`"))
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
					f.Python = append(f.Python, [2]string{prefix, ""})
				}
				for i := range names {
					item := &names[i]
					if v := item.ChildByFieldName("name"); v != nil {
						item = v
					}
					if prefix == "" {
						f.Python = append(f.Python, [2]string{item.Utf8Text(b), ""})
					} else {
						f.Python = append(f.Python, [2]string{prefix, item.Utf8Text(b)})
					}
				}
			case "symbol":
				if s := n.Utf8Text(b); !strings.HasPrefix(s, "_") {
					f.Exports = append(f.Exports, s)
				}
			}
		}
	}
	return nil
}
