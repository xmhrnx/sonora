package core

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mehran9675/sonora/internal/engines"
	"github.com/mehran9675/sonora/internal/library"
	"github.com/mehran9675/sonora/internal/manager"
	"github.com/mehran9675/sonora/internal/settings"
)

type liveEngine struct {
	engines.Engine
	started chan context.Context
}

func (e *liveEngine) Manifest() *engines.Manifest {
	return &engines.Manifest{ID: "live", Task: engines.TaskConversation, Kind: engines.KindPython}
}

func (e *liveEngine) Conversation(ctx context.Context, _ engines.ConversationRequest, _ engines.Logger) error {
	e.started <- ctx
	<-ctx.Done()
	return ctx.Err()
}

func TestNavigationKeepsLiveConversationUntilStop(t *testing.T) {
	t.Setenv("SONORA_HOME", t.TempDir())
	posted := make(chan func(), 4)
	m := manager.New(func(f func()) { posted <- f }, settings.Open(), nil, nil)
	c := &Ctx{Manager: m, page: PageConversation}
	engine := &liveEngine{started: make(chan context.Context, 1)}
	rt := &manager.Runtime{Engine: engine, State: manager.StateReady}
	var result error
	m.Converse(rt, true, "", "", func(_ library.Entry, err error) { result = err })
	defer m.Cancel(rt)
	job := m.Conversation
	var ctx context.Context
	select {
	case ctx = <-engine.started:
	case <-time.After(3 * time.Second):
		t.Fatal("live session did not start")
	}
	for _, p := range []Page{PageSettings, PageStudio, PageConversation, PageLibrary} {
		c.Go(p)
		if c.Page() != p || ctx.Err() != nil || m.Conversation != job || !rt.Busy() {
			t.Fatalf("navigating to page %d interrupted live audio", p)
		}
	}
	m.Cancel(job.Runtime)
	select {
	case done := <-posted:
		done()
	case <-time.After(3 * time.Second):
		t.Fatal("Stop did not finish the session")
	}
	if !errors.Is(result, context.Canceled) || m.Conversation != nil || rt.Busy() {
		t.Fatalf("session still active after Stop or unexpected result: %v", result)
	}
}
