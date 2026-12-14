package engines

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/components/chip"
	"github.com/mehran9675/sonora/ui/components/picker"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

// card is one engine tile.
type card struct {
	c  *core.Ctx
	rt *manager.Runtime

	install   *giode.ButtonElement
	cancel    *giode.ButtonElement
	use       *giode.ButtonElement
	logBtn    *giode.ButtonElement
	remove    *giode.ButtonElement
	configure *giode.ButtonElement
	site      *giode.ButtonElement
	eject     *giode.ButtonElement

	// Choosing a model to download, for engines with a model choice:
	// choosing shows the chooser in place of the card's details.
	choosing bool
	choice   string
	models   *picker.Picker
	model    *picker.Trigger
	download *giode.ButtonElement
	back     *giode.ButtonElement
	addModel *giode.ButtonElement
}

// Fixed heights for each part of a card, so every card is the same
// size whatever its state.
const (
	cardHeight   = 356
	descHeight   = 64 // three lines
	metaHeight   = 32 // two lines
	statusHeight = 38
)

func (cd *card) element() giode.Element {
	rt := cd.rt
	m := rt.Manifest()
	st := theme.Card()
	st.Width, st.Height, st.Gap, st.Overflow = 318, cardHeight, 12, giode.OverflowHidden
	if giode.Compact() {
		st.Width = -1 // one card per row on a phone
	}
	header := cardHeaderRow(m, rt)
	var tags []giode.Element
	for _, t := range m.Tags {
		tags = append(tags, chip.Chip(tr.T(t)))
	}
	if cd.choosing && cd.rt.State != manager.StateInstalling {
		// The chooser takes the place of the description, tags, details
		// and status.
		return modelChooserCard(st, header, cd)
	}
	return engineDetails(st, header, m, tags, cd)
}
