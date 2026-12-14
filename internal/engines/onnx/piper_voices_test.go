package onnx

import "testing"

func TestPiperVoiceDownloads(t *testing.T) {
	t.Parallel()
	for _, engine := range All(t.TempDir()) {
		if engine.Manifest().ID != "ondevice-piper" {
			continue
		}
		piper := engine.(*Engine)
		packages := make(map[string]bool)
		for _, choice := range piper.Models() {
			if packages[choice.Value] {
				t.Fatalf("duplicate Piper package %q", choice.Value)
			}
			packages[choice.Value] = true
		}
		for _, voice := range piper.Manifest().Voices {
			want := "vits-piper-" + voice.ID
			if !packages[want] || piper.pick(voice.ID, nil).ID != want {
				t.Errorf("voice %q does not resolve to an installable package %q", voice.ID, want)
			}
		}
		if !packages["vits-piper-kk_KZ-iseke-x_low"] {
			t.Fatal("missing Kazakh voice Iseke")
		}
		return
	}
	t.Fatal("missing on-device Piper engine")
}
