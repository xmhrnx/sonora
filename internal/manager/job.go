package manager

import (
	"context"
	"errors"
	"time"
)

// Job is a generation or transcription in progress.
type Job struct {
	Runtime *Runtime
	Started time.Time
}

// finishJob restores the ready state before notifying the UI.
func (rt *Runtime) finishJob(err error, failure string) {
	rt.cancel()
	rt.cancel = nil
	rt.State, rt.Progress = StateReady, -1
	switch {
	case errors.Is(err, context.Canceled):
		rt.Status = "Stopped"
	case err != nil:
		rt.Err, rt.Status = err.Error(), failure
	default:
		rt.Status = "Done"
	}
}
