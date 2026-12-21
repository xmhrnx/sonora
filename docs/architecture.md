# Architecture

Sonora uses [Giode v2](https://github.com/xmhrnx/giode) on top of [Gio](https://gioui.org).
GOX files define the views for desktop, Android and iOS. Go controllers own state and
event handlers. The Giode CLI compiles the markup into a temporary build overlay.
Desktop Python models run in isolated worker processes. On-device engines use
Sherpa ONNX in the app process.

```
┌───────────────────────────── Sonora (Go) ─────────────────────────────┐
│ ui/        pages → components → giode                                 │
│ manager/   engine state for the UI, background jobs, friendly errors  │
│ engines/   Engine interface ─┬─ python   → worker.py ⇄ adapter.py     │
│            (+ Transcriber)   ├─ openai   → /v1/audio/speech, …/trans… │
│                              ├─ command  → any CLI writing a WAV      │
│                              ├─ system   → SAPI / say / eSpeak NG     │
│                              └─ onnx     → sherpa-onnx and ggml       │
│ pyenv/     uv: downloads Python, one virtualenv per engine            │
│ audio/     WAV + Opus codecs, decoding (MP3/FLAC/Ogg/ffmpeg), playback│
│ textfile/  documents → script text;  transcripts/ the transcript store│
└───────────────────────────────────────────────────────────────────────┘
```

## Python engines

1. **Install** (`internal/engines/python/install.go`): `pyenv.EnsureUV` downloads
   [uv](https://github.com/astral-sh/uv) on first use; uv creates
   `<data>/engines/<id>/venv` with the requested Python (downloading it if needed) and
   installs the manifest's packages. `UV_TORCH_BACKEND=auto` picks the PyTorch build that
   matches the GPU; if PyTorch's index is unreachable, the step is retried from PyPI.
2. **Run** (`worker.go`): the venv's Python runs `python/runtime/worker.py` with the
   engine's `adapter.py`. They talk JSON lines: `load` (with the load-scope options),
   `synthesize`, and `transcribe` for speech-to-text engines; the worker sends
   `log`/`progress` events. The worker moves stdout to
   stderr at startup so library prints can't corrupt the protocol.
3. Studio reads static voices from the manifest. For adapters that return speakers
   from `load`, the first picker request or generation starts the worker. Opening
   Studio or selecting the engine leaves it unloaded. Eject stops the worker and
   keeps the speaker list available for the same model. Changing load options
   invalidates the list.

The Python sources and built-in engine definitions are embedded in the binary
(`python/embed.go`) and unpacked to `<data>/runtime` at startup, so updates take effect
on the next launch. User plugins live in `<data>/plugins`.

## On-device engines

`internal/engines/onnx` runs Kitten, Kokoro, Piper and ZipVoice models inside the app through
[sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx)'s C API (`onnx/sherpa`, cgo). It is
included on Android and iOS arm64 devices. Desktop builds opt in with the `sherpa` build tag. Without it the
package reports `Available = false` and the engines are hidden. `tools/fetchsherpa`
downloads the prebuilt libraries into `third_party/sherpa-onnx/`. Android packages
shared libraries in an AAR. iOS uses the verified device slices from static XCFrameworks.

The same binding transcribes with Whisper, Parakeet, Underdog Bark, SenseVoice,
Qwen3-ASR and Moonshine. Moonshine v2 uses two ORT files, including a merged decoder.
Older English packages keep their preprocessor and separate decoders.

Qwen3-ASR uses a convolutional frontend, int8 encoder and decoder and a tokenizer
directory. Qwen3-TTS uses the qwen3-tts.cpp C API with ggml. Its two GGUF
files share the on-device model store. The app loads weights on first synthesis,
checks cancellation between audio chunks and releases the model on Eject.

Most models are sherpa-onnx's self-contained packages (model, tokens, espeak-ng data, voices),
downloaded on first use to `<data>/models/ondevice/<package>/`. Each Piper voice is its own
package; Kitten, Kokoro and ZipVoice offer their packages through a load-scope "model"
option. ZipVoice also needs the Vocos vocoder, downloaded once next to the packages, and
gets the reference recording (WAV) and its transcript per request. The model stays in
memory until Eject, and Stop cancels generation through sherpa-onnx's progress callback.

## Models

An engine whose models download one by one implements `engines.ModelStore`: which are
downloaded, and `InstallModel` to fetch one - an on-device package, or for a Python engine
a first load (recorded in `models.json`). `engines.Models` lists what the user picks from:
the model option's choices (a `select` named `model`, or the manifest's `model_option`),
or for engines whose packages aren't an option (Piper's voices, a single-model
recognizer) the engine's own list (`engines.ModelLister`). Nothing downloads on its own:
on-device engines' `Install` refuses, and the engine card asks which model to download,
with nothing preselected, and offers more later. On the Studio and Transcribe pages the
Install button names the model it downloads (`core.SetupModel`), or opens the card's
chooser when there are several. `manager.Values` resolves an untouched model setting to a
downloaded model, so those pages start on one, while a model picked there downloads on
first use.

## Voice profiles

`internal/profiles` keeps voices to clone in `<data>/profiles`: each an Opus recording (cut
to 30 s, 64 kbps) and its transcript, listed in `index.json`. Recording one
(`ui/components/profiledialog`) shows one of `profiles.Passages` to read aloud, and the
passage becomes the transcript; an imported file gets its transcript from a ready
transcription engine (`manager.TranscribeClip`, which doesn't add to the Transcribe
history). The Studio's Clone tab passes the chosen profile's recording and transcript to
the engine as the reference, so the user never types one.

## Speech to text

An engine whose manifest has `task: "transcribe"` also implements
`engines.Transcriber`. The manager (`manager/transcribe.go`) first decodes the picked or
recorded file with `audio/decode` - WAV, MP3, FLAC, Ogg Vorbis and Opus in Go, anything
else through ffmpeg - resampling to 16 kHz mono block by block into a temporary WAV, so
every engine gets the same 16 kHz WAV. The transcript keeps an Opus copy of the audio
(24 kbps) in `<data>/transcripts`.

The microphone (`audio/record`) captures 48 kHz mono and a goroutine encodes it to an
Ogg Opus file as it arrives (`audio/opusfile`, pure Go via gopus), so a recording's length
costs disk, not memory. Cloning references recorded this way are converted to a
temporary WAV before an engine sees them.

On device, `onnx/asr.go` cuts the audio into utterances with Silero VAD (each widened a
little so first syllables survive, at most 20 s for Whisper) and recognizes them one by
one, which gives the segments their timestamps; Whisper's language and task are fixed
when the model loads, so changing them reloads it. Transcripts export as text, SRT or
WebVTT (`transcripts/export.go`).

## UI

- `ui/app` wires services and pages and configures the native frame. `ui/shell` switches between the sidebar and bottom tabs at 1100 dp.
- `ui/pages/transcribe` is the speech-to-text page; the Engines page shows voice and
  transcription engines on two tabs.
- `ui/pages/*` are the six screens (Studio, Transcribe, Library, Profiles, Engines,
  Settings), each split into one file per part. Library, Profiles and Settings
  create their controls on the first visit.
- `ui/components/*` are reusable pieces, one per package: picker, waveform, player bar,
  option fields (which render any engine's settings from its manifest), segmented
  control, toggle, badges, chips, log view, the profile recorder, the play button.
- `ui/core` is the context every page shares: services, navigation, saving, sharing and
  receiving files (shared, dropped, or sent from the file manager's menu);
  `ui/format` formats durations, times and detail lines; `ui/platform` holds what
  differs by OS (the microphone and its permission).
- `ui/tr` translates the UI (giode's `i18n` underneath). Messages are keyed by their English
  text: `tr.T("Install")`, `tr.T("Downloading {file}", "file", name)`, `tr.N("{n} words", n)`.
  Text drawn every frame calls `tr.T` there; elements built once take theirs through
  `tr.Bind`, which sets it again when the language changes; English kept in tables is
  marked `tr.Msg` and translated where it's shown. Engine descriptions, option labels and
  the manager's status messages are English data, translated where they're shown.
  Catalogs are `ui/tr/locales/<code>.json`. Startup loads English plural forms
  and the selected language. Other catalogs load on first use.
  `go run ./tools/i18nkeys -missing de` lists what a catalog lacks, and `ui/tr`'s test fails
  when a catalog misses a key, changes a placeholder or lacks a plural form.
- Background work never touches UI state directly: the manager applies results with
  `App.Post`, so everything the view reads is changed on the UI goroutine.

## Data folder

| OS | Location |
| --- | --- |
| Windows | `%LOCALAPPDATA%\Sonora` |
| macOS | `~/Library/Application Support/Sonora` |
| Linux | `$XDG_DATA_HOME/sonora` (`~/.local/share/sonora`) |

`SONORA_HOME` overrides it. Inside: `settings.json`, `library/` (clips + `index.json`),
`engines/<id>/` (venv, sources, models), `plugins/`, `python/` (uv-managed Pythons),
`bin/uv`. Hugging Face models use the standard Hugging Face cache, so models already
downloaded by other tools are reused.
