package studio

import (
	"github.com/xmhrnx/giode/v2"
)

// engineSection is the engine picker, plus an Eject control while the
// engine's model is held in memory.
func (v *voicePanel) engineSection() giode.Element {
	if !v.rt.Engine.Loaded() || v.rt.Busy() {
		return v.engine.Element()
	}
	return voicePanelEngineSectionStack(v)
}
