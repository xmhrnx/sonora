package voicerecorder

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/internal/audio/record"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/format"
	"github.com/mehran9675/sonora/ui/platform"
	"github.com/mehran9675/sonora/ui/tr"
)

// New returns a recorder for cloning that calls onDone with the saved
// file. Cloning models use a few seconds of speech, so it stops at
// MaxLength.
func New(c *core.Ctx, onDone func(path string)) *Recorder {
	return NewWith(c, Options{Max: MaxLength}, onDone)
}

// Recording reports whether the microphone is open.
func (r *Recorder) Recording() bool { return r.rec != nil }

// Button is the Record button shown while idle.
func (r *Recorder) Button() giode.Element { return r.start.Loading(r.opening) }

func (r *Recorder) begin() {
	if r.Busy() {
		return
	}
	r.opening = true
	epoch := r.epoch
	ctx, cancel := context.WithCancel(context.Background())
	r.cancelOpen = cancel
	r.c.Player.Pause() // don't record the speakers
	// Recordings go to the folder chosen in Settings, at its quality.
	dir, stamp := r.c.RecordingsDir(), "2006-01-02 15.04.05"
	if r.opts.Temporary {
		dir, stamp = core.PickedDir(), "2006-01-02 15.04.05.000000000"
	}
	path := filepath.Join(dir, r.opts.Name+"-"+time.Now().Format(stamp)+".opus")
	limit := r.limit()
	var rec *record.Recorder
	r.c.Background(func() error {
		// Android asks the user for the microphone the first time.
		if err := platform.RequestMicrophone(r.c.App, ctx); err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var err error
		rec, err = record.Start(record.Options{Path: path, Bitrate: r.c.RecordBitrate(), Device: r.c.Settings.Get().Microphone})
		return err
	}, func(err error) {
		r.opening = false
		cancel()
		r.cancelOpen = nil
		if epoch != r.epoch {
			if rec != nil {
				go rec.Cancel()
			}
			return
		}
		if err != nil {
			r.c.Error(err)
			return
		}
		r.rec = rec
		r.timer = time.AfterFunc(limit, func() {
			r.c.App.Post(func() {
				if r.rec == rec {
					r.finish(true)
				}
			})
		})
	})
}

// Busy includes waiting for a permission prompt or closing the file.
func (r *Recorder) Busy() bool { return r.opening || r.finishing || r.Recording() }

// Discard also invalidates a pending permission request or Stop callback.
func (r *Recorder) Discard() {
	r.epoch++
	if r.cancelOpen != nil {
		r.cancelOpen()
	}
	r.finish(false)
}

// limit returns how long this recorder records at most.
func (r *Recorder) limit() time.Duration {
	if r.opts.Max > 0 {
		return r.opts.Max
	}
	return r.c.RecordMax()
}

// finish closes the microphone and the file and, when keep is set,
// hands the take over; otherwise it's deleted.
func (r *Recorder) finish(keep bool) {
	rec := r.rec
	if rec == nil {
		return
	}
	r.rec = nil
	r.timer.Stop()
	r.finishing = true
	epoch := r.epoch
	var path string
	r.c.Background(func() error {
		if !keep {
			rec.Cancel()
			return nil
		}
		p, length, err := rec.Stop()
		if err != nil {
			return err
		}
		if length < r.opts.Min {
			os.Remove(p)
			return errors.New(tr.N("That recording is too short; speak for at least {n} seconds", int(r.opts.Min.Seconds())))
		}
		path = p
		return nil
	}, func(err error) {
		r.finishing = false
		if epoch != r.epoch {
			if path != "" {
				os.Remove(path)
			}
			return
		}
		if err != nil {
			r.c.Error(err)
			return
		}
		if path != "" {
			r.onDone(path)
		}
	})
}

// Element is the live recording panel; lay it out while Recording.
func (r *Recorder) Element() giode.Element {
	if r.rec == nil {
		return recorderBox()
	}
	giode.HandleBack(func() { r.finish(false) }) // Back discards the take
	elapsed := r.rec.Elapsed()
	clock := fmt.Sprintf("%s / %s", format.Clock(elapsed), format.Clock(r.limit()))
	hint := tr.T(r.opts.Hint)
	if elapsed >= r.opts.Min {
		hint = tr.T(r.opts.Ready)
	}
	return recorderStack(clock, r, hint)
}
