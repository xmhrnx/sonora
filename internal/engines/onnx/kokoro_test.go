package onnx

import (
	"path/filepath"
	"strconv"
	"testing"

	"github.com/mehran9675/sonora/internal/catalog"
	"github.com/mehran9675/sonora/internal/engines"
)

func TestKokoroVoices(t *testing.T) {
	dir := t.TempDir()
	if _, err := catalog.Unpack(dir); err != nil {
		t.Fatal(err)
	}
	desktop, err := catalog.Read(filepath.Join(dir, "engines", "kokoro"))
	if err != nil {
		t.Fatal(err)
	}
	mobile := kokoroManifest()
	if len(desktop.Voices) != 54 || len(mobile.Voices) != 54 {
		t.Fatal("expected the full Kokoro 82M v1.0 voice list")
	}
	byID := map[string]engines.Voice{}
	for _, v := range desktop.Voices {
		byID[v.ID] = v
	}
	for i, v := range mobile.Voices {
		id := kokoroVoices[i]
		want, ok := byID[id]
		if !ok || v.ID != strconv.Itoa(i) || v.Group != want.Group || v.Description != want.Description || v.Name != want.Name {
			t.Errorf("speaker %d (%s): %+v differs from desktop %+v", i, id, v, want)
		}
		delete(byID, id)
	}
}
