package library

import (
	"strconv"
	"sync"
	"testing"
)

func TestConcurrentAddsPersist(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	l := Open(dir)
	const n = 24
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { l.Add(Entry{ID: strconv.Itoa(i)}) })
	}
	wg.Wait()
	got := Open(dir).Entries()
	if len(got) != n {
		t.Fatalf("reloaded %d of %d clips", len(got), n)
	}
	for i, e := range l.Entries() {
		if got[i].ID != e.ID {
			t.Fatalf("reloaded clip %d = %q, want %q", i, got[i].ID, e.ID)
		}
	}
}
