package studio

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/components/badge"
	"github.com/mehran9675/sonora/ui/components/group"
	"github.com/mehran9675/sonora/ui/components/picker"
	"github.com/mehran9675/sonora/ui/components/statuspill"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/format"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

// voicePanel is the right-hand column: engine, voice, settings and the
// Generate button.
type voicePanel struct {
	p        *Page
	scroll   *scroll.Scroll
	engine   *picker.Trigger
	install  *giode.ButtonElement
	manage   *giode.ButtonElement
	generate *giode.ButtonElement
	eject    *giode.ButtonElement
	rt       *manager.Runtime // engine shown this frame
}

func newVoicePanel(p *Page) *voicePanel {
	v := &voicePanel{p: p}
	c := p.c
	v.engine = picker.NewTrigger(tr.Msg("Engine"), func() (string, string) {
		label, _ := statuspill.Describe(v.rt)
		return v.rt.Manifest().Name, format.Join(format.Parts(v.rt.Manifest().Vendor), tr.T(label))
	}, func() giode.Element { return badge.Engine(v.rt.Manifest(), 32) }, p.engines.Open)
	v.install = voicePanelInstallButton(func() {
		rt := v.rt
		done := func(err error) {
			if err == nil {
				c.Success(tr.T("{name} is ready", "name", rt.Manifest().Name))
				c.Manager.LoadVoices(rt, false)
			} else {
				c.Error(err)
			}
		}
		c.Setup(rt, done)
	})
	// callout sets Install's text every frame (core.SetupLabel).
	v.manage = voicePanelManageButton(func() { c.Go(core.PageEngines) })
	tr.Bind(func(s string) { v.manage.Label(s) }, "Open Engines")
	// footer sets Generate's text every frame.
	v.generate = voicePanelGenerateButton(p)
	v.eject = voicePanelEjectButton(func() {
		rt := v.rt
		if err := c.Manager.Eject(rt); err != nil {
			c.Error(err)
			return
		}
		c.Info(tr.T("{name} unloaded — memory freed", "name", rt.Manifest().Name))
	})
	tr.Bind(func(s string) { v.eject.Label(s) }, "Eject")
	v.scroll = voiceScroll(v)
	return v
}

func (v *voicePanel) element(rt *manager.Runtime) giode.Element {
	v.rt = rt
	card := theme.Card()
	card.Width, card.Height, card.Gap = 340, -1, 0
	card.Padding = giode.UniformInset(0)
	return voicePanelStack(card, v)
}

// compactElement is the same panel for the phone layout: full width,
// no inner scrolling (the whole page scrolls).
func (v *voicePanel) compactElement(rt *manager.Runtime) giode.Element {
	v.rt = rt
	card := theme.Card()
	card.Width, card.Gap = -1, 0
	card.Padding = giode.UniformInset(0)
	return voicePanelCompactStack(card, v)
}

func (v *voicePanel) content() giode.Element {
	rt := v.rt
	m := rt.Manifest()
	f := v.p.form(rt)
	els := []giode.Element{group.New(tr.T("Engine"), v.engineSection())}
	if callout := v.callout(); callout != nil {
		els = append(els, callout)
	}
	// The script card shows the hint on wide screens; a phone shows it
	// here.
	if giode.Compact() && m.Hint != "" && rt.State != manager.StateUnavailable {
		els = append(els, voicePanelContentText(m))
	}
	ready := rt.State == manager.StateReady || rt.State == manager.StateWorking
	if ready {
		els = append(els, group.New(tr.T("Voice"), voiceChoice(v.p.cloner, f)))
		if m.Speed {
			els = append(els, speedControl(f))
		}
		for _, fl := range f.fields {
			els = append(els, fl.Element())
		}
	}
	return voiceSettings(els)
}
