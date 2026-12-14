// Package progressbar draws one slim progress bar: filled to a known
// fraction, or a sliding stripe while the amount of work is unknown.
package progressbar

import (
	"image"
	"math"
	"time"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"

	"github.com/mehran9675/sonora/ui/theme"
)

type fraction float32

func (b fraction) draw(p *giode.Painter) {
	gtx := p.Context()
	w, h := gtx.Constraints.Max.X, gtx.Constraints.Max.Y
	r := h / 2
	track := properties.CalcColor("theme.text/0.08")
	paint.FillShape(gtx.Ops, track, clip.UniformRRect(image.Rect(0, 0, w, h), r).Op(gtx.Ops))

	var lo, hi int
	if float32(b) >= 0 {
		lo, hi = 0, int(float32(w)*min(1, float32(b)))
	} else {
		// A stripe a third of the width, gliding across every 1.4 s.
		t := math.Mod(float64(gtx.Now.UnixMilli())/1400, 1)
		stripe := float64(w) / 3
		start := -stripe + t*(float64(w)+stripe)
		lo, hi = max(0, int(start)), min(w, int(start+stripe))
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(16 * time.Millisecond)})
	}
	if hi > lo {
		defer clip.UniformRRect(image.Rect(0, 0, w, h), r).Push(gtx.Ops).Pop()
		from, to := properties.CalcColor(theme.BrandFrom), properties.CalcColor(theme.BrandTo)
		paint.LinearGradientOp{Stop1: f32.Pt(float32(lo), 0), Stop2: f32.Pt(float32(max(hi, lo+1)), 0), Color1: from, Color2: to}.Add(gtx.Ops)
		defer clip.UniformRRect(image.Rect(lo, 0, hi, h), r).Push(gtx.Ops).Pop()
		paint.PaintOp{}.Add(gtx.Ops)
	}
}
