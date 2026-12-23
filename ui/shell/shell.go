package shell

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/ui/core"
)

// Shell lays out the frame around the current page.
type Shell struct {
	c       *core.Ctx
	sidebar *Sidebar
	live    *liveBar
	pages   map[core.Page]func() giode.Element
}

// The wide layout needs a 232dp sidebar, 340dp panel, 68dp of
// gutters and at least 460dp for the editor and its toolbar.
const compactBelow = 1100

// New builds the shell; pages maps each page to its view function.
func New(c *core.Ctx, pages map[core.Page]func() giode.Element, onTheme func()) *Shell {
	return &Shell{c: c, sidebar: NewSidebar(c, onTheme), live: newLiveBar(c), pages: pages}
}
