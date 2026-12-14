// Package logdialog shows an engine's full log in a modal dialog.
package logdialog

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/components/logview"
	"github.com/mehran9675/sonora/ui/components/overlay"
)

// Dialog is created once and registers itself as an overlay.
type Dialog struct {
	open  bool
	rt    *manager.Runtime
	view  *logview.View
	close *giode.ButtonElement
}

// New returns a closed dialog.
func New() *Dialog {
	d := &Dialog{}
	d.close = closeButton(func() { d.open = false })
	overlay.Add(logDialog(d))
	return d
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
