package manager

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/mehran9675/sonora/internal/audio/decode"
	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/library"
	"github.com/mehran9675/sonora/internal/paths"
)

type ConversationJob struct {
	Job
	Live bool
}

// Converse only opens the microphone for an explicit live request. File
// responses enter the Library through the same validation as Studio clips.
func (m *Manager) Converse(rt *Runtime, live bool, source, title string, done func(library.Entry, error)) {
	engine, ok := rt.Engine.(engines.Converser)
	if !ok || rt.Manifest().Task != engines.TaskConversation || rt.State != StateReady || rt.Busy() || m.Conversation != nil {
		done(library.Entry{}, errors.New("speech-to-speech engine is not ready"))
		return
	}
	if !live && source == "" {
		done(library.Entry{}, errors.New("choose a recording first"))
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	rt.cancel = cancel
	rt.State, rt.Status, rt.Err, rt.Progress = StateWorking, "Preparing…", "", -1
	m.Conversation = &ConversationJob{Job: Job{Runtime: rt, Started: time.Now()}, Live: live}
	opts := m.values(rt.Manifest())
	microphone := m.settings.Get().MicrophoneName
	sink := m.sink(rt)
	go func() {
		var entry library.Entry
		var err error
		req := engines.ConversationRequest{Live: live, Options: opts}
		if live {
			req.Microphone = microphone
			err = engine.Conversation(ctx, req, sink.Log)
		} else {
			entry, err = m.reply(ctx, engine, rt.Manifest(), source, title, req, sink.Log)
		}
		err = explain(err)
		sink.finish(func() {
			m.Conversation = nil
			rt.finishJob(err, "Generation failed")
			done(entry, err)
		})
	}()
}

func (m *Manager) reply(ctx context.Context, engine engines.Converser, man *engines.Manifest, source, title string, req engines.ConversationRequest, log engines.Logger) (library.Entry, error) {
	clip, err := decode.File(source, 24000)
	if err != nil {
		return library.Entry{}, err
	}
	if err := ctx.Err(); err != nil {
		return library.Entry{}, err
	}
	id, out := m.library.NewFile()
	req.Audio, req.Output = filepath.Join(paths.Sub("cache"), "conversation-"+id+".wav"), out
	defer os.Remove(req.Audio)
	if err := wav.Write(req.Audio, clip); err != nil {
		return library.Entry{}, err
	}
	err = engine.Conversation(ctx, req, log)
	if err == nil {
		err = ctx.Err()
	}
	var entry library.Entry
	if err == nil {
		name := req.Options.String("voice")
		if name == "" {
			name = req.Options.String("model")
		}
		voice := engines.Voice{ID: name, Name: name}
		entry, err = m.record(id, out, man, Input{Voice: voice}, engines.Request{Text: title})
	}
	if err != nil {
		os.Remove(out)
	}
	return entry, err
}
