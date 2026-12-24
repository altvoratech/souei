package history

import (
	"encoding/json"

	"github.com/altvoratech/souei/internal/project"
)

// Document is the map together with its history, as embedded in the offline page.
type Document struct {
	Project *project.Project
	History *History
}

func (d Document) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(d.Project)
	if err != nil || d.History == nil {
		return b, err
	}
	h, err := json.Marshal(d.History)
	if err != nil {
		return nil, err
	}
	b = append(b[:len(b)-1], `,"history":`...)
	return append(append(b, h...), '}'), nil
}
