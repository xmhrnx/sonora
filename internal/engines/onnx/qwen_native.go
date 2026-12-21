//go:build android || (ios && arm64) || (sherpa && qwen3)

package onnx

/*
#cgo CFLAGS: -I${SRCDIR}/../../../third_party/qwen3-tts.cpp/src
#cgo android,arm64 LDFLAGS: -L${SRCDIR}/../../../third_party/sherpa-onnx/android/arm64-v8a
#cgo android,arm LDFLAGS: -L${SRCDIR}/../../../third_party/sherpa-onnx/android/armeabi-v7a
#cgo android,amd64 LDFLAGS: -L${SRCDIR}/../../../third_party/sherpa-onnx/android/x86_64
#cgo ios,arm64 LDFLAGS: -L${SRCDIR}/../../../third_party/sherpa-onnx/ios-arm64 -lc++
#cgo linux,!android,amd64 LDFLAGS: -L${SRCDIR}/../../../third_party/sherpa-onnx/linux-x64
#cgo LDFLAGS: -lsonora_qwen
#include <stdlib.h>
#include "qwen3_tts_c.h"

extern int32_t sonoraQwenContinue(uintptr_t handle);
static int32_t check_chunk(const qwen3_tts_audio_chunk_t *chunk, void *arg) {
	return sonoraQwenContinue((uintptr_t)arg);
}

static qwen3_tts_result_t speak(qwen3_tts_context_t *model, const char *text, const char *ref,
                                int threads, uintptr_t handle) {
	qwen3_tts_streaming_params_t params = {
		.generation = {
			.max_audio_tokens = 4096, .temperature = 0.9f, .top_p = 1, .top_k = 50,
			.n_threads = threads, .repetition_penalty = 1.05f, .language_id = -1,
		},
		.chunk_sec = 1, .left_context_sec = -1, .collect_audio = 1,
	};
	if (ref) {
		return qwen3_tts_synthesize_with_voice_streaming(model, text, ref, params, check_chunk, (void *)handle);
	}
	return qwen3_tts_synthesize_streaming(model, text, params, check_chunk, (void *)handle);
}
*/
import "C"

import (
	"context"
	"errors"
	"runtime"
	"runtime/cgo"
	"unsafe"

	"github.com/mehran9675/sonora/internal/audio"
	"github.com/mehran9675/sonora/internal/audio/wav"
	"github.com/mehran9675/sonora/internal/engines"
)

type qwenModel struct{ ptr *C.qwen3_tts_context_t }

func openQwen(dir string) (*qwenModel, error) {
	path := C.CString(dir)
	defer C.free(unsafe.Pointer(path))
	ptr := C.qwen3_tts_init()
	if ptr == nil {
		return nil, errors.New("could not initialize Qwen3-TTS")
	}
	if C.qwen3_tts_load_models(ptr, path) == 0 {
		msg := C.qwen3_tts_get_last_error(ptr)
		err := errors.New("loading Qwen3-TTS: " + C.GoString(msg))
		C.qwen3_tts_free_string(msg)
		C.qwen3_tts_free(ptr)
		return nil, err
	}
	return &qwenModel{ptr: ptr}, nil
}

func (m *qwenModel) close() { C.qwen3_tts_free(m.ptr) }

//export sonoraQwenContinue
func sonoraQwenContinue(handle C.uintptr_t) C.int32_t {
	if cgo.Handle(handle).Value().(context.Context).Err() != nil {
		return 0
	}
	return 1
}

func (m *qwenModel) synthesize(ctx context.Context, r engines.Request) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	text := C.CString(r.Text)
	defer C.free(unsafe.Pointer(text))
	var ref *C.char
	if r.Reference != "" {
		ref = C.CString(r.Reference)
		defer C.free(unsafe.Pointer(ref))
	}
	handle := cgo.NewHandle(ctx)
	defer handle.Delete()
	result := C.speak(m.ptr, text, ref, C.int(min(4, runtime.NumCPU())), C.uintptr_t(handle))
	defer C.qwen3_tts_free_result(result)
	if err := ctx.Err(); err != nil {
		return err
	}
	if result.success == 0 {
		return errors.New("Qwen3-TTS: " + C.GoString(result.error_msg))
	}
	if result.audio == nil || result.audio_len <= 0 || result.sample_rate <= 0 {
		return errors.New("Qwen3-TTS produced no audio")
	}
	samples := unsafe.Slice((*float32)(unsafe.Pointer(result.audio)), int(result.audio_len))
	return wav.Write(r.Output, &audio.Clip{Samples: samples, SampleRate: int(result.sample_rate)})
}
