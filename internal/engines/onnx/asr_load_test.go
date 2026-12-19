package onnx

import (
	"context"
	"strings"
	"testing"

	"github.com/mehran9675/sonora/internal/engines"
)

func TestEnglishWhisperRejectsUnsupportedTasksBeforeDownload(t *testing.T) {
	t.Parallel()
	for _, m := range whisperModels {
		english := strings.HasSuffix(m.ID, ".en") || strings.Contains(m.ID, "-distil-")
		if english != m.EnglishOnly {
			t.Fatalf("incorrect English-only flag for %s", m.ID)
		}
		if !english {
			continue
		}
		if got := supportedLanguage(m, ""); got != "en" {
			t.Fatalf("%s: expected English, got %q", m.ID, got)
		}
		for _, tc := range []struct {
			name      string
			language  string
			translate bool
		}{
			{name: "translation", translate: true},
			{name: "multilingual", language: "de"},
		} {
			t.Run(m.ID+"/"+tc.name, func(t *testing.T) {
				e := newRecognizer(whisperManifest(), t.TempDir(), whisperModels)
				req := engines.TranscribeRequest{Options: engines.Values{"model": m.ID}, Language: tc.language, Translate: tc.translate}
				// No network request should be made, even if validation regresses.
				ctx, cancel := context.WithCancel(t.Context())
				cancel()
				_, _, err := e.load(ctx, req, func(string) {})
				if err == nil || !strings.Contains(err.Error(), "only transcribes English") {
					t.Fatalf("expected an English-only error before download, got %v", err)
				}
			})
		}
	}
}
