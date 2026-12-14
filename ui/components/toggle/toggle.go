// Package toggle is an on/off switch.
package toggle

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/ui/tr"
)

// Toggle is a stateful switch with a label. Create it once.
type Toggle struct {
	p  *giode.PressableElement
	on bool
	fn func(bool)
}

// New returns a switch labelled label (English, shown translated).
func New(label string, on bool, onChange func(bool)) *Toggle {
	t := &Toggle{on: on, fn: onChange}
	t.p = pressTarget(func(s giode.PressState) giode.Element {
		track := "theme.text/0.14"
		if t.on {
			track = "theme.primary"
		} else if s.Hovered {
			track = "theme.text/0.2"
		}
		knobLeft := 3
		if t.on {
			knobLeft = 19
		}
		sw := swBox(track, knobLeft)
		return contentRow(sw, label)
	}, func(giode.ClickEvent) {
		t.on = !t.on
		if t.fn != nil {
			t.fn(t.on)
		}
	})
	tr.Bind(func(s string) { t.p.Label(s) }, label)
	return t
}

// Set changes the state without calling onChange.
func (t *Toggle) Set(on bool) { t.on = on }

// On reports the state.
func (t *Toggle) On() bool { return t.on }

// Element returns the switch for layout.
func (t *Toggle) Element() giode.Element { return t.p }
