//go:build android || (ios && arm64) || (sherpa && qwen3)

package onnx

import (
	"context"
	"sync/atomic"

	"github.com/mehran9675/sonora/internal/engines"
)

// Qwen uses the same package store and install controls as the ONNX engines.
// Only synthesis loads the GGUF runtime's weights.
type qwenEngine struct {
	*Engine
	model *qwenModel
	ready atomic.Bool
}

func withGGUF(list []engines.Engine, dir string) []engines.Engine {
	models := []model{{
		ID: "qwen3-tts-0.6b-base-q4-k-m", Label: "0.6B Base · Q4_K_M", Size: "884 MB",
		Repo:  "Serveurperso/Qwen3-TTS-GGUF",
		Files: []string{"qwen-talker-0.6b-base-Q4_K_M.gguf", "qwen-tokenizer-12hz-Q4_K_M.gguf"},
	}}
	m := &engines.Manifest{
		ID: "ondevice-qwen3-tts", Name: "Qwen3-TTS", Vendor: "Qwen · on device",
		Description: "Speech synthesis in ten languages.",
		Tags:        []string{"Offline", "Voice cloning"}, License: "Apache-2.0", Homepage: "https://github.com/QwenLM/Qwen3-TTS",
		Size: models[0].Size, Accent: []string{"#6366f1", "#9333ea"},
		Kind: engines.KindOnDevice, Clone: engines.CloneOptional,
		DefaultVoice: "default", Voices: []engines.Voice{{ID: "default", Name: "Default"}},
		Options: []engines.Option{modelOption(models, "A new model downloads the first time you use it.")},
	}
	return append(list, &qwenEngine{Engine: &Engine{m: m, dir: dir, models: models}}, assistant(dir, generateReply))
}

func (e *qwenEngine) Loaded() bool { return e.ready.Load() }

func (e *qwenEngine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.unload()
}

func (e *qwenEngine) unload() {
	if e.model != nil {
		e.model.close()
		e.model = nil
		e.ready.Store(false)
	}
}

func (e *qwenEngine) Uninstall() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.unload()
	return removeModels(e.dir, e.models)
}

func (e *qwenEngine) Synthesize(ctx context.Context, r engines.Request, log engines.Logger) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if e.model == nil {
		dir, err := fetch(ctx, e.dir, e.models[0], log)
		if err != nil {
			return err
		}
		log("Loading Qwen3-TTS…")
		e.model, err = openQwen(dir)
		if err != nil {
			return err
		}
		e.ready.Store(true)
	}
	return e.model.synthesize(ctx, r)
}
