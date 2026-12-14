// Package actionsheet is a dialog listing actions for one item - save
// a copy, share, export as… - opened from a single button, which keeps
// rows narrow enough for a phone. One sheet serves the whole app.
package actionsheet

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/ui/components/overlay"
)

// Action is one choice in the sheet.
type Action struct {
	Icon   string // path from package icons
	Label  string
	Detail string // optional second line
	Do     func()
}

// Sheet is the shared dialog. Create it once.
type Sheet struct {
	open    bool
	title   string
	actions []Action
	rows    []*giode.PressableElement
	close   *giode.ButtonElement
}

// New creates the sheet and registers it as an overlay.
func New() *Sheet {
	s := &Sheet{}
	s.close = closeButton(func() { s.open = false })
	overlay.Add(sheetDialog(s))
	return s
}

// Show opens the sheet titled title with actions.
func (s *Sheet) Show(title string, actions ...Action) {
	s.title, s.actions = title, actions
	s.rows = make([]*giode.PressableElement, len(actions))
	for i, a := range actions {
		a := a
		s.rows[i] = sheetShowPressable(func(ps giode.PressState) giode.Element {
			bg := ""
			if ps.Hovered {
				bg = "theme.text/0.05"
			}
			text := []giode.Element{actionLabel(a)}
			if a.Detail != "" {
				text = append(text, actionDetail(a))
			}
			return sheetShowContentRow(bg, a, text)
		}, a, func(giode.ClickEvent) {
			s.open = false
			a.Do()
		})
	}
	s.open = true
}

func (s *Sheet) content() giode.Element {
	els := []giode.Element{sheetContentRow(s)}
	for _, r := range s.rows {
		els = append(els, r)
	}
	return sheetContentStack(els)
}
