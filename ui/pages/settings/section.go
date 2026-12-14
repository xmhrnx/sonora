// Package settings is the Settings screen.
package settings

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/ui/theme"
)

// section is a titled settings card.
func section(title, subtitle string, rows ...giode.Element) giode.Element {
	st := theme.Card()
	st.Width, st.Gap = -1, 18
	head := sectionHeadStack(title, subtitle)
	return sectionStack(st, head, rows)
}

// setting is one labelled row: label and help on the left, control on
// the right - or the control below the label on narrow screens.
func (p *Page) setting(label, help string, control giode.Element) giode.Element {
	textStyle := giode.Styles{FlexGrow: 1, Gap: 3}
	if giode.Compact() {
		textStyle.FlexGrow = 0 // stacked: must not grow vertically
	}
	text := pageSettingTextStack(textStyle, label, help)
	if giode.Compact() {
		return pageSettingStack(text, control)
	}
	return pageSettingRow(text, control)
}
