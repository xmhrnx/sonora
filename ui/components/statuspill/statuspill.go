// Package statuspill shows an engine's state as a colored dot and
// label.
package statuspill

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/tr"
)

// For returns the pill for rt.
func For(rt *manager.Runtime) giode.Element {
	label, color := Describe(rt)
	return Pill(label, color)
}

// Describe returns the translated label and theme color for rt's state.
func Describe(rt *manager.Runtime) (string, string) {
	switch rt.State {
	case manager.StateReady:
		return tr.T("Ready"), "theme.success"
	case manager.StateWorking:
		return tr.T("Working"), "theme.accent"
	case manager.StateInstalling:
		return tr.T("Installing"), "theme.primary"
	case manager.StateUnavailable:
		return tr.T("Unavailable"), "theme.warning"
	}
	if rt.Err != "" {
		return tr.T("Install failed"), "theme.danger"
	}
	return tr.T("Not installed"), "theme.muted"
}
