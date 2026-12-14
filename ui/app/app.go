// Package app assembles Sonora: services, pages and the window.
package app

import (
	"github.com/xmhrnx/giode/v2"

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
		Toasts:      toastLayer(),
		Sheet:       actionsheet.New(),
	}
	var studioPage *studio.Page
	cfg := windowConfig(c, func() {
		if studioPage != nil {
			studioPage.SaveDraft()
		}
	})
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
