package app

import (
	"cmp"
	"image"
	"log"
	"os"
	"runtime"
	"runtime/debug"

	gioapp "gioui.org/app"
	"gioui.org/io/event"
	"github.com/xmhrnx/giode/v2"

	"github.com/mehran9675/sonora/assets"
	"github.com/mehran9675/sonora/ui/core"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

func windowConfig(c *core.Ctx, saveDraft func()) giode.Config {
	store := c.Settings
	cfg := giode.Config{
		Title:     "Sonora",
		Size:      image.Pt(1280, 820),
		MinWidth:  360, // narrow windows get the phone layout
		MinHeight: 560,
		Resizable: true,
		NativeFrame: giode.NativeFrame{
			Appearance: giode.FrameAppearanceTheme,
			TitleBar:   "theme.surface",
			TitleText:  "theme.text",
			Border:     "theme.border",
			Corners:    giode.FrameCornersRound,
		},
		Center:     true,
		Background: "theme.background",
		// The chosen language, or the system's when Sonora has it.
		Locale:   cmp.Or(store.Get().UILanguage, tr.System()),
		Logger:   log.Default(),
		LogLevel: giode.LogLevelWarning,
		// Android may end a backgrounded app without warning, so the
		// draft is saved whenever the app leaves the screen.
		OnBackground: func() {
			core.SetAway(true)
			if core.Mobile {
				c.Manager.InterruptLive()
			}
			saveDraft()
		},
		OnForeground: func() { core.SetAway(false) },
		// With the System theme, follow the platform's appearance as it
		// changes.
		OnSystemThemeChange: func(bool) {
			if store.Get().Theme == "system" {
				theme.Apply("system")
				giode.InvalidateCaches()
			}
		},
		// Android can destroy the screen while the app sits in the
		// background - after a dark-mode, language or font-size change,
		// or to reclaim memory - and keep the process. Launching again
		// then hangs on the splash screen while Gio attaches a new view
		// to the old window. With nothing running, end the process
		// instead: the next launch starts clean. Work in progress keeps
		// it alive to finish.
		OnEvent: func(ev event.Event) {
			if v, ok := ev.(gioapp.ViewEvent); ok && runtime.GOOS == "android" && !v.Valid() && !c.Busy() {
				saveDraft()
				log.Print("sonora: the screen was destroyed while idle; exiting so the next launch starts clean")
				os.Exit(0)
			}
		},
		// Audio and video shared from another app, or dropped on the
		// window, open on the Transcribe page; documents and text
		// become the Studio's script.
		OnShareReceived: c.Receive,
		OnFileDrop:      c.ReceivePaths,
		// Files sent from the file manager's menu go the same way.
		ContextActions:  core.ContextActions(),
		OnContextAction: func(_ string, paths []string) { c.ReceivePaths(paths) },
		OnStartup: func() {
			// Refresh the menu entries, in case the app moved.
			if store.Get().ContextMenu {
				go c.ContextMenu(true)
			}
		},
		// Font indexing allocates large temporary tables, especially on
		// systems with many fonts. An idle window may allocate too little
		// to trigger another GC. Return those pages once, off the UI thread.
		OnReady: func() { go debug.FreeOSMemory() },
		OnShutdown: func() {
			saveDraft()
			c.Manager.Shutdown()
		},
	}
	// Other platforms use the packaged icon. Giode would still decode
	// and retain a separate image if we passed it there.
	if runtime.GOOS == "windows" {
		cfg.Icon = assets.Icon
	}
	if core.Mobile {
		// The OS owns the window and runs one instance.
		cfg.Center = false
	} else {
		cfg.SingleInstanceLock = &giode.SingleInstanceLock{UniqueID: "com.sonora.app"}
	}
	return cfg
}
