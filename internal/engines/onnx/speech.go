package onnx

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mehran9675/sonora/internal/engines"
)

// Conversation runs one recorded turn. Each stage owns its weights only
// while it runs, so peak memory needn't accommodate all three models.
func (e *speechEngine) Conversation(ctx context.Context, r engines.ConversationRequest, log engines.Logger) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.Live || r.Audio == "" || r.Output == "" {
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
	voice := ""
	for i, v := range kittenVoices {
		if v.Name == r.Options.String("voice") {
			voice = strconv.Itoa(i)
			break
		}
	}
	if voice == "" {
		return errors.New("unknown voice")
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
		text, err = e.respond(ctx, file, chatPrompt(r.Options.String("role"), text))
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
	return tts.Synthesize(ctx, engines.Request{Text: text, Voice: voice, Speed: 1, Output: r.Output}, log)
}

// Both Instruct checkpoints use ChatML. Keep user content outside the
// reserved token namespace even when the role contains markup.
func chatPrompt(role, text string) string {
	clean := func(s string) string { return strings.ReplaceAll(strings.TrimSpace(s), "<|", "< |") }
	return "<|im_start|>system\n" + clean(role) + " Reply in English in one or two short, spoken sentences. Use plain text.<|im_end|>\n<|im_start|>user\n" + clean(text) + "<|im_end|>\n<|im_start|>assistant\n"
}
