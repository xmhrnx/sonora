# Sonora

**Generate speech, transcribe recordings and talk to local voice models in one app.**

Type some text (or open a document), pick an engine and a voice, press **Generate**. Or
pick a recording (or record one), press **Transcribe**, and get the text back with
timestamps. Sonora installs models like **Kitten TTS 2**, **IndexTTS** and **Whisper** with
one click, keeps every clip and transcript, and can drive almost any other speech model:
Python models through a small plugin, servers through the OpenAI-compatible speech and
transcription APIs, and command-line programs through a template.

Built in Go with [giode](https://github.com/xmhrnx/giode). Runs on Windows, macOS,
Linux and Android. Website: [xmhrnx.github.io/sonora](https://xmhrnx.github.io/sonora/). The layout adapts to the window: narrow windows and phones get a
single scrolling column with a bottom tab bar.

**On Android**, choose a model on the Engines page to run it offline. Sonora
downloads only the models you select. Kokoro 82M offers 54 voices and a choice of
compact or full precision weights. Qwen3-TTS and ZipVoice can clone a voice
profile on the phone. Qwen3-ASR detects the spoken language automatically.
Piper has 145 voices in 43 languages. Whisper has 17 variants. Moonshine covers eight languages. API servers
work too — run a server such as [Kokoro-FastAPI](https://github.com/remsky/Kokoro-FastAPI)
on your computer, or use a cloud speech or transcription API, and add it under
*Engines → Add engine*. The Python engines (IndexTTS, Chatterbox, faster-whisper…) are
desktop only: they need PyTorch or CTranslate2, which don't run on Android. Recording
works on phones too (Sonora asks for the microphone the first time). Phones read
WAV, MP3, FLAC, Ogg Vorbis and Opus audio; other formats (M4A, video) need ffmpeg, which
desktops can use when it's installed. Clips, recordings and transcripts are saved to
Downloads/Sonora (the system file picker on Android 8 and 9) or sent to other apps with the
share sheet, and Sonora is in the share sheet itself: share a voice memo or video to
transcribe it, or a document or text to speak it. Back closes dialogs and returns to the
Studio; your script is kept when you switch away.

![Studio](docs/screenshots/studio.png)

| Engines | Voices | Library (light theme) |
| --- | --- | --- |
| ![Engines](docs/screenshots/engines.png) | ![Voices](docs/screenshots/voices.png) | ![Library](docs/screenshots/library-light.png) |

## Features

- **One-click engines.** Sonora downloads its own Python (via [uv](https://github.com/astral-sh/uv)),
  creates a private environment per engine, picks the right PyTorch for your GPU, and
  shows progress and logs while it installs. Nothing to configure.
- **Studio.** A large script editor, searchable voice picker, speed control and every
  engine setting rendered as proper controls. **Open file** loads the script from a
  document: text, Markdown, subtitles (SRT, WebVTT), HTML, Word, OpenDocument, EPUB, PDF
  or RTF.
- **Transcribe.** Pick an audio or video file, or record (up to an hour by default),
  choose the language (or let it be detected) and get an editable transcript with
  timestamps. Translate into English, copy, export or share it as text or SRT subtitles,
  or send it to the Studio to be spoken. Every transcript is kept with its audio.
- **Recording.** Recordings stream straight to an Opus file as you speak, so their length
  is limited only by the cap you choose. *Settings → Recording* picks the microphone (an
  unplugged one falls back to the system default), the quality (16 to 128 kbps; standard
  is about 14 MB an hour), the longest recording (15 minutes to 8 hours, 1 hour by
  default) and, on desktops, the folder they're kept in.
- **Voice profiles.** A profile is a voice to clone: record yourself reading a short text
  Sonora shows (22 to choose from), or import a recording of one person. The text read
  becomes the profile's transcript, and an imported file's is filled in by a
  transcription engine, so engines get the recording and its words without anyone
  typing. The *Profiles* page lists them to play, rename, delete or use.
- **Voice cloning.** On engines that can clone (Kitten TTS 2, Audio8, IndexTTS, Chatterbox,
  Coqui, ZipVoice), switch to *Clone a voice* and pick a profile, or record a new one right
  there.
- **Memory control.** A model stays loaded between generations for speed; **Eject** stops
  its Python process and frees the RAM (or VRAM) whenever you want it back.
- **Player.** A waveform you can click to seek, play/pause, save as WAV, show in folder.
- **Library.** Every clip is kept with its text, engine and voice. Search, replay, export
  or share the audio file as it is, or load a clip's settings back into the Studio. The
  *Recordings* tab lists your recordings to play, transcribe, export or delete.
- **Drop and go.** Drop an audio or video file on the window to transcribe it, or a
  document to load it as the script; *Transcribe with Sonora* and *Read aloud with Sonora*
  do the same from the file manager's right-click menu (the installers add them; on Linux,
  turn them on in *Settings → Desktop*). Ctrl+1 to Ctrl+7 (⌘ on macOS) switch pages, and
  Ctrl+, opens Settings.
- **Any model.** Built-in engines, Python plugins, API servers and command-line tools all
  appear in the same list and work the same way.
- **Your language.** Sonora speaks English, Bulgarian, Catalan, Croatian, Czech, Danish,
  Dutch, Estonian, Finnish, French, German, Greek, Hungarian, Italian, Latvian, Lithuanian,
  Norwegian, Polish, Portuguese, Romanian, Russian, Slovak, Slovenian, Spanish, Swedish,
  Turkish and Ukrainian. It follows the system language, or pick one in *Settings →
  Appearance*; the app switches at once.
- **Modern design.** Dark and light themes (or follow the system), a themed native desktop frame,
  the Inter typeface, a violet-to-cyan accent.

## Engines

| Engine | What it's good at | Cloning | Runs on |
| --- | --- | --- | --- |
| **Kitten TTS 2** (KittenML) | 47 voices, 20 languages, emotion tags | ✓ | CPU · GPU · Apple silicon |
| **Audio8 TTS** (Audio8) | 0.6B multilingual, 11 languages | ✓ | CPU · GPU |
| **IndexTTS** (Bilibili) | Expressive zero-shot cloning, emotion control; 2.5 speaks 5 languages | ✓ | GPU recommended |
| **Kitten TTS Lite** | 15–80M models, tiny and fast | – | CPU |
| **Kokoro 82M** | 54 voices in 8 languages | – | CPU · GPU |
| **Qwen3-TTS** | 0.6B or 1.7B CustomVoice, 9 speakers in 10 languages | – | CPU · GPU |
| **Qwen3-TTS** *(on device)* | 0.6B Base Q4_K_M, default voice or WAV reference | ✓ | Android · iOS |
| **Chatterbox** (Resemble AI) | Strong cloning, emotion control | ✓ | GPU recommended |
| **Piper** | 193 voices in 59 languages | – | CPU |
| **Underdog Woof** (Conway Research) | Tiny (40 MB) English voices that read numbers, dates and codes naturally; non-commercial license, credit "Voice by Underdog Woof" | – | CPU |
| **Coqui TTS** | XTTS-v2 or any of 100+ Coqui models by name | ✓ | CPU · GPU |
| **Hugging Face models** | Any Transformers TTS model by ID (MMS, Bark, VITS…) | – | CPU · GPU |
| **System voices** | Your OS's built-in voices, offline, instant | – | – |
| **Kitten TTS Lite · Kokoro 82M · Piper** *(on device)* | The same models running inside the app, no Python | – | Android |
| **ZipVoice** *(on device)* | Cloning a voice profile, English and Chinese | ✓ | Android |
| **API server** *(add your own)* | OpenAI, Kokoro-FastAPI, LocalAI, Audio8's server… | – | remote |
| **Command line** *(add your own)* | espeak-ng, piper CLI, `say`, anything that writes WAV | – | local |

Speech to text:

| Engine | What it's good at | Runs on |
| --- | --- | --- |
| **Whisper** (OpenAI, via faster-whisper) | ~100 languages, timestamps, translation to English; Tiny to Large v3 | CPU · NVIDIA GPU |
| **Qwen3-ASR** | Automatic detection in 30 languages, 0.6B or 1.7B | CPU · GPU |
| **Qwen3-ASR** *(on device)* | 0.6B int8 with automatic detection and timed segments | Android · iOS |
| **Hugging Face speech recognition** | Any Transformers ASR model by ID (Whisper variants, Moonshine, wav2vec 2.0, MMS…) | CPU · GPU |
| **Whisper** *(on device)* | Tiny through Large v3, Turbo and English-only Distil models | Android |
| **Parakeet** (NVIDIA) *(on device)* | Fast and accurate, English + 24 European languages (v3) or English (v2), punctuated | Android |
| **Underdog Bark** (Conway Research) *(on device)* | Parakeet fine-tune for English, more accurate; lowercase, no punctuation | Android |
| **SenseVoice** *(on device)* | Very fast Chinese, Cantonese, English, Japanese, Korean | Android |
| **Moonshine** *(on device)* | Arabic, Chinese, English, Japanese, Korean, Spanish, Ukrainian and Vietnamese | Android |
| **Transcription API** *(add your own)* | OpenAI, Groq, a local Whisper server… | remote |

The experimental iOS device build uses the Android on-device catalog.
On mobile, Qwen3-TTS downloads [two GGUF files](https://huggingface.co/Serveurperso/Qwen3-TTS-GGUF)
(884 MB) and Qwen3-ASR downloads an 879 MB model. Allow several GB of free
memory for inference. Older desktop Kokoro installations may need a reinstall
for Japanese and Mandarin. Older mobile Kokoro packages with 53 voices need
a fresh download for the Spanish Santa voice.

Moonshine English models use the MIT license. Other Moonshine languages use
the [Moonshine Community License](https://github.com/moonshine-ai/moonshine/blob/main/LICENSE).

Each model has its own license (some, like XTTS-v2, are non-commercial). The engine card
shows it; check it before commercial use.

## Speech to speech on Android and iOS

Open **Talk** or **Engines → Talk** and download a model. The same packs run on
Android and the experimental arm64 iOS device build. Each works offline after
installation and offers eight English voices.

| Engine | Model | Approximate first download |
| --- | --- | --- |
| Moonshine + Kitten | [SmolLM2 360M Instruct](https://huggingface.co/bartowski/SmolLM2-360M-Instruct-GGUF) | 290 MB |
| Moonshine + Kitten | [Qwen2.5 0.5B Instruct](https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF) | 460 MB |
| Whisper + Kitten | Whisper Tiny for spoken translation into English | 142 MB |
| Whisper + Kitten | Whisper Base for spoken translation into English | 229 MB |

Choose **Microphone → Start conversation** for English chat or **Microphone →
Translate** for spoken English translations. Allow microphone access, wait for
**Listening…** and speak. A short pause (about 400 ms) ends your turn. Speak
again to interrupt a reply. Use headphones to prevent the speaker from
triggering the microphone.

Sonora keeps listening while it answers. Moonshine Tiny v2 recognizes your
question, the selected language model generates a reply and Kitten Nano starts
speaking as phrases become available. Chat remembers up to two completed
exchanges in the current session. Translation uses Whisper to translate each
utterance into English and Kitten to read it aloud.

Live audio stays in memory. You can switch pages and keep talking. Use the
bar at the top to return to **Talk** or tap **Stop** to end the session.
Putting the app in the background on a phone also closes the microphone.
Live mode keeps the selected models loaded until the session ends.
Response time depends on your phone. This pipeline waits for a pause before
interpreting speech. See the [phone model comparison](docs/mobile-speech.md)
for research on models that reason directly over ongoing audio.

For a saved reply or lower memory use, choose **Recording**. Pick a file or tap
**Record**, speak for up to 30 seconds and tap **Stop**. Sonora loads one stage
at a time, plays the result and saves it to the Library. It deletes temporary
microphone takes. Each recording is independent.

## Speech to speech on desktop

Open **Speech to speech** with **Ctrl+7** (⌘7 on macOS). Choose an engine and
download the model you want. Sonora runs these Python engines locally on desktop.
A GPU is recommended for live speech. The desktop models below support continuous microphone input.

| Engine | What it does | Approximate download per model |
| --- | --- | --- |
| [NVIDIA PersonaPlex 7B](https://github.com/NVIDIA/personaplex) | Hold an English conversation with one of 18 voices and an editable role prompt | 17 GB |
| [Kyutai Moshi](https://github.com/kyutai-labs/moshi) | Talk in English with Moshika or Moshiko, each a separate 7B model | 16 GB |
| [Kyutai Hibiki](https://github.com/kyutai-labs/hibiki) | Translate spoken French into spoken English with the 1B or 2B model | 2.5–4.5 GB |

For PersonaPlex, sign in to Hugging Face, accept the
[NVIDIA model license](https://huggingface.co/nvidia/personaplex-7b-v1)
and add a Hugging Face read token in **Settings** before downloading.

### GPU memory and live playback

After updating Sonora, open **Engines → Speech to speech**, open the log for
Moshi or PersonaPlex and select **Reinstall engine**. Repeat for each engine
you use. This updates PyTorch and keeps the downloaded models. On Windows
and Linux x64, the installer detects NVIDIA Blackwell GPUs (including GeForce
RTX 50 series) with `nvidia-smi` and selects CUDA 13.0 for driver series 580
and newer or CUDA 12.8 for earlier Blackwell drivers.

On the **Speech to speech** page, start with both settings on **Automatic**.

- **Precision** uses 4-bit weights for supported projections on Apple Silicon
  and on CUDA GPUs with less than 20 GiB free, when the installed kernels
  pass a startup check. Packing takes time and system RAM during loading.
  The original files stay on disk. Select **Full precision** if you notice
  a change in voice quality and have enough memory.
- **RAM offload** estimates how many of the 32 main transformer layers need
  to run on the CPU using free CUDA memory. On Apple Silicon, the CPU and GPU
  share memory, so Automatic keeps the layers on Metal. If you still run out
  of VRAM, choose a higher count than shown in **Logs**, starting with
  **8 / 32** and increasing as needed. More layers in RAM can slow replies.
  **0 / 32** disables offload. Even at **32 / 32**, the codec and parts of
  the model use the GPU. For an entirely CPU session, select **CPU only**
  under **Settings → Compute device**.

Wait for the **Microphone** and **Model** meters before speaking. The microphone
opens after warmup and voice preparation. The first meter shows the raw input
level and the second shows the audio sent to playback. If the first stays flat
while you talk, check mute, microphone permissions and **Settings → Recording**.
If only the first moves, open **Logs**. Every few seconds Sonora reports peaks
for the microphone, the audio reaching the model, the decoded response and
playback. The log includes frame counts and never includes speech samples.

For Moshi and PersonaPlex, 50 model frames in four seconds is real time.
On slower machines Sonora preserves the pause after speech and buffers replies
in short chunks before playing them at normal speed. This adds delay. Sustained
overload can still cause gaps between phrases and lost microphone input.

If a Python engine reports that no CUDA kernel is available for your GPU,
**Settings → Compute device → Automatic** retries once on the CPU in a
fresh process. CPU replies can be too slow for live speech. Selecting
**GPU** keeps the error visible so you can diagnose the installation.

- **Microphone** uses the input selected in Settings. Wear headphones to avoid
  feedback. Switching pages keeps the microphone, model and conversation
  active. The bar at the top lets you return to **Talk** or press **Stop**
  from any page. Sonora does not save live conversations.
- **Recording** takes an audio file and saves the model's audio to the Library.
  Sonora feeds up to ten seconds of silence after the recording to give the model
  time to reply. Longer replies may be cut short. Use **Eject** to free model memory.

![PersonaPlex setup in Sonora](docs/screenshots/speech-to-speech.png)

## Getting started

### Download

Grab the archive for your OS and CPU from the [Releases](https://github.com/Mehran9675/sonora/releases) page and run it. That's it: the
first time you install a Python engine, Sonora downloads its toolchain (~30 MB) by itself.

- **Linux:** System voices need `espeak-ng` (`sudo apt install espeak-ng`); file dialogs
  go through the desktop's XDG portal (standard on GNOME, KDE and most other desktops).
- **macOS:** the app isn't notarized by Apple yet, so the first launch is blocked. Run
  `xattr -dr com.apple.quarantine /Applications/Sonora.app` once (or right-click → Open).
  macOS asks for microphone access the first time you record a voice.
- **Windows:** nothing extra.
- **Optional:** `ffmpeg` lets Sonora accept MP3/OGG from API servers and command-line tools.

### Build from source

Requires Go 1.27.5 or newer. Use the same Giode version as the release workflow.

```sh
# Linux only: Gio and audio dependencies
sudo apt install gcc pkg-config libwayland-dev libx11-dev libx11-xcb-dev \
  libxkbcommon-x11-dev libgles-dev libegl-dev libffi-dev \
  libxcursor-dev libvulkan-dev libasound2-dev
```

Builds use the [giode CLI](https://github.com/xmhrnx/giode/tree/main/cli), which reads
[`giode.toml`](giode.toml):

```sh
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@v2.0.26-alpha.1
giode doctor          # what's installed and what each target still needs
giode run             # run on this computer
giode build linux     # dist/linux: the executable, a .desktop entry and the icon
```

Use `giode build windows` or `giode build macos` for the other desktop platforms.
Giode compiles the `.gox` views using a temporary overlay. Plain `go build` and
`go test` skip these files. Keep Gio at v0.10.2 until the Giode CLI supports
patching newer releases.

## Using it

1. **Engines** → press **Install** on an engine (or use *System Voices* right away). Engines
   with models (or Piper's voices) ask which to download, right in the card, and download
   nothing until you pick one; **Add model** fetches more later.
2. **Studio** → write or paste text, choose the engine and voice, press **Generate speech**.
3. Click the waveform to seek; use the download button to save a WAV.
4. **Library** keeps every clip; ↺ loads one back into the Studio.

The Studio's (and Transcribe page's) model selector starts on a model you've downloaded and
marks the rest; choosing another downloads it the first time you use it. Settings lets you switch theme, force CPU or GPU, and add a Hugging Face token for gated
models.

## Adding other models

- **A server you run** (or a cloud API): *Engines → Add engine → API server*, enter its
  URL. Voices are read from the server when it lists them.
- **A program on your computer**: *Add engine → Command line*, e.g.
  `espeak-ng -w {output} -v {voice} -f {text_file}`.
- **A Python model**: write an `engine.json` and a ~20-line `adapter.py`, drop them in the
  plugins folder. See [docs/plugins.md](docs/plugins.md).

## Project layout

```
cmd/sonora/            entry point
ui/
  app/                 wiring: services, pages, window
  shell/               responsive navigation and overlays
  pages/               studio/ transcribe/ conversation/ library/ profiles/ engines/ settings/ (one file per part)
  components/          one package per component (picker, waveform, playerbar, profiledialog, …)
  core/                shared context: services, navigation, saving, sharing, receiving files
  format/ platform/    display formatting; what differs by OS (the microphone)
  theme/ icons/ tr/    palette & fonts, icon paths, translations
internal/
  engines/             Engine interface + python/ openai/ command/ system/ onnx/ backends
  manager/             engine state for the UI, jobs, friendly errors
  catalog/             finds built-in engines and plugins
  pyenv/               uv toolchain, virtualenvs, downloads
  audio/               clip ops, wav/, playback/, record/, convert/
  library/ profiles/   generated clips; voice profiles and the passages to read
  transcripts/ settings/ paths/
python/
  runtime/             worker.py + the `sonora` helper package
  engines/<id>/        engine.json + adapter.py for each built-in engine
assets/                fonts and the app icon
tools/makeicon/        draws the app icon
tools/fetchsherpa/     downloads the sherpa-onnx libraries for on-device engines
tools/packapk/         adds those libraries to an APK built without android.libraries
tools/setversion.sh    writes a release's version into giode.toml
giode.toml             app ID, version, icon and Android manifest entries for the giode CLI
docs/                  architecture, plugin guide, screenshots
```

See [docs/architecture.md](docs/architecture.md) for how the pieces fit together.

## Releasing

Publishing a GitHub release runs [`.github/workflows/release.yml`](.github/workflows/release.yml),
which builds Windows, macOS and Linux for both x86_64 and arm64 plus an Android APK, and
attaches the archives (`.zip` for Windows and the macOS `.app`, `.tar.gz` for Linux,
`.apk` for Android) to the release, along with the store packages: Microsoft Store MSIX
packages, a Google Play bundle and a notarized macOS `.dmg` when their secrets are set.
[RELEASING.md](RELEASING.md) lists the secrets and how to set up each store.

Local Android builds need Git, CMake 3.22+, Make, the Android SDK and the NDK.
Set `ANDROID_NDK_ROOT` to the NDK folder, such as `$ANDROID_HOME/ndk/27.2.12479018`.


```sh
go run ./tools/fetchsherpa android   # builds Qwen3-TTS and llama.cpp and packages all native libraries in android.aar
giode build android                  # dist/android/Sonora.apk (giode build aab for the Play bundle)
adb install -r dist/android/Sonora.apk
```

Use a CLI from 28 October 2026 or later (releases pin it as `GIODE_CLI` in
`.github/workflows/release.yml`): it builds Android against a patched Gio that keeps held keys repeating (holding backspace
clears a field) and renders at the display's full refresh rate.

The CLI adds what `giode.toml` asks for to the manifest (the microphone, notifications and
the foreground service that keeps long jobs running). Sonora's `libgio.so` links against
sherpa-onnx and Qwen3-TTS, so `giode.toml` lists `third_party/sherpa-onnx/android.aar` (written by
`tools/fetchsherpa`) under `android.libraries`, and giode packs its libraries into the APK
and the bundle. `tools/packapk` still adds them to an APK built without it. Android builds
always include the on-device engines; on desktops they need the `sherpa` build tag.

### Experimental iOS device build

Use a Mac with Xcode, Git and CMake 3.22+ and an arm64 device running iOS 15 or later. Set
`GIODE_IOS_PROFILE` and `GIODE_IOS_SHARE_PROFILE` to the app and share extension
provisioning profiles. Both need the `group.com.sonora.app` App Group.

```sh
go run ./tools/fetchsherpa ios
giode build ios
```

The fetcher verifies the static Sherpa and ONNX Runtime archives against the
upstream Swift package checksums and compiles Qwen3-TTS and llama.cpp with
a shared ggml backend into a static archive. This path targets physical
devices only. Grant microphone access when prompted to record or start a live session.

### Desktop speech checks

See the [native macOS and Windows test results](docs/desktop-speech-checks.md) for generated audio durations, transcripts, and known limitations.

Run `go run ./tools/enginecheck -engine system` to synthesize a short sentence
with the OS voice. Replace `system` with a directory name from `python/engines`
to install that engine in a temporary Sonora directory and exercise it. This
downloads real packages and model weights. Large models can require tens of
gigabytes of storage and RAM. The tool removes its temporary installation on
exit. External model caches may persist.

The tool writes generated audio or a transcript to `evidence/`. Use `-out` for
a separate run directory. Speech-to-speech, recognition and cloning tests
use synthetic recordings from the OS voice or French Piper for Hibiki. The checks do not use the microphone.
Coqui uses the public LJSpeech Tacotron2-DDC checkpoint. PersonaPlex requires
prior NVIDIA model access and a local `HF_TOKEN`.

In GitHub Actions, **Desktop speech checks** runs on native macOS and Windows
runners and uploads the results for seven days. Run **Transcribe desktop
speech artifacts** with the first workflow's run ID to independently check
the words in the WAVs. Review conversational responses for relevance and
listen to the audio to assess naturalness. These file tests do not measure
live audio latency or verify a specific GPU.

### Linux on-device testing

To test the mobile Qwen3-TTS and spoken reply runtimes on Linux x64, run both
`go run ./tools/fetchsherpa linux-x64` and `go run ./tools/fetchsherpa qwen-linux-x64`.
Use `-tags "sherpa qwen3"` with the library path below. Set `SONORA_ONDEVICE_TEST`
to a model cache directory to enable the optional synthesis and cloning test.
For the speech-to-speech test, set `SONORA_SPEECH_TEST` to a Sonora data directory
with installed Talk packs under `models/ondevice/` and an `input.wav` file at
the root. With the native library path set, test file processing and two
live replies per installed pack using a simulated microphone and speaker.

```sh
go test -count=1 -tags "sherpa qwen3" ./internal/engines/onnx -run 'Test(Native|Live)SpeechPacks'
```

The on-device engines can also be built into the Linux desktop app for testing:

```sh
go run ./tools/fetchsherpa linux-x64
# Uncomment tags = "sherpa" in the [app] section of giode.toml for this build.
giode build -o dist/sonora linux
LD_LIBRARY_PATH=third_party/sherpa-onnx/linux-x64${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH} ./dist/sonora
```

To check recognition against the audio shipped with the upstream archives,
unpack Moonshine or Whisper packages into a folder, keeping their top-level
directories and `test_wavs`. Then run the following from the repository root.

```sh
SONORA_ASR_PACKAGES=/path/to/packages LD_LIBRARY_PATH=third_party/sherpa-onnx/linux-x64 \
  go test -tags sherpa -count=1 -run TestRecognizerPackages ./internal/engines/onnx
```

## Development

Put layouts, controls and conditional markup in `.gox` files next to their Go
controllers. Keep event handlers, state and canvas drawing callbacks in Go.
Create inputs and buttons once so they keep focus and edits across frames.

```sh
giode fmt -check ui    # check GOX formatting
giode test ./...       # unit + integration tests (the worker test uses python3 if present)
giode run -mcp         # exposes the UI over MCP (giode) for automated UI testing
                       # its window tool resizes to a phone, e.g. {"action":"resize","width":400,"height":840}
SONORA_HOME=$(mktemp -d) giode run   # use a throwaway data folder
```

The icon - an S of three sound-wave strands, violet to cyan on navy - is drawn by code.
`tools/makeicon` writes the full-bleed icon (Windows, Linux, the window and the sidebar),
the macOS one on Apple's icon grid, an opaque square one for iOS, and the layers of Android's adaptive icon: the S on a
transparent canvas inside the launcher's safe zone, and its shape for themed icons
(`giode.toml` sets those and the navy background). After changing it, regenerate the PNGs
and the Windows resources:

```sh
go run ./tools/makeicon assets/icon
go install github.com/tc-hib/go-winres@v0.3.3
(cd cmd/sonora/winres && go-winres make --in winres.json --arch amd64,arm64)
```

## Credits

[giode](https://github.com/xmhrnx/giode) and [Gio](https://gioui.org) for the UI,
[oto](https://github.com/ebitengine/oto) for audio, [uv](https://github.com/astral-sh/uv)
for Python, [sherpa-onnx](https://github.com/k2-fsa/sherpa-onnx) (Apache-2.0) and
[ONNX Runtime](https://onnxruntime.ai) (MIT) for on-device models,
[qwen3-tts.cpp](https://github.com/Danmoreng/qwen3-tts.cpp) and
[ggml](https://github.com/ggml-org/ggml) ([MIT notices](docs/qwen-licenses.txt)) for mobile speech synthesis, [Inter](https://rsms.me/inter/) (SIL OFL) for type, and the authors of every
model Sonora runs.
