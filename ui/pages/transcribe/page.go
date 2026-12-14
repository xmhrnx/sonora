// Package transcribe is the speech-to-text screen: pick or record
// audio, choose an engine and language, transcribe, then edit, copy,
// export or speak the text.
package transcribe

import (
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/ui/components/emptystate"
	"github.com/mehran9675/sonora/ui/components/playerbar"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/icons"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

// Page is the Transcribe screen. Create it once.
type Page struct {
	c       *core.Ctx
	panel   *panel
	result  *result
	history *history
	player  *playerbar.Bar
	// left scrolls the result and history in the wide layout; column
	// scrolls everything in the phone layout.
	left, column *scroll.Scroll
	addEngine    *giode.ButtonElement

	// source is the audio waiting to be transcribed; temp marks a copy
	// Sonora made of a picked file (the Android picker hands over a
	// stream) to delete once it's transcribed. Recordings are kept.
	source, sourceName string
	temp               bool
}

// New builds the page and registers its hooks on c.
func New(c *core.Ctx) *Page {
	p := &Page{c: c}
	p.panel = newPanel(p)
	p.result = newResult(p)
	p.history = newHistory(p)
	p.player = playerbar.New(c)
	bar := theme.Scrolling(5)
	p.left = leftScroll(p, bar)
	p.column = columnScroll(p, bar)
	p.addEngine = addEngineButton(func() { c.ShowEngines(engines.TaskTranscribe) })
	tr.Bind(func(s string) { p.addEngine.Label(s) }, "Open Engines")
	c.Transcribe = func(path, title string) {
		p.setSource(path, title, false)
		c.Go(core.PageTranscribe)
	}
	c.UseTranscriber = func(id string) {
		p.selectEngine(id)
		c.Go(core.PageTranscribe)
	}
	if es := c.Transcripts.Entries(); len(es) > 0 {
		p.result.show(es[0])
	}
	// Copies of picked files are only kept until they're transcribed;
	// clear what an earlier session left behind.
	olds, _ := filepath.Glob(filepath.Join(core.PickedDir(), "*"))
	for _, f := range olds {
		os.Remove(f)
	}
	return p
}

// Element lays out the page.
func (p *Page) Element() giode.Element {
	rt := p.engine()
	if rt == nil {
		return emptystate.New(icons.Captions, tr.T("Add a speech-to-text engine"),
			tr.T("Install Whisper or another transcription engine from the Engines page, or connect a transcription API."),
			p.addEngine)
	}
	if giode.Compact() {
		return compactPage(p)
	}
	return widePage(p, rt)
}

// compactColumn stacks everything for narrow screens: settings with
// the Transcribe button, the result, the player and past transcripts.
func (p *Page) compactColumn() giode.Element {
	rt := p.engine()
	if rt == nil {
		return emptyColumn()
	}
	return compactContent(p, rt)
}
