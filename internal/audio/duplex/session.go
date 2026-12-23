package duplex

import (
	"context"
	"errors"
	"time"
)

// Detect accepts one 16 kHz window and returns whether speech is in
// progress and, on a pause, the completed utterance.
type Detect func([]float32) (bool, []float32)
type Respond func(context.Context, []float32) error

// Run keeps the detector on the capture path even while a reply is
// computing or playing. Only one worker uses the native models at a time.
func (s *Stream) Run(ctx context.Context, stop func(), detect Detect, respond Respond, status func(string)) error {
	var work context.Context
	var cancel context.CancelFunc
	var result <-chan error
	var pending []float32
	var speaking bool
	watchdog := time.NewTimer(3 * time.Second)
	defer watchdog.Stop()
	defer func() {
		if cancel != nil {
			cancel()
		}
		stop() // release the microphone before waiting for a native call to finish
		if result != nil {
			<-result
		}
	}()
	status("Listening…")
	var guard echoGuard
	window := make([]float32, 512)
	for {
		if pending != nil && result == nil && ctx.Err() == nil {
			work, cancel, result = startReply(ctx, pending, respond)
			pending = nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-watchdog.C:
			return errors.New("no microphone input. Check the audio device and permissions")
		case err := <-result:
			interrupted := work.Err() != nil
			cancel()
			result, cancel = nil, nil
			if err != nil && !interrupted {
				return err
			}
			if !speaking && pending == nil {
				status("Listening…")
			}
		case captured := <-s.input:
			watchdog.Reset(3 * time.Second)
			block := captured.mic[:]
			if guard.echo(&captured) {
				clear(block)
			}
			// 24 -> 16 kHz in continuous, integral 3:2 blocks.
			for i, j := 0, 0; i < len(window); i, j = i+2, j+3 {
				window[i] = (2*block[j] + block[j+1]) / 3
				window[i+1] = (block[j+1] + 2*block[j+2]) / 3
			}
			active, utterance := detect(window)
			if active && !speaking {
				if cancel != nil {
					cancel()
				}
				pending = nil
				status("Hearing speech…")
			}
			speaking = active
			if len(utterance) > 0 {
				pending = utterance
				if cancel != nil {
					cancel()
				}
			}
		}
	}
}

func startReply(ctx context.Context, audio []float32, respond Respond) (context.Context, context.CancelFunc, <-chan error) {
	turn, cancel := context.WithCancel(ctx)
	result := make(chan error, 1)
	go func() { result <- respond(turn, audio) }()
	return turn, cancel, result
}
