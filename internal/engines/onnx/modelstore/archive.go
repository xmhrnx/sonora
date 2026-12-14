// Package modelstore writes model downloads to disk.
package modelstore

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Unpack strips the top folder of a sherpa-onnx archive, keeping selected
// files in a fresh staging directory. Archive links are ignored.
func Unpack(dir string, tr *tar.Reader, keep func(string) bool) error {
	wroteFile := false
	for {
		h, err := tr.Next()
		if err == io.EOF {
			if !wroteFile {
				return errors.New("archive contains no model files")
			}
			return nil
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		_, name, ok := strings.Cut(h.Name, "/")
		if !ok || name == "" || !keep(name) {
			continue
		}
		local, err := filepath.Localize(name)
		if err != nil || !filepath.IsLocal(local) {
			return fmt.Errorf("invalid model file %q", name)
		}
		if err := WriteFile(filepath.Join(dir, local), tr); err != nil {
			return err
		}
		wroteFile = true
	}
}

// WriteFile streams one model file, creating its parent directories.
func WriteFile(path string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
