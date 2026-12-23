package onnx

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"sync"

	"github.com/mehran9675/sonora/internal/engines"
)

// A pack combines a recognizer, an optional ChatML language model and a
// Kitten voice. Variants share files within an engine. Keep each engine's
// downloads separate so uninstalling it never breaks another engine.
type speechPack struct {
	choice engines.Choice
	asr    model
	chat   model
}

type speechEngine struct {
	manifest   *engines.Manifest
	dir        string
	packs      []speechPack
	mu         sync.RWMutex
	downloaded map[string]bool
	respond    func(context.Context, string, string) (string, error)
}

func (e *speechEngine) pack(id string) (speechPack, error) {
	for _, p := range e.packs {
		if p.choice.Value == id {
			return p, nil
		}
	}
	return speechPack{}, fmt.Errorf("unknown speech model %q", id)
}

func (e *speechEngine) Manifest() *engines.Manifest { return e.manifest }

func (e *speechEngine) Installed() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.downloaded) != 0
}

// The UI asks for availability on every frame. Scan on startup and
// install changes, and verify again before running without network access.
func (e *speechEngine) DownloadedModels() map[string]bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return maps.Clone(e.downloaded)
}

func (e *speechEngine) refresh() {
	found := e.scan()
	e.mu.Lock()
	e.downloaded = found
	e.mu.Unlock()
}

func (e *speechEngine) scan() map[string]bool {
	have := map[string]bool{}
	exists := func(path string) bool {
		s, err := os.Stat(path)
		return err == nil && s.Mode().IsRegular() && s.Size() > 0
	}
	kittenDir := filepath.Join(e.dir, kittenModels[0].ID)
	if !exists(extraPath(e.dir, sileroVAD)) || !exists(filepath.Join(kittenDir, "voices.bin")) || !exists(filepath.Join(kittenDir, "model.int8.onnx")) || !exists(filepath.Join(kittenDir, "tokens.txt")) {
		return have
	}
	for _, p := range e.packs {
		if _, err := recognizerConfig(filepath.Join(e.dir, p.asr.ID), p.asr); err != nil {
			continue
		}
		if p.chat.ID != "" && !exists(filepath.Join(e.dir, p.chat.ID, p.chat.Files[0])) {
			continue
		}
		have[p.choice.Value] = true
	}
	return have
}

func (e *speechEngine) InstallModel(ctx context.Context, id string, log engines.Logger) error {
	p, err := e.pack(id)
	if err != nil {
		return err
	}
	for _, m := range []model{p.chat, p.asr, kittenModels[0]} {
		if m.ID == "" {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := fetch(ctx, e.dir, m, log); err != nil {
			return err
		}
	}
	e.refresh()
	if !e.DownloadedModels()[id] {
		return errors.New("speech model download is incomplete")
	}
	return nil
}

func (e *speechEngine) Install(context.Context, engines.Logger) error { return errChooseModel }

func (e *speechEngine) Uninstall() error {
	err := os.RemoveAll(e.dir)
	e.refresh()
	return err
}

func (e *speechEngine) Loaded() bool { return false }

func (e *speechEngine) Close() {}

func (e *speechEngine) Voices(context.Context, engines.Values, engines.Logger) ([]engines.Voice, error) {
	return nil, nil
}

func (e *speechEngine) Synthesize(context.Context, engines.Request, engines.Logger) error {
	return errors.New("a recording is required")
}
