// Package sherpa is a minimal binding to sherpa-onnx's C API
// (https://github.com/k2-fsa/sherpa-onnx, Apache-2.0) for offline text
// to speech (VITS/Piper, Kitten, Kokoro and ZipVoice models) and speech
// recognition (Whisper, NeMo transducers such as Parakeet, SenseVoice, Moonshine, Qwen3-ASR)
// on the CPU, with Silero voice activity detection to cut long
// recordings into utterances.
//
// Android and iOS arm64 devices include the binding by default. Desktop
// builds opt in with the "sherpa" tag. The native libraries live under
// third_party/sherpa-onnx (see tools/fetchsherpa). Without it,
// Available is false and New fails, so normal desktop builds need no
// native library. c-api.h is the header of the release named in
// tools/fetchsherpa.
package sherpa

// Family selects the model architecture.
type Family string

// Config locates a model's files.
type Config struct {
	Family  Family
	Model   string // .onnx file
	Voices  string // voices.bin (Kitten, Kokoro)
	Tokens  string // tokens.txt
	DataDir string // espeak-ng-data
	Lexicon string // comma-separated lexicons (Kokoro, ZipVoice)
	DictDir string // dict (Kokoro)
	// Encoder, Decoder and Vocoder are ZipVoice's three models.
	Encoder, Decoder, Vocoder string
	Threads                   int
}

// Params are per-request settings.
type Params struct {
	Language string // Kokoro pronunciation override
	Speaker  int    // speaker id of multi-speaker models
	Speed    float32
	// Reference is the recording a cloning model copies (mono samples at
	// ReferenceRate), and ReferenceText what is said in it.
	Reference     []float32
	ReferenceRate int
	ReferenceText string
	// Steps is the number of flow-matching steps (ZipVoice); 0 uses the
	// model's default.
	Steps int
}

// Progress receives generation progress in [0, 1]; returning false
// stops generation.
type Progress func(fraction float32) bool

// RecognizerConfig locates a speech recognition model's files.
type RecognizerConfig struct {
	Family Family
	// Encoder and Decoder (Whisper, transducers), Joiner (transducers)
	// or Model (SenseVoice). Moonshine has a Preprocessor, an Encoder,
	// and a Decoder for the first token and CachedDecoder for the rest.
	Encoder, Decoder, Joiner, Model string
	Preprocessor, CachedDecoder     string
	// Moonshine v2 uses an encoder and a single merged decoder.
	MergedDecoder string
	// Qwen3-ASR uses a convolutional frontend and a tokenizer directory.
	ConvFrontend, Tokenizer string
	Tokens                  string
	// Language is a language code, or empty to detect it (Whisper,
	// SenseVoice).
	Language string
	// Translate asks Whisper for English instead of a transcript.
	Translate bool
	Threads   int
}

// Recognition is what a recognizer heard.
type Recognition struct {
	Text     string
	Language string // as the model reports it, e.g. "<|en|>" or "en"
}

const (
	VITS   Family = "vits" // Piper voices
	Kitten Family = "kitten"
	Kokoro Family = "kokoro"
	// ZipVoice clones the voice of a reference recording.
	ZipVoice Family = "zipvoice"

	// Speech recognition.
	Qwen3ASR   Family = "qwen3_asr"
	Whisper    Family = "whisper"
	Transducer Family = "nemo_transducer" // NVIDIA Parakeet TDT
	SenseVoice Family = "sense_voice"
	Moonshine  Family = "moonshine"
)

// VADWindow is how many samples the voice activity detector takes at
// a time.
const VADWindow = 512
