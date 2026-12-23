package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/mehran9675/sonora/internal/audio/decode"
	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/engines"
)

// Use an synthetic utterance, never the runner's microphone or a personal recording.
func fixture(ctx context.Context, dir, id string, speaker engines.Engine) (string, error) {
	raw := filepath.Join(dir, "system.wav")
	text, rate, voice := prompt, 16000, ""
	switch id {
	case "moshi", "personaplex":
		text, rate = "Hello. What is the capital of France?", 24000
	case "hibiki":
		text, rate, voice = "Bonjour, comment allez-vous aujourd'hui ?", 24000, "fr_FR-siwis-medium"
	case "indextts":
		text, rate = "Welcome to the station. Please stand behind the yellow line.", 24000
	}
	if err := speaker.Synthesize(ctx, engines.Request{Voice: voice, Text: text, Output: raw, Speed: 1}, logLine); err != nil {
		return "", err
	}
	clip, err := decode.File(raw, rate)
	if err != nil {
		return "", err
	}
	input := filepath.Join(dir, "question.wav")
	return input, wav.Write(input, clip)
}

func speak(ctx context.Context, e engines.Engine, opts engines.Values, ref, dir string) error {
	m := e.Manifest()
	tmp, err := os.MkdirTemp(dir, ".synthesis-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	req := engines.Request{Text: prompt, Voice: m.DefaultVoice, Speed: 1, Options: opts, Reference: ref, Output: filepath.Join(tmp, "speech.wav")}
	fmt.Println("Generating", req.Text, "with", req.Voice)
	if err := e.Synthesize(ctx, req, logLine); err != nil {
		return err
	}
	return verify(req.Output, filepath.Join(dir, m.ID+".wav"), 15*time.Second)
}

func reply(ctx context.Context, e engines.Engine, opts engines.Values, input, dir string) error {
	output := filepath.Join(filepath.Dir(input), "reply.wav")
	if err := e.(engines.Converser).Conversation(ctx, engines.ConversationRequest{Audio: input, Output: output, Options: opts}, logLine); err != nil {
		return err
	}
	return verify(output, filepath.Join(dir, e.Manifest().ID+".wav"), 30*time.Second)
}

// Signal checks reject empty files, non-finite samples, silence, DC and clicks.
// The WAV is retained for an independent intelligibility check.
func verify(source, dst string, maxDuration time.Duration) error {
	c, err := wav.Read(source)
	if err != nil {
		return err
	}
	if c.SampleRate < 8000 || c.Duration() < 400*time.Millisecond {
		return errors.New("short or invalid audio")
	}
	if c.Duration() > maxDuration {
		return fmt.Errorf("excessive duration for short test prompt: %v", c.Duration())
	}
	var active int
	var peak float64
	window := c.SampleRate / 50
	for i := 0; i+window <= len(c.Samples); i += window {
		var sum, squared float64
		for _, sample := range c.Samples[i : i+window] {
			v := float64(sample)
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return errors.New("invalid samples")
			}
			peak = max(peak, math.Abs(v))
			sum += v
			squared += v * v
		}
		n := float64(window)
		if squared/n-math.Pow(sum/n, 2) > 1e-5 {
			active++
		}
	}
	fmt.Printf("WAV %d Hz, %.2f s, %d ms active, peak %.3f\n", c.SampleRate, c.Duration().Seconds(), 20*active, peak)
	if active < 12 {
		return errors.New("insufficient audible signal")
	}
	return wav.Write(dst, c)
}
