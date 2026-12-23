package manager

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mehran9675/sonora/internal/audio"
	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/library"
)

type conversationEngine struct {
	*dynamicEngine
	request engines.ConversationRequest
	started chan struct{}
}

func (e *conversationEngine) Conversation(ctx context.Context, r engines.ConversationRequest, _ engines.Logger) error {
	e.request = r
	if r.Live {
		if e.started != nil {
			close(e.started)
		}
		<-ctx.Done()
		return ctx.Err()
	}
	clip, err := wav.Read(r.Audio)
	if err != nil {
		return err
	}
	if clip.SampleRate != 24000 {
		return errors.New("bad input sample rate")
	}
	return wav.Write(r.Output, clip)
}

func TestConversation(t *testing.T) {
	m, rt, d, wait := dynamicRuntime(t)
	d.manifest.Task = engines.TaskConversation
	d.manifest.Options = []engines.Option{{ID: "voice", Default: "NATF2"}}
	engine := &conversationEngine{dynamicEngine: d, started: make(chan struct{})}
	rt.Engine = engine
	m.list = []*Runtime{rt}
	if len(m.EnginesFor(engines.TaskSpeak)) > 0 || len(m.EnginesFor(engines.TaskConversation)) != 1 {
		t.Fatal("incorrect engine category")
	}
	m.Generate(rt, Input{}, func(_ library.Entry, err error) {
		if err == nil {
			t.Fatal("accepted conversation as TTS")
		}
	})
	var entry library.Entry
	var failure error
	done := func(e library.Entry, err error) { entry, failure = e, err }
	source := filepath.Join(t.TempDir(), "speech.wav")
	if err := wav.Write(source, &audio.Clip{SampleRate: 16000, Samples: make([]float32, 1600)}); err != nil {
		t.Fatal(err)
	}
	m.Converse(rt, false, source, "example", done)
	wait()
	if failure != nil {
		t.Fatal(failure)
	}
	if entry.Text != "example" || entry.Voice != "NATF2" || len(m.library.Entries()) != 1 {
		t.Fatalf("bad result: %+v", entry)
	}
	if _, err := os.Stat(engine.request.Audio); !os.IsNotExist(err) {
		t.Error("temporary recording wasn't removed")
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatal(err)
	}
	m.Converse(rt, true, "", "", done)
	if j := m.Conversation; j == nil || !j.Live || !rt.Busy() {
		t.Fatal("missing active live session")
	}
	<-engine.started
	report := engine.request.Levels
	if report == nil {
		t.Fatal("live session has no audio meters")
	}
	levels := engines.AudioLevels{Microphone: 0.5, Playback: 0.1}
	report(levels)
	wait()
	if got := m.Conversation.Levels; got == nil || *got != levels {
		t.Fatalf("live levels: %v", got)
	}
	m.Cancel(rt)
	wait()
	if !errors.Is(failure, context.Canceled) || m.Conversation != nil || rt.Busy() {
		t.Fatalf("stopping session: %v", failure)
	}
	// Late events from the stopped session must not light up a new one.
	m.Conversation = &ConversationJob{Live: true}
	report(levels)
	wait()
	if m.Conversation.Levels != nil {
		t.Fatal("next conversation inherited old levels")
	}
	if engine.request.Output != "" || engine.request.Audio != "" || len(m.library.Entries()) != 1 {
		t.Fatal("live mode should not record")
	}
}

func TestInterruptLiveDuringPermissionRequest(t *testing.T) {
	m, rt, d, wait := dynamicRuntime(t)
	d.manifest.Task, d.manifest.Kind = engines.TaskConversation, engines.KindOnDevice
	e := &conversationEngine{dynamicEngine: d}
	rt.Engine = e
	asking := make(chan struct{})
	m.RequestMicrophone = func(ctx context.Context) error {
		close(asking)
		<-ctx.Done()
		return ctx.Err()
	}
	var failure error
	m.Converse(rt, true, "", "", func(_ library.Entry, err error) { failure = err })
	<-asking
	m.InterruptLive()
	wait()
	if !errors.Is(failure, context.Canceled) || rt.Busy() || m.Conversation != nil || e.request.Live {
		t.Fatal("backgrounded session started a microphone")
	}
}
