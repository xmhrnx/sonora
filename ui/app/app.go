// Package app assembles Sonora: services, pages and the window.
package app

import (
	"cmp"
	"image"
	"log"
	"os"
	"runtime"

	gioapp "gioui.org/app"
	"gioui.org/io/event"
	"github.com/xmhrnx/giode"

	"github.com/mehran9675/sonora/assets"
	"github.com/mehran9675/sonora/internal/audio/playback"
	"github.com/mehran9675/sonora/internal/library"
	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/internal/paths"
	"github.com/mehran9675/sonora/internal/profiles"
	"github.com/mehran9675/sonora/internal/settings"
	"github.com/mehran9675/sonora/internal/transcripts"
	"github.com/mehran9675/sonora/ui/components/actionsheet"
	"github.com/mehran9675/sonora/ui/core"
	enginespage "github.com/mehran9675/sonora/ui/pages/engines"
	librarypage "github.com/mehran9675/sonora/ui/pages/library"
	profilespage "github.com/mehran9675/sonora/ui/pages/profiles"
	settingspage "github.com/mehran9675/sonora/ui/pages/settings"
	"github.com/mehran9675/sonora/ui/pages/studio"
	"github.com/mehran9675/sonora/ui/pages/transcribe"
	"github.com/mehran9675/sonora/ui/shell"
	"github.com/mehran9675/sonora/ui/theme"
	"github.com/mehran9675/sonora/ui/tr"
)

// Run opens the window and blocks until it closes.
func Run() error {
	theme.LoadFonts()
	store := settings.Open()
	theme.Apply(store.Get().Theme)
	// The language first, so text made before the window (the file
	// manager actions' labels) is in it.
	tr.Use(store.Get().UILanguage)

	c := &core.Ctx{
		Settings:    store,
		Library:     library.Open(paths.Sub("library")),
		Transcripts: transcripts.Open(paths.Sub("transcripts")),
		Profiles:    profiles.Open(paths.Sub("profiles")),
		Player:      playback.New(),
		Toasts:      giode.Toaster().Placement(giode.ToastBottomRight),
		Sheet:       actionsheet.New(),
	}
	var studioPage *studio.Page
	cfg := giode.Config{
		Title:     "Sonora",
		Icon:      assets.Icon,
		Size:      image.Pt(1280, 820),
		MinWidth:  360, // narrow windows get the phone layout
		MinHeight: 560,
		Resizable: true,
		Center:    true,
		// The system's own frame, in the app's colours: dark or light
		// with the theme, the title bar in the sidebar's surface colour
		// (Windows 11; macOS runs the content under a transparent title
		// bar that keeps only the traffic lights).
		NativeFrame: giode.NativeFrame{
			Appearance:           giode.FrameAppearanceTheme,
			TitleBar:             "theme.surface",
			TitleText:            "theme.text",
			Border:               "theme.border",
			Corners:              giode.FrameCornersRound,
			ContentUnderTitleBar: runtime.GOOS == "darwin",
		},
		Background: "theme.background",
		// The chosen language, or the system's when Sonora has it.
		Locale:   cmp.Or(store.Get().UILanguage, tr.System()),
		Logger:   log.Default(),
		LogLevel: giode.LogLevelWarning,
		// Android may end a backgrounded app without warning, so the
		// draft is saved whenever the app leaves the screen.
		OnBackground: func() {
			core.SetAway(true)
			if studioPage != nil {
				studioPage.SaveDraft()
			}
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
			if v, ok := ev.(gioapp.ViewEvent); ok && core.Mobile && !v.Valid() && !c.Busy() {
				if studioPage != nil {
					studioPage.SaveDraft()
				}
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
		OnShutdown: func() {
			if studioPage != nil {
				studioPage.SaveDraft()
			}
			c.Manager.Shutdown()
		},
	}
	if core.Mobile {
		// The OS owns the window and runs one instance.
		cfg.Center = false
	} else {
		cfg.SingleInstanceLock = &giode.SingleInstanceLock{UniqueID: "com.sonora.app"}
	}
	c.App = giode.New(cfg)
	c.Manager = manager.New(c.App.Post, store, c.Library, c.Transcripts)

	applyTheme := func(mode string) {
		store.Update(func(s *settings.Settings) { s.Theme = mode })
		theme.Apply(mode)
		giode.InvalidateCaches()
	}
	toggleTheme := func() {
		if theme.IsDark() {
			applyTheme("light")
		} else {
			applyTheme("dark")
		}
	}

	studioPage = studio.New(c)
	transcribePage := transcribe.New(c)
	libraryPage := librarypage.New(c)
	profilesPage := profilespage.New(c)
	enginesPage := enginespage.New(c)
	settingsPage := settingspage.New(c, applyTheme)
	frame := shell.New(c, map[core.Page]func() giode.Element{
		core.PageStudio:     studioPage.Element,
		core.PageTranscribe: transcribePage.Element,
		core.PageLibrary:    libraryPage.Element,
		core.PageProfiles:   profilesPage.Element,
		core.PageEngines:    enginesPage.Element,
		core.PageSettings:   settingsPage.Element,
	}, toggleTheme)

	return c.App.Run(frame.Element)
}
