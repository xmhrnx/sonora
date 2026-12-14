package studio

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/profiles"
	"github.com/mehran9675/sonora/internal/settings"
	"github.com/mehran9675/sonora/ui/components/picker"
	"github.com/mehran9675/sonora/ui/components/profiledialog"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/icons"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

// cloner is the Clone tab: the voice profile to copy, chosen from the
// Profiles page's list or recorded right here. The engine gets the
// profile's recording and its transcript; nobody types anything.
type cloner struct {
	c       *core.Ctx
	list    *picker.Picker
	trigger *picker.Trigger
	play    *giode.PressableElement
	create  *giode.ButtonElement
	manage  *giode.ButtonElement
	fill    *giode.ButtonElement
	dialog  *profiledialog.Dialog
	filling bool
}

func newCloner(c *core.Ctx) *cloner {
	cl := &cloner{c: c}
	choose := func(id string) { c.Settings.Update(func(s *settings.Settings) { s.Profile = id }) }
	cl.dialog = profiledialog.New(c, func(p profiles.Profile) { choose(p.ID) })
	cl.list = picker.New(tr.Msg("Choose a voice profile"), func() []picker.Item {
		var items []picker.Item
		for _, p := range c.Profiles.List() {
			items = append(items, picker.Item{ID: p.ID, Label: p.Name, Detail: profileDetail(p)})
		}
		return items
	}, func() string { p, _ := cl.selected(); return p.ID }, func(it picker.Item) { choose(it.ID) })
	cl.trigger = picker.NewTrigger(tr.Msg("Voice profile"), func() (string, string) {
		p, ok := cl.selected()
		if !ok {
			return tr.T("Choose a voice profile"), ""
		}
		return p.Name, profileDetail(p)
	}, nil, cl.list.Open)
	cl.play = clonerPlayPressable(func(s giode.PressState) giode.Element {
		p, _ := cl.selected()
		icon := icons.Solid(icons.Play, 13, "theme.primary")
		if c.IsPlaying(c.Profiles.Path(p)) {
			icon = icons.Solid(icons.Pause, 13, "theme.primary")
		}
		bg := "theme.primary/0.14"
		if s.Hovered {
			bg = "theme.primary/0.26"
		}
		return clonerContentBox(bg, icon)
	}, func(giode.ClickEvent) {
		if p, ok := cl.selected(); ok {
			c.PlayPause(c.Profiles.Path(p), p.Name, tr.T("Voice profile"))
		}
	})
	tr.Bind(func(s string) { cl.play.Label(s) }, "Play recording")
	ghost := giode.Styles{Color: "theme.primary", Background: "theme.primary", FontSize: 12,
		Padding: giode.SymmetricInset(8, 5), BorderRadius: theme.RadiusSm}
	cl.create = clonerCreateButton(ghost, cl)
	tr.Bind(func(s string) { cl.create.Label(s) }, "New profile")
	cl.manage = clonerManageButton(ghost, func() { c.Go(core.PageProfiles) })
	tr.Bind(func(s string) { cl.manage.Label(s) }, "All profiles")
	cl.fill = clonerFillButton(ghost, func() {
		if p, ok := cl.selected(); ok {
			cl.filling = true
			c.FillTranscript(p, func(error) { cl.filling = false })
		}
	})
	tr.Bind(func(s string) { cl.fill.Label(s) }, "Find out what is said")
	return cl
}

// selected is the profile to clone: the one chosen, or the newest.
func (cl *cloner) selected() (profiles.Profile, bool) {
	if p, ok := cl.c.Profiles.Get(cl.c.Settings.Get().Profile); ok {
		return p, true
	}
	if all := cl.c.Profiles.List(); len(all) > 0 {
		return all[0], true
	}
	return profiles.Profile{}, false
}

// element lays out the tab for an engine described by m.
func (cl *cloner) element(m *engines.Manifest) giode.Element {
	note := giode.Styles{Color: "theme.muted", FontSize: 12, LineHeight: 17}
	links := clonerLinksRow(cl)
	p, ok := cl.selected()
	if !ok {
		return noProfiles(note, links)
	}
	body := []giode.Element{
		clonerBodyRow(cl),
		links,
	}
	if p.Transcript == "" && m.Transcript != engines.CloneNone {
		msg := tr.T("{engine} works out what is said itself.", "engine", m.Name)
		style := note
		if m.Transcript == engines.CloneRequired {
			msg = tr.T("{engine} needs to know what is said in this recording.", "engine", m.Name)
			style.Color = "theme.danger"
		}
		row := []giode.Element{clonerRowBox(msg, style)}
		switch {
		case cl.filling:
			row = append(row, clonerRowText())
		case cl.c.CanFillTranscripts():
			row = append(row, cl.fill)
		case m.Transcript == engines.CloneRequired:
			row[0] = clonerBox(m, style)
		}
		body = append(body, cloneTranscriptRow(row))
	}
	return cloneSettings(body)
}
