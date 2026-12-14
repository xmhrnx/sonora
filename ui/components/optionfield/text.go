package optionfield

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/ui/tr"
)

// text is a single-line input with optional suggestion chips.
type text struct {
	opt  engines.Option
	in   *input.Input
	sugg []*giode.PressableElement
}

func newText(opt engines.Option, st Store) *text {
	t := &text{opt: opt}
	t.in = textInText(func(s string) { st.Set(opt.ID, s) })
	if opt.Type == engines.OptionSecret {
		t.in.Password(true)
	}
	if k, ok := keyboards[opt.Keyboard]; ok {
		t.in.Keyboard(k)
	}
	t.in.SetText(fmt.Sprint(valueOr(st.Get(opt.ID), valueOr(opt.Default, ""))))
	for _, s := range opt.Suggestions {
		s := s
		t.sugg = append(t.sugg, textSuggPressable(func(ps giode.PressState) giode.Element {
			bg := "theme.text/0.05"
			if ps.Hovered {
				bg = "theme.primary/0.18"
			}
			return textContentBox(bg, s)
		}, s, func(giode.ClickEvent) { t.in.ChangeText(s) }))
	}
	return t
}

func (t *text) Element() giode.Element {
	// Fields are rebuilt whenever a form opens, so the label and
	// placeholder are translated here rather than bound. A placeholder
	// that's the default value isn't translated.
	placeholder := tr.T(t.opt.Placeholder)
	if t.opt.Placeholder == "" && t.opt.Default != nil {
		placeholder = fmt.Sprint(t.opt.Default)
	}
	t.in.Label(tr.T(t.opt.Label)).Placeholder(placeholder)
	if len(t.sugg) == 0 {
		return textBox(t)
	}
	chips := make([]giode.Element, len(t.sugg))
	for i, s := range t.sugg {
		chips[i] = s
	}
	return textStack(t, chips)
}

// keyboards maps an option's "keyboard" to giode's on-screen keyboards.
var keyboards = map[string]input.Keyboard{
	"url":    giode.KeyboardURL,
	"number": giode.KeyboardNumeric,
	"email":  giode.KeyboardEmail,
	"phone":  giode.KeyboardPhone,
}
