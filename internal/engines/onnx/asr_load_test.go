package onnx

import (
	"context"
	"strings"
	"testing"

	"github.com/mehran9675/sonora/internal/engines"
)

func TestDistilWhisperRejectsUnsupportedTasksBeforeDownload(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		language  string
		translate bool
	}{
		{name: "translation", translate: true},
		{name: "multilingual", language: "de"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newRecognizer(whisperManifest(), t.TempDir(), whisperModels)
			req := engines.TranscribeRequest{Options: engines.Values{"model": whisperDistilV35}, Language: tc.language, Translate: tc.translate}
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
