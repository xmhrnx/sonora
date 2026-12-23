// Package python runs engines implemented as Python adapters, each in
// its own uv-managed virtual environment and worker process.
package python

import (
	"context"
	"encoding/json"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/pyenv"
)

// Engine is a Python-backed engine.
type Engine struct {
	m      *engines.Manifest
	dir    string // install folder: venv/, src/, models/
	script string // worker.py
	env    func() engines.Environment

	mu sync.Mutex
	w  *worker
	// current mirrors w for Loaded, which must not wait on mu while a
	// model is loading.
	current atomic.Pointer[worker]
	loaded  engines.Values
	voices  []engines.Voice

	// models records the model option values that have loaded, and so
	// are downloaded (models.json); see DownloadedModels.
	modelsMu sync.Mutex
	models   map[string]bool
}

// New returns the engine for m, installed under dataDir/engines/<id>
// and run by the worker script at script.
func New(m *engines.Manifest, dataDir, script string, env func() engines.Environment) *Engine {
	return &Engine{m: m, dir: filepath.Join(dataDir, "engines", m.ID), script: script, env: env}
}

// Manifest returns the engine's manifest.
func (e *Engine) Manifest() *engines.Manifest { return e.m }

// ensure starts the worker and loads the model with opts, reusing a
// running worker when nothing that needs a reload changed.
func (e *Engine) ensure(ctx context.Context, opts engines.Values, settings engines.Environment, fallback bool, log engines.Logger) (*worker, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.w != nil && e.w.alive() && e.w.preference == settings.Device &&
		(!fallback || e.w.fallback) && reflect.DeepEqual(e.loaded, opts) {
		e.w.setLog(log)
		return e.w, nil
	}
	if e.w != nil {
		e.w.close()
		e.w = nil
	}
	env := map[string]string{}
	for k, v := range e.m.Env {
		env[k] = v
	}
	env["SONORA_DEVICE"] = settings.Device
	if fallback || settings.Device == "cpu" {
		env["SONORA_DEVICE"] = "cpu"
		// Some libraries and subprocesses select a device independently.
		env["CUDA_VISIBLE_DEVICES"] = "-1"
	}
	if settings.HFToken != "" {
		env["HF_TOKEN"] = settings.HFToken
	}
	log("Starting " + e.m.Name + "…")
	w, err := startWorker(ctx, pyenv.VenvPython(e.venv()), e.script,
		filepath.Join(e.m.Dir, "adapter.py"), e.dir, env, log)
	if err != nil {
		return nil, err
	}
	raw, err := w.call(ctx, "load", opts, nil)
	if err != nil {
		w.close()
		return nil, err
	}
	var res loadResult
	json.Unmarshal(raw, &res)
	e.voices = nil
	for _, v := range res.Voices {
		e.voices = append(e.voices, engines.Voice{ID: v.ID, Name: v.Name, Group: v.Group, Description: v.Description})
	}
	w.preference, w.fallback = settings.Device, fallback
	e.w, e.loaded = w, opts
	e.current.Store(w)
	if o := e.m.ModelOption(); o != nil {
		e.recordModel(engines.Resolve(e.m.Options, opts).String(o.ID))
	}
	log(e.m.Name + " is ready.")
	return w, nil
}
