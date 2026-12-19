package studio

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestScriptFooterReservesFullLineForStats(t *testing.T) {
	const stats = "110 characters · 21 words · ≈ 0:08"
	const notice = "Voice by Underdog Woof. Free for non-commercial use; commercial use needs a license from Underdog."
	for _, width := range []int{420, 600} {
		measure := func(text, hint string) int {
			var ops op.Ops
			gtx := layout.Context{
				Ops:         &ops,
				Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
				Constraints: layout.Constraints{Max: image.Pt(width, 800)},
			}
			return scriptFooter(text, hint).Layout(gtx).Size.Y
		}
		line := measure("0:08", "")
		full := measure(stats, notice)
		// A long license must wrap independently. Replacing the counts
		// with just the duration should leave the total height unchanged.
		if line <= 0 || measure(stats, "") != line || full <= line || full != measure("0:08", notice) {
			t.Errorf("width %d: one line %d, stats %d, with notice %d, shortened %d",
				width, line, measure(stats, ""), full, measure("0:08", notice))
		}
	}
}
