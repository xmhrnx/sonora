package shell

import (
	"bytes"
	"image"
	"image/png"
	"sync"

	"github.com/mehran9675/sonora/assets"
)

// logoImage decodes the pre-sized sidebar icon once.
var logoImage = sync.OnceValue(func() image.Image {
	img, err := png.Decode(bytes.NewReader(assets.Icon))
	if err != nil {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	return img
})
