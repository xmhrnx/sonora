package manager

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mehran9675/sonora/internal/audio"
	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/library"
	"github.com/mehran9675/sonora/internal/settings"
)

// Like Kitten and Coqui, this adapter must load the model to list speakers.
type dynamicEngine struct {
	engines.Engine
	manifest engines.Manifest
	calls    int
	err      error
	spoken   string
}

func (e *dynamicEngine) Manifest() *engines.Manifest { return &e.manifest }
func (e *dynamicEngine) Close()                      {}
func (e *dynamicEngine) Voices(context.Context, engines.Values, engines.Logger) ([]engines.Voice, error) {
	e.calls++
	return []engines.Voice{{ID: "a", Name: "Alpha"}, {ID: "b", Name: "Beta"}}, e.err
}
func (e *dynamicEngine) Synthesize(_ context.Context, r engines.Request, _ engines.Logger) error {
	e.spoken = r.Voice
	return wav.Write(r.Output, &audio.Clip{SampleRate: 16000, Samples: make([]float32, 1600)})
}

func dynamicRuntime(t *testing.T) (*Manager, *Runtime, *dynamicEngine, func()) {
	t.Helper()
	t.Setenv("SONORA_HOME", t.TempDir())
	e := &dynamicEngine{manifest: engines.Manifest{ID: "dynamic", Kind: engines.KindPython}}
	rt := &Runtime{Engine: e, State: StateReady}
	posted := make(chan func(), 10)
	m := &Manager{settings: settings.Open(), library: library.Open(t.TempDir()), post: func(fn func()) { posted <- fn }}
	wait := func() {
		t.Helper()
		select {
		case fn := <-posted:
			fn()
		case <-time.After(3 * time.Second):
			t.Fatal("missing UI completion")
		}
	}
	return m, rt, e, wait
}

func TestStudioDoesNotStartVoiceWorker(t *testing.T) {
	m, rt, e, wait := dynamicRuntime(t)
	for range 10 {
		m.LoadVoices(rt, false)
		if rt.VoicesBusy || rt.VoicesLoaded {
			t.Fatal("displaying the engine triggered voice discovery")
		}
	}
	opened := 0
	open := func() { opened++ }
	m.PrepareVoicePicker(rt, open)
	m.PrepareVoicePicker(rt, open)
	if !rt.Busy() {
		t.Fatal("loading should prevent overlapping jobs")
	}
	wait()
	if opened != 1 || e.calls != 1 || len(rt.Voices) != 2 || rt.Busy() {
		t.Fatal("expected one explicit voice request")
	}
	if err := m.Eject(rt); err != nil {
		t.Fatal(err)
	}
	m.LoadVoices(rt, false)
	m.PrepareVoicePicker(rt, open)
	if opened != 2 || e.calls != 1 || rt.VoicesBusy {
		t.Fatal("picker did not reuse voices after eject")
	}
}

func TestVoiceDiscoveryRetriesOnlyOnRequest(t *testing.T) {
	m, rt, e, wait := dynamicRuntime(t)
	e.err = errors.New("offline")
	m.PrepareVoicePicker(rt, func() { t.Fatal("opened after failed lookup") })
	wait()
	m.LoadVoices(rt, false)
	if rt.Err == "" || rt.Busy() || rt.VoicesBusy || rt.VoicesLoaded {
		t.Fatal("failed voice lookup should wait for retry")
	}
	e.err = nil
	m.PrepareVoicePicker(rt, func() {})
	wait()
	if e.calls != 2 || !rt.VoicesLoaded || rt.Err != "" {
		t.Fatal("retry failed")
	}
}

func TestGenerateBeforeOpeningVoicePicker(t *testing.T) {
	for _, tc := range []struct{ want, spoken string }{{"", "a"}, {"b", "b"}, {"removed", "a"}} {
		t.Run("voice-"+tc.want, func(t *testing.T) {
			m, rt, e, wait := dynamicRuntime(t)
			in := Input{Text: "hi", Voice: engines.Voice{ID: tc.want}}
			m.Generate(rt, in, func(entry library.Entry, err error) {
				if err != nil {
					t.Fatal(err)
				}
				if entry.Voice != tc.spoken || entry.VoiceName == "" {
					t.Fatalf("wrong recorded voice: %+v", entry)
				}
			})
			wait()
			if e.spoken != tc.spoken || e.calls != 1 || !rt.VoicesLoaded {
				t.Fatalf("voice %q, calls %d, loaded %v", e.spoken, e.calls, rt.VoicesLoaded)
			}
		})
	}
}

func TestIgnoreStaleVoiceList(t *testing.T) {
	m, rt, e, wait := dynamicRuntime(t)
	e.manifest.Options = []engines.Option{{ID: "model", Scope: engines.ScopeLoad, Default: "old"}}
	m.PrepareVoicePicker(rt, func() { t.Fatal("opened picker for the previous model") })
	m.settings.SetValue(e.manifest.ID, "model", "other")
	wait()
	if rt.Busy() || rt.VoicesBusy || rt.VoicesLoaded || len(rt.Voices) > 0 {
		t.Fatal("stale voice list retained after a model switch")
	}
}

func TestManifestVoicesStayAvailableWithoutWorker(t *testing.T) {
	m, rt, e, _ := dynamicRuntime(t)
	e.manifest.Voices = []engines.Voice{{ID: "static"}}
	m.LoadVoices(rt, false)
	if !rt.VoicesLoaded || rt.VoicesBusy || len(rt.Voices) != 1 || rt.Voices[0].ID != "static" {
		t.Fatal("expected immediate access to the manifest's voices")
	}
}
