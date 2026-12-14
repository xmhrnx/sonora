package manager

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mehran9675/sonora/internal/audio"
	"github.com/mehran9675/sonora/internal/audio/decode"
	"github.com/mehran9675/sonora/internal/audio/opusfile"
	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/paths"
)

// wavReference returns a WAV copy of a non-WAV reference recording
// (Opus, MP3…), for engines that read only WAV, and a function that
// deletes it.
func wavReference(path string) (string, func(), error) {
	noop := func() {}
	if path == "" || strings.EqualFold(filepath.Ext(path), ".wav") {
		return path, noop, nil
	}
	clip, err := decode.File(path, 0)
	if err != nil {
		return "", noop, err
	}
	out := filepath.Join(paths.Sub("cache"), fmt.Sprintf("reference-%d.wav", time.Now().UnixNano()))
	if err := wav.Write(out, clip); err != nil {
		return "", noop, err
	}
	return out, func() { os.Remove(out) }, nil
}

// transcriptBitrate keeps transcribed speech clear at 16 kHz.
const transcriptBitrate = 24000

// saveOpus writes a 16 kHz clip as Opus.
func saveOpus(path string, clip *audio.Clip) error {
	w, err := opusfile.Create(path, clip.SampleRate, transcriptBitrate)
	if err != nil {
		return err
	}
	if err := w.Write(clip.Samples); err != nil {
		w.Close()
		return err
	}
	return w.Close()
}
