// Package duplex exchanges mono 24 kHz audio with a full-duplex device.
// Only the device callback touches the partial blocks. Neither inference
// nor a slow consumer can block it or grow its queues.
package duplex

import (
	"context"
	"encoding/binary"
	"math"
)

const Rate = 24000

// Each block is 32 ms, exactly one Silero window at 16 kHz.
type Block [768]float32

type packet struct {
	samples Block
	n       int
	cancel  <-chan struct{}
	drained chan struct{}
}

type Stream struct {
	input     chan capture
	output    chan packet
	recording capture
	filled    int
	playing   packet
	offset    int
}

func New() *Stream {
	return &Stream{input: make(chan capture, 12), output: make(chan packet, 6)}
}

// Exchange is a miniaudio data callback. The driver owns both byte slices.
func (s *Stream) Exchange(out, in []byte, _ uint32) {
	s.render(out)
	for len(in) >= 4 {
		if len(out) >= 4 {
			s.recording.speaker[s.filled/stride] += math.Float32frombits(binary.NativeEndian.Uint32(out))
			out = out[4:]
		}
		s.recording.mic[s.filled] = math.Float32frombits(binary.NativeEndian.Uint32(in))
		s.filled++
		in = in[4:]
		if s.filled == len(s.recording.mic) {
			select {
			case s.input <- s.recording:
			default:
			}
			s.filled = 0
			clear(s.recording.speaker[:])
		}
	}
}

func (s *Stream) render(out []byte) {
	for len(out) >= 4 {
		if s.offset == s.playing.n {
			select {
			case s.playing = <-s.output:
				s.offset = 0
				if s.playing.drained != nil {
					close(s.playing.drained)
					continue
				}
			default:
				clear(out)
				return
			}
		}
		select {
		case <-s.playing.cancel:
			s.offset = s.playing.n
			continue
		default:
		}
		count := min(s.playing.n-s.offset, len(out)/4)
		for _, v := range s.playing.samples[s.offset : s.offset+count] {
			binary.NativeEndian.PutUint32(out, math.Float32bits(v))
			out = out[4:]
		}
		s.offset += count
	}
}

// Write queues one chunk. Cancelling the turn silences even partially
// consumed blocks on the next device callback.
func (s *Stream) Write(ctx context.Context, pcm []float32) error {
	for len(pcm) > 0 {
		p := packet{cancel: ctx.Done()}
		p.n = copy(p.samples[:], pcm)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case s.output <- p:
		}
		pcm = pcm[p.n:]
	}
	return ctx.Err()
}

// Drain waits for the last block of a reply to reach the playback device.
func (s *Stream) Drain(ctx context.Context) error {
	done := make(chan struct{})
	select {
	case <-ctx.Done():
		return ctx.Err()
	case s.output <- packet{drained: done}:
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return ctx.Err()
	}
}
