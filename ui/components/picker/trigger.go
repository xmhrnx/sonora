package picker

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/ui/icons"
	"github.com/mehran9675/sonora/ui/tr"
)

// Trigger is the field that opens a picker, showing the current choice.
type Trigger struct {
	p *giode.PressableElement
}

// NewTrigger returns a field named name (for accessibility) showing label() (and an optional leading
// element from lead()) that calls onClick.
func NewTrigger(name string, label func() (title, detail string), lead func() giode.Element, onClick func()) *Trigger {
	t := &Trigger{}
	t.p = triggerButton(func(s giode.PressState) giode.Element {
		title, detail := label()
		border := "theme.border"
		if s.Hovered {
			border = "theme.text/0.25"
		}
		text := []giode.Element{triggerText(title)}
		if detail != "" {
			text = append(text, triggerDetail(detail))
		}
		row := []giode.Element{}
		if lead != nil {
			if el := lead(); el != nil {
				row = append(row, el)
			}
		}
		row = append(row,
			triggerRowStack(text),
			icons.Icon(icons.ChevronDown, 16, "theme.muted"),
		)
		return triggerContentRow(border, row)
	}, func(giode.ClickEvent) { onClick() })
	tr.Bind(func(s string) { t.p.Label(s) }, name)
	return t
}

// Element returns the field for layout.
func (t *Trigger) Element() giode.Element { return t.p }
