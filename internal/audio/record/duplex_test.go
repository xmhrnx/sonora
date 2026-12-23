//go:build linux && !android && sherpa

package record

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gen2brain/malgo"
	"github.com/mehran9675/sonora/internal/audio/duplex"
)

// Exercise miniaudio's real capture and playback callbacks at wall-clock
// speed without connecting a physical microphone or speaker.
func TestDuplexClock(t *testing.T) {
	s := duplex.New()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	stop, err := openDuplexWith(ctx, "", s, []malgo.Backend{malgo.BackendNull})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if !Active() {
		t.Fatal("device not active")
	}
	var windows int
	detect := func(pcm []float32) (bool, []float32) {
		windows++
		if windows == 1 {
			return false, []float32{1}
		}
		return false, nil
	}
	respond := func(ctx context.Context, _ []float32) error {
		if err := s.Write(ctx, make([]float32, duplex.Rate/4)); err != nil {
			return err
		}
		if err := s.Drain(ctx); err != nil {
			return err
		}
		cancel()
		return nil
	}
	err = s.Run(ctx, stop, detect, respond, func(string) {})
	if !errors.Is(err, context.Canceled) || windows < 6 || Active() {
		t.Fatalf("windows %d, active %t, err %v", windows, Active(), err)
	}
}
