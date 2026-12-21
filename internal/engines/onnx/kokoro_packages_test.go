//go:build sherpa

package onnx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/engines"
)

func TestKokoroPackage(t *testing.T) {
	root := os.Getenv("SONORA_TTS_PACKAGES")
	if root == "" {
		t.Skip("set SONORA_TTS_PACKAGES to the directory with the unpacked Kokoro int8 model")
	}
	e := &Engine{dir: root, m: kokoroManifest(), pick: byOption(kokoroModels)}
	defer e.Close()
	samples := map[string]string{
		"3": "Hello there.", "20": "Good morning.", "53": "Buenos días.", "30": "Bonjour à tous.",
		"31": "नमस्ते दुनिया", "35": "Buongiorno.", "37": "こんにちは。", "42": "Bom dia.", "45": "你好世界。",
	}
	for id, text := range samples {
		t.Run(id, func(t *testing.T) {
			r := engines.Request{Voice: id, Text: text, Output: filepath.Join(t.TempDir(), "out.wav")}
			if err := e.Synthesize(t.Context(), r, func(string) {}); err != nil {
				t.Fatal(err)
			}
			clip, err := wav.Read(r.Output)
			if err != nil {
				t.Fatal(err)
			}
			if len(clip.Samples) < clip.SampleRate/10 {
				t.Fatal("no usable audio")
			}
		})
	}
}
