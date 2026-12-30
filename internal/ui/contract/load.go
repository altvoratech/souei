package contract

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/altvoratech/souei/internal/files"
)

// Load reads a saved contract, including v1 tokens keyed by file:line.
func Load(name string) (Contract, error) {
	var c Contract
	if err := files.ReadJSON(name, &c); err != nil {
		return c, err
	}
	if c.Version != 1 || len(c.Required) == 0 {
		return c, fmt.Errorf("invalid contract")
	}
	// The last declaration in source order wins, regardless of JSON key order.
	last := map[string]int{}
	for key, value := range c.Required {
		if !strings.HasPrefix(key, "theme.") {
			continue
		}
		file, rest, _ := strings.Cut(key, ":")
		number, scope, ok := strings.Cut(rest, " ")
		if !ok || number == "" {
			continue
		}
		line, err := strconv.Atoi(number)
		if err != nil || line < 1 {
			continue
		}
		delete(c.Required, key)
		stable := file + " " + scope
		if line > last[stable] {
			last[stable] = line
			c.Required[stable] = value
		}
	}
	return c, nil
}
