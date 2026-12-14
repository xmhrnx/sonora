package shell

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/tr"
)

// Tabs lays out the same navigation as a bottom bar for narrow screens.
func (s *Sidebar) Tabs() giode.Element {
	tabs := make([]giode.Element, len(s.items))
	for i, it := range s.items {
		tabs[i] = it.Tab()
	}
	return sidebarTabsRow(tabs)
}

// Element lays out the sidebar.
func (s *Sidebar) Element() giode.Element {
	els := []giode.Element{logo(), sidebarBox()}
	for _, it := range s.items {
		els = append(els, it.Element())
	}
	els = append(els,
		sidebarSpacer(),
		s.engineSummary(),
		s.theme,
	)
	return sidebarStack(els)
}

func (s *Sidebar) engineSummary() giode.Element {
	ready := len(s.c.Manager.Ready())
	msg := tr.N("{n} engines ready", ready)
	m := s.c.Manager
	for _, rt := range m.Engines() {
		if rt.Busy() && rt.State == manager.StateInstalling {
			msg = tr.T("Installing {name}", "name", rt.Manifest().Name)
		}
	}
	if j := m.TranscribeJob; j != nil {
		msg = tr.T("Transcribing with {name}", "name", j.Runtime.Manifest().Name)
	}
	if j := m.Job; j != nil {
		msg = tr.T("Generating with {name}", "name", j.Runtime.Manifest().Name)
	}
	return sidebarEngineSummaryRow(msg)
}
