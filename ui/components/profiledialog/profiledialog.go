// Package profiledialog records a new voice profile: a name, a passage
// to read aloud and the recorder. The passage becomes the profile's
// transcript, so cloning engines get the words without anyone typing
// them.
package profiledialog

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/mehran9675/sonora/internal/profiles"
	"github.com/mehran9675/sonora/ui/components/overlay"
	"github.com/mehran9675/sonora/ui/components/voicerecorder"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/icons"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

// Dialog is stateful; create one and Open it as often as needed.
type Dialog struct {
	c       *core.Ctx
	onSaved func(profiles.Profile)

	open    bool
	passage int
	take    string // the recording, until saved or discarded
	saving  bool

	name     *input.Input
	another  *giode.ButtonElement
	recorder *voicerecorder.Recorder
	play     *giode.PressableElement
	redo     *giode.ButtonElement
	cancel   *giode.ButtonElement
	save     *giode.ButtonElement
	close    *giode.ButtonElement
}

// New returns a closed dialog that calls onSaved with each profile it
// saves, on the UI goroutine.
func New(c *core.Ctx, onSaved func(profiles.Profile)) *Dialog {
	d := &Dialog{c: c, onSaved: onSaved}
	d.name = nameText()
	tr.Bind(func(s string) { d.name.Placeholder(s) }, "Name, like “My voice”")
	tr.Bind(func(s string) { d.name.Label(s) }, "Profile name")
	ghost := giode.Styles{Color: "theme.primary", Background: "theme.primary", FontSize: 12,
		Padding: giode.SymmetricInset(8, 5), BorderRadius: theme.RadiusSm}
	d.another = anotherButton(ghost, func() { d.passage = (d.passage + 1) % len(profiles.Passages) })
	tr.Bind(func(s string) { d.another.Label(s) }, "Another text")
	d.recorder = voicerecorder.NewWith(c, voicerecorder.Options{
		Max: profiles.MaxLength, Name: "profile",
		Hint:  tr.Msg("Read the text above at your normal pace."),
		Ready: tr.Msg("Sounds good — press Stop when you've read it all."),
	}, func(path string) { d.discard(); d.take = path })
	d.play = playPressable(func(s giode.PressState) giode.Element {
		icon := icons.Play
		if c.IsPlaying(d.take) {
			icon = icons.Pause
		}
		return contentBox(icon)
	}, func(giode.ClickEvent) { c.PlayPause(d.take, tr.T("Voice sample"), d.profileName()) })
	tr.Bind(func(s string) { d.play.Label(s) }, "Play recording")
	outline := giode.Styles{Color: "theme.text", Background: "theme.border", BorderColor: "theme.border", FontSize: 13,
		Padding: giode.SymmetricInset(14, 8), BorderRadius: theme.RadiusSm}
	d.redo = redoButton(outline, func() { d.discard() })
	tr.Bind(func(s string) { d.redo.Label(s) }, "Record again")
	d.cancel = cancelButton(outline, d)
	tr.Bind(func(s string) { d.cancel.Label(s) }, "Cancel")
	d.save = saveButton(d)
	tr.Bind(func(s string) { d.save.Label(s) }, "Save profile")
	d.close = closeButton(d)
	overlay.Add(profileDialog(d))
	return d
}

func (d *Dialog) content() giode.Element {
	title := dialogContentTitleRow(d)
	passage := dialogContentPassageStack(d)
	d.another.Disabled(d.recorder.Recording() || d.take != "")
	var take giode.Element
	switch {
	case d.recorder.Recording():
		take = d.recorder.Element()
	case d.take != "":
		take = dialogContentTakeRow(d)
	default:
		take = recordActions(d)
	}
	d.save.Disabled(d.take == "").Loading(d.saving)
	d.cancel.Disabled(d.recorder.Recording())
	return dialogContentStack(title, d, passage, take)
}
