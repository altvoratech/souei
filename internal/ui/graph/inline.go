package graph

import "strings"

var inline = map[string]bool{}

func init() {
	for tag := range strings.FieldsSeq("a abbr b bdi bdo br button cite code data del dfn em i img input ins kbd label mark meter output progress q s samp select small span strong sub sup svg time u var wbr") {
		inline[tag] = true
	}
}

// Inline tells the HTML elements that stay in the same line as the text around them.
func Inline(tag string) bool { return inline[tag] }
