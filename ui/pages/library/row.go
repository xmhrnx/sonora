package library

import (
	"strings"

	"github.com/xmhrnx/giode/v2"

	lib "github.com/mehran9675/sonora/internal/library"
	"github.com/mehran9675/sonora/ui/components/playbutton"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/theme"
)

// row is one clip in the list.
type row struct {
	c      *core.Ctx
	e      lib.Entry
	play   *giode.PressableElement
	reuse  *giode.ButtonElement
	share  *giode.ButtonElement
	remove *giode.ButtonElement
}

func newRow(c *core.Ctx, e lib.Entry) *row {
	r := &row{c: c, e: e}
	path := c.Library.Path(e)
	r.play = playbutton.New(c, path, e.VoiceName, e.EngineName)
	ghost := giode.Styles{Color: "theme.muted", Background: "theme.text", Padding: giode.UniformInset(8), BorderRadius: 8}
	r.reuse = rowReuseButton(ghost, func() { c.Reuse(e) })
	r.share = rowShareButton(ghost, func() { c.ExportFile(path, e.VoiceName+" - "+firstWords(e.Text, 6)) })
	r.remove = rowRemoveButton(ghost, func() {
		giode.AfterLayout(func() {
			if c.Player.Loaded() == path {
				c.Player.Unload()
				c.Now = nil
			}
			c.Library.Remove(e.ID)
		})
	})
	return r
}

func (r *row) element() giode.Element {
	e := r.e
	card := theme.Card()
	card.FlexDirection, card.Align, card.Gap, card.Width = giode.FlexDirectionRow, giode.AlignCenter, 16, -1
	card.Padding = giode.SymmetricInset(16, 14)
	card.Wrap = giode.WrapNoWrap
	return rowRow(card, r, e)
}

// firstWords returns up to n words of text, for a file name.
func firstWords(text string, n int) string {
	w := strings.Fields(text)
	if len(w) > n {
		w = w[:n]
	}
	return strings.Join(w, " ")
}
