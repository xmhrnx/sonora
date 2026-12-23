//go:build android || (ios && arm64) || (sherpa && !windows)

package record

// #include <stdlib.h>
import "C"

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"sync"

	"github.com/gen2brain/malgo"

	"github.com/mehran9675/sonora/internal/audio/duplex"
)

// OpenDuplex uses one shared audio clock for capture and playback. It
// never silently falls back to a different selected microphone.
func OpenDuplex(ctx context.Context, device string, s *duplex.Stream) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var backend []malgo.Backend
	switch {
	case strings.HasPrefix(device, AndroidPrefix):
		backend = []malgo.Backend{malgo.BackendAaudio}
	case runtime.GOOS == "android":
		backend = []malgo.Backend{malgo.BackendAaudio, malgo.BackendOpensl}
	case runtime.GOOS == "ios":
		backend = []malgo.Backend{malgo.BackendCoreaudio}
	}
	return openDuplexWith(ctx, device, s, backend)
}

func openDuplexWith(ctx context.Context, device string, s *duplex.Stream, backend []malgo.Backend) (func(), error) {
	audio, err := malgo.InitContext(backend, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, err
	}
	var dev *malgo.Device
	release := func() {
		if dev != nil {
			dev.Uninit()
		}
		audio.Uninit()
		audio.Free()
		afterDuplex()
	}
	cfg := malgo.DefaultDeviceConfig(malgo.Duplex)
	cfg.Capture.Format, cfg.Playback.Format = malgo.FormatF32, malgo.FormatF32
	cfg.Capture.Channels, cfg.Playback.Channels = 1, 1
	cfg.SampleRate = duplex.Rate
	cfg.PeriodSizeInMilliseconds = 20
	cfg.AAudio.Usage = malgo.AAudioUsageVoiceCommunication
	cfg.AAudio.ContentType = malgo.AAudioContentTypeSpeech
	cfg.AAudio.InputPreset = malgo.AAudioInputPresetVoiceCommunication
	if device != "" {
		id, err := findDevice(audio, device)
		if err != nil {
			release()
			return nil, err
		}
		ptr := id.Pointer()
		defer C.free(ptr)
		cfg.Capture.DeviceID = ptr
	}
	dev, err = malgo.InitDevice(audio.Context, cfg, malgo.DeviceCallbacks{Data: s.Exchange})
	if err != nil {
		release()
		return nil, err
	}
	if dev.Type() != malgo.Duplex {
		release()
		return nil, errors.New("two-way audio is unavailable")
	}
	if err := ctx.Err(); err != nil {
		release()
		return nil, err
	}
	if err := dev.Start(); err != nil {
		release()
		return nil, err
	}
	active.Add(1)
	return sync.OnceFunc(func() {
		dev.Stop()
		release()
		active.Add(-1)
	}), nil
}
