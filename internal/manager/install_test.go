package manager

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/mehran9675/sonora/internal/engines"
)

type quickInstall struct{ engines.Engine }

func (quickInstall) Install(_ context.Context, log engines.Logger) error {
	log("Downloading 90%")
	return nil
}

func TestInstallKeepsFinalStatus(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		posted := make(chan func(), 4)
		m := &Manager{post: func(f func()) { posted <- f }}
		rt := &Runtime{Engine: quickInstall{}}
		m.Install(rt, nil)
		(<-posted)()
		// Give even a delayed log batch a chance to reach the UI.
		time.Sleep(time.Second)
		synctest.Wait()
		for len(posted) > 0 {
			(<-posted)()
		}
		if rt.Status != "Installed" || rt.Progress != -1 {
			t.Fatalf("finished install shows %q, progress %f", rt.Status, rt.Progress)
		}
		if len(rt.Log) != 1 || rt.Log[0] != "Downloading 90%" {
			t.Fatalf("lost install log: %q", rt.Log)
		}
	})
}
