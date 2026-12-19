package theme

import (
	"log"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"github.com/xmhrnx/giode/v2"
	"golang.org/x/image/font/gofont/gomono"

	"github.com/mehran9675/sonora/assets"
)

// Mono is the typeface used for logs and paths.
const Mono = "Go Mono"

// LoadFonts registers only the faces the UI uses. Inter is registered
// first so it is the default. System fallback still handles other scripts.
func LoadFonts() {
	var coll []font.FontFace
	add := func(family font.Typeface, weight font.Weight, data []byte) {
		face, err := opentype.Parse(data)
		if err != nil {
			log.Printf("font %s (%v): %v", family, weight, err)
			return
		}
		coll = append(coll, font.FontFace{
			Font: font.Font{Typeface: family, Weight: weight},
			Face: face,
		})
	}
	add("Inter", font.Normal, assets.InterRegular)
	add("Inter", font.Medium, assets.InterMedium)
	// Giode's bold maps to SemiBold at UI sizes.
	add("Inter", font.Bold, assets.InterSemiBold)
	add("Inter", font.ExtraBold, assets.InterBold)
	add(Mono, font.Normal, gomono.TTF)
	giode.RegisterFonts(coll)
}
