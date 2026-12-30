package extract

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/altvoratech/souei/internal/ui/graph"
)

// Expressions and actions remain available even when their result is unknown.
// Only initial state is read: an action describes a possible future write.
func specProps(n *graph.Node, element, state map[string]any, warn func(string)) {
	s := specState{root: state, warn: warn, remaining: 64 << 10}
	props, _ := element["props"].(map[string]any)
	for _, key := range slices.Sorted(maps.Keys(props)) {
		s.field = "props." + key
		if strings.HasPrefix(key, "$") {
			s.problem("reserved prop name")
			continue
		}
		v := props[key]
		if specExpression(v) {
			n.Props["$expr."+key] = specJSON(v)
			var ok bool
			if v, ok = s.value(v, 0); !ok {
				continue
			}
		}
		if v != nil {
			n.Props[key] = specText(v)
		}
	}
	if v, ok := element["visible"]; ok {
		s.field = "visible"
		n.Props["$visible"] = specJSON(v)
		if shown, known := s.condition(v, 0); known {
			n.Props["$shown"] = strconv.FormatBool(shown)
		}
	}
	if on, ok := element["on"]; ok {
		n.Props["$on"] = specJSON(on)
		s.actions(on)
	}
}

func specJSON(v any) string {
	b, _ := json.Marshal(v) // Values come from the JSON decoder.
	return string(b)
}

func specText(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	case bool:
		return strconv.FormatBool(x)
	}
	return specJSON(v)
}

func specExpression(v any) bool {
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			if strings.HasPrefix(k, "$") || specExpression(child) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(x, specExpression)
	}
	return false
}

type specState struct {
	root      map[string]any
	warn      func(string)
	field     string
	remaining int // Bound repeated expansions independently of state size.
}

func (s *specState) problem(message string) {
	s.warn(fmt.Sprintf("%.128s: %s", s.field, message))
}

// Resolve a JSON pointer, distinguishing a present null from a missing path.
func (s *specState) lookup(path any) (any, bool) {
	p, _ := path.(string)
	invalid := func() (any, bool) {
		s.problem(fmt.Sprintf("invalid state path %.128q", p))
		return nil, false
	}
	if !strings.HasPrefix(p, "/") {
		return invalid()
	}
	var v any = s.root
	for part := range strings.SplitSeq(p[1:], "/") {
		if strings.Contains(part, "~") {
			for i := range part {
				if part[i] == '~' && (i+1 == len(part) || part[i+1] != '0' && part[i+1] != '1') {
					return invalid()
				}
			}
			part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		}
		var found bool
		switch x := v.(type) {
		case map[string]any:
			v, found = x[part]
		case []any:
			i, err := strconv.ParseUint(part, 10, 64)
			if err != nil || len(part) > 1 && part[0] == '0' {
				return invalid()
			}
			if i < uint64(len(x)) {
				v, found = x[i], true
			}
		}
		if !found {
			s.problem(fmt.Sprintf("missing state path %.128q", p))
			return nil, false
		}
	}
	return v, true
}

// Do not serialize whole state subtrees into each referencing prop.
func (s *specState) readScalar(path any) (any, bool) {
	v, found := s.lookup(path)
	if !found || v == nil {
		return v, found
	}
	switch v.(type) {
	case string, json.Number, bool:
		size := len(specText(v))
		if size <= s.remaining {
			s.remaining -= size
			return v, true
		}
		s.problem("state expansion too large")
	default:
		s.problem("unsupported non-scalar state value")
	}
	return nil, false
}

func (s *specState) value(v any, depth int) (any, bool) {
	if depth > 64 {
		s.problem("expression too deep")
		return nil, false
	}
	e, object := v.(map[string]any)
	path, state := e["$state"]
	bind, binding := e["$bindState"]
	eq, compare := e["eq"]
	switch {
	case !object:
		if _, array := v.([]any); !array {
			return v, true
		}
	case binding && len(e) == 1:
		return s.readScalar(bind)
	case state && len(e) == 1:
		return s.readScalar(path)
	case state && compare && len(e) == 2:
		value, found := s.lookup(path)
		if !found {
			return nil, false
		}
		a, aOK := specScalar(value)
		b, bOK := specScalar(eq)
		if aOK && bOK {
			return a == b, true
		}
	case len(e) == 1 && e["$template"] != nil:
		if text, ok := e["$template"].(string); ok {
			return s.template(text)
		}
	case len(e) == 3 && e["$cond"] != nil:
		yes, hasYes := e["$then"]
		no, hasNo := e["$else"]
		if hasYes && hasNo {
			choose, known := s.condition(e["$cond"], depth+1)
			if !known {
				return nil, false
			}
			if choose {
				return s.value(yes, depth+1)
			}
			return s.value(no, depth+1)
		}
	}
	s.problem("unsupported expression")
	return nil, false
}

// Compare JSON numbers as numbers, not by their spelling. Object identity
// and numbers outside the runtime's range cannot be inferred here.
func specScalar(v any) (any, bool) {
	switch x := v.(type) {
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case nil, bool, string:
		return v, true
	}
	return nil, false
}

func (s *specState) condition(v any, depth int) (bool, bool) {
	if e, ok := v.(map[string]any); ok && len(e) == 1 && e["$state"] != nil {
		value, found := s.lookup(e["$state"])
		if !found {
			return false, false
		}
		if scalar, ok := specScalar(value); ok {
			return scalar != nil && scalar != false && scalar != "" && scalar != float64(0), true
		}
	} else {
		value, known := s.value(v, depth)
		if !known {
			return false, false
		}
		if b, ok := value.(bool); ok {
			return b, true
		}
	}
	s.problem("unsupported condition")
	return false, false
}

func (s *specState) template(text string) (any, bool) {
	var b strings.Builder
	for {
		literal, rest, more := strings.Cut(text, "${")
		b.WriteString(literal)
		if !more {
			return b.String(), true
		}
		path, tail, closed := strings.Cut(rest, "}")
		if !closed {
			s.problem("unterminated template expression")
			return nil, false
		}
		v, found := s.readScalar(path)
		if !found {
			return nil, false
		}
		if v == nil {
			s.problem("null template value")
			return nil, false
		}
		b.WriteString(specText(v))
		text = tail
	}
}

func (s *specState) actions(on any) {
	events, ok := on.(map[string]any)
	if !ok {
		s.warn("on: unresolved action")
		return
	}
	for _, event := range slices.Sorted(maps.Keys(events)) {
		s.field = "on." + event
		action, _ := events[event].(map[string]any)
		name, _ := action["action"].(string)
		if name != "setState" {
			s.problem(fmt.Sprintf("unresolved action %.128q", name))
			continue
		}
		params, _ := action["params"].(map[string]any)
		s.lookup(params["statePath"])
		if v, ok := params["value"]; !ok {
			s.problem("unresolved setState action: missing value")
		} else if specExpression(v) {
			s.value(v, 0)
		}
	}
}
