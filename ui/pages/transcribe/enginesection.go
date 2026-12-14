package transcribe

import (
	"github.com/xmhrnx/giode/v2"
)

// engineSection is the engine picker, plus Eject while a model is in
// memory.
func (v *panel) engineSection() giode.Element {
	if !v.rt.Engine.Loaded() || v.rt.Busy() {
		return v.engine.Element()
	}
	return panelEngineSectionStack(v)
}
