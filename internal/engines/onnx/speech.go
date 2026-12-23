package onnx

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mehran9675/sonora/internal/engines"
)

// A recording uses one model at a time. Live mode preloads the selected
// models for the session to avoid cold starts between turns.
func (e *speechEngine) Conversation(ctx context.Context, r engines.ConversationRequest, log engines.Logger) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !r.Live && (r.Audio == "" || r.Output == "") {
		return errors.New("record a turn or choose an audio file")
	}
	id := r.Options.String("model")
	p, err := e.pack(id)
	if err != nil {
		return err
	}
	if !e.scan()[id] {
		return errors.New("download the selected speech model first")
	}
	speaker := -1
	for i, v := range kittenVoices {
		if v.Name == r.Options.String("voice") {
			speaker = i
			break
		}
	}
	if speaker < 0 {
		return errors.New("unknown voice")
	}
	if r.Live {
		return e.live(ctx, p, speaker, r, log)
	}
	rec := newRecognizer(&engines.Manifest{Name: p.asr.Label}, e.dir, []model{p.asr})
	result, err := rec.Transcribe(ctx, engines.TranscribeRequest{Audio: r.Audio, Translate: p.chat.ID == ""}, log)
	rec.Close()
	if err != nil {
		return err
	}
	text := strings.TrimSpace(result.Text)
	if text == "" {
		return errors.New("no speech detected")
	}
	if p.chat.ID != "" {
		if err := ctx.Err(); err != nil {
			return err
		}
		log("Loading " + p.chat.Label + "…")
		file := filepath.Join(e.dir, p.chat.ID, p.chat.Files[0])
		chat, err := e.openChat(ctx, file)
		if err != nil {
			return err
		}
		text, err = chat.Reply(ctx, chatPrompt(r.Options.String("role"), text), nil)
		chat.Close()
		if err != nil {
			return err
		}
		if strings.TrimSpace(text) == "" {
			return errors.New("the language model returned an empty reply")
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	tts := &Engine{m: kittenManifest(), dir: e.dir, pick: byOption(kittenModels[:1])}
	defer tts.Close()
	return tts.Synthesize(ctx, engines.Request{Text: text, Voice: strconv.Itoa(speaker), Speed: 1, Output: r.Output}, log)
}
