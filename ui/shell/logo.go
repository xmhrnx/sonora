package shell

import (
	"bytes"
	"image"
	"image/png"
	"sync"

	"golang.org/x/image/draw"

	"github.com/mehran9675/sonora/assets"
)

// logoImage is the app icon, decoded once and shrunk for the sidebar so
// it stays crisp.
var logoImage = sync.OnceValue(func() image.Image {
	src, err := png.Decode(bytes.NewReader(assets.Icon))
	if err != nil {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	dst := image.NewNRGBA(image.Rect(0, 0, 128, 128))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	return dst
})
