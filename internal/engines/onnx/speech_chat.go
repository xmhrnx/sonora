package onnx

import (
	"context"
	"errors"
	"strings"
)

type chatFactory func(context.Context, string) (chatModel, error)
type chatModel interface {
	Reply(ctx context.Context, prompt string, emit func(string) error) (string, error)
	Close()
}

var errChatTooLong = errors.New("use a shorter recording or role prompt")

type exchange struct{ question, answer string }

// Both checkpoints use ChatML. Only completed exchanges from the current
// microphone session enter the prompt.
func chatPrompt(role, text string, history ...exchange) string {
	var b strings.Builder
	add := func(who, content string) {
		clean := strings.ReplaceAll(strings.TrimSpace(content), "<|", "< |")
		b.WriteString("<|im_start|>" + who + "\n" + clean + "<|im_end|>\n")
	}
	add("system", role+" Reply in English in one or two short, spoken sentences. Use plain text.")
	for _, pair := range history {
		add("user", pair.question)
		add("assistant", pair.answer)
	}
	add("user", text)
	b.WriteString("<|im_start|>assistant\n")
	return b.String()
}

// Split on a phrase boundary or a space after eight complete words.
// Leave an unfinished word (including a decimal number) for later tokens.
func phraseEnd(text string) int {
	words := 0
	word := false
	for i, r := range text {
		if r == ' ' || r == '\n' || r == '\t' {
			if word {
				words++
				if words >= 8 || r == '\n' || strings.ContainsRune(".!?,:;", rune(text[i-1])) {
					return i + 1
				}
			}
			word = false
		} else {
			word = true
		}
	}
	return 0
}

// Stream synthesis concurrently with token generation. Backpressure is
// limited to two phrases, and a failed speaker cancels further decoding.
func streamAnswer(ctx context.Context, chat chatModel, role, question string, history []exchange, speak func(string) error) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	parts := make(chan string, 2)
	finished := make(chan error, 1)
	go func() {
		defer cancel()
		for part := range parts {
			if ctx.Err() != nil {
				break
			}
			if err := speak(part); err != nil {
				finished <- err
				return
			}
		}
		finished <- nil
	}()
	emit := func(s string) error {
		if strings.TrimSpace(s) == "" {
			return nil
		}
		select {
		case parts <- strings.TrimSpace(s):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	var text string
	var err error
	for {
		text, err = chat.Reply(ctx, chatPrompt(role, question, history...), emit)
		if !errors.Is(err, errChatTooLong) || len(history) == 0 {
			break
		}
		history = history[1:]
	}
	close(parts)
	if speakErr := <-finished; speakErr != nil {
		return "", speakErr
	}
	return text, err
}
