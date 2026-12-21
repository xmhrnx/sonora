//go:build !android && !(ios && arm64) && !(sherpa && qwen3)

package onnx

import "github.com/mehran9675/sonora/internal/engines"

func withQwenTTS(list []engines.Engine, _ string) []engines.Engine { return list }
