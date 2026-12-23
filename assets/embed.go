// Package assets embeds the fonts and icon bundled with the app.
package assets

import _ "embed"

// Inter (SIL Open Font License, see fonts/OFL.txt). Embed the faces
// directly so loading a font doesn't copy it out of an embed.FS.
var (
	//go:embed fonts/Inter-Regular.ttf
	InterRegular []byte
	//go:embed fonts/Inter-Medium.ttf
	InterMedium []byte
	//go:embed fonts/Inter-SemiBold.ttf
	InterSemiBold []byte
	//go:embed fonts/Inter-Bold.ttf
	InterBold []byte
)

// Icon is the 128px runtime icon. Packages use the full-size artwork.
//
//go:embed icon/icon-window.png
var Icon []byte

// GGUFNotice covers llama.cpp, ggml and qwen3-tts.cpp in native builds.
//
//go:embed licenses/gguf.txt
var GGUFNotice string
