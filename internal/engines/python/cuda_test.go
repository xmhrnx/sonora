package python

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/mehran9675/sonora/internal/engines"
)

const cudaAdapter = `
import os, sys
from types import SimpleNamespace

error = "CUDA error: no kernel image is available for execution on the device"

class Tensor:
    def add_(self, x):
        return self
    def item(self):
        if os.environ['FAIL'] == 'probe':
            raise RuntimeError(error)
        return 1

sys.modules["torch"] = SimpleNamespace(
    cuda=SimpleNamespace(is_available=lambda: True),
    zeros=lambda n, device: Tensor(),
)

class Engine:
    def __init__(self, ctx):
        self.ctx = ctx
    def load(self, options):
        self.device = self.ctx.device()
        assert options.get("model") == "m2"
        if self.device == "cpu":
            assert os.environ.get("CUDA_VISIBLE_DEVICES") == "-1"
        return {"voices": [{"id": self.device}]}
    def conversation(self, req):
        assert req["options"]["model"] == "m2"
        if os.environ['FAIL'] == 'oom':
            raise RuntimeError("CUDA out of memory")
        if self.device == "cuda" or os.environ['FAIL'] == 'both':
            raise RuntimeError(error)
        return {}
`

func TestCUDARecovery(t *testing.T) {
	for _, tc := range []struct {
		device, fail, wantErr string
		restarts              int32
	}{
		{"auto", "probe", "", 1},
		{"auto", "inference", "", 1},
		{"auto", "both", "no kernel image", 1},
		{"auto", "oom", "CUDA out of memory", 0},
		{"gpu", "probe", "Compute device", 0},
		{"gpu", "inference", "Compute device", 0},
		{"cpu", "inference", "", 0},
	} {
		t.Run(tc.device+"/"+tc.fail, func(t *testing.T) {
			e := testEngine(t, t.TempDir(), cudaAdapter, tc.device)
			e.m.Env = map[string]string{"FAIL": tc.fail}
			var retries atomic.Int32
			log := func(line string) {
				if strings.Contains(line, "Retrying on the CPU") {
					retries.Add(1)
				}
			}
			opts := engines.Values{"model": "m2"}
			req := engines.ConversationRequest{Options: opts, Live: true}
			err := e.Conversation(t.Context(), req, log)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("got %v, want %q", err, tc.wantErr)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				w := e.current.Load()
				voices, err := e.Voices(t.Context(), opts, log)
				if err != nil || len(voices) != 1 || voices[0].ID != "cpu" || e.current.Load() != w {
					t.Fatalf("failed to reuse CPU worker: %v %v", voices, err)
				}
			}
			if tc.fail == "oom" && e.Loaded() {
				t.Fatal("failed conversation retained the worker")
			}
			if retries.Load() != tc.restarts {
				t.Fatalf("got %d retries, want %d", retries.Load(), tc.restarts)
			}
		})
	}
}

func TestCancelBeforeCPURetry(t *testing.T) {
	e := testEngine(t, t.TempDir(), cudaAdapter, "auto")
	e.m.Env = map[string]string{"FAIL": "probe"}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, err := e.Voices(ctx, engines.Values{"model": "m2"}, func(line string) {
		if strings.Contains(line, "Retrying on the CPU") {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) || e.Loaded() {
		t.Fatalf("expected cancelled retry, got %v", err)
	}
}

func TestBlackwellBackend(t *testing.T) {
	report := "0, GPU-A, 8.9, 591.22\r\n1, GPU-B, 12.0, 591.22\r\n"
	for _, tc := range []struct{ report, device, want string }{
		{report, "0", ""}, {report, "1", "cu130"}, {report, "GPU-B", "cu130"},
		{report, "-1", ""}, {report, "", ""}, {"0, GPU-A, 12.0, 572.60", "0", "cu128"},
		{"0, GPU-A, 10.0, 580.01", "0", "cu130"}, {"0, GPU-A, 12.0, N/A", "0", ""},
		{"malformed", "0", ""},
	} {
		if got := blackwellBackend(tc.report, tc.device); got != tc.want {
			t.Errorf("%q device %q: got %q, want %q", tc.report, tc.device, got, tc.want)
		}
	}
}
