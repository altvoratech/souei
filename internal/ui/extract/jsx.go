package extract

import (
	"strconv"
	"strings"

	ts "github.com/tree-sitter/go-tree-sitter"

	"github.com/altvoratech/souei/internal/ui/graph"
)

func jsx(parent *graph.Node, n *ts.Node, b []byte) {
	if n == nil {
		return
	}
	file := parent.Source.File
	switch n.Kind() {
	case "if_statement":
		el := nodeAt(file, n.Kind(), "condition", n)
		el.Expression = condition(field(n, "condition", b))
		for _, key := range []string{"consequence", "alternative"} {
			branch(el, n.ChildByFieldName(key), key, b)
		}
		value := returned(n.ChildByFieldName("consequence"), b)
		if value != "" {
			el.Props["return"] = value
		}
		if len(el.Children) > 0 || value == "null" && inCode(parent) && ownBody(n) {
			parent.Add(el)
		}
		return
	case "switch_statement":
		switchCases(parent, n, b)
		return
	case "jsx_element", "jsx_self_closing_element":
		open := n
		if n.Kind() == "jsx_element" {
			open = n.NamedChild(0)
		}
		if open == nil {
			return
		}
		tag := field(open, "name", b)
		if tag == "" {
			tag = "Fragment"
		}
		el := nodeAt(file, tag, "element", n)
		parent.Add(el)
		parent = el
		for i := uint(0); i < open.NamedChildCount(); i++ {
			a := open.NamedChild(i)
			if a.Kind() == "jsx_attribute" && a.NamedChildCount() > 0 {
				key := a.NamedChild(0).Utf8Text(b)
				v := "true"
				if a.NamedChildCount() > 1 {
					v = strings.Trim(a.NamedChild(1).Utf8Text(b), "\"'")
				}
				el.Props[key] = v
			} else if a.Kind() == "jsx_expression" {
				el.Props[a.Utf8Text(b)] = "spread"
			}
		}
		if open == n {
			return
		}
	case "jsx_opening_element", "jsx_closing_element":
		return
	case "jsx_text", "jsx_expression", "ternary_expression", "binary_expression":
		s := strings.TrimSpace(n.Utf8Text(b))
		if s == "" {
			return
		}
		el := nodeAt(file, n.Kind(), "expression", n)
		if el.ID == parent.ID || strings.HasPrefix(parent.ID, el.ID+"@") {
			el.ID += "@" + strconv.Itoa(int(n.EndByte()))
		}
		el.Expression = s
		if n.Kind() == "jsx_text" {
			el.Kind = "text"
		}
		if n.Kind() == "binary_expression" || n.Kind() == "ternary_expression" {
			key := "condition"
			if n.Kind() == "binary_expression" {
				key = "left"
				if !strings.Contains(s, "&&") {
					break
				}
			}
			el.Kind = "condition"
			el.Expression = field(n, key, b)
		}
		if n.Kind() == "ternary_expression" {
			jsx(el, n.ChildByFieldName("condition"), b)
			for _, key := range []string{"consequence", "alternative"} {
				branch(el, n.ChildByFieldName(key), key, b)
			}
		} else {
			jsxChildren(el, n, b)
		}
		// Outside JSX, conditions without any are plain logic.
		if el.Kind == "condition" && len(el.Children) == 0 && inCode(parent) {
			return
		}
		parent.Add(el)
		return
	}
	jsxChildren(parent, n, b)
}

func jsxChildren(parent *graph.Node, n *ts.Node, b []byte) {
	for i := range n.NamedChildCount() {
		jsx(parent, n.NamedChild(i), b)
	}
}

// branch adds what a condition renders on one side and marks which side it is.
func branch(el *graph.Node, n *ts.Node, key string, b []byte) {
	before := len(el.Children)
	jsx(el, n, b)
	for _, added := range el.Children[before:] {
		added.Props["branch"] = key
	}
}

func inCode(n *graph.Node) bool {
	return n.Kind == "component" || n.Tag == "if_statement" || n.Tag == "switch_case"
}

func condition(s string) string {
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		s = s[1 : len(s)-1]
	}
	return strings.TrimSpace(s)
}

// returned says how a branch ends: "null" renders nothing, "value" returns
// something else and "" goes on to the code after it.
func returned(n *ts.Node, b []byte) string {
	if n == nil {
		return ""
	}
	if n.Kind() == "return_statement" {
		switch strings.Trim(strings.TrimPrefix(n.Utf8Text(b), "return"), " \t\r\n;()") {
		case "", "null", "undefined":
			return "null"
		}
		return "value"
	}
	if n.Kind() == "statement_block" {
		for i := range n.NamedChildCount() {
			if value := returned(n.NamedChild(i), b); value != "" && n.NamedChild(i).Kind() == "return_statement" {
				return value
			}
		}
	}
	return ""
}

// ownBody tells the code of a component from the handlers and callbacks inside it.
func ownBody(n *ts.Node) bool {
	functions := 0
	for p := n.Parent(); p != nil; p = p.Parent() {
		switch p.Kind() {
		case "function_declaration", "function_expression", "arrow_function", "method_definition", "generator_function", "generator_function_declaration":
			functions++
		}
	}
	return functions == 1
}

// switchCases adds one condition per case with JSX. Cases that share a body are joined.
func switchCases(parent *graph.Node, n *ts.Node, b []byte) {
	value, body := condition(field(n, "value", b)), n.ChildByFieldName("body")
	if body == nil {
		return
	}
	var tests []string
	for i := range body.NamedChildCount() {
		c := body.NamedChild(i)
		label := c.ChildByFieldName("value")
		if c.Kind() == "switch_default" {
			tests = append(tests, "nenhum outro caso de "+value)
		} else if label != nil {
			tests = append(tests, value+" === "+label.Utf8Text(b))
		} else {
			continue
		}
		el := nodeAt(parent.Source.File, "switch_case", "condition", c)
		statements := false
		for j := range c.NamedChildCount() {
			child := c.NamedChild(j)
			if child.Kind() == "comment" || label != nil && child.Id() == label.Id() {
				continue
			}
			statements = true
			jsx(el, child, b)
		}
		if !statements {
			continue
		}
		el.Expression = strings.Join(tests, " || ")
		tests = nil
		if len(el.Children) > 0 {
			parent.Add(el)
		}
	}
}
