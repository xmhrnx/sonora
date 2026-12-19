package studio

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/components/enginestatus"
	"github.com/mehran9675/sonora/ui/icons"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

func (v *voicePanel) footer() giode.Element {
	rt := v.rt
	c := v.p.c
	busy := c.Manager.Job != nil
	ready := rt.State == manager.StateReady || rt.State == manager.StateWorking
	st := giode.Styles{Width: -1, Justify: giode.JustifyCenter, BackgroundGradient: theme.Brand(90), Color: "#ffffff", FontSize: 15, BorderRadius: theme.RadiusMd,
		Padding: giode.SymmetricInset(16, 13), BoxShadow: giode.BoxShadow{Y: 8, Blur: 24, Color: "#8b5cf650"}}
	if busy {
		st.BackgroundGradient = nil
		st.Background = "theme.danger"
		st.BoxShadow = giode.BoxShadow{}
		v.generate.Label(tr.T("Stop")).Icon(icons.Solid(icons.Stop, 14, ""))
	} else {
		v.generate.Label(tr.T("Generate speech")).Icon(icons.Icon(icons.Sparkles, 18, ""))
	}
	v.generate.Styles(st).Disabled(!busy && (!ready || rt.Busy() || v.p.editor.text() == ""))

	var status giode.Element
	switch {
	case busy:
		job := c.Manager.Job
		status = enginestatus.Running(job)
	case rt.Err != "" && rt.State == manager.StateReady:
		status = enginestatus.Failure(rt)
	case !ready:
		status = installPrompt()
	default:
		status = autosaveHint()
	}
	return voicePanelFooterStack(v, status)
}
