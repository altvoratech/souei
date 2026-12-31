// Package css reads the structure of stylesheets.
package css

import (
	"fmt"
	"regexp"
	"strings"
)

// Rule is one block of declarations, in source order. Context lists the
// at-rules around it, outermost first: without them, a rule that only applies on
// wide screens or in dark mode looks unconditional.
type Rule struct {
	File     string
	Line     int
	Context  []string `json:",omitempty"`
	Selector string
	// Scoped rules only apply to the components of their own file.
	Scoped bool `json:",omitempty"`
	Rules  map[string]string
}

// Key identifies a rule across scans and projects. Moving it down a line is not a change.
func (r Rule) Key() string { return r.File + " " + r.scope() }

// Origin locates a rule: file, line, conditions and selector.
func (r Rule) Origin() string { return fmt.Sprintf("%s:%d %s", r.File, r.Line, r.scope()) }

func (r Rule) scope() string {
	if len(r.Context) == 0 {
		return r.Selector
	}
	return strings.Join(r.Context, " › ") + " › " + r.Selector
}

// Deeper blocks are skipped, so malformed files cannot exhaust the stack.
const maxDepth = 64

// scanner follows the block structure of CSS Syntax without knowing the rules,
// so Tailwind directives and future at-rules need no special cases.
type scanner struct {
	src       string
	pos       int
	line, end int // line is the 1-based line of offset end.
	file      string
	rules     []Rule
}

// Parse returns the rules of a stylesheet in source order.
func Parse(file, src string) []Rule {
	p := scanner{src: blankComments(src), file: file, line: 1}
	for p.pos < len(p.src) {
		p.block(nil, "", nil, "", 0)
	}
	return p.rules
}

// block reads up to the closing brace. Declarations belong to selector within
// context; nested rules are resolved against parent within inner.
func (p *scanner) block(context []string, selector string, inner []string, parent string, depth int) {
	at := len(p.rules)
	p.rules = append(p.rules, Rule{File: p.file, Line: p.line, Context: context, Selector: selector, Rules: map[string]string{}})
	rules := p.rules[at].Rules
	for {
		p.pos += len(p.src[p.pos:]) - len(strings.TrimLeft(p.src[p.pos:], " \t\r\n\f;"))
		start := p.pos
		custom := strings.HasPrefix(p.src[start:], "--")
		stop := p.until(custom)
		text := strings.Join(strings.Fields(p.src[start:p.pos]), " ")
		p.pos = min(p.pos+1, len(p.src))
		if stop == '{' {
			p.line += strings.Count(p.src[p.end:start], "\n")
			p.end = start
			p.rule(text, inner, parent, depth+1)
			continue
		}
		if directive, value, _ := strings.Cut(text, " "); directive == "@apply" {
			rules[directive] = strings.TrimSpace(rules[directive] + " " + value)
		} else if k, v, ok := strings.Cut(text, ":"); ok && !strings.HasPrefix(text, "@") {
			rules[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
		if stop != ';' {
			break
		}
	}
	if len(rules) == 0 || selector == "" {
		p.rules = append(p.rules[:at], p.rules[at+1:]...)
	}
}

func (p *scanner) rule(prelude string, context []string, parent string, depth int) {
	if depth > maxDepth {
		for open := 1; open > 0 && p.pos < len(p.src); p.pos++ {
			switch p.until(false) {
			case '{':
				open++
			case '}':
				open--
			}
		}
		return
	}
	if !strings.HasPrefix(prelude, "@") {
		selector := nest(parent, prelude)
		p.block(context, selector, context, selector, depth)
		return
	}
	inner := append(context[:len(context):len(context)], prelude)
	if parent != "" {
		p.block(inner, parent, inner, parent, depth) // Nested @media applies to the rule around it.
	} else {
		p.block(context, prelude, inner, "", depth)
	}
}

// until advances to the next ; { or } outside brackets, strings and URLs and
// returns it, or 0 at the end. In custom properties, braces are part of the value.
func (p *scanner) until(custom bool) byte {
	depth := 0
	for ; p.pos < len(p.src); p.pos++ {
		switch c := p.src[p.pos]; c {
		case '\\':
			p.pos++
		case '"', '\'':
			p.pos = stringEnd(p.src, p.pos)
		case '(', '[':
			if c == '(' {
				if end := urlEnd(p.src, p.pos); end > 0 {
					p.pos = end
					continue
				}
			}
			depth++
		case ')', ']':
			depth = max(depth-1, 0)
		case '{':
			if custom {
				depth++
			} else if depth == 0 {
				return c
			}
		case '}':
			if depth == 0 {
				return c
			}
			if custom {
				depth--
			}
		case ';':
			if depth == 0 {
				return c
			}
		}
	}
	p.pos = min(p.pos, len(p.src))
	return 0
}

// stringEnd returns the offset of the closing quote, or of the last byte.
func stringEnd(s string, i int) int {
	quote := s[i]
	for i++; i < len(s) && s[i] != quote; i++ {
		if s[i] == '\\' {
			i++
		}
	}
	return min(i, len(s)-1)
}

// urlEnd returns the closing parenthesis of an unquoted url( that opens at i. Its
// text is raw: it may hold ; or /* without ending the value.
func urlEnd(s string, i int) int {
	if i < 3 || !strings.EqualFold(s[i-3:i], "url") {
		return 0
	}
	if rest := strings.TrimLeft(s[i+1:], " \t\r\n\f"); rest == "" || rest[0] == '"' || rest[0] == '\'' {
		return 0
	}
	for i++; i < len(s); i++ {
		if s[i] == '\\' {
			i++
		} else if s[i] == ')' {
			return i
		}
	}
	return len(s) - 1
}

// blankComments keeps offsets and line breaks, so positions stay right.
func blankComments(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '"', '\'':
			i = stringEnd(s, i)
		case '(':
			if end := urlEnd(s, i); end > 0 {
				i = end
			}
		case '/':
			if !strings.HasPrefix(s[i:], "/*") {
				continue
			}
			end := len(s)
			if n := strings.Index(s[i+2:], "*/"); n >= 0 {
				end = i + 2 + n + 2
			}
			if out == nil {
				out = []byte(s)
			}
			for ; i < end; i++ {
				if out[i] != '\n' {
					out[i] = ' '
				}
			}
			i--
		}
	}
	if out == nil {
		return s
	}
	return string(out)
}

// Split splits a selector list at the commas outside brackets and strings.
func Split(s string) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '"', '\'':
			i = stringEnd(s, i)
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	return append(out, strings.TrimSpace(s[start:]))
}

// nest writes a nested selector in full, as native CSS nesting reads it.
func nest(parent, selector string) string {
	if parent == "" {
		return selector
	}
	if len(Split(parent)) > 1 {
		parent = ":is(" + parent + ")"
	}
	parts := Split(selector)
	for i, s := range parts {
		if strings.Contains(s, "&") {
			parts[i] = strings.ReplaceAll(s, "&", parent)
		} else {
			parts[i] = parent + " " + s
		}
	}
	return strings.Join(parts, ", ")
}

var urlPattern = regexp.MustCompile(`url\(\s*["']?([^"')\s]+)`)

// Resources returns the URLs a stylesheet loads, ignoring comments.
func Resources(src string) []string {
	var out []string
	for _, m := range urlPattern.FindAllStringSubmatch(blankComments(src), -1) {
		out = append(out, m[1])
	}
	return out
}
