package settings

import (
	"testing"

	"github.com/mehran9675/sonora/internal/engines"
)

func TestGetReturnsStableSnapshot(t *testing.T) {
	t.Setenv("SONORA_HOME", t.TempDir())
	s := Open()
	s.Update(func(v *Settings) {
		v.Values["engine"] = engines.Values{"model": "small"}
		v.Voices["engine"] = "alice"
		v.Speed["engine"] = 1
	})
	snapshot := s.Get()
	s.Update(func(v *Settings) {
		v.Values["engine"]["model"] = "large"
		v.Voices["engine"] = "bob"
		v.Speed["engine"] = 2
	})
	if snapshot.Values["engine"]["model"] != "small" || snapshot.Voices["engine"] != "alice" || snapshot.Speed["engine"] != 1 {
		t.Fatal("a later update changed the settings snapshot")
	}
	if got := Open().Values("engine")["model"]; got != "large" {
		t.Fatalf("reloaded model = %v", got)
	}
}
