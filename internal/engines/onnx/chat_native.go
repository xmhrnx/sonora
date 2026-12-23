//go:build android || (ios && arm64) || (sherpa && qwen3)

package onnx

/*
#cgo CFLAGS: -I${SRCDIR}/../../../third_party/llama.cpp/include -I${SRCDIR}/../../../third_party/qwen3-tts.cpp/ggml/include
#include <stdlib.h>
#include "llama.h"

static int decode_tokens(struct llama_context *ctx, llama_token *tokens, int n) {
    return llama_decode(ctx, llama_batch_get_one(tokens, n));
}
*/
import "C"

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"
	"unsafe"
)

var initLlama = sync.OnceFunc(func() { C.llama_backend_init() })

// Bound both the KV cache and the amount of speech a single turn produces.
// Small prefill batches keep the peak CPU allocation low on phones.
const (
	chatContext = 512
	replyTokens = 80
	promptBatch = 64
)

type nativeChat struct {
	model *C.struct_llama_model
	state *C.struct_llama_context
}

func openChat(ctx context.Context, file string) (chatModel, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	initLlama()
	path := C.CString(file)
	defer C.free(unsafe.Pointer(path))
	params := C.llama_model_default_params()
	params.n_gpu_layers = 0
	model := C.llama_model_load_from_file(path, params)
	if model == nil {
		return nil, errors.New("could not load the language model")
	}
	conf := C.llama_context_default_params()
	conf.n_ctx, conf.n_batch, conf.n_ubatch = chatContext, promptBatch, promptBatch
	threads := C.int32_t(min(4, runtime.GOMAXPROCS(0)))
	conf.n_threads, conf.n_threads_batch = threads, threads
	state := C.llama_init_from_model(model, conf)
	if state == nil {
		C.llama_model_free(model)
		return nil, errors.New("could not allocate language model context")
	}
	return &nativeChat{model, state}, nil
}

func (m *nativeChat) Close() {
	C.llama_free(m.state)
	C.llama_model_free(m.model)
}

func (m *nativeChat) Reply(ctx context.Context, prompt string, emit func(string) error) (string, error) {
	model, state := m.model, m.state
	C.llama_memory_clear(C.llama_get_memory(state), false)
	vocab := C.llama_model_get_vocab(model)
	input := C.CString(prompt)
	defer C.free(unsafe.Pointer(input))
	tokens := make([]C.llama_token, chatContext-replyTokens)
	n := C.llama_tokenize(vocab, input, C.int32_t(len(prompt)), &tokens[0], C.int32_t(len(tokens)), false, true)
	if n <= 0 {
		return "", errChatTooLong
	}
	sampler := C.llama_sampler_init_greedy()
	defer C.llama_sampler_free(sampler)
	reply := make([]C.llama_token, 0, replyTokens)
	batch := tokens[:n]
	buf := make([]byte, 8192)
	decode := func() string {
		size := C.llama_detokenize(vocab, &reply[0], C.int32_t(len(reply)), (*C.char)(unsafe.Pointer(&buf[0])), C.int32_t(len(buf)), true, false)
		if size <= 0 {
			return ""
		}
		return string(buf[:size])
	}
	sent := 0
	for len(reply) < replyTokens {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		count := min(promptBatch, len(batch))
		if C.decode_tokens(state, &batch[0], C.int(count)) != 0 {
			return "", errors.New("language model inference failed")
		}
		batch = batch[count:]
		if len(batch) > 0 {
			continue
		}
		token := C.llama_sampler_sample(sampler, state, -1)
		if bool(C.llama_vocab_is_eog(vocab, token)) {
			break
		}
		reply = append(reply, token)
		if emit != nil {
			text := decode()
			if len(text) > sent && utf8.ValidString(text) {
				if end := phraseEnd(text[sent:]); end > 0 {
					if err := emit(text[sent : sent+end]); err != nil {
						return "", err
					}
					sent += end
				}
			}
		}
		batch = reply[len(reply)-1:]
	}
	if len(reply) == 0 {
		return "", errors.New("the language model produced no reply")
	}
	text := strings.ToValidUTF8(decode(), "")
	if len(text) == 0 {
		return "", errors.New("could not decode the language model reply")
	}
	if emit != nil && len(text) > sent {
		if err := emit(text[sent:]); err != nil {
			return "", err
		}
	}
	return strings.TrimSpace(text), nil
}
