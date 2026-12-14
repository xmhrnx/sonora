package transcribe

import (
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"github.com/mehran9675/sonora/internal/transcripts"
	"github.com/mehran9675/sonora/ui/components/chip"
	"github.com/mehran9675/sonora/ui/icons"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

// result shows the selected transcript, editable, with its exports.
type result struct {
	p     *Page
	entry *transcripts.Entry
	text  *input.Input
	save  *time.Timer // debounces saving edits

	play, copy, export, speak *giode.ButtonElement
}

func newResult(p *Page) *result {
	r := &result{p: p}
	c := p.c
	r.text = resultText(r)
	tr.Bind(func(s string) { r.text.Placeholder(s) }, "The transcript appears here.")
	tr.Bind(func(s string) { r.text.Label(s) }, "Transcript")
	ghost := giode.Styles{Color: "theme.muted", Background: "theme.text", FontSize: 13, Padding: giode.SymmetricInset(10, 6), BorderRadius: 8}
	button := func(label, icon string, fn func()) *giode.ButtonElement {
		return resultButtonButton(label, ghost, icon, func() {
			if r.entry != nil {
				fn()
			}
		})
	}
	r.play = button(tr.T("Play"), icons.Play, func() {
		c.PlayPause(c.Transcripts.AudioPath(*r.entry), r.entry.Title, tr.T("Transcribed audio"))
	})
	r.copy = button(tr.T("Copy"), icons.Copy, func() {
		c.App.SetClipboard(r.text.Text())
		c.Success(tr.T("Copied"))
	})
	r.export = button(tr.T("Export"), icons.Share, func() { c.ExportTranscript(*r.entry, r.text.Text()) })
	r.speak = button(tr.T("Speak"), icons.Speaker, func() { c.Speak(r.text.Text()) })
	return r
}

// element lays out the card; height 0 fills the space available.
func (r *result) element(height int) giode.Element {
	card := theme.Card()
	card.Width, card.Gap = -1, 12
	card.Padding = giode.Inset{Top: 16, Left: 24, Right: 16, Bottom: 16}
	if giode.Compact() {
		card.Padding.Left = 18
	}
	textHeight := 360
	if height > 0 {
		textHeight = height - 120
	}
	if r.entry == nil {
		return emptyResult(card)
	}
	e := r.entry
	meta := []giode.Element{chip.Chip(e.EngineName)}
	if l := languageName(e.Language); l != "" {
		label := l
		if e.Translated {
			label = tr.T("{language} → English", "language", l)
		}
		meta = append(meta, chip.Chip(label))
	}
	words := len(strings.Fields(r.text.Text()))
	meta = append(meta, resultMetaText(e, words))

	// A phone has room for the buttons' icons only.
	for _, b := range []struct {
		btn   *giode.ButtonElement
		label string
	}{{r.play, tr.Msg("Play")}, {r.copy, tr.Msg("Copy")}, {r.export, tr.Msg("Export")}, {r.speak, tr.Msg("Speak")}} {
		label := tr.T(b.label)
		if giode.Compact() {
			label = ""
		}
		b.btn.Label(label)
	}
	return transcriptResult(card, e, meta, textHeight, r)
}
