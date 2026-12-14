package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveJSONPreservesLastGoodFile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "index.json")
	if err := SaveJSON(path, "saved"); err != nil {
		t.Fatal(err)
	}
	if err := SaveJSON(path, func() {}); err == nil {
		t.Fatal("saved an invalid value")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != `"saved"` {
		t.Fatalf("previous file = %q, %v", data, err)
	}
}
