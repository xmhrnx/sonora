//go:build sherpa

package onnx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/engines/onnx/sherpa"
)

// TestRecognizerPackages runs the upstream examples from full, unpacked
// archives. The app normally discards test_wavs during installation.
func TestRecognizerPackages(t *testing.T) {
	root := os.Getenv("SONORA_ASR_PACKAGES")
	if root == "" {
		t.Skip("set SONORA_ASR_PACKAGES to the directory with unpacked recognition packages")
	}
	found := false
	for _, list := range [][]model{moonshineModels, whisperModels, qwenASRModels} {
		for _, m := range list {
			dir := filepath.Join(root, m.ID)
			if _, err := os.Stat(dir); os.IsNotExist(err) {
				continue
			}
			found = true
			t.Run(m.ID, func(t *testing.T) {
				cfg, err := recognizerConfig(dir, m)
				if err != nil {
					t.Fatal(err)
				}
				cfg.Language = supportedLanguage(m, "")
				rec, err := sherpa.NewRecognizer(cfg)
				if err != nil {
					t.Fatal(err)
				}
				defer rec.Close()
				sample := "0.wav"
				if m.Family == sherpa.Qwen3ASR {
					sample = "de.wav"
				}
				clip, err := wav.Read(filepath.Join(dir, "test_wavs", sample))
				if err != nil {
					t.Fatal(err)
				}
				result, err := rec.Recognize(clip.Samples, clip.SampleRate)
				if err != nil {
					t.Fatal(err)
				}
				if strings.TrimSpace(result.Text) == "" {
					t.Fatal("empty transcript")
				}
				t.Log(result.Text)
			})
		}
	}
	if !found {
		t.Fatal("no supported recognition packages found")
	}
}
