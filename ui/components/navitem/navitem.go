// Package navitem is a navigation entry: a row in the sidebar, or a
// tab in the bottom bar on narrow screens.
package navitem

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/ui/icons"
	"github.com/mehran9675/sonora/ui/tr"
)

// Item is a clickable sidebar row. Create it once.
type Item struct {
	p       *giode.PressableElement
	compact bool
	tab     string // the bottom-bar label; the sidebar's when empty
}

// New returns an item showing icon and label; active reports whether
// it is the current page; badge (optional) returns a count to show.
// label is English (tr.Msg); it shows in the current language.
func New(icon, label string, active func() bool, badge func() string, onClick func()) *Item {
	it := &Item{}
	it.p = pressTarget(func(s giode.PressState) giode.Element {
		on := active()
		bg, fg := "", "theme.muted"
		switch {
		case on:
			bg, fg = "theme.primary/0.16", "theme.text"
		case s.Hovered:
			bg, fg = "theme.text/0.05", "theme.text"
		}
		iconColor := fg
		if on {
			iconColor = "theme.primary"
		}
		if it.compact {
			// A bottom-bar tab: icon over a short label, no badge.
			// Six tabs share a phone's width: the label keeps to one line.
			return contentStack(bg, icon, iconColor, it, label, fg)
		}
		row := []giode.Element{
			icons.Icon(icon, 18, iconColor),
			rowBox(label, fg),
		}
		if badge != nil {
			if b := badge(); b != "" {
				row = append(row, navBadge(b))
			}
		}
		return contentRow(bg, row)
	}, func(giode.ClickEvent) { onClick() })
	tr.Bind(func(s string) { it.p.Label(s) }, label)
	return it
}

// TabLabel sets a shorter label for the bottom bar, English (tr.Msg):
// "Settings (tab)" can read "Optionen" where "Einstellungen" won't fit.
func (it *Item) TabLabel(label string) *Item {
	it.tab = label
	return it
}

// Element returns the item as a sidebar row.
func (it *Item) Element() giode.Element {
	it.compact = false
	return it.p
}

// Tab returns the item as an equal-width bottom-bar tab.
func (it *Item) Tab() giode.Element {
	it.compact = true
	return itemTabBox(it)
}
