package modelstore

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func archive(t *testing.T, names ...string) *tar.Reader {
	t.Helper()
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	for _, name := range names {
		h := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(name))}
		if err := w.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(w, name); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return tar.NewReader(&buf)
}

func TestUnpack(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	tr := archive(t, "package/audio.wav", "package/dict/words.txt")
	if err := Unpack(dir, tr, func(name string) bool { return !strings.HasSuffix(name, ".wav") }); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "dict", "words.txt"))
	if err != nil || string(got) != "package/dict/words.txt" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "audio.wav")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("filtered file: %v", err)
	}
}

func TestUnpackRejectsInvalidPackages(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		files []string
	}{
		{name: "empty"},
		{name: "outside the package", files: []string{"package/../other"}},
		{name: "absolute name", files: []string{"package//other"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			err := Unpack(filepath.Join(dir, "staging"), archive(t, tc.files...), func(string) bool { return true })
			if err == nil {
				t.Fatal("invalid archive was accepted")
			}
			if _, err := os.Stat(filepath.Join(dir, "other")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("file outside staging directory: %v", err)
			}
		})
	}
}
