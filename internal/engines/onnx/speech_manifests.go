package onnx

import (
	"context"
	"path/filepath"

	"github.com/mehran9675/sonora/internal/engines"
)

func interpreter(root string) *speechEngine {
	e := &speechEngine{packs: []speechPack{
		{choice: engines.Choice{Value: "tiny", Label: "Whisper Tiny · 142 MB"}, asr: whisperModels[0]},
		{choice: engines.Choice{Value: "base", Label: "Whisper Base · 229 MB"}, asr: whisperModels[1]},
	}}
	e.init(root, &engines.Manifest{
		ID: "ondevice-interpreter", Name: "Whisper + Kitten", Vendor: "OpenAI · KittenML",
		Description: "Translate speech into spoken English on this device.",
		Tags:        []string{"Offline", "Translate"}, License: "MIT · Apache-2.0", Homepage: "https://github.com/openai/whisper",
		Size: "142–229 MB", Accent: []string{"#14b8a6", "#0284c7"},
	})
	return e
}

func assistant(root string, respond func(context.Context, string, string) (string, error)) *speechEngine {
	asr := moonshineModels[2] // English Tiny v2
	e := &speechEngine{respond: respond, packs: []speechPack{
		{choice: engines.Choice{Value: "smollm2-360m", Label: "SmolLM2 360M · ≈ 290 MB"}, asr: asr,
			chat: model{ID: "smollm2-360m", Label: "SmolLM2 360M", Repo: "bartowski/SmolLM2-360M-Instruct-GGUF", Files: []string{"SmolLM2-360M-Instruct-Q4_K_M.gguf"}}},
		{choice: engines.Choice{Value: "qwen2.5-0.5b", Label: "Qwen2.5 0.5B · ≈ 460 MB"}, asr: asr,
			chat: model{ID: "qwen2.5-0.5b", Label: "Qwen2.5 0.5B", Repo: "Qwen/Qwen2.5-0.5B-Instruct-GGUF", Files: []string{"qwen2.5-0.5b-instruct-q4_k_m.gguf"}}},
	}}
	e.init(root, &engines.Manifest{
		ID: "ondevice-chat", Name: "Moonshine + Kitten", Vendor: "SmolLM2 · Qwen2.5",
		Description: "Ask a question in English and hear a spoken reply.",
		Tags:        []string{"Offline", "English"}, License: "MIT · Apache-2.0", Homepage: "https://github.com/ggml-org/llama.cpp",
		Size: "≈ 290–460 MB", Accent: []string{"#8b5cf6", "#2563eb"},
	})
	e.manifest.Options = append(e.manifest.Options, engines.Option{ID: "role", Label: "Role prompt", Type: engines.OptionText, Default: "You are a helpful assistant."})
	return e
}

func (e *speechEngine) init(root string, m *engines.Manifest) {
	e.dir = filepath.Join(root, m.ID)
	e.manifest = m
	m.Kind, m.Task = engines.KindOnDevice, engines.TaskConversation
	models := engines.Option{ID: "model", Label: "Model", Type: engines.OptionSelect, Scope: engines.ScopeLoad, Default: e.packs[0].choice.Value}
	for _, p := range e.packs {
		models.Choices = append(models.Choices, p.choice)
	}
	voice := engines.Option{ID: "voice", Label: "Voice", Type: engines.OptionSelect, Default: kittenVoices[1].Name}
	for _, v := range kittenVoices {
		voice.Choices = append(voice.Choices, engines.Choice{Value: v.Name, Label: v.Name})
	}
	m.Options = []engines.Option{models, voice}
	e.refresh()
}
