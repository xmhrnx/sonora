package transcripts

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"github.com/mehran9675/sonora/internal/paths"
)

// Open loads the store in dir.
func Open(dir string) *Store {
	s := &Store{dir: dir}
	os.MkdirAll(dir, 0o755)
	if data, err := os.ReadFile(s.index()); err == nil {
		json.Unmarshal(data, &s.entries)
	}
	return s
}

// NewFile returns a fresh id and the path its Opus audio should be
// written to.
func (s *Store) NewFile() (id, path string) {
	id = fmt.Sprintf("%d", time.Now().UnixNano())
	return id, filepath.Join(s.dir, id+".opus")
}

// AudioPath returns the absolute path of an entry's audio.
func (s *Store) AudioPath(e Entry) string { return filepath.Join(s.dir, e.Audio) }

// Add records an entry, newest first.
func (s *Store) Add(e Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append([]Entry{e.clone()}, s.entries...)
	s.saveLocked()
}

// SetText replaces an entry's text (after the user edits it).
func (s *Store) SetText(id, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.entries {
		if s.entries[i].ID == id {
			s.entries[i].Text = text
		}
	}
	s.saveLocked()
}

// Get returns the entry with id.
func (s *Store) Get(id string) (Entry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range s.entries {
		if e.ID == id {
			return e.clone(), true
		}
	}
	return Entry{}, false
}

// Remove deletes an entry and its audio.
func (s *Store) Remove(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, e := range s.entries {
		if e.ID == id {
			os.Remove(filepath.Join(s.dir, e.Audio))
			s.entries = append(s.entries[:i], s.entries[i+1:]...)
			break
		}
	}
	s.saveLocked()
}

// Entries returns a copy of all entries, newest first.
func (s *Store) Entries() []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := slices.Clone(s.entries)
	for i := range out {
		out[i] = out[i].clone()
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out
}

func (s *Store) saveLocked() {
	if err := paths.SaveJSON(s.index(), s.entries); err != nil {
		log.Printf("save transcripts: %v", err)
	}
}

func (e Entry) clone() Entry {
	e.Segments = slices.Clone(e.Segments)
	return e
}
