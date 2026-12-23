// Package manager connects engines to the UI: it builds the engine
// list, runs installs, voice loading, generation and transcription in
// the background, and publishes their progress as Runtime values on the
// UI goroutine.
package manager

import (
	"context"
	"sync"

	"github.com/mehran9675/sonora/internal/library"
	"github.com/mehran9675/sonora/internal/settings"
	"github.com/mehran9675/sonora/internal/transcripts"
)

// Manager owns every engine's Runtime.
type Manager struct {
	post        func(func())
	settings    *settings.Store
	library     *library.Library
	transcripts *transcripts.Store
	script      string

	list []*Runtime
	byID map[string]*Runtime

	// RequestMicrophone is called on a worker before on-device capture.
	RequestMicrophone func(context.Context) error
	liveMu            sync.Mutex
	stopLive          context.CancelFunc

	// One job of each kind can run at a time.
	Job           *Job
	TranscribeJob *Job
	Conversation  *ConversationJob
}
