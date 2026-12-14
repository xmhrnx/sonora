package core

import (
	"sync/atomic"

	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/giode/v2/system/power"

	"github.com/mehran9675/sonora/internal/audio/record"
	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/ui/tr"
)

// away is set while the app is in the background (minimized, or behind
// another app on a phone).
var away atomic.Bool

// SetAway records whether the app is in the background; the app's
// OnBackground and OnForeground hooks call it, from any goroutine.
func SetAway(v bool) { away.Store(v) }

// StayAwake keeps the screen on and the app running for long work -
// generating, transcribing, downloading a model - until the returned
// function is called. Calls nest. Call both on the UI goroutine.
//
// On Android, running on behind other apps needs a foreground service
// the APK doesn't declare yet, so there only the screen is kept on.
func (c *Ctx) StayAwake(reason string) (done func()) {
	if c.awake == 0 {
		power.KeepScreenOn(c.App, true)
		if release, err := power.KeepAlive(c.App, reason); err == nil {
			c.release = release
		}
	}
	c.awake++
	finished := false
	return func() {
		if finished {
			return
		}
		finished = true
		if c.awake--; c.awake == 0 {
			power.KeepScreenOn(c.App, false)
			if c.release != nil {
				c.release()
				c.release = nil
			}
		}
	}
}

// Busy reports whether long work is running (generating, transcribing,
// downloading: whatever holds StayAwake) or a recording. Call it on the
// UI goroutine.
func (c *Ctx) Busy() bool { return c.awake > 0 || record.Active() }

// NotifyIfAway shows a system notification when the app is in the
// background, so the user learns that long work finished.
func (c *Ctx) NotifyIfAway(title, body string) {
	if away.Load() {
		go notification.Notify(c.App, title, body)
	}
}

// Install installs an engine, keeping the device awake through its
// downloads; done (optional) runs afterwards on the UI goroutine.
func (c *Ctx) Install(rt *manager.Runtime, done func(error)) {
	awake := c.StayAwake(tr.T("Installing {name}", "name", rt.Manifest().Name))
	c.Manager.Install(rt, func(err error) {
		awake()
		if err == nil {
			c.NotifyIfAway(tr.T("{name} is installed", "name", rt.Manifest().Name), tr.T("Ready to use."))
		}
		if done != nil {
			done(err)
		}
	})
}
