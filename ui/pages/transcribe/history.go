package transcribe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/transcripts"
	"github.com/mehran9675/sonora/ui/tr"
)

// history lists earlier transcripts; a click opens one.
type history struct {
	p    *Page
	rows *giode.KeyedCache[string, *row]
}

// row is one past transcript.
type row struct {
	p      *Page
	id     string
	open   *giode.PressableElement
	export *giode.ButtonElement
	remove *giode.ButtonElement
}

func newHistory(p *Page) *history {
	return &history{p: p, rows: giode.NewKeyedCache[string, *row]()}
}

func (h *history) element() giode.Element {
	entries := h.p.c.Transcripts.Entries()
	if len(entries) == 0 {
		return historyBox()
	}
	els := []giode.Element{historyText()}
	for _, e := range entries {
		e := e
		els = append(els, h.rows.Get(e.ID, func() *row { return newRow(h.p, e) }).element())
	}
	return historyStack(els)
}

func newRow(p *Page, e transcripts.Entry) *row {
	r := &row{p: p, id: e.ID}
	c := p.c
	r.open = rowOpenPressable(func(s giode.PressState) giode.Element {
		// Read the stored entry each frame: its text may have been edited.
		cur, _ := c.Transcripts.Get(r.id)
		selected := p.result.entry != nil && p.result.entry.ID == r.id
		bg := ""
		switch {
		case selected:
			bg = "theme.primary/0.10"
		case s.Hovered:
			bg = "theme.text/0.04"
		}
		return rowContentRow(bg, cur)
	}, func(giode.ClickEvent) {
		if cur, ok := c.Transcripts.Get(r.id); ok {
			p.result.show(cur)
		}
	})
	tr.Bind(func(s string) { r.open.Label(s) }, "Open transcript")
	ghost := giode.Styles{Color: "theme.muted", Background: "theme.text", Padding: giode.UniformInset(8), BorderRadius: 8}
	r.export = rowExportButton(ghost, func() {
		if cur, ok := c.Transcripts.Get(r.id); ok {
			c.ExportTranscript(cur, cur.Text)
		}
	})
	r.remove = rowRemoveButton(ghost, func() {
		giode.AfterLayout(func() {
			cur, _ := c.Transcripts.Get(r.id)
			if path := c.Transcripts.AudioPath(cur); c.Player.Loaded() == path {
				c.Player.Unload()
				c.Now = nil
			}
			if p.result.entry != nil && p.result.entry.ID == r.id {
				p.result.clear()
			}
			c.Transcripts.Remove(r.id)
		})
	})
	return r
}
