package extract

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	ts "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_typescript "github.com/tree-sitter/tree-sitter-typescript/bindings/go"

	"github.com/altvoratech/souei/internal/ui/graph"
)

// readScripts keeps the data that the scripts of a page declare. Generated pages often
// leave the text of tabs, steps and tables there and draw it later. Nothing is run: only
// literal objects and arrays count, and each one goes to the component that shows it.
func (h *document) readScripts(top *part) {
	var parser *ts.Parser
	s := scripts{values: map[string]json.RawMessage{}, elements: map[string][]string{}, shown: map[string][]string{}}
	for _, n := range h.scripts {
		raw := childOf(n, "raw_text")
		if raw == nil {
			continue
		}
		src := h.src[raw.StartByte():raw.EndByte()]
		props := h.props(n)
		switch strings.ToLower(props["type"]) {
		case "application/json":
			if props["id"] != "" && json.Valid(src) {
				s.values[props["id"]] = src
			}
			continue
		case "", "module", "text/javascript", "application/javascript":
		default:
			continue
		}
		if parser == nil {
			parser = ts.NewParser()
			defer parser.Close()
			if parser.SetLanguage(ts.NewLanguage(tree_sitter_typescript.LanguageTypescript())) != nil {
				return
			}
		}
		tree := parser.Parse(src, nil)
		defer tree.Close()
		s.declare(tree.RootNode(), src)
	}
	if len(s.values) == 0 {
		return
	}
	for _, c := range s.code {
		names, ids := map[string]bool{}, []string{}
		s.uses(c.node, c.src, names, &ids)
		for name := range names {
			s.shown[name] = append(s.shown[name], ids...)
		}
	}
	for name, value := range s.values {
		var owner *part
		for _, id := range s.shown[name] {
			if p := h.owners[id]; p != nil && owner == nil {
				owner = p
			} else if p != nil {
				owner = around(owner, p)
			}
		}
		if owner == nil {
			owner = top
		}
		if owner.node.Data == nil {
			owner.node.Data = map[string]json.RawMessage{}
		}
		owner.node.Data[name] = value
	}
}

// around returns the innermost part that contains both.
func around(a, b *part) *part {
	for x := a; x != nil; x = x.above {
		for y := b; y != nil; y = y.above {
			if x == y {
				return x
			}
		}
	}
	return nil
}

type fragment struct {
	node *ts.Node
	src  []byte
}

type scripts struct {
	values   map[string]json.RawMessage
	elements map[string][]string // Variable → ids of the elements it holds.
	shown    map[string][]string // Value → ids of the elements in the code that uses it.
	code     []fragment
}

// declare separates the data at the top of a script from the code that uses it.
func (s *scripts) declare(root *ts.Node, src []byte) {
	for _, n := range statements(root) {
		switch n.Kind() {
		case "lexical_declaration", "variable_declaration":
			for i := range n.NamedChildCount() {
				if d := n.NamedChild(i); d.Kind() == "variable_declarator" {
					s.assign(d, field(d, "name", src), d.ChildByFieldName("value"), src)
				}
			}
			continue
		case "expression_statement":
			if a := n.NamedChild(0); a != nil && a.Kind() == "assignment_expression" {
				s.assign(a, field(a, "left", src), a.ChildByFieldName("right"), src)
				continue
			}
		}
		s.code = append(s.code, fragment{n, src})
	}
}

func (s *scripts) assign(n *ts.Node, name string, value *ts.Node, src []byte) {
	name = strings.TrimPrefix(name, "window.")
	if value != nil && (value.Kind() == "object" || value.Kind() == "array") {
		w := literals{src: src}
		w.write(value)
		if w.text && !w.code {
			s.values[name] = w.out.Bytes()
			return
		}
	}
	if value != nil && value.Kind() == "call_expression" {
		var ids []string
		s.uses(value, src, map[string]bool{}, &ids)
		s.elements[name] = ids
	}
	s.code = append(s.code, fragment{n, src})
}

// uses collects the values that n mentions and the ids of the elements it looks for.
func (s *scripts) uses(n *ts.Node, src []byte, names map[string]bool, ids *[]string) {
	switch n.Kind() {
	case "identifier", "member_expression":
		name := strings.TrimPrefix(n.Utf8Text(src), "window.")
		if s.values[name] != nil {
			names[name] = true
		}
		*ids = append(*ids, s.elements[name]...)
	case "call_expression":
		fn, args := n.ChildByFieldName("function"), n.ChildByFieldName("arguments")
		if fn == nil || args == nil || fn.Kind() != "member_expression" || args.NamedChildCount() == 0 {
			break
		}
		target, ok := literalString(args.NamedChild(0), src)
		if !ok {
			break
		}
		switch field(fn, "property", src) {
		case "getElementById":
			*ids = append(*ids, target)
		case "querySelector", "querySelectorAll":
			if id, found := strings.CutPrefix(target, "#"); found {
				if end := strings.IndexAny(id, " .:[>+~,"); end >= 0 {
					id = id[:end]
				}
				*ids = append(*ids, id)
			}
		}
	}
	for i := range n.NamedChildCount() {
		s.uses(n.NamedChild(i), src, names, ids)
	}
}

// statements returns the top of a script, looking inside functions that only wrap it, as
// in (() => {...})() and addEventListener("load", () => {...}).
func statements(n *ts.Node) []*ts.Node {
	var out []*ts.Node
	for i := range n.NamedChildCount() {
		c := n.NamedChild(i)
		if body := wrapped(c); body != nil {
			out = append(out, statements(body)...)
		} else {
			out = append(out, c)
		}
	}
	return out
}

func wrapped(n *ts.Node) *ts.Node {
	if n.Kind() != "expression_statement" {
		return nil
	}
	call := bare(n.NamedChild(0))
	if call == nil || call.Kind() != "call_expression" {
		return nil
	}
	candidates := []*ts.Node{bare(call.ChildByFieldName("function"))}
	if args := call.ChildByFieldName("arguments"); args != nil {
		for i := range args.NamedChildCount() {
			candidates = append(candidates, args.NamedChild(i))
		}
	}
	for _, c := range candidates {
		if c != nil && (c.Kind() == "arrow_function" || c.Kind() == "function_expression") {
			if body := c.ChildByFieldName("body"); body != nil && body.Kind() == "statement_block" {
				return body
			}
		}
	}
	return nil
}

func bare(n *ts.Node) *ts.Node {
	for n != nil && n.Kind() == "parenthesized_expression" {
		n = n.NamedChild(0)
	}
	return n
}

// literals writes a JS value as JSON, with the keys in the original order. A value that
// only exists at run time becomes {"$expression": "its source"}.
type literals struct {
	out        bytes.Buffer
	src        []byte
	text, code bool // Has strings; has functions, so it is not data.
}

func (w *literals) write(n *ts.Node) {
	if s, ok := literalString(n, w.src); ok {
		w.text = true
		w.string(s)
		return
	}
	switch n.Kind() {
	case "object":
		w.out.WriteByte('{')
		first := true
		for i := range n.NamedChildCount() {
			c := n.NamedChild(i)
			if c.Kind() == "comment" {
				continue
			}
			key, value := c, c
			if c.Kind() == "pair" {
				key, value = c.ChildByFieldName("key"), c.ChildByFieldName("value")
			} else if c.Kind() != "shorthand_property_identifier" {
				w.code = true // A method or a spread.
			}
			if w.code || key == nil || value == nil {
				w.code = true
				return
			}
			if !first {
				w.out.WriteByte(',')
			}
			first = false
			name, ok := literalString(key, w.src)
			if !ok {
				name = key.Utf8Text(w.src)
			}
			w.string(name)
			w.out.WriteByte(':')
			w.write(value)
		}
		w.out.WriteByte('}')
		return
	case "array":
		w.out.WriteByte('[')
		first := true
		for i := range n.NamedChildCount() {
			c := n.NamedChild(i)
			if c.Kind() == "comment" {
				continue
			}
			if c.Kind() == "spread_element" {
				w.code = true
				return
			}
			if !first {
				w.out.WriteByte(',')
			}
			first = false
			w.write(c)
		}
		w.out.WriteByte(']')
		return
	case "true", "false", "null":
		w.out.WriteString(n.Kind())
		return
	case "undefined":
		w.out.WriteString("null")
		return
	case "number", "unary_expression":
		if s, ok := number(n.Utf8Text(w.src)); ok {
			w.out.WriteString(s)
			return
		}
	case "arrow_function", "function_expression", "generator_function", "class":
		w.code = true
		return
	}
	w.out.WriteString(`{"$expression":`)
	w.string(n.Utf8Text(w.src))
	w.out.WriteByte('}')
}

func (w *literals) string(s string) {
	b, _ := json.Marshal(s) // A string cannot fail.
	w.out.Write(b)
}

func number(s string) (string, bool) {
	s = strings.ReplaceAll(s, "_", "")
	if json.Valid([]byte(s)) {
		return s, true
	}
	if i, e := strconv.ParseInt(s, 0, 64); e == nil {
		return strconv.FormatInt(i, 10), true
	}
	f, e := strconv.ParseFloat(s, 64)
	if e != nil {
		return "", false
	}
	b, e := json.Marshal(f)
	return string(b), e == nil
}

// literalString reads a string, a template without expressions or a sum of them.
func literalString(n *ts.Node, src []byte) (string, bool) {
	n = bare(n)
	if n == nil {
		return "", false
	}
	switch n.Kind() {
	case "template_string":
		if childOf(n, "template_substitution") != nil {
			return "", false
		}
		fallthrough
	case "string":
		s := n.Utf8Text(src)
		if len(s) < 2 {
			return "", false
		}
		return unescape(strings.ReplaceAll(s[1:len(s)-1], "\r\n", "\n")), true
	case "binary_expression":
		if field(n, "operator", src) != "+" {
			return "", false
		}
		left, ok := literalString(n.ChildByFieldName("left"), src)
		if !ok {
			return "", false
		}
		right, ok := literalString(n.ChildByFieldName("right"), src)
		return left + right, ok
	}
	return "", false
}

// unescape resolves the escapes of a JS string.
func unescape(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var out strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '\\' || i+1 == len(s) {
			out.WriteByte(s[i])
			i++
			continue
		}
		c := s[i+1]
		i += 2
		switch c {
		case 'n':
			out.WriteByte('\n')
		case 't':
			out.WriteByte('\t')
		case 'r':
			out.WriteByte('\r')
		case 'b':
			out.WriteByte('\b')
		case 'f':
			out.WriteByte('\f')
		case 'v':
			out.WriteByte('\v')
		case '0':
			out.WriteByte(0)
		case '\n': // The string goes on in the next line.
		case 'x', 'u':
			r, size := hexRune(s[i:], c)
			if size == 0 {
				out.WriteByte(c)
				break
			}
			i += size
			if utf16.IsSurrogate(r) && strings.HasPrefix(s[i:], `\u`) {
				if low, n := hexRune(s[i+2:], 'u'); n > 0 {
					if both := utf16.DecodeRune(r, low); both != utf8.RuneError {
						r = both
						i += 2 + n
					}
				}
			}
			out.WriteRune(r)
		default:
			out.WriteByte(c)
		}
	}
	return out.String()
}

// hexRune reads what follows \x or \u and returns how many bytes it takes, or 0.
func hexRune(s string, kind byte) (rune, int) {
	size, skip := 4, 0
	if kind == 'x' {
		size = 2
	} else if strings.HasPrefix(s, "{") {
		size, skip = strings.IndexByte(s, '}')-1, 1
	}
	if size < 1 || len(s) < size+skip {
		return 0, 0
	}
	v, e := strconv.ParseUint(s[skip:skip+size], 16, 21)
	if e != nil {
		return 0, 0
	}
	return rune(v), size + 2*skip
}

// readable undoes the escapes that Go adds to <, > and &, which only matter inside a page.
func readable(data map[string]json.RawMessage) {
	for name, raw := range data {
		if !bytes.Contains(raw, []byte(`\u00`)) {
			continue
		}
		out := make([]byte, 0, len(raw))
		for i := 0; i < len(raw); i++ {
			if raw[i] != '\\' {
				out = append(out, raw[i])
				continue
			}
			if i+6 <= len(raw) {
				if c := (graph.Map{`\u003c`: "<", `\u003e`: ">", `\u0026`: "&"})[string(raw[i:i+6])]; c != "" {
					out = append(out, c...)
					i += 5
					continue
				}
			}
			out = append(out, raw[i], raw[i+1])
			i++
		}
		data[name] = out
	}
}
