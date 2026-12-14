package openai

import (
	"testing"

	"github.com/mehran9675/sonora/internal/engines"
)

func TestVoicesMalformedURL(t *testing.T) {
	t.Parallel()
	e := New(Template("api", "API"), func() engines.Values {
		return engines.Values{"base_url": "http://[", "voices": "alice, bob"}
	})
	voices, err := e.Voices(t.Context(), nil, nil)
	if err != nil || len(voices) != 2 || voices[0].ID != "alice" || voices[1].ID != "bob" {
		t.Fatalf("expected configured voices, got %v, %v", voices, err)
	}
}
