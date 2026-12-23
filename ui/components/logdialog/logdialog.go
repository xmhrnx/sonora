// Package logdialog shows an engine's full log in a modal dialog.
package logdialog

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/components/logview"
	"github.com/mehran9675/sonora/ui/components/overlay"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/tr"
)

// Dialog is created once and registers itself as an overlay.
type Dialog struct {
	open             bool
	rt               *manager.Runtime
	view             *logview.View
	close, reinstall *giode.ButtonElement
}

// New returns a closed dialog.
func New(c *core.Ctx) *Dialog {
	d := &Dialog{}
	d.close = closeButton(func() { d.open = false })
	d.reinstall = reinstallButton(func() {
		if !d.canReinstall() {
			return
		}
		rt := d.rt
		c.Install(rt, func(err error) {
			if err != nil {
				c.Error(err)
				return
			}
			c.Success(tr.T("{engine} is installed", "engine", rt.Manifest().Name))
		})
	})
	tr.Bind(func(label string) { d.reinstall.Label(label) }, "Reinstall engine")
	overlay.Add(logDialog(d))
	return d
}

func (d *Dialog) canReinstall() bool {
	return d.rt != nil && d.rt.Manifest().Kind == engines.KindPython &&
		d.rt.State == manager.StateReady && !d.rt.Busy() && !d.rt.VoicesBusy
}

// Show opens the log of rt; it keeps updating while open.
func (d *Dialog) Show(rt *manager.Runtime) {
	d.rt = rt
	d.view = logview.New(func() []string { return rt.Log })
	d.open = true
}

func (d *Dialog) content() giode.Element {
	if d.rt == nil {
		return dialogContentBox()
	}
	body := giode.Element(d.view.Element(420))
	if len(d.rt.Log) == 0 {
		body = dialogContentBodyBox()
	}
	return dialogContentStack(d, body)
}
