// Package vue reads the structure of single-file components: their blocks and the tree
// of the template. It follows the syntax of Vue, which differs from HTML: <Link> can have
// children, any tag can close itself, and {{ a < b }} does not open one.
package vue

import (
	"bytes"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kind tells the nodes of a template apart.
type Kind int

// The kinds of nodes. Comments are left out.
const (
	Element Kind = iota
	Text
	Interpolation
)

// Attr is an attribute or directive as written, such as :to="path".
type Attr struct {
	Name, Value string
	HasValue    bool
	Start, End  int
}

// Node is a block, a tag, a text or an interpolation. Offsets are bytes in the source,
// and the body is what lies between the tags.
type Node struct {
	Kind                           Kind
	Tag, Text                      string // Text keeps the braces of an interpolation.
	Attrs                          []Attr
	Children                       []*Node
	Start, End, BodyStart, BodyEnd int
}

// Attr returns the value of an attribute and whether it is there.
func (n *Node) Attr(name string) (string, bool) {
	for _, a := range n.Attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

// File is a component. Broken says that some tag did not match.
type File struct {
	Blocks []*Node
	Broken bool
}

// Template returns the template block, or nil without one. It is false when another
// language, such as pug, writes it: then it has no children.
func (f *File) Template() (*Node, bool) {
	for _, b := range f.Blocks {
		if b.Tag == "template" {
			return b, isHTML(b)
		}
	}
	return nil, true
}

func isHTML(block *Node) bool {
	lang, _ := block.Attr("lang")
	return lang == "" || lang == "html"
}

// Mask blanks everything outside the bodies of the chosen blocks and keeps the line
// breaks, so another parser reports the positions of the original file.
func (f *File) Mask(src []byte, keep func(*Node) bool) []byte {
	out := bytes.Repeat([]byte{' '}, len(src))
	for i, c := range src {
		if c == '\n' || c == '\r' {
			out[i] = c
		}
	}
	for _, b := range f.Blocks {
		if keep(b) {
			copy(out[b.BodyStart:b.BodyEnd], src[b.BodyStart:b.BodyEnd])
		}
	}
	return out
}

// Lines holds where each line starts.
type Lines []int

// NewLines indexes the lines of src.
func NewLines(src []byte) Lines {
	lines := Lines{0}
	for i, c := range src {
		if c == '\n' {
			lines = append(lines, i+1)
		}
	}
	return lines
}

// At returns the line and column of an offset, from 1. Columns count bytes, as in Tree-sitter.
func (l Lines) At(offset int) (line, column uint) {
	i, exact := slices.BinarySearch(l, offset)
	if !exact {
		i--
	}
	return uint(i + 1), uint(offset - l[i] + 1)
}

// Pascal writes a tag as the name of a component: "media-card" becomes "MediaCard".
func Pascal(name string) string {
	var out strings.Builder
	for part := range strings.SplitSeq(name, "-") {
		r, size := utf8.DecodeRuneInString(part)
		if size > 0 {
			out.WriteRune(unicode.ToUpper(r))
			out.WriteString(part[size:])
		}
	}
	return out.String()
}

// Deeper tags stay at the last level, so a malformed file cannot exhaust the stack.
const maxDepth = 512

// PascalCase tags with these names are components, and those can have children.
var void = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true,
	"input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true,
}

type parser struct {
	src   []byte
	pos   int
	file  File
	stack []*Node
	// Next offset of a pattern, so that repeated searches do not read the file again.
	found map[string]int
}

// Parse reads a component. It never fails: what it cannot match sets Broken.
func Parse(src []byte) *File {
	p := parser{src: src, found: map[string]int{}}
	for p.pos < len(src) {
		switch rest := src[p.pos:]; {
		case bytes.HasPrefix(rest, []byte("<!--")):
			p.comment()
		case len(rest) > 2 && rest[0] == '<' && rest[1] == '/' && isLetter(rest[2]):
			p.close()
		case len(rest) > 1 && rest[0] == '<' && isLetter(rest[1]):
			p.open()
		default:
			p.text()
		}
	}
	p.unwind(0, len(src))
	return &p.file
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

// next returns where a pattern appears from pos on, or the length of the file.
func (p *parser) next(pattern string, pos int) int {
	if at, ok := p.found[pattern]; ok && at >= pos {
		return at
	}
	at := len(p.src)
	if i := bytes.Index(p.src[pos:], []byte(pattern)); i >= 0 {
		at = pos + i
	}
	p.found[pattern] = at
	return at
}

func (p *parser) add(n *Node) {
	if len(p.stack) == 0 {
		if n.Kind == Element {
			p.file.Blocks = append(p.file.Blocks, n)
		}
		return
	}
	parent := p.stack[len(p.stack)-1]
	parent.Children = append(parent.Children, n)
}

// unwind closes the open tags above depth, which had no closing tag.
func (p *parser) unwind(depth, end int) {
	for _, n := range p.stack[depth:] {
		n.BodyEnd, n.End = end, end
		p.file.Broken = true
	}
	p.stack = p.stack[:depth]
}

func (p *parser) comment() {
	end := p.next("-->", p.pos+4)
	p.file.Broken = p.file.Broken || end == len(p.src)
	p.pos = min(end+3, len(p.src))
}

func (p *parser) name() string {
	start := p.pos
	for p.pos < len(p.src) && !isSpace(p.src[p.pos]) && p.src[p.pos] != '>' && p.src[p.pos] != '/' {
		p.pos++
	}
	return string(p.src[start:p.pos])
}

func (p *parser) close() {
	start := p.pos
	p.pos += 2
	tag := p.name()
	end := bytes.IndexByte(p.src[p.pos:], '>')
	if end < 0 {
		p.pos = len(p.src)
		p.file.Broken = true
	} else {
		p.pos += end + 1
	}
	for i, n := range slices.Backward(p.stack) {
		if n.Tag == tag {
			p.unwind(i+1, start)
			n.BodyEnd, n.End = start, p.pos
			p.stack = p.stack[:i]
			return
		}
	}
	p.file.Broken = true
}

func (p *parser) open() {
	n := &Node{Start: p.pos}
	p.pos++
	n.Tag = p.name()
	closed := p.attributes(n)
	n.BodyStart, n.BodyEnd, n.End = p.pos, p.pos, p.pos
	p.add(n)
	switch {
	case closed || len(p.stack) > 0 && void[n.Tag]:
	case len(p.stack) == 0 && (n.Tag != "template" || !isHTML(n)):
		p.raw(n)
	case len(p.stack) == maxDepth:
		p.file.Broken = true
	default:
		p.stack = append(p.stack, n)
	}
}

// attributes reads up to the end of the tag and tells whether it closes itself.
func (p *parser) attributes(n *Node) bool {
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		switch {
		case c == '>':
			p.pos++
			return false
		case c == '/' && p.pos+1 < len(p.src) && p.src[p.pos+1] == '>':
			p.pos += 2
			return true
		case isSpace(c) || c == '/':
			p.pos++
		default:
			n.Attrs = append(n.Attrs, p.attribute())
		}
	}
	p.file.Broken = true
	return true
}

func (p *parser) attribute() Attr {
	a := Attr{Start: p.pos}
	// The first character is always part of the name, even if it is an "=".
	for p.pos++; p.pos < len(p.src); p.pos++ {
		if c := p.src[p.pos]; isSpace(c) || c == '=' || c == '>' || c == '/' {
			break
		}
	}
	a.Name, a.End = string(p.src[a.Start:p.pos]), p.pos
	after := p.pos
	for after < len(p.src) && isSpace(p.src[after]) {
		after++
	}
	if after == len(p.src) || p.src[after] != '=' {
		return a
	}
	for after++; after < len(p.src) && isSpace(p.src[after]); after++ {
	}
	a.HasValue = true
	start, end := after, after
	if after < len(p.src) && (p.src[after] == '"' || p.src[after] == '\'') {
		start = after + 1
		end = len(p.src)
		if i := bytes.IndexByte(p.src[start:], p.src[after]); i >= 0 {
			end = start + i
		} else {
			p.file.Broken = true
		}
		p.pos = min(end+1, len(p.src))
	} else {
		for end < len(p.src) && !isSpace(p.src[end]) && p.src[end] != '>' {
			end++
		}
		p.pos = end
	}
	a.Value, a.End = string(p.src[start:end]), p.pos
	return a
}

// raw skips the body of a block in another language.
func (p *parser) raw(n *Node) {
	closing := "</" + n.Tag
	for at := p.next(closing, p.pos); at < len(p.src); at = p.next(closing, at+1) {
		after := at + len(closing)
		if after < len(p.src) && p.src[after] != '>' && !isSpace(p.src[after]) {
			continue
		}
		n.BodyEnd = at
		p.pos = len(p.src)
		if i := bytes.IndexByte(p.src[after:], '>'); i >= 0 {
			p.pos = after + i + 1
		} else {
			p.file.Broken = true
		}
		n.End = p.pos
		return
	}
	p.pos = len(p.src)
	n.BodyEnd, n.End = p.pos, p.pos
	p.file.Broken = true
}

// text reads up to the next tag, and the interpolations on the way.
func (p *parser) text() {
	start := p.pos
	flush := func(end int) {
		if end > start {
			p.add(&Node{Kind: Text, Text: string(p.src[start:end]), Start: start, BodyStart: start, BodyEnd: end, End: end})
		}
	}
	// Parse only comes here when the first character does not start a tag.
	for first := true; p.pos < len(p.src); first = false {
		rest := p.src[p.pos:]
		if !first && rest[0] == '<' && len(rest) > 1 && (isLetter(rest[1]) || rest[1] == '/' || rest[1] == '!') {
			break
		}
		if len(p.stack) > 0 && bytes.HasPrefix(rest, []byte("{{")) {
			end := p.next("}}", p.pos+2)
			// Without its own end, it would take the rest of the file.
			if end < len(p.src) && end < p.next("</template", p.pos) {
				flush(p.pos)
				end += 2
				p.add(&Node{Kind: Interpolation, Text: string(p.src[p.pos:end]), Start: p.pos, BodyStart: p.pos, BodyEnd: end, End: end})
				p.pos, start = end, end
				continue
			}
			p.pos++
		}
		p.pos++
	}
	flush(p.pos)
}
