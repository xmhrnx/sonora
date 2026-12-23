package manager

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/library"
)

// Input is what the Studio asks for.
type Input struct {
	Text          string
	Voice         engines.Voice
	Speed         float64
	Reference     string
	ReferenceText string
}

// Generate synthesizes in the background and adds the clip to the
// library; done runs on the UI goroutine.
func (m *Manager) Generate(rt *Runtime, in Input, done func(library.Entry, error)) {
	if m.Job != nil || rt.Busy() {
		done(library.Entry{}, errors.New("already generating"))
		return
	}
	man := rt.Manifest()
	if man.Task != engines.TaskSpeak {
		done(library.Entry{}, errors.New(man.Name+" needs audio input. Pick a voice engine."))
		return
	}
	id, out := m.library.NewFile()
	req := engines.Request{
		Text:          strings.TrimSpace(in.Text),
		Voice:         in.Voice.ID,
		Speed:         in.Speed,
		Options:       m.values(man),
		Output:        out,
		Reference:     in.Reference,
		ReferenceText: strings.TrimSpace(in.ReferenceText),
	}
	if !man.Speed {
		req.Speed = 0
	}
	ctx, cancel := context.WithCancel(context.Background())
	rt.cancel = cancel
	rt.State, rt.Err, rt.Progress, rt.Status = StateWorking, "", -1, "Generating…"
	m.Job = &Job{Runtime: rt, Started: time.Now()}
	// The user may generate without opening the voice picker first.
	discover := rt.needsVoiceModel() && req.Reference == ""
	sink := m.sink(rt)
	go func() {
		// Engines read WAV; recordings are Opus.
		ref, cleanup, err := wavReference(req.Reference)
		defer cleanup()
		req.Reference = ref
		var voices []engines.Voice
		var loadOpts engines.Values
		if err == nil && discover {
			loadOpts = engines.Subset(man.Options, req.Options, engines.ScopeLoad)
			voices, err = rt.Engine.Voices(ctx, loadOpts, sink.Log)
			if err == nil && len(voices) > 0 {
				idx := slices.IndexFunc(voices, func(v engines.Voice) bool { return v.ID == req.Voice })
				in.Voice = voices[max(0, idx)]
				req.Voice = in.Voice.ID
			}
		}
		if err == nil {
			err = explain(rt.Engine.Synthesize(ctx, req, sink.Log))
		}
		var entry library.Entry
		if err == nil {
			entry, err = m.record(id, out, man, in, req)
		}
		if err != nil {
			os.Remove(out)
		}
		sink.finish(func() {
			if len(voices) > 0 && m.sameVoiceOptions(rt, loadOpts) {
				rt.Voices, rt.VoicesLoaded = voices, true
			}
			m.Job = nil
			rt.finishJob(err, "Generation failed")
			done(entry, err)
		})
	}()
}

// record checks the engine's output and adds it to the library.
func (m *Manager) record(id, out string, man *engines.Manifest, in Input, req engines.Request) (library.Entry, error) {
	clip, err := wav.Read(out)
	if err != nil {
		return library.Entry{}, errors.New("the engine did not produce playable audio: " + err.Error())
	}
	if len(clip.Samples) == 0 {
		return library.Entry{}, errors.New("the engine produced an empty clip")
	}
	voice := in.Voice.Label()
	if req.Reference != "" {
		voice = "Cloned voice"
	}
	e := library.Entry{
		ID: id, Text: req.Text, EngineID: man.ID, EngineName: man.Name,
		Voice: in.Voice.ID, VoiceName: voice, Created: time.Now(),
		Duration: clip.Duration(), File: id + ".wav",
	}
	m.library.Add(e)
	return e, nil
}
