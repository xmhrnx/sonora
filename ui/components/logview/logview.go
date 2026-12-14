// Package logview shows an engine's log in a monospaced, scrollable
// panel that follows new lines.
package logview

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
)

// View is a stateful log panel. Create it once per log.
type View struct {
	scroll *scroll.Scroll
	lines  func() []string
	seen   int
}

// New returns a panel showing lines().
func New(lines func() []string) *View {
	v := &View{lines: lines}
	v.scroll = contentScroll(func() giode.Element {
		ls := v.lines()
		rows := make([]giode.Element, 0, len(ls))
		for _, l := range ls {
			rows = append(rows, logviewText(l))
		}
		return contentStack(rows)
	})
	return v
}

// Element returns the panel at height dp.
func (v *View) Element(height int) giode.Element {
	if n := len(v.lines()); n != v.seen {
		v.seen = n
		v.scroll.ScrollTo(1e9) // follow the tail
	}
	return viewBox(height, v)
}
