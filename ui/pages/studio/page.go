// Package studio is the main screen: write text, choose an engine and
// voice, generate, and listen.
package studio

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/library"
	"github.com/mehran9675/sonora/internal/settings"
	"github.com/mehran9675/sonora/ui/components/emptystate"
	"github.com/mehran9675/sonora/ui/components/playerbar"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/icons"
	"github.com/mehran9675/sonora/ui/tr"
)

// Page is the Studio. Create it once.
type Page struct {
	c       *core.Ctx
	editor  *editor
	engines *enginePicker
	forms   map[string]*engineForm
	panel   *voicePanel
	cloner  *cloner
	player  *playerbar.Bar
	// column scrolls the one-column layout used on narrow screens.
	column *scroll.Scroll
	// addEngine leads to the Engines page when no engine exists yet,
	// which happens on mobile until an API server is added.
	addEngine *giode.ButtonElement
}

// New builds the Studio and registers its hooks on c.
func New(c *core.Ctx) *Page {
	p := &Page{c: c, forms: map[string]*engineForm{}}
	p.editor = newEditor(c)
	p.engines = newEnginePicker(c, p.selectEngine)
	p.player = playerbar.New(c)
	p.cloner = newCloner(c)
	p.panel = newVoicePanel(p)
	p.column = columnScroll(p)
	p.addEngine = addEngineButton(func() { c.Go(core.PageEngines) })
	tr.Bind(func(s string) { p.addEngine.Label(s) }, "Add an engine")
	c.UseEngine = func(id string) {
		p.selectEngine(id)
		c.Go(core.PageStudio)
	}
	c.UseProfile = p.useProfile
	c.Speak = func(text string) {
		p.editor.setText(text)
		c.Go(core.PageStudio)
	}
	c.Reuse = func(e library.Entry) {
		if rt := c.Manager.Get(e.EngineID); rt != nil && rt.Manifest().Task == engines.TaskConversation {
			c.Open(c.Library.Path(e), e.Text, e.EngineName, false)
			c.UseConversation(e.EngineID)
			return
		}
		p.editor.setText(e.Text)
		if c.Manager.Get(e.EngineID) != nil {
			p.selectEngine(e.EngineID)
			c.Settings.Update(func(s *settings.Settings) { s.Voices[e.EngineID] = e.Voice })
		}
		c.Open(c.Library.Path(e), e.EngineName, e.VoiceName, false)
		c.Go(core.PageStudio)
	}
	return p
}

// Element lays out the page.
func (p *Page) Element() giode.Element {
	rt := p.engine()
	if rt == nil {
		return emptystate.New(icons.Globe, tr.T("Connect a voice engine"),
			tr.T("Add an API server, such as Kokoro-FastAPI on your computer or a cloud TTS service, and Sonora speaks through it."),
			p.addEngine)
	}
	p.c.Manager.LoadVoices(rt, false)
	if giode.Compact() {
		return compactPage(p)
	}
	return widePage(p, rt)
}

// compactEditorHeight is the script card's height in the phone layout,
// before it's expanded: room for the header's 48dp touch targets, a few
// lines of text and the stats.
const compactEditorHeight = 300

// compactColumn stacks the same parts in one scrolling column for
// narrow screens: script, voice settings with Generate, player.
func (p *Page) compactColumn() giode.Element {
	rt := p.engine()
	if rt == nil {
		return emptyColumn()
	}
	g := core.Gutter()
	return compactContent(g, p, rt)
}
