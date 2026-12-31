package extract

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/altvoratech/souei/internal/ui/graph"
)

func TestSpecInitialState(t *testing.T) {
	state := map[string]any{"a/b": []any{map[string]any{"~count": json.Number("2.0")}}, "done": false}
	var element map[string]any
	d := json.NewDecoder(strings.NewReader(`{
		"props": {
			"value": {"$bindState":"/a~1b/0/~0count"}, "empty": null,
			"text": {"$cond":{"$state":"/a~1b/0/~0count","eq":2},
				"$then":{"$template":"Done: ${/done}"}, "$else":"Other"}
		},
		"visible": {"eq":false,"$state":"/done"},
		"on": {"press":{"params":{"value":true,"statePath":"/done"},"action":"setState"}}
	}`))
	d.UseNumber()
	if err := d.Decode(&element); err != nil {
		t.Fatal(err)
	}
	n := &graph.Node{Props: graph.Map{"$id": "counter"}}
	specProps(n, element, state, func(w string) { t.Error(w) })
	p := n.Props
	if _, hasEmpty := p["empty"]; hasEmpty || p["value"] != "2.0" || p["text"] != "Done: false" || p["$shown"] != "true" || state["done"] != false {
		t.Fatal(p, state)
	}
	if p["$expr.value"] != `{"$bindState":"/a~1b/0/~0count"}` || p["$visible"] != `{"$state":"/done","eq":false}` ||
		p["$on"] != `{"press":{"action":"setState","params":{"statePath":"/done","value":true}}}` {
		t.Fatal(p)
	}
}

func TestSpecExpansionLimit(t *testing.T) {
	state := map[string]any{"chunk": strings.Repeat("a", 4096), "enabled": false}
	element := map[string]any{
		"props":   map[string]any{"text": map[string]any{"$template": strings.Repeat("${/chunk}", 100)}},
		"visible": map[string]any{"$state": "/enabled"},
	}
	n := &graph.Node{Props: graph.Map{"$id": "item"}}
	var warning string
	specProps(n, element, state, func(w string) { warning = w })
	if _, present := n.Props["text"]; present || n.Props["$shown"] != "false" || !strings.Contains(warning, "too large") {
		t.Fatal(n.Props, warning)
	}
}

func TestSpecUnknownValues(t *testing.T) {
	element := map[string]any{
		"props": map[string]any{
			"text": map[string]any{"$cond": map[string]any{"$state": "/absent", "eq": nil}, "$then": "yes", "$else": "no"},
			"hint": map[string]any{"$template": "Prefix ${/bad~2key}"},
			"$id":  "override",
		},
		"visible": map[string]any{"$state": "/flag", "neq": true},
		"on": map[string]any{
			"press":  map[string]any{"action": "setState", "params": map[string]any{"statePath": "/unknown"}},
			"change": map[string]any{"action": "submit"},
		},
	}
	n := &graph.Node{Props: graph.Map{"$id": "original"}}
	var warnings []string
	specProps(n, element, map[string]any{"flag": false}, func(w string) { warnings = append(warnings, w) })
	if n.Props["$id"] != "original" || n.Props["$expr.text"] == "" || n.Props["$visible"] == "" || n.Props["$on"] == "" {
		t.Fatal(n.Props)
	}
	for _, k := range []string{"text", "hint", "$shown"} {
		if _, known := n.Props[k]; known {
			t.Fatalf("unexpected resolved %s: %v", k, n.Props)
		}
	}
	want := []string{"props.$id: reserved prop name", `props.hint: invalid state path "/bad~2key"`,
		`props.text: missing state path "/absent"`, "visible: unsupported expression", `on.change: unresolved action "submit"`,
		`on.press: missing state path "/unknown"`, "on.press: unresolved setState action: missing value"}
	if !slices.Equal(warnings, want) {
		t.Fatal(warnings)
	}
}
