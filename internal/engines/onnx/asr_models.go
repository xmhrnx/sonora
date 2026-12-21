package onnx

import "github.com/mehran9675/sonora/internal/engines/onnx/sherpa"

// whisperTurbo and whisperLargeV3 also know Cantonese (see
// supportedLanguage).
const (
	whisperTurbo   = "sherpa-onnx-whisper-turbo"
	whisperLargeV3 = "sherpa-onnx-whisper-large-v3"
)

// The speech recognition packages. Sizes are downloads; Whisper
// packages carry fp32 and int8 models, and only int8 is unpacked.
var (
	whisperModels = []model{
		{ID: "sherpa-onnx-whisper-tiny", Label: "Tiny · 39M", Size: "110 MB"},
		{ID: "sherpa-onnx-whisper-base", Label: "Base · 74M", Size: "197 MB"},
		{ID: "sherpa-onnx-whisper-small", Label: "Small · 244M", Size: "609 MB"},
		{ID: whisperTurbo, Label: "Large v3 Turbo · 809M", Size: "537 MB"},
		{ID: "sherpa-onnx-whisper-medium", Label: "Medium · 769M", Size: "1.9 GB"},
		{ID: whisperLargeV3, Label: "Large v3 · 1550M", Size: "1.1 GB"},
		{ID: "sherpa-onnx-whisper-distil-large-v3.5", Label: "Distil Large v3.5 · English", Size: "504 MB", EnglishOnly: true},
		{ID: "sherpa-onnx-whisper-large-v1", Label: "Large v1", Size: "1 GB"},
		{ID: "sherpa-onnx-whisper-large-v2", Label: "Large v2", Size: "1.1 GB"},
		{ID: "sherpa-onnx-whisper-tiny.en", Label: "Tiny · English", Size: "113 MB", EnglishOnly: true},
		{ID: "sherpa-onnx-whisper-base.en", Label: "Base · English", Size: "199 MB", EnglishOnly: true},
		{ID: "sherpa-onnx-whisper-small.en", Label: "Small · English", Size: "606 MB", EnglishOnly: true},
		{ID: "sherpa-onnx-whisper-medium.en", Label: "Medium · English", Size: "1.8 GB", EnglishOnly: true},
		{ID: "sherpa-onnx-whisper-distil-small.en", Label: "Distil Small · English", Size: "433 MB", EnglishOnly: true},
		{ID: "sherpa-onnx-whisper-distil-medium.en", Label: "Distil Medium · English", Size: "961 MB", EnglishOnly: true},
		{ID: "sherpa-onnx-whisper-distil-large-v2", Label: "Distil Large v2 · English", Size: "550 MB", EnglishOnly: true},
		{ID: "sherpa-onnx-whisper-distil-large-v3", Label: "Distil Large v3 · English", Size: "505 MB", EnglishOnly: true},
	}
	// parakeetModels: v3 knows 25 European languages and finds which
	// is spoken; v2 is English only, a little more accurate there.
	parakeetModels = []model{
		{ID: "sherpa-onnx-nemo-parakeet-tdt-0.6b-v3-int8", Label: "TDT 0.6B v3 · 25 languages", Size: "464 MB", Family: sherpa.Transducer},
		{ID: "sherpa-onnx-nemo-parakeet-tdt-0.6b-v2-int8", Label: "TDT 0.6B v2 · English", Size: "482 MB", Family: sherpa.Transducer},
	}
	senseVoiceModels = []model{
		{ID: "sherpa-onnx-sense-voice-zh-en-ja-ko-yue-int8-2025-09-09", Label: "Small · int8", Size: "158 MB", Family: sherpa.SenseVoice},
		{ID: "sherpa-onnx-sense-voice-zh-en-ja-ko-yue-2025-09-09", Label: "Small · Full quality · fp32", Size: "887 MB", Family: sherpa.SenseVoice},
	}
	// barkModels are Conway Research's Underdog Bark 3.0 recognizers,
	// English fine-tunes of Parakeet TDT 0.6B v3, as sherpa-onnx files
	// converted by velddev (weights unchanged but for quantization).
	qwenASRModels = []model{
		{ID: "sherpa-onnx-qwen3-asr-0.6B-int8-2026-03-25", Label: "0.6B · int8", Size: "879 MB", Family: sherpa.Qwen3ASR},
	}
	barkModels = []model{
		{ID: "underdog-bark-3.0-int4", Label: "Bark 3.0 · Compact · int4", Size: "397 MB", Family: sherpa.Transducer,
			Repo: "velddev/Underdog-Bark-3.0-sherpa-onnx", Files: transducerFiles("int4")},
		{ID: "underdog-bark-3.0-int8", Label: "Bark 3.0 · int8", Size: "685 MB", Family: sherpa.Transducer,
			Repo: "velddev/Underdog-Bark-3.0-sherpa-onnx", Files: transducerFiles("int8")},
		{ID: "underdog-bark-3.0-plus-int8", Label: "Bark 3.0 Plus · int8", Size: "685 MB", Family: sherpa.Transducer,
			Repo: "velddev/Underdog-Bark-3.0-Plus-sherpa-onnx", Files: transducerFiles("int8")},
	}
	moonshineModels = []model{
		{ID: "sherpa-onnx-moonshine-tiny-en-int8", Label: "Tiny · English · 27M", Size: "108 MB", Family: sherpa.Moonshine},
		{ID: "sherpa-onnx-moonshine-base-en-int8", Label: "Base · English · 61M", Size: "251 MB", Family: sherpa.Moonshine},
		moonshineV2("tiny-en", "Tiny v2 · English", "29 MB"),
		moonshineV2("tiny-ja", "Tiny v2 · Japanese", "46 MB"),
		moonshineV2("tiny-ko", "Tiny v2 · Korean", "47 MB"),
		moonshineV2("base-ar", "Base v2 · Arabic", "114 MB"),
		moonshineV2("base-zh", "Base v2 · Chinese", "95 MB"),
		moonshineV2("base-en", "Base v2 · English", "106 MB"),
		moonshineV2("base-ja", "Base v2 · Japanese", "99 MB"),
		moonshineV2("base-es", "Base v2 · Spanish", "49 MB"),
		moonshineV2("base-uk", "Base v2 · Ukrainian", "106 MB"),
		moonshineV2("base-vi", "Base v2 · Vietnamese", "102 MB"),
	}
)

func moonshineV2(variant, label, size string) model {
	return model{ID: "sherpa-onnx-moonshine-" + variant + "-quantized-2026-02-27",
		Label: label, Size: size, Family: sherpa.Moonshine, MergedDecoder: true}
}

func init() {
	for i := range whisperModels {
		whisperModels[i].Family, whisperModels[i].Int8 = sherpa.Whisper, true
	}
	for _, list := range [][]model{whisperModels, parakeetModels, senseVoiceModels, moonshineModels, barkModels, qwenASRModels} {
		for i := range list {
			list[i].Release, list[i].Extra = "asr-models", []string{sileroVAD}
		}
	}
}

// transducerFiles are a NeMo transducer's files at a quantization.
func transducerFiles(quant string) []string {
	return []string{"encoder." + quant + ".onnx", "decoder." + quant + ".onnx", "joiner." + quant + ".onnx", "tokens.txt"}
}
