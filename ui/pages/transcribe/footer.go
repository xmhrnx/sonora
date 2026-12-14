package transcribe

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/components/enginestatus"
	"github.com/mehran9675/sonora/ui/icons"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

func (v *panel) footer() giode.Element {
	rt := v.rt
	c := v.p.c
	job := c.Manager.TranscribeJob
	ready := rt.State == manager.StateReady || rt.State == manager.StateWorking
	st := giode.Styles{Width: -1, Justify: giode.JustifyCenter, BackgroundGradient: theme.Brand(90), Color: "#ffffff", FontSize: 15,
		BorderRadius: theme.RadiusMd, Padding: giode.SymmetricInset(16, 13), BoxShadow: giode.BoxShadow{Y: 8, Blur: 24, Color: "#8b5cf650"}}
	if job != nil {
		st.BackgroundGradient, st.Background, st.BoxShadow = nil, "theme.danger", giode.BoxShadow{}
		v.run.Label(tr.T("Stop")).Icon(icons.Solid(icons.Stop, 14, ""))
	} else {
		v.run.Label(tr.T("Transcribe")).Icon(icons.Icon(icons.Captions, 18, ""))
	}
	v.run.Styles(st).Disabled(job == nil && (!ready || v.p.source == "" || v.recorder.Recording()))

	var status giode.Element
	switch {
	case job != nil:
		status = enginestatus.Running(job)
	case rt.Err != "" && rt.State == manager.StateReady:
		status = enginestatus.Failure(rt)
	case !ready:
		status = installPrompt()
	default:
		status = historyHint()
	}
	return panelFooterStack(v, status)
}
