package onnx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMoonshineLayouts(t *testing.T) {
	for _, m := range moonshineModels {
		t.Run(m.ID, func(t *testing.T) {
			dir := t.TempDir()
			files := []string{"preprocess.onnx", "encode.int8.onnx", "uncached_decode.int8.onnx", "cached_decode.int8.onnx"}
			if m.MergedDecoder {
				files = []string{"encoder_model.ort", "decoder_model_merged.ort"}
			}
			for _, name := range append(files, "tokens.txt") {
				if !m.keep(name) {
					t.Fatalf("installer would discard %s", name)
				}
				if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cfg, err := recognizerConfig(dir, m)
			if err != nil {
				t.Fatal(err)
			}
			if m.MergedDecoder {
				if cfg.MergedDecoder == "" || cfg.Decoder != "" || cfg.CachedDecoder != "" || cfg.Preprocessor != "" {
					t.Fatalf("bad v2 configuration: %+v", cfg)
				}
			} else if cfg.MergedDecoder != "" || cfg.Decoder == "" || cfg.CachedDecoder == "" || cfg.Preprocessor == "" {
				t.Fatalf("bad legacy configuration: %+v", cfg)
			}
			if err := os.Remove(filepath.Join(dir, files[len(files)-1])); err != nil {
				t.Fatal(err)
			}
			if _, err := recognizerConfig(dir, m); err == nil {
				t.Fatal("accepted missing decoder")
			}
		})
	}
}
