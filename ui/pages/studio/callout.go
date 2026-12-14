package studio

import (
	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/components/enginestatus"
	"github.com/xmhrnx/giode/v2"
)

func (v *voicePanel) callout() giode.Element {
	rt := v.rt
	var model giode.Element
	switch rt.State {
	case manager.StateNotInstalled:
		if fl := v.p.form(rt).modelField(); fl != nil {
			model = fl.Element()
		}
		v.install.Label(v.p.c.SetupLabel(rt))
	case manager.StateInstalling, manager.StateUnavailable:
	default:
		return nil
	}
	return enginestatus.Setup(rt, model, v.install, v.manage)
}
