// Package set handles lists of unique names.
package set

import (
	"slices"
)

// Sorted orders items in place, without duplicates. It never returns nil.
func Sorted(items []string) []string {
	slices.Sort(items)
	if items == nil {
		return []string{}
	}
	return slices.Compact(items)
}
