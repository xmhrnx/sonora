// Command enginecheck installs and exercises a single bundled desktop engine.
// Each run uses a fresh Sonora data directory and writes its evidence separately.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/mehran9675/sonora/internal/catalog"
	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/engines/python"
	"github.com/mehran9675/sonora/internal/engines/system"
)

const prompt = "Hello, the blue train arrives at nine."

func main() {
	id := flag.String("engine", "", "bundled engine ID, or system")
	out := flag.String("out", "evidence", "directory for the generated WAV or transcript")
	flag.Parse()
	// CPU-only hosted machines can take over half an hour to generate
	// the full conversation response and its trailing audio.
	timeout := 35 * time.Minute
	if *id == "moshi" || *id == "personaplex" {
		timeout = 110 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := check(ctx, *id, *out); err != nil {
		fmt.Fprintln(os.Stderr, "FAILED", *id, err)
		os.Exit(1)
	}
}

func check(ctx context.Context, id, out string) error {
	home, err := os.MkdirTemp("", "sonora-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	if err := os.Setenv("SONORA_HOME", home); err != nil {
		return err
	}
	dir, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	fmt.Println(runtime.GOOS, runtime.GOARCH, id)
	if id == "system" {
		return speak(ctx, system.New(), engines.Values{}, "", dir)
	}
	script, err := catalog.Unpack(filepath.Join(home, "runtime"))
	if err != nil {
		return err
	}
	manifests, errs := catalog.LoadDir(filepath.Join(home, "runtime", "engines"))
	if len(errs) != 0 {
		return errors.Join(errs...)
	}
	for _, m := range manifests {
		if m.ID != id {
			continue
		}
		e := python.New(m, home, script, func() engines.Environment {
			env := engines.Environment{Device: "auto"}
			if id == "personaplex" {
				env.HFToken = os.Getenv("HF_TOKEN")
			}
			return env
		})
		defer e.Close()
		if err := e.Install(ctx, logLine); err != nil {
			return fmt.Errorf("install: %w", err)
		}
		opts := engines.Resolve(m.Options, nil)
		// Do not accept the XTTS license on anyone's behalf.
		if id == "coqui" {
			opts["model"] = "tts_models/en/ljspeech/tacotron2-DDC"
		}
		fmt.Println("Options", opts)
		if m.Task == engines.TaskSpeak && id != "indextts" {
			return speak(ctx, e, opts, "", dir)
		}
		var speaker engines.Engine = system.New()
		if id == "hibiki" {
			// An English system voice reading French is not a valid translation test.
			for _, voice := range manifests {
				if voice.ID == "piper" {
					speaker = python.New(voice, home, script, func() engines.Environment {
						return engines.Environment{Device: "cpu"}
					})
					break
				}
			}
			if speaker.Manifest().ID != "piper" {
				return errors.New("missing Piper for French input")
			}
			defer speaker.Close()
			if err := speaker.Install(ctx, logLine); err != nil {
				return fmt.Errorf("French input: %w", err)
			}
		}
		input, err := fixture(ctx, home, id, speaker)
		if err != nil {
			return fmt.Errorf("speech input: %w", err)
		}
		switch m.Task {
		case engines.TaskSpeak:
			return speak(ctx, e, opts, input, dir)
		case engines.TaskConversation:
			return reply(ctx, e, opts, input, dir)
		case engines.TaskTranscribe:
			t, err := e.Transcribe(ctx, engines.TranscribeRequest{Audio: input, Language: "en", Options: opts}, logLine)
			if err != nil {
				return err
			}
			fmt.Println("Transcript:", t.Text)
			if err := os.WriteFile(filepath.Join(dir, id+".txt"), []byte(t.Text), 0644); err != nil {
				return err
			}
			if !strings.Contains(strings.ToLower(t.Text), "train") {
				return errors.New("expected train in transcript")
			}
			return nil
		}
	}
	return fmt.Errorf("unknown engine %q", id)
}

func logLine(s string) { fmt.Println(s) }
