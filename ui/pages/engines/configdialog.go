package engines

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/components/optionfield"
	"github.com/mehran9675/sonora/ui/components/overlay"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/tr"
)

// configDialog edits a custom engine's setup options in place.
type configDialog struct {
	c      *core.Ctx
	open   bool
	rt     *manager.Runtime
	fields []*optionfield.Field
	done   *giode.ButtonElement
}

func newConfigDialog(c *core.Ctx) *configDialog {
	d := &configDialog{c: c}
	d.done = configDialogDoneButton(func() {
		d.open = false
		if d.rt != nil {
			c.Manager.LoadVoices(d.rt, true)
		}
	})
	tr.Bind(func(s string) { d.done.Label(s) }, "Done")
	overlay.Add(configureEngineDialog(d))
	return d
}

func (d *configDialog) show(rt *manager.Runtime) {
	d.rt = rt
	m := rt.Manifest()
	st := optionfield.Store{
		Get: func(id string) any { return d.c.Settings.Values(m.ID)[id] },
		Set: func(id string, v any) { d.c.Settings.SetValue(m.ID, id, v) },
	}
	d.fields = nil
	for _, o := range m.Options {
		if o.Scope == engines.ScopeSetup {
			d.fields = append(d.fields, optionfield.New(o, st))
		}
	}
	d.open = true
}

func (d *configDialog) content() giode.Element {
	if d.rt == nil {
		return configDialogContentBox()
	}
	els := []giode.Element{configDialogContentText(d)}
	for _, f := range d.fields {
		els = append(els, f.Element())
	}
	els = append(els, configDialogContentRow(d))
	return configDialogContentStack(els)
}
