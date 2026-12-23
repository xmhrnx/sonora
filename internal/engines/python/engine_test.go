package python

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/catalog"
	"github.com/mehran9675/sonora/internal/engines"
)

// adapter is a dependency-free engine: it reports two voices and writes
// a short silent clip whose length depends on the text.
const adapter = `
import wave
class Engine:
    def __init__(self, ctx):
        self.ctx = ctx
    def load(self, options):
        print("noise on stdout must not break the protocol")
        self.ctx.log("loaded " + str(options.get("model")))
        return {"voices": [{"id": "a", "name": "Alpha"}, {"id": "b", "name": "Beta"}]}
    def synthesize(self, req):
        if req["text"] == "fail":
            raise ValueError("asked to fail")
        with wave.open(req["output"], "wb") as w:
            w.setnchannels(1); w.setsampwidth(2); w.setframerate(16000)
            w.writeframes(b"\x00\x00" * 160 * len(req["text"]))
        return {}
    def conversation(self, req):
        if req["live"]:
            import time
            self.ctx.levels(0.75, 0.25)
            self.ctx.log("Microphone on")
            time.sleep(60)
            return
        import shutil
        shutil.copyfile(req["audio"], req["output"])
    def transcribe(self, req):
        with wave.open(req["audio"]) as w:
            secs = w.getnframes() / w.getframerate()
        return {"text": "heard %.2fs" % secs, "language": req.get("language") or "en",
                "segments": [{"start": 0, "end": secs, "text": "heard"}]}
`

// testEngine runs the real worker.py against a fake adapter
// using the system Python in place of an installed environment.
func testEngine(t *testing.T, data, adapter, device string) *Engine {
	t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("needs python3 on a Unix system")
	}
	script, err := catalog.Unpack(filepath.Join(data, "runtime"))
	if err != nil {
		t.Fatal(err)
	}
	engDir := filepath.Join(data, "def")
	if err := os.MkdirAll(engDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(engDir, "adapter.py"), []byte(adapter), 0o644); err != nil {
		t.Fatal(err)
	}
	m := &engines.Manifest{ID: "fake", Name: "Fake", Kind: engines.KindPython, Dir: engDir,
		Options: []engines.Option{{ID: "model", Type: engines.OptionSelect, Scope: engines.ScopeLoad, Default: "m1",
			Choices: []engines.Choice{{Value: "m1", Label: "One"}, {Value: "m2", Label: "Two"}}}}}
	e := New(m, data, script, func() engines.Environment { return engines.Environment{Device: device} })
	t.Cleanup(e.Close)

	// Stand in for "Install": point venv/bin/python at the system Python.
	if err := os.MkdirAll(filepath.Join(e.venv(), "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(py, filepath.Join(e.venv(), "bin", "python")); err != nil {
		t.Fatal(err)
	}

	return e
}

func TestWorkerRoundTrip(t *testing.T) {
	data := t.TempDir()
	e := testEngine(t, data, adapter, "cpu")

	// stdout and stderr can call the logger concurrently.
	var loaded atomic.Bool
	log := func(line string) {
		if strings.Contains(line, "loaded m1") {
			loaded.Store(true)
		}
	}
	ctx := context.Background()
	voices, err := e.Voices(ctx, engines.Values{"model": "m1"}, log)
	if err != nil {
		t.Fatal(err)
	}
	if len(voices) != 2 || voices[1].Name != "Beta" {
		t.Fatalf("voices: %+v", voices)
	}
	if !loaded.Load() {
		t.Fatal("missing adapter log for model m1")
	}

	out := filepath.Join(t.TempDir(), "o.wav")
	req := engines.Request{Text: "hello", Voice: "a", Output: out, Options: engines.Values{"model": "m1"}}
	if err := e.Synthesize(ctx, req, log); err != nil {
		t.Fatal(err)
	}
	clip, err := wav.Read(out)
	if err != nil || len(clip.Samples) != 800 {
		t.Fatalf("clip: %v, %v", clip, err)
	}

	tr, err := e.Transcribe(ctx, engines.TranscribeRequest{Audio: out, Language: "de", Options: engines.Values{"model": "m1"}}, log)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Text != "heard 0.05s" || tr.Language != "de" || len(tr.Segments) != 1 || tr.Segments[0].End != 0.05 {
		t.Fatalf("transcript: %+v", tr)
	}

	reply := filepath.Join(t.TempDir(), "reply.wav")
	if err := e.Conversation(ctx, engines.ConversationRequest{Options: req.Options, Audio: out, Output: reply}, log); err != nil {
		t.Fatal(err)
	}
	if got, err := wav.Read(reply); err != nil || len(got.Samples) != 800 {
		t.Fatalf("conversation audio: %v", err)
	}

	if !e.Loaded() {
		t.Fatal("the model should be loaded after a request")
	}

	// A model counts as downloaded once it has loaded; InstallModel loads
	// one and frees it again.
	if got := e.DownloadedModels(); !got["m1"] || got["m2"] {
		t.Fatalf("downloaded models: %v", got)
	}
	os.WriteFile(e.markerPath(), []byte("{}"), 0o644) // stand in for Install
	if err := e.InstallModel(ctx, "m2", log); err != nil {
		t.Fatal(err)
	}
	if e.Loaded() {
		t.Fatal("InstallModel must unload the model")
	}
	if got := New(e.m, data, e.script, nil).DownloadedModels(); !got["m1"] || !got["m2"] {
		t.Fatalf("downloaded models after a restart: %v", got)
	}
	e.Close()
	if e.Loaded() {
		t.Fatal("Close must unload the model")
	}

	req.Text = "fail"
	if err := e.Synthesize(ctx, req, log); err == nil || !strings.Contains(err.Error(), "asked to fail") {
		t.Fatalf("adapter errors must come back: %v", err)
	}

	live, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	levels := make(chan engines.AudioLevels, 1)
	err = e.Conversation(live, engines.ConversationRequest{
		Options: req.Options, Live: true, Levels: func(v engines.AudioLevels) { levels <- v },
	}, func(line string) {
		if line == "Microphone on" {
			cancel()
		}
	})
	select {
	case got := <-levels:
		if got.Microphone != 0.75 || got.Playback != 0.25 {
			t.Fatalf("incorrect live audio levels: %+v", got)
		}
	default:
		t.Fatal("missing live audio levels")
	}
	if !errors.Is(err, context.Canceled) || e.Loaded() {
		t.Fatalf("microphone worker should exit on cancel, got %v", err)
	}
}
