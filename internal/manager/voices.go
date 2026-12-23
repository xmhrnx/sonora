package manager

import (
	"context"
	"reflect"

	"github.com/mehran9675/sonora/internal/engines"
)

// LoadVoices fetches the engine's voice list in the background once;
// pass force to refresh it (after changing the model, say).
func (m *Manager) LoadVoices(rt *Runtime, force bool) {
	if rt.VoicesBusy || (rt.VoicesLoaded && !force) || rt.State != StateReady {
		return
	}
	man := rt.Manifest()
	if man.Task != engines.TaskSpeak {
		rt.VoicesLoaded = true
		return
	}
	if len(man.Voices) > 0 {
		rt.Voices, rt.VoicesLoaded = man.Voices, true
		return
	}
	// A Python adapter returns dynamic voices from load(), which can
	// download weights and start a long-lived worker. Rendering Studio,
	// installing or ejecting a model must never trigger that work.
	if man.Kind == engines.KindPython {
		return
	}
	m.fetchVoices(rt, nil)
}

// PrepareVoicePicker loads dynamic Python voices only on an explicit
// picker request. A previously fetched list survives model ejection.
func (m *Manager) PrepareVoicePicker(rt *Runtime, open func()) {
	if rt.VoicesBusy {
		return
	}
	if !rt.needsVoiceModel() {
		open()
		return
	}
	if rt.State == StateReady && !rt.Busy() {
		m.fetchVoices(rt, open)
	}
}

func (rt *Runtime) needsVoiceModel() bool {
	man := rt.Manifest()
	return man.Kind == engines.KindPython && man.Task == engines.TaskSpeak && len(man.Voices) == 0 && !rt.VoicesLoaded
}

func (m *Manager) fetchVoices(rt *Runtime, open func()) {
	rt.VoicesBusy = true
	man := rt.Manifest()
	opts := engines.Subset(man.Options, m.values(man), engines.ScopeLoad)
	sink := m.sink(rt)
	ctx := context.Background()
	if open != nil {
		// Model loading must not overlap a generation or an uninstall.
		ctx, rt.cancel = context.WithCancel(ctx)
	}
	go func() {
		vs, err := rt.Engine.Voices(ctx, opts, sink.Log)
		sink.finish(func() {
			if open != nil {
				rt.cancel()
				rt.cancel = nil
			}
			rt.VoicesBusy = false
			if !m.sameVoiceOptions(rt, opts) {
				return
			}
			// Allow a failed picker request to be retried. Background
			// lookups must not retry on every frame.
			rt.VoicesLoaded = err == nil || open == nil
			if err != nil {
				rt.Err = explain(err).Error()
				return
			}
			rt.Voices = vs
			if open != nil {
				rt.Err = ""
				open()
			}
		})
	}()
}

func (m *Manager) sameVoiceOptions(rt *Runtime, opts engines.Values) bool {
	man := rt.Manifest()
	return reflect.DeepEqual(opts, engines.Subset(man.Options, m.values(man), engines.ScopeLoad))
}

// values returns an engine's option values with defaults filled in.
// Until the user picks a model, the model option names one that's
// downloaded, rather than the manifest's default.
func (m *Manager) values(man *engines.Manifest) engines.Values {
	stored := m.settings.Values(man.ID)
	v := engines.Resolve(man.Options, stored)
	if o := man.ModelOption(); o != nil {
		if _, picked := stored[o.ID]; !picked {
			if id := m.firstDownloaded(man); id != "" {
				v[o.ID] = id
			}
		}
	}
	return v
}

// Values is values for the UI: what a setting shows when the user
// hasn't changed it.
func (m *Manager) Values(man *engines.Manifest) engines.Values { return m.values(man) }

// firstDownloaded returns the first model choice on this device, or "".
func (m *Manager) firstDownloaded(man *engines.Manifest) string {
	have := m.Downloaded(man.ID)
	for _, c := range man.ModelOption().Choices {
		if have[c.Value] {
			return c.Value
		}
	}
	return ""
}

// Downloaded reports which models of the engine with id are on this
// device (nil for engines without a model choice).
func (m *Manager) Downloaded(id string) map[string]bool {
	rt := m.byID[id]
	if rt == nil || len(engines.Models(rt.Engine)) == 0 {
		return nil
	}
	if s, ok := rt.Engine.(engines.ModelStore); ok {
		return s.DownloadedModels()
	}
	return nil
}
