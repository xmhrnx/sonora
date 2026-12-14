package manager

import (
	"sync"
	"time"
)

// logSink batches log lines from background goroutines and applies
// them to the runtime on the UI goroutine at most ten times a second,
// so a chatty pip install doesn't flood the render loop.
type logSink struct {
	mu      sync.Mutex
	pending []string
	timer   *time.Timer
	closed  bool
	post    func(func())
	rt      *Runtime
}

const maxLog = 400

func (m *Manager) sink(rt *Runtime) *logSink {
	return &logSink{post: m.post, rt: rt}
}

func (s *logSink) Log(line string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.pending = append(s.pending, line)
	if s.timer == nil {
		s.timer = time.AfterFunc(100*time.Millisecond, func() { s.post(s.flush) })
	}
}

// finish sends the last pending lines and the final state in one UI update.
// A previously queued timer can still fire, but it will find an empty batch.
func (s *logSink) finish(done func()) {
	s.post(func() {
		s.mu.Lock()
		s.closed = true
		if s.timer != nil {
			s.timer.Stop()
		}
		s.mu.Unlock()
		s.flush()
		done()
	})
}

// flush runs on the UI goroutine.
func (s *logSink) flush() {
	s.mu.Lock()
	lines := s.pending
	s.pending, s.timer = nil, nil
	s.mu.Unlock()
	if len(lines) == 0 {
		return
	}
	rt := s.rt
	for _, l := range lines {
		rt.Log = appendLine(rt.Log, l)
	}
	if len(rt.Log) > maxLog {
		rt.Log = rt.Log[len(rt.Log)-maxLog:]
	}
	rt.Status, rt.Progress = tidy(lines[len(lines)-1])
}

// appendLine adds l to the log, replacing the previous line when both
// are updates of the same progress bar, so a download shows as one
// line rather than hundreds.
func appendLine(log []string, l string) []string {
	if n := len(log); n > 0 {
		prev, cur := tqdmLine.FindStringSubmatch(log[n-1]), tqdmLine.FindStringSubmatch(l)
		if prev != nil && cur != nil && prev[1] == cur[1] {
			log[n-1] = l
			return log
		}
	}
	return append(log, l)
}
