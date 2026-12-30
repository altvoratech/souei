package extract

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/altvoratech/souei/internal/ui/graph"
)

// Keep source ranges for definitions and document nodes, not for each scalar
// inside props, actions or state. Offsets and columns count bytes, like TSX.
type jsonObject struct {
	at     graph.Source
	fields map[string]any
}

func (o *jsonObject) text(key string) string {
	s, _ := o.fields[key].(string)
	return s
}

type jsonReader struct {
	*json.Decoder
	src              []byte
	file             string
	pos, line, start int
}

func (r *jsonReader) position(offset int) (uint, uint) {
	for ; r.pos < offset; r.pos++ {
		if r.src[r.pos] == '\n' {
			r.line++
			r.start = r.pos + 1
		}
	}
	return uint(r.line + 1), uint(offset - r.start + 1)
}

// Only follow structural keys. Decode everything else, including expressions,
// with the standard decoder, without interpreting a prop named "content".
func (r *jsonReader) value(depth int, definitions bool) (any, error) {
	if depth > 256 {
		return nil, fmt.Errorf("excessive JSON document depth")
	}
	token, err := r.Token()
	if err != nil {
		return nil, err
	}
	switch token {
	case json.Delim('{'):
		o := &jsonObject{fields: make(map[string]any)}
		o.at.File = r.file
		o.at.Line, o.at.Column = r.position(int(r.InputOffset()) - 1)
		for r.More() {
			name, err := r.Token()
			if err != nil {
				return nil, err
			}
			key := name.(string)
			if _, exists := o.fields[key]; exists {
				return nil, fmt.Errorf("duplicate key %q", key)
			}
			var v any
			if definitions || key == "content" || depth == 0 && (key == "elements" || key == "blocks") {
				v, err = r.value(depth+1, depth == 0 && key == "elements")
			} else {
				err = r.Decode(&v)
			}
			if err != nil {
				return nil, err
			}
			o.fields[key] = v
		}
		_, err = r.Token()
		o.at.EndLine, o.at.EndColumn = r.position(int(r.InputOffset()))
		return o, err
	case json.Delim('['):
		var values []any
		for r.More() {
			v, err := r.value(depth+1, false)
			if err != nil {
				return nil, err
			}
			values = append(values, v)
		}
		_, err = r.Token()
		return values, err
	}
	return token, nil
}

func (x *extractor) JSON(file string, src []byte) json.RawMessage {
	// Most JSON files are configuration or lockfiles. Don't build a tree for them.
	spec := bytes.Contains(src, []byte(`"elements"`)) && bytes.Contains(src, []byte(`"root"`))
	post := bytes.Contains(src, []byte(`"content"`)) && bytes.Contains(src, []byte(`"blocks"`)) && bytes.Contains(src, []byte(`"doc"`))
	if !spec && !post {
		return nil
	}
	r := jsonReader{Decoder: json.NewDecoder(bytes.NewReader(src)), file: file, src: src}
	r.UseNumber()
	v, err := r.value(0, false)
	if err != nil || len(bytes.TrimSpace(src[r.InputOffset():])) != 0 {
		if err == nil {
			err = fmt.Errorf("unexpected data after JSON value")
		}
		return (&fileData{Warnings: []string{file + ": " + err.Error()}}).encode()
	}
	root, ok := v.(*jsonObject)
	if !ok {
		return nil
	}
	var d fileData
	var component *graph.Node
	if defs, ok := root.fields["elements"].(*jsonObject); ok && root.text("root") != "" {
		component = d.spec(root, defs)
	} else if doc, ok := root.fields["content"].(*jsonObject); post && ok && doc.text("type") == "doc" {
		blocks, ok := root.fields["blocks"].([]any)
		if !ok {
			return nil
		}
		component = d.document(root, doc, blocks)
	} else {
		return nil
	}
	d.Components = map[string]graph.Wire{component.Tag: component.Pack(file)}
	return d.encode()
}
