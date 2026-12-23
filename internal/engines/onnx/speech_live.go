package onnx

import (
	"context"
	"errors"
	"path/filepath"
	"strings"

	"github.com/mehran9675/sonora/internal/audio"
	"github.com/mehran9675/sonora/internal/audio/duplex"
	"github.com/mehran9675/sonora/internal/audio/record"
	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/engines/onnx/sherpa"
)

type openDevice func(context.Context, string, *duplex.Stream) (func(), error)

func (e *speechEngine) live(ctx context.Context, p speechPack, speaker int, r engines.ConversationRequest, log engines.Logger) error {
	return e.runLive(ctx, p, speaker, r, log, record.OpenDuplex)
}

func (e *speechEngine) runLive(ctx context.Context, p speechPack, speaker int, r engines.ConversationRequest, log engines.Logger, open openDevice) error {
	recognition := newRecognizer(&engines.Manifest{Name: p.asr.Label}, e.dir, []model{p.asr})
	defer recognition.Close()
	rec, vad, err := recognition.load(ctx, engines.TranscribeRequest{Translate: p.chat.ID == ""}, log)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	voices := &Engine{m: kittenManifest(), dir: e.dir}
	defer voices.Close()
	tts, err := voices.load(ctx, kittenModels[0], log)
	if err != nil {
		return err
	}

	session := &liveSession{
		stream: duplex.New(), recognizer: rec, tts: tts, speaker: speaker,
		role: r.Options.String("role"), log: log,
	}
	if p.chat.ID != "" {
		log("Loading " + p.chat.Label + "…")
		session.chat, err = e.openChat(ctx, filepath.Join(e.dir, p.chat.ID, p.chat.Files[0]))
		if err != nil {
			return err
		}
		defer session.chat.Close()
	}
	// Only start capturing after all models are ready.
	if err := ctx.Err(); err != nil {
		return err
	}
	stop, err := open(ctx, r.Microphone, session.stream)
	if err != nil {
		return err
	}
	return session.stream.Run(ctx, stop, vad.Push, session.turn, log)
}

type liveSession struct {
	stream     *duplex.Stream
	recognizer *sherpa.Recognizer
	tts        *sherpa.TTS
	chat       chatModel
	history    []exchange
	role       string
	speaker    int
	log        engines.Logger
}

func (s *liveSession) turn(ctx context.Context, samples []float32) error {
	s.log("Transcribing")
	result, err := s.recognizer.Recognize(samples, 16000)
	if err != nil {
		return err
	}
	question := strings.TrimSpace(result.Text)
	if ctx.Err() != nil || question == "" {
		return ctx.Err()
	}
	started := false
	speak := func(text string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		pcm, rate, err := s.tts.Generate(text, sherpa.Params{Speaker: s.speaker, Speed: 1}, func(float32) bool { return ctx.Err() == nil })
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return err
		}
		if len(pcm) == 0 || rate <= 0 {
			return errors.New("the voice produced no audio")
		}
		if !started {
			s.log("Speaking…")
			started = true
		}
		clip := audio.Clip{Samples: pcm, SampleRate: rate}
		return s.stream.Write(ctx, clip.Resample(duplex.Rate))
	}
	s.log("Generating…")
	var answer string
	if s.chat != nil {
		answer, err = streamAnswer(ctx, s.chat, s.role, question, s.history, speak)
	} else {
		// Whisper already produced the English translation.
		for question != "" && err == nil {
			n := phraseEnd(question)
			if n == 0 {
				n = len(question)
			}
			err = speak(strings.TrimSpace(question[:n]))
			question = strings.TrimSpace(question[n:])
		}
	}
	if err != nil {
		return err
	}
	if err := s.stream.Drain(ctx); err != nil {
		return err
	}
	if s.chat != nil {
		s.history = append(s.history, exchange{question, answer})
		if len(s.history) > 2 {
			s.history = s.history[len(s.history)-2:]
		}
	}
	return nil
}
