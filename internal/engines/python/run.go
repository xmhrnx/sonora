package python

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mehran9675/sonora/internal/engines"
)

// A GPU can be visible to CUDA even when a wheel lacks kernels for it.
// Don't retry memory errors, bad input, or unrelated driver failures.
func missingCUDAKernel(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no kernel image is available for execution on the device") ||
		strings.Contains(msg, "cudaerrornokernelimagefordevice") ||
		strings.Contains(msg, "cuda_error_no_binary_for_gpu") ||
		strings.Contains(msg, "cuda error: invalid device function")
}

// run covers both eager loading and engines that first touch the GPU during
// inference. Restart in a clean process so no CUDA state or tensors survive.
func (e *Engine) run(ctx context.Context, cmd string, opts engines.Values, req any, log engines.Logger) (json.RawMessage, error) {
	settings := e.env()
	var w *worker
	attempt := func(fallback bool) (json.RawMessage, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var err error
		w, err = e.ensure(ctx, opts, settings, fallback, log)
		if err != nil || cmd == "load" {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if r, ok := req.(engines.ConversationRequest); ok && r.Live {
			w.mu.Lock()
			w.levels = r.Levels
			w.mu.Unlock()
			defer func() {
				w.mu.Lock()
				w.levels = nil
				w.mu.Unlock()
			}()
		}
		result, err := w.call(ctx, cmd, nil, req)
		// A duplex engine allocates the model and its streaming caches
		// during the first conversation. Release partial loads on failure.
		if err != nil && cmd == "conversation" && ctx.Err() == nil {
			w.close()
		}
		return result, err
	}
	result, err := attempt(false)
	if !missingCUDAKernel(err) || settings.Device == "cpu" || (w != nil && w.fallback) {
		return result, err
	}
	if w != nil {
		w.close()
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if settings.Device == "gpu" {
		return nil, fmt.Errorf("this engine's CUDA build does not support your GPU. Choose Automatic or CPU only in Settings → Compute device.\n%w", err)
	}
	log("This engine's CUDA build does not support your GPU. Retrying on the CPU…")
	return attempt(true)
}
