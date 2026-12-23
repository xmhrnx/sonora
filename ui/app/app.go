// Package app assembles Sonora: services, pages and the window.
package app

import (
	"context"
	"github.com/mehran9675/sonora/internal/selfupdate"
	"sync"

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
	"github.com/mehran9675/sonora/ui/pages/conversation"
	enginespage "github.com/mehran9675/sonora/ui/pages/engines"
	librarypage "github.com/mehran9675/sonora/ui/pages/library"
	profilespage "github.com/mehran9675/sonora/ui/pages/profiles"
	settingspage "github.com/mehran9675/sonora/ui/pages/settings"
	"github.com/mehran9675/sonora/ui/pages/studio"
	"github.com/mehran9675/sonora/ui/pages/transcribe"
	"github.com/mehran9675/sonora/ui/platform"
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
	c.Manager.RequestMicrophone = func(ctx context.Context) error { return platform.RequestMicrophone(c.App, ctx) }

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
	enginesPage := enginespage.New(c)
	frame := shell.New(c, map[core.Page]func() giode.Element{
		core.PageStudio:       studioPage.Element,
		core.PageTranscribe:   transcribePage.Element,
		core.PageConversation: lazyPage(func() *conversation.Page { return conversation.New(c) }),
		core.PageLibrary:      lazyPage(func() *librarypage.Page { return librarypage.New(c) }),
		core.PageProfiles:     lazyPage(func() *profilespage.Page { return profilespage.New(c) }),
		core.PageEngines:      enginesPage.Element,
		core.PageSettings:     lazyPage(func() *settingspage.Page { return settingspage.New(c, applyTheme) }),
	}, toggleTheme)

	return selfupdate.Updates.Run(c.App, frame.Element)
}

// Pages without startup hooks can wait until first navigation to build
// their controls, register dialogs and query local tools.
func lazyPage[P interface{ Element() giode.Element }](build func() P) func() giode.Element {
	page := sync.OnceValue(build)
	return func() giode.Element { return page().Element() }
}
