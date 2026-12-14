//go:build !android && !ios

package manager

import (
	"sync"
	"testing"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/settings"
)

func TestCommandVoicesDuringReload(t *testing.T) {
	t.Setenv("SONORA_HOME", t.TempDir())
	m := &Manager{settings: settings.Open()}
	options := engines.Values{"voices": "alice"}
	id := m.AddCustom(engines.KindCommand, "test", options)
	options["voices"] = "changed"
	engine := m.Get(id).Engine
	var wg sync.WaitGroup
	wg.Go(func() {
		voices, err := engine.Voices(t.Context(), nil, nil)
		if err != nil || len(voices) != 1 || voices[0].ID != "alice" {
			t.Errorf("configured voices = %v, %v", voices, err)
		}
	})
	// A different engine can be added or removed while the voice list loads.
	m.Reload()
	wg.Wait()
}
