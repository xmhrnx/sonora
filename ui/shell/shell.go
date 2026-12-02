package shell

import (
	"runtime"

	"github.com/xmhrnx/giode"

	"github.com/mehran9675/sonora/ui/core"
)

// Shell lays out the frame around the current page.
type Shell struct {
	c       *core.Ctx
	bar     giode.Element // macOS only: the title bar's row under the traffic lights
	sidebar *Sidebar
	pages   map[core.Page]func() giode.Element
}

// compactBelow is the width, in dp, up to which the app uses the
// one-column phone layout with a bottom tab bar. Inside it,
// giode.Compact() reports true, which is how pages and components
// adapt.
const compactBelow = 760

// New builds the shell; pages maps each page to its view function.
func New(c *core.Ctx, pages map[core.Page]func() giode.Element, onTheme func()) *Shell {
	s := &Shell{c: c, sidebar: NewSidebar(c, onTheme), pages: pages}
	// Elsewhere the system draws the title bar (app.go styles it); on
	// macOS the content runs under it, so this row holds the title and
	// the drag area beside the native traffic lights.
	if runtime.GOOS == "darwin" && !core.Mobile {
		s.bar = giode.TitleBar(c.App, "Sonora", giode.Styles{Background: "theme.surface", Color: "theme.muted"}).
			Variant(giode.TitleBarMac).NativeButtons()
	}
	return s
}
