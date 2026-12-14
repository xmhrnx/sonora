package settings

import (
	"encoding/json"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/paths"
)

// Store loads and saves Settings. Methods are safe from any goroutine.
type Store struct {
	mu   sync.Mutex
	path string
	s    Settings
}

// Open reads settings.json, falling back to defaults.
func Open() *Store {
	st := &Store{path: filepath.Join(paths.Data(), "settings.json")}
	st.s = Settings{Theme: "system", Device: "auto", Engine: "system"}
	if data, err := os.ReadFile(st.path); err == nil {
		json.Unmarshal(data, &st.s)
	}
	if st.s.Voices == nil {
		st.s.Voices = map[string]string{}
	}
	if st.s.Values == nil {
		st.s.Values = map[string]engines.Values{}
	}
	if st.s.Speed == nil {
		st.s.Speed = map[string]float64{}
	}
	return st
}

// Get returns a read-only snapshot. Change settings through Update.
func (st *Store) Get() Settings {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.s
}

// Update changes the settings and saves them.
func (st *Store) Update(fn func(s *Settings)) {
	st.mu.Lock()
	defer st.mu.Unlock()
	// Copy on write so frequent UI reads can keep their snapshots even
	// during a background update. Custom manifests are immutable.
	st.s.Voices = maps.Clone(st.s.Voices)
	st.s.Speed = maps.Clone(st.s.Speed)
	st.s.Custom = slices.Clone(st.s.Custom)
	st.s.Values = maps.Clone(st.s.Values)
	for id, values := range st.s.Values {
		st.s.Values[id] = maps.Clone(values)
	}
	fn(&st.s)
	if err := paths.SaveJSON(st.path, st.s); err != nil {
		log.Printf("save settings: %v", err)
	}
}

// Values returns a copy of an engine's option values.
func (st *Store) Values(id string) engines.Values {
	st.mu.Lock()
	defer st.mu.Unlock()
	out := engines.Values{}
	for k, v := range st.s.Values[id] {
		out[k] = v
	}
	return out
}

// SetValue stores one option value.
func (st *Store) SetValue(id, key string, v any) {
	st.Update(func(s *Settings) {
		if s.Values[id] == nil {
			s.Values[id] = engines.Values{}
		}
		s.Values[id][key] = v
	})
}
