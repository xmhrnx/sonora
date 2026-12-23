//go:build sherpa && qwen3

package onnx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/engines"
)

// Point SONORA_SPEECH_TEST at a data folder containing installed packs
// and an input.wav recording to exercise the same native path as mobile.
func TestNativeSpeechPacks(t *testing.T) {
	root := os.Getenv("SONORA_SPEECH_TEST")
	if root == "" {
		t.Skip("set SONORA_SPEECH_TEST to a data folder")
	}
	count := 0
	for _, engine := range All(root) {
		e, ok := engine.(*speechEngine)
		if !ok {
			continue
		}
		for id := range e.DownloadedModels() {
			count++
			t.Run(id, func(t *testing.T) {
				opts := engines.Resolve(e.Manifest().Options, engines.Values{"model": id})
				req := engines.ConversationRequest{Audio: filepath.Join(root, "input.wav"), Output: filepath.Join(t.TempDir(), "reply.wav"), Options: opts}
				if err := e.Conversation(t.Context(), req, func(s string) { t.Log(s) }); err != nil {
					t.Fatal(err)
				}
				clip, err := wav.Read(req.Output)
				if err != nil || len(clip.Samples) == 0 || clip.SampleRate != 24000 {
					t.Fatalf("invalid audio: %v", err)
				}
				t.Logf("%d samples", len(clip.Samples))
			})
		}
	}
	if count == 0 {
		t.Fatal("no installed packs found")
	}
}
