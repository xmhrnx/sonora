package engines

import "context"

// TaskConversation streams speech in both directions without a text intermediate.
const TaskConversation Task = "conversation"

// ConversationRequest uses the local microphone and speakers when Live is
// set. Otherwise Audio and Output are paths to mono WAV files at 24 kHz.
type ConversationRequest struct {
	Live       bool   `json:"live"`
	Audio      string `json:"audio,omitempty"`
	Output     string `json:"output,omitempty"`
	Microphone string `json:"microphone,omitempty"`
	Options    Values `json:"options"`
}

type Converser interface {
	Conversation(context.Context, ConversationRequest, Logger) error
}
