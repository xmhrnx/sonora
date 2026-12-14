package transcripts

import (
	"testing"

	"github.com/mehran9675/sonora/internal/engines"
)

func TestStoreOwnsSegments(t *testing.T) {
	t.Parallel()
	s := Open(t.TempDir())
	e := Entry{ID: "sample", Segments: []engines.Segment{{Text: "original"}}}
	s.Add(e)
	e.Segments[0].Text = "changed"
	if got := s.Entries()[0].Segments[0].Text; got != "original" {
		t.Fatalf("add retained caller's segment slice: %q", got)
	}
	snapshot, _ := s.Get(e.ID)
	snapshot.Segments[0].Text = "edited"
	if got := s.Entries()[0].Segments[0].Text; got != "original" {
		t.Fatalf("changing a retrieved segment mutated the store: %q", got)
	}
}
