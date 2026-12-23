package duplex

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"testing"
	"time"
)

func TestDeviceCallback(t *testing.T) {
	s := New()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := s.Write(ctx, []float32{.5, .25}); err != nil {
		t.Fatal(err)
	}
	in := make([]byte, 768*4)
	binary.NativeEndian.PutUint32(in, math.Float32bits(.75))
	out := make([]byte, 4)
	s.Exchange(out, in[:4], 1)
	if math.Float32frombits(binary.NativeEndian.Uint32(out)) != .5 {
		t.Fatal("no audio")
	}
	cancel()
	s.Exchange(out, in[4:], 767)
	if binary.NativeEndian.Uint32(out) != 0 {
		t.Fatal("stale audio after interruption")
	}
	if got := <-s.input; got.mic[0] != .75 || got.mic[1] != 0 {
		t.Fatal("lost partial capture block")
	}
	// A stalled recognizer cannot grow the backlog or block the audio thread.
	for range 60 {
		s.Exchange(nil, in, 768)
	}
	if len(s.input) != cap(s.input) {
		t.Fatal("expected bounded capture backlog")
	}
}

func TestInterruptAndStop(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	s := New()
	stopped := make(chan struct{})
	started := make(chan struct{}, 1)
	interrupted := make(chan struct{}, 1)
	done := make(chan error, 1)
	detect := func(in []float32) (bool, []float32) {
		if in[0] > 0 {
			return true, nil
		}
		return false, []float32{.5}
	}
	respond := func(ctx context.Context, _ []float32) error {
		if err := s.Write(ctx, []float32{1, 1}); err != nil {
			return err
		}
		started <- struct{}{}
		err := s.Drain(ctx)
		interrupted <- struct{}{}
		return err
	}
	go func() { done <- s.Run(ctx, func() { close(stopped) }, detect, respond, func(string) {}) }()
	await := func(ch <-chan struct{}) {
		t.Helper()
		select {
		case <-ch:
		case <-ctx.Done():
			t.Fatal("session blocked")
		}
	}
	for range 3 {
		s.input <- capture{}
		await(started)
		out := make([]byte, 4)
		s.Exchange(out, nil, 1)
		if binary.NativeEndian.Uint32(out) == 0 {
			t.Fatal("reply did not play")
		}
		s.input <- capture{mic: Block{1}}
		await(interrupted)
		s.Exchange(out, nil, 1)
		if binary.NativeEndian.Uint32(out) != 0 {
			t.Fatal("interrupted audio kept playing")
		}
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("device was left open")
	}
}

func TestStopReleasesDeviceBeforeNativeWorkFinishes(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	s := New()
	stopped := make(chan struct{})
	s.input <- capture{}
	err := s.Run(ctx, func() { close(stopped) }, func([]float32) (bool, []float32) { return false, []float32{1} }, func(ctx context.Context, _ []float32) error {
		cancel()
		select {
		case <-stopped:
		case <-time.After(time.Second):
			t.Error("device was not released before joining worker")
		}
		return ctx.Err()
	}, func(string) {})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestSpeakerLeakAndInterruption(t *testing.T) {
	var guard echoGuard
	var sent, echo, voice capture
	for i := range sent.speaker {
		v := float32(math.Sin(float64(i)*0.31) + math.Cos(float64(i)*0.67))
		sent.speaker[i] = v
		if i+7 < len(sent.speaker) {
			echo.mic[(i+7)*stride] = 0.05 * v
		}
	}
	if guard.echo(&sent) || !guard.echo(&echo) {
		t.Fatal("missed delayed playback")
	}
	voice = echo
	for i := range voice.mic {
		voice.mic[i] += 0.1 * float32(math.Sin(float64(i)*0.19))
	}
	if guard.echo(&voice) {
		t.Fatal("suppressed user speaking over playback")
	}
}
