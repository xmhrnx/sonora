package library

import (
	"github.com/xmhrnx/giode/v2"
)

// column stacks list rows.
func column(els []giode.Element) giode.Element {
	// Room for the scrollbar, which phones don't show.
	right := 12
	if giode.Compact() {
		right = 0
	}
	return columnStack(right, els)
}
