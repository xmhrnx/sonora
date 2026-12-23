// Package settings persists the user's choices to settings.json in the
// data folder.
package settings

import "github.com/mehran9675/sonora/internal/engines"

// Settings is everything Sonora remembers between runs.
type Settings struct {
	Theme   string `json:"theme"`  // "system", "dark" or "light"
	Device  string `json:"device"` // "auto", "cpu" or "gpu"
	HFToken string `json:"hf_token,omitempty"`

	Engine string                    `json:"engine"`
	Voices map[string]string         `json:"voices"` // engine id → voice id
	Values map[string]engines.Values `json:"values"` // engine id → option values
	Speed  map[string]float64        `json:"speed"`  // engine id → speed
	Custom []*engines.Manifest       `json:"custom"` // user-added API/command engines
	Draft  string                    `json:"draft"`  // the editor's text

	ConversationEngine string `json:"conversation_engine,omitempty"`

	// Transcription: the engine, the spoken language ("" detects it)
	// and whether to translate into English.
	TranscribeEngine string `json:"transcribe_engine,omitempty"`
	Language         string `json:"language,omitempty"`
	Translate        bool   `json:"translate,omitempty"`

	// Recording: quality ("small", "standard", "high", "best"; empty is
	// standard), the folder ("" is recordings/ in the data folder) and
	// the longest a recording runs, in minutes (0 is an hour).
	RecordQuality string `json:"record_quality,omitempty"`
	RecordDir     string `json:"record_dir,omitempty"`
	RecordMinutes int    `json:"record_minutes,omitempty"`
	// Microphone is the record.Device ID to record from ("" is the
	// system default); MicrophoneName is its name, shown while it's
	// unplugged.
	Microphone     string `json:"microphone,omitempty"`
	MicrophoneName string `json:"microphone_name,omitempty"`

	// Profile is the voice profile the Studio clones ("" until one is
	// chosen).
	Profile string `json:"profile,omitempty"`

	// ContextMenu is set when Sonora's actions are in the file
	// manager's right-click menu (installed for this user from
	// Settings; installers add them on their own).
	ContextMenu bool `json:"context_menu,omitempty"`

	// UILanguage is the language Sonora's own text is in ("de"; "" is
	// the system's).
	UILanguage string `json:"ui_language,omitempty"`
}
