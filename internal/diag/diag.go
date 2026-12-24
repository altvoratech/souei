// Package diag describes problems and differences found in maps.
package diag

import (
	"fmt"
)

// Difference is a requirement of a reference that a target does not meet.
type Difference struct{ Severity, Key, Expected, Observed string }

// Item is one finding. Level is ERROR, CRITICAL, WARNING or UNRESOLVED, which marks a
// limit of static analysis.
type Item struct{ Level, At, Message string }

// List collects findings in order.
type List []Item

// Add appends a finding.
func (d *List) Add(level, at, message string) { *d = append(*d, Item{level, at, message}) }

// Result returns the first finding that should fail a command. With strict, any does.
func (d List) Result(strict bool) error {
	for _, x := range d {
		if strict || x.Level == "ERROR" || x.Level == "CRITICAL" {
			return fmt.Errorf("%s %s: %s", x.Level, x.At, x.Message)
		}
	}
	return nil
}
