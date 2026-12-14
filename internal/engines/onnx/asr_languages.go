package onnx

import (
	"slices"
	"strings"

	"github.com/mehran9675/sonora/internal/engines/onnx/sherpa"
)

// whisperLanguages are the languages Whisper models know; sherpa-onnx
// ends the process when given any other. Cantonese ("yue") came with
// Large v3, so only it and Turbo know it.
var whisperLanguages = strings.Fields(`en zh de es ru ko fr ja pt tr pl ca nl ar sv it id hi fi vi he uk el ms cs ro
	da hu ta no th ur hr bg lt la mi ml cy sk te fa lv bn sr az sl kn et mk br eu is hy ne mn bs kk sq sw gl mr pa si
	km sn yo so af oc ka be tg sd gu am yi lo uz fo ht ps tk nn mt sa lb my bo tl mg as tt haw ln ha ba jw su`)

// senseVoiceLanguages are the language hints SenseVoice accepts.
var senseVoiceLanguages = []string{"zh", "en", "yue", "ja", "ko"}

// supportedLanguage selects English for Distil Whisper, a supported
// language hint for multilingual models, or "" for auto detection.
func supportedLanguage(m model, lang string) string {
	var known []string
	switch m.Family {
	case sherpa.Whisper:
		if m.ID == whisperDistilV35 {
			return "en"
		}
		if lang == "yue" && (m.ID == whisperTurbo || m.ID == whisperLargeV3) {
			return lang
		}
		known = whisperLanguages
	case sherpa.SenseVoice:
		known = senseVoiceLanguages
	}
	if slices.Contains(known, lang) {
		return lang
	}
	return ""
}
