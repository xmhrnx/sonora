package engines

import "context"

// TaskConversation accepts speech and produces a spoken response.
const TaskConversation Task = "conversation"

// AudioLevels contains the most recent microphone and playback levels
// scaled to [0, 1]. Raw samples stay in the engine.
type AudioLevels struct {
	Microphone float32 `json:"microphone"`
	Playback   float32 `json:"playback"`
}

// ConversationRequest uses the local microphone and speakers when Live is
// set. Otherwise Audio and Output are paths to mono WAV files at 24 kHz.
type ConversationRequest struct {
	Live       bool              `json:"live"`
	Audio      string            `json:"audio,omitempty"`
	Output     string            `json:"output,omitempty"`
	Microphone string            `json:"microphone,omitempty"`
	Options    Values            `json:"options"`
	Levels     func(AudioLevels) `json:"-"`
}

type Converser interface {
	Conversation(context.Context, ConversationRequest, Logger) error
}
