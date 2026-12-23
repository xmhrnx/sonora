package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mehran9675/sonora/internal/audio"
	"github.com/mehran9675/sonora/internal/audio/wav"
)

func TestVerify(t *testing.T) {
	for _, tc := range []struct {
		name           string
		length, active int
		dc             float32
		valid          bool
	}{
		{"silence", 16000, 0, 0, false},
		{"constant", 16000, 0, .2, false},
		{"click", 16000, 10, 0, false},
		{"runaway", 16 * 16000, 16 * 16000, 0, false},
		{"short", 4000, 4000, 0, false},
		{"audible", 16000, 12000, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			src, dst := filepath.Join(dir, "in.wav"), filepath.Join(dir, "out.wav")
			c := &audio.Clip{SampleRate: 16000, Samples: make([]float32, tc.length)}
			for i := range c.Samples {
				c.Samples[i] = tc.dc
				if i < tc.active {
					c.Samples[i] += .2 * float32(math.Sin(2*math.Pi*440*float64(i)/16000))
				}
			}
			if err := wav.Write(src, c); err != nil {
				t.Fatal(err)
			}
			if err := verify(src, dst, 15*time.Second); (err == nil) != tc.valid {
				t.Fatalf("verify returned %v", err)
			}
			if _, err := os.Stat(dst); (err == nil) != tc.valid {
				t.Fatalf("unexpected evidence file status %v", err)
			}
		})
	}
}
