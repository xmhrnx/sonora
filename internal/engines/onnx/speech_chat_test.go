package onnx

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type testChat func(context.Context, string, func(string) error) (string, error)

func (f testChat) Close() {}
func (f testChat) Reply(ctx context.Context, prompt string, emit func(string) error) (string, error) {
	return f(ctx, prompt, emit)
}

func TestSpeechOverlapsGeneration(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	started := make(chan struct{})
	chat := testChat(func(ctx context.Context, prompt string, emit func(string) error) (string, error) {
		if strings.Contains(prompt, "old question") {
			return "", errChatTooLong
		}
		if !strings.Contains(prompt, "recent question") {
			return "", errors.New("lost conversation history")
		}
		if err := emit("Hello, "); err != nil {
			return "", err
		}
		select {
		case <-started:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		return "Hello, world!", emit("world!")
	})
	var parts []string
	speak := func(text string) error {
		parts = append(parts, text)
		if len(parts) == 1 {
			close(started)
		}
		return nil
	}
	result, err := streamAnswer(ctx, chat, "", "next", []exchange{{"old question", "old answer"}, {"recent question", "recent answer"}}, speak)
	if err != nil || result != "Hello, world!" || strings.Join(parts, " ") != result {
		t.Fatalf("reply=%q parts=%v err=%v", result, parts, err)
	}
}

func TestSpeakFailureCancelsGeneration(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	chat := testChat(func(ctx context.Context, _ string, emit func(string) error) (string, error) {
		if err := emit("Hello"); err != nil {
			return "", err
		}
		<-ctx.Done()
		return "", ctx.Err()
	})
	failure := errors.New("speaker failed")
	_, err := streamAnswer(ctx, chat, "", "", nil, func(string) error { return failure })
	if !errors.Is(err, failure) || ctx.Err() != nil {
		t.Fatalf("cancel failed: %v", err)
	}
}

func TestPhraseBoundaries(t *testing.T) {
	for text, want := range map[string]string{"A half": "", "It costs 1.25 dollars. Next": "It costs 1.25 dollars. ", "First, second": "First, ", "one two three four five six seven eight nine": "one two three four five six seven eight "} {
		if got := text[:phraseEnd(text)]; got != want {
			t.Errorf("phrase %q, want %q", got, want)
		}
	}
}
