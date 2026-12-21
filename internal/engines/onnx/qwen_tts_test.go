//go:build android || (ios && arm64) || (sherpa && qwen3)

package onnx

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/engines"
)

func TestQwenRuntime(t *testing.T) {
	e := withQwenTTS(nil, t.TempDir())[0]
	defer e.Close()
	if e.Loaded() || e.Installed() {
		t.Fatal("Qwen must start unloaded")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := e.Synthesize(ctx, engines.Request{}, func(string) {}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if model, err := openQwen(t.TempDir()); err == nil {
		model.close()
		t.Fatal("loaded empty model directory")
	}
}

func TestQwenSynthesis(t *testing.T) {
	root := os.Getenv("SONORA_ONDEVICE_TEST")
	if root == "" {
		t.Skip("set SONORA_ONDEVICE_TEST to download or reuse the Qwen3-TTS GGUF files")
	}
	e := withQwenTTS(nil, filepath.Join(root, "models", "ondevice"))[0]
	defer e.Close()
	r := engines.Request{Text: "Hello from Sonora.", Output: filepath.Join(t.TempDir(), "out.wav")}
	for _, name := range []string{"default", "clone"} {
		if err := e.Synthesize(t.Context(), r, func(line string) { t.Log(line) }); err != nil {
			t.Fatal(name, err)
		}
		clip, err := wav.Read(r.Output)
		if err != nil || len(clip.Samples) == 0 || !e.Loaded() {
			t.Fatalf("%s: no audio or model not loaded (%v)", name, err)
		}
		r.Reference, r.Output = r.Output, filepath.Join(t.TempDir(), "clone.wav")
	}
	e.Close()
	if e.Loaded() {
		t.Fatal("model still loaded after Close")
	}
}
