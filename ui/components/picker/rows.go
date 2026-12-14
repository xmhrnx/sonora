package picker

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
)

func (p *Picker) list() giode.Element {
	q := strings.ToLower(strings.TrimSpace(p.search.Text()))
	var rows []giode.Element
	group := "\x00"
	for _, it := range p.items() {
		if !it.matches(q) {
			continue
		}
		if it.Group != group {
			group = it.Group
			if group != "" {
				rows = append(rows, groupHeading(group))
			}
		}
		rows = append(rows, p.row(it))
	}
	if len(rows) == 0 {
		rows = append(rows, noMatches(q))
	}
	return pickerListStack(rows)
}

func (p *Picker) row(it Item) giode.Element {
	return p.rows.Get(it.ID+"\x00"+it.Label+"\x00"+it.Detail, func() *giode.PressableElement {
		return pickerRowPressable(func(s giode.PressState) giode.Element {
			sel := p.selected() == it.ID
			bg := ""
			switch {
			case sel:
				bg = "theme.primary/0.16"
			case s.Hovered:
				bg = "theme.text/0.05"
			}
			return optionRow(it, bg, sel)
		}, it, func(giode.ClickEvent) {
			p.open = false
			p.onPick(it)
		})
	})
}
