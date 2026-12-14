// Package pagehead is the title row at the top of each page.
package pagehead

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/ui/theme"
)

// Head returns a title, subtitle and trailing actions. On narrow
// screens (compact) the actions move below the title.
func Head(compact bool, title, subtitle string, actions ...giode.Element) giode.Element {
	titleStyle := theme.Title
	if compact {
		titleStyle.FontSize = 22
	}
	textStyle := giode.Styles{Gap: 4, FlexGrow: 1}
	if compact {
		// Stacked vertically, growing would push the page content away.
		textStyle.FlexGrow = 0
	}
	text := headTextStack(textStyle, title, titleStyle, subtitle)
	if compact {
		if len(actions) == 0 {
			return text
		}
		return headStack(text, actions)
	}
	return headRow(text, actions)
}
