package transcribe

import (
	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/components/enginestatus"
	"github.com/xmhrnx/giode/v2"
)

func (v *panel) callout() giode.Element {
	rt := v.rt
	var model giode.Element
	switch rt.State {
	case manager.StateNotInstalled:
		if o := rt.Manifest().ModelOption(); o != nil {
			for _, fl := range v.form(rt).fields {
				if fl.ID() == o.ID {
					model = fl.Element()
				}
			}
		}
		v.install.Label(v.p.c.SetupLabel(rt))
	case manager.StateInstalling, manager.StateUnavailable:
	default:
		return nil
	}
	return enginestatus.Setup(rt, model, v.install, v.manage)
}
