//go:build sherpa && qwen3

package onnx

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mehran9675/sonora/internal/audio/duplex"
	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/engines"
)

// Run the complete live pipeline twice without opening a real microphone.
// A virtual callback provides the same recording after each listening cue.
func TestLiveSpeechPacks(t *testing.T) {
	root := os.Getenv("SONORA_SPEECH_TEST")
	if root == "" {
		t.Skip("set SONORA_SPEECH_TEST to a data folder")
	}
	clip, err := wav.Read(filepath.Join(root, "input.wav"))
	if err != nil {
		t.Fatal(err)
	}
	input := clip.Resample(duplex.Rate)
	for _, engine := range All(root) {
		e, ok := engine.(*speechEngine)
		if !ok {
			continue
		}
		for id := range e.DownloadedModels() {
			t.Run(id, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
				defer cancel()
				pack, err := e.pack(id)
				if err != nil {
					t.Fatal(err)
				}
				var audio atomic.Int64
				var stopped atomic.Bool
				next := make(chan struct{}, 1)
				open := func(ctx context.Context, _ string, s *duplex.Stream) (func(), error) {
					stop := make(chan struct{})
					done := make(chan struct{})
					go func() {
						defer close(done)
						tick := time.NewTicker(5 * time.Millisecond)
						defer tick.Stop()
						in, out := make([]byte, 768*4), make([]byte, 768*4)
						var pcm []float32
						for {
							select {
							case <-stop:
								return
							case <-next:
								pcm = input
							case <-tick.C:
								clear(in)
								n := min(768, len(pcm))
								for i, v := range pcm[:n] {
									binary.NativeEndian.PutUint32(in[4*i:], math.Float32bits(v))
								}
								pcm = pcm[n:]
								s.Exchange(out, in, 768)
								for i := 0; i < len(out); i += 4 {
									if math.Abs(float64(math.Float32frombits(binary.NativeEndian.Uint32(out[i:])))) > 0.001 {
										audio.Add(1)
										break
									}
								}
							}
						}
					}()
					return func() { close(stop); <-done; stopped.Store(true) }, nil
				}
				var replies int
				log := func(line string) {
					t.Log(line)
					if line == "Listening…" {
						if replies == 2 {
							cancel()
							return
						}
						select {
						case next <- struct{}{}:
						default:
						}
					}
					if line == "Speaking…" {
						replies++
					}
				}
				req := engines.ConversationRequest{Live: true, Options: engines.Resolve(e.Manifest().Options, engines.Values{"model": id})}
				err = e.runLive(ctx, pack, 1, req, log, open)
				if !errors.Is(err, context.Canceled) || !stopped.Load() || audio.Load() == 0 || replies != 2 {
					t.Fatalf("live session ended with %d replies, %d audible blocks, stopped %t, err %v", replies, audio.Load(), stopped.Load(), err)
				}
			})
		}
	}
}
