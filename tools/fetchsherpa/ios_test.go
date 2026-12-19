package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestIOSDeviceLibrary(t *testing.T) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, slice := range []string{"ios-arm64", "ios-arm64-simulator"} {
		f, err := w.Create(slice + "/Library")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(slice)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	lib := iosLibrary{checksum: fmt.Sprintf("%x", sha256.Sum256(buf.Bytes())), member: "ios-arm64/Library", name: "libtest.a"}
	if err := lib.install(out, buf.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := lib.install(out, []byte("corrupt")); err == nil {
		t.Fatal("accepted unverified archive")
	}
	lib.member = "missing/Library"
	if err := lib.install(out, buf.Bytes()); err == nil {
		t.Fatal("accepted archive without the device library")
	}
	if got, err := os.ReadFile(filepath.Join(out, lib.name)); err != nil || string(got) != "ios-arm64" {
		t.Fatalf("installed device library = %q, %v", got, err)
	}
}
