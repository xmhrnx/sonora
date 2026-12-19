package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

// The Swift package manifests pin both static XCFrameworks. Only the
// physical device slice is linked, never a simulator or macOS slice.
type iosLibrary struct {
	url, checksum, member, name string
}

func fetchIOS() error {
	out := filepath.Join("third_party", "sherpa-onnx", "ios-arm64")
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for _, lib := range []iosLibrary{
		{
			url:      "https://github.com/k2-fsa/sherpa-onnx/releases/download/xcframework/sherpa-onnx-v" + Version + "-ios-static.xcframework.zip",
			checksum: "6b8e769cb153343270fdccbe92e3b3db0d1c421d67fa0989ab01fdf5b2fcf2de",
			member:   "sherpa-onnx.xcframework/ios-arm64/SherpaOnnxC.framework/SherpaOnnxC",
			name:     "libsherpa-onnx-c-api.a",
		},
		{
			url:      "https://github.com/csukuangfj/onnxruntime-libs/releases/download/v1.28.1/onnxruntime-ios-static-xcframework-1.28.1.xcframework.zip",
			checksum: "992d8a0cc6014cccc3a7815c36bbff5e5a06833ea2c4d47dd43ef071f639cf9d",
			member:   "onnxruntime.xcframework/ios-arm64/onnxruntime.framework/onnxruntime",
			name:     "libonnxruntime.a",
		},
	} {
		log.Printf("downloading %s", lib.url)
		if err := lib.download(out); err != nil {
			return fmt.Errorf("%s: %w", lib.name, err)
		}
	}
	return nil
}

func (lib iosLibrary) download(out string) error {
	resp, err := http.Get(lib.url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return err
	}
	return lib.install(out, data)
}

func (lib iosLibrary) install(out string, data []byte) error {
	if fmt.Sprintf("%x", sha256.Sum256(data)) != lib.checksum {
		return fmt.Errorf("XCFramework checksum mismatch")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	src, err := z.Open(lib.member)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.CreateTemp(out, ".partial-*")
	if err != nil {
		return err
	}
	defer os.Remove(dst.Name())
	_, err = io.Copy(dst, src)
	closeErr := dst.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(dst.Name(), filepath.Join(out, lib.name))
}
