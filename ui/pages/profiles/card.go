package profiles

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/mehran9675/sonora/internal/profiles"
	"github.com/mehran9675/sonora/ui/components/playbutton"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

// card is one profile: play, its name (renamed in place), how long it
// is, what is said in it, and Use in Studio, rename and delete.
type card struct {
	c  *core.Ctx
	id string

	play       *giode.PressableElement
	use        *giode.ButtonElement
	rename     *giode.ButtonElement
	remove     *giode.ButtonElement
	transcribe *giode.ButtonElement

	editing bool
	name    *input.Input
	done    *giode.ButtonElement
	filling bool // a transcription engine is listening to it
}

func newCard(c *core.Ctx, id string) *card {
	cd := &card{c: c, id: id}
	pr, _ := c.Profiles.Get(id)
	cd.play = playbutton.New(c, c.Profiles.Path(pr), pr.Name, tr.T("Voice profile"))
	ghost := giode.Styles{Color: "theme.muted", Background: "theme.text", Padding: giode.UniformInset(8), BorderRadius: 8}
	cd.use = cardUseButton(func() {
		if c.UseProfile != nil {
			c.UseProfile(id)
		}
	})
	tr.Bind(func(s string) { cd.use.Label(s) }, "Use in Studio")
	cd.rename = cardRenameButton(ghost, func() {
		pr, _ := c.Profiles.Get(id)
		cd.name.SetText(pr.Name)
		cd.name.Focus()
		cd.editing = true
	})
	cd.remove = cardRemoveButton(ghost, func() {
		pr, _ := c.Profiles.Get(id)
		c.Toasts.ShowAction(giode.ToastWarning, tr.T("Delete {name}?", "name", pr.Name), tr.T("Delete"), func() {
			giode.AfterLayout(func() {
				if path := c.Profiles.Path(pr); c.Player.Loaded() == path {
					c.Player.Unload()
					c.Now = nil
				}
				c.Error(c.Profiles.Delete(id))
			})
		})
	})
	cd.transcribe = cardTranscribeButton(func() {
		pr, _ := c.Profiles.Get(id)
		cd.filling = true
		c.FillTranscript(pr, func(error) { cd.filling = false })
	})
	tr.Bind(func(s string) { cd.transcribe.Label(s) }, "Find out what is said")
	cd.name = profileNameInput(func(string) { cd.saveName() })
	tr.Bind(func(s string) { cd.name.Label(s) }, "Profile name")
	cd.done = cardDoneButton(cd)
	tr.Bind(func(s string) { cd.done.Label(s) }, "Save")
	return cd
}

func (cd *card) element(pr profiles.Profile) giode.Element {
	st := theme.Card()
	st.FlexDirection, st.Align, st.Gap, st.Width = giode.FlexDirectionRow, giode.AlignCenter, 16, -1
	st.Padding, st.Wrap = giode.SymmetricInset(16, 14), giode.WrapNoWrap
	kind := tr.T("Recorded")
	if pr.Imported {
		kind = tr.T("Imported")
	}
	meta := cardMetaRow(pr, kind)
	name := giode.Element(profileNameLabel(pr))
	actions := cardActionsRow(cd)
	if cd.editing {
		name = cardNameBox(cd)
		actions = editActions(cd)
	}
	body := []giode.Element{name, meta, cd.transcript(pr)}
	if giode.Compact() {
		// Phones put the actions under the text.
		body = append(body, actions)
		return compactProfileCard(st, cd, body)
	}
	return wideProfileCard(st, cd, body, actions)
}
