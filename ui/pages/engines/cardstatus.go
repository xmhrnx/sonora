package engines

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/manager"
)

// status is the one-line state area: install progress, a problem, or
// whether the model is in memory.
func (cd *card) status() giode.Element {
	rt := cd.rt
	m := rt.Manifest()
	switch {
	case rt.State == manager.StateInstalling:
		return cardStatusStack(rt)
	case rt.Err != "":
		return cardStatusText(rt)
	case rt.State == manager.StateUnavailable && m.Hint != "":
		return unavailableHint(m)
	case rt.Engine.Loaded():
		return cardStatusRow()
	case cd.downloadedModels() != "":
		text := installedModels(cd)
		if rt.State != manager.StateReady || cd.allDownloaded() {
			return text
		}
		// Download another model.
		return downloadActions(text, cd)
	}
	return cardStatusBox()
}
