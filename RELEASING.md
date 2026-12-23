# Releasing Sonora

Publishing a GitHub release with a tag like `v1.2.0` runs
`.github/workflows/release.yml`. The tag sets the version
(`tools/setversion.sh` writes it into `giode.toml`, the build number is the
workflow's run number). The workflow tests, builds every package and
attaches them to the release.

The workflow installs the Giode v2 CLI pinned in `.github/workflows/release.yml`.
Keep `GIODE_CLI` aligned with `github.com/xmhrnx/giode/v2` in `go.mod`.
Every native test run and every release build uses Giode to compile the GOX
views. Both the Windows zip and the Store package use Giode's generated
resources. The workflow also builds Linux for arm64 and downloads Android's
sherpa-onnx libraries with `tools/fetchsherpa`. It uses the same
secret names as `giode ci`'s workflow, so the steps below match the other
Giode apps.

| Where | What the release gets | Needs |
| --- | --- | --- |
| GitHub, Windows | `sonora-<tag>-windows-amd64.zip`, `-arm64.zip` | nothing |
| GitHub, macOS | `sonora-<tag>-darwin-arm64.zip`, `-amd64.zip` (ad-hoc signed) | nothing; users must clear the quarantine flag |
| GitHub, macOS | `sonora-<tag>-macos-universal.dmg`, signed and notarized | a Developer ID certificate and the notary secrets; without them the job is skipped |
| GitHub, Linux | `sonora-<tag>-linux-amd64.tar.gz`, `-arm64.tar.gz` | nothing |
| GitHub, Android | `sonora-<tag>-android.apk` | the release keystore, or it is signed with a throwaway key |
| Google Play | `sonora-<tag>-android.aab` | the release keystore secrets (no bundle without them) |
| Microsoft Store | `sonora-<tag>-windows-amd64.msix`, `-arm64.msix` | a Partner Center account and the reserved name |

**Not released to:**

- **Mac App Store.** Every Mac App Store app runs in the App Sandbox, and
  Sonora's desktop engines are Python programs it installs at run time: it
  downloads `uv`, a Python interpreter, PyTorch and each engine's packages,
  then runs them as child processes. The sandbox won't execute programs an
  app downloads into its container (they're quarantined), and App Review
  guideline 2.5.2 forbids downloading or running code that adds features.
  Without them the store version would keep only the system voices and API
  servers the user runs elsewhere; the on-device sherpa-onnx engines aren't
  built for macOS. That isn't Sonora. macOS users get the notarized `.dmg`.
- **Apple App Store (iOS).** The experimental arm64 device build links
  Sherpa, ONNX Runtime, Qwen3-TTS and llama.cpp statically. See the [device build instructions](README.md#experimental-ios-device-build).
  Test the first microphone permission prompt, cancelling a recording,
  playback and imported audio on a signed device before adding iOS to the
  release workflow.
- **Live Talk on Android and iOS.** In airplane mode after download, ask two
  questions without tapping Stop. Interrupt a reply and check that old audio
  stays silent. Repeat with translation, headphones and the built-in speaker.
  Switch pages and verify the microphone stays active and the same conversation
  continues. Check the Talk and Stop controls on the other pages. Verify that
  Stop and backgrounding the mobile app each close the microphone. Reopen
  Talk and verify that conversation and normal playback work.
- **Snap Store / Flathub.** Linux users download from the GitHub release.

Sonora has no `LICENSE` file yet. Microsoft and Google don't require one,
but add one before publishing if the source is meant to be open, and keep
the third-party credits in the README (each model has its own license,
shown on its engine card).

## Repository secrets

Set these in GitHub under Settings → Secrets and variables → Actions. Each
`*_BASE64` secret is the file encoded with `base64 -i file | pbcopy` on
macOS, or `base64 -w0 file` on Linux. Without a secret, that step is
skipped (or uses a throwaway key) and the rest of the release still builds.

| Secret | What it is |
| --- | --- |
| `ANDROID_KEYSTORE_BASE64`, `GIODE_KEYSTORE_PASS` | The Android release keystore and its password: signs the APK and the Play bundle (the upload key with Play App Signing). The older `ANDROID_KEYSTORE` and `ANDROID_KEYSTORE_PASSWORD` names still work. |
| `MACOS_CERT_BASE64`, `MACOS_CERT_PASS` | The "Developer ID Application" certificate as a `.p12`, and its password: signs the `.dmg` |
| `GIODE_NOTARY_ID`, `GIODE_NOTARY_TEAM_ID`, `GIODE_NOTARY_PASS` | Your Apple ID, team ID and an app-specific password: notarizes the `.dmg` |

The Microsoft Store packages need no secret: Partner Center signs them.

## Android and Google Play

The APK and the bundle are built by `giode build -release android aab`.
Two settings in `giode.toml` matter here:

- **`target_sdk = 36`.** Google Play requires Android 16 (API 36) for new
  apps and updates since 31 August 2026; the CLI's default (35) is
  rejected. The workflow installs `platforms;android-36` to match. Test
  the release on an Android 16 device or emulator before the first upload.
- **`application_attributes = { enableOnBackInvokedCallback = "false" }`.**
  Gio handles Back in `onBackPressed()`, which Android 16 no longer calls
  for apps targeting 36 (predictive back). The opt-out keeps Back closing
  dialogs and returning to the Studio. **Test the back gesture on an
  Android 16 device**: open a dialog, swipe back (it should close), then
  swipe back from another page (it should return to the Studio, not exit).
- **`keystore = "release.keystore"`.** `giode build -release` refuses to
  run without `android.keystore`. The workflow writes `release.keystore`
  from `ANDROID_KEYSTORE_BASE64` and passes the password in
  `GIODE_KEYSTORE_PASS`. The file is in `.gitignore`; never commit it.

`android.libraries` points at `third_party/sherpa-onnx/android.aar`, which
`go run ./tools/fetchsherpa android` writes. giode packs its libraries
beside `libgio.so` in the APK and the bundle. The workflow sets `ANDROID_NDK_ROOT`
and runs `fetchsherpa` before building. Git, CMake 3.22+ and Make build the pinned
Qwen3-TTS runtime and ggml for all three ABIs. (`tools/packapk` isn't needed any more for
these builds.)

1. Create the upload keystore once, and keep it and its password safe
   (Play only accepts uploads signed with it):

   ```sh
   GIODE_KEYSTORE_PASS='a long password' giode keystore
   base64 -w0 release.keystore   # paste into ANDROID_KEYSTORE_BASE64
   ```

   If releases were already signed with a key from the old
   `ANDROID_KEYSTORE` secret, keep using that keystore, so APK updates
   still install over earlier versions.
2. Add `ANDROID_KEYSTORE_BASE64` and `GIODE_KEYSTORE_PASS`.
3. In the Play Console, create the app: name **Sonora**, app (not game),
   free. The package name is `com.sonora.app` (`app.id`); it can never
   change after the first upload.
4. Use **Play App Signing** (the default): Google keeps the app signing
   key and the keystore above is the upload key. Upload the first bundle
   in a test track (internal testing first).
5. Publish a release; download `sonora-<tag>-android.aab` from it and
   upload it in the Play Console.
6. Fill in App content:
   - **Privacy policy:** https://xmhrnx.github.io/sonora/#privacy
   - **Data safety:** see below.
   - **Foreground service permissions:** Sonora declares a `dataSync`
     foreground service (`android.keep_alive`): it keeps speech
     generation, transcription and model downloads running when the user
     switches apps, and shows a notification while it runs. Play asks for
     a short description and a video of the feature (start a long
     transcription, switch apps, show the notification). Android 15 and
     later limit `dataSync` services to about 6 hours a day.
   - **Ads:** no ads.
   - **Content rating:** see below.
   - **Target audience:** 13 and over (or 18 and over); not designed for
     children.
7. Store listing: the copy below, the icon, a feature graphic and phone
   screenshots.

## Microsoft Store

1. Open a Partner Center developer account (the one EasySend and AnyFile
   use: publisher `CN=B40E8F57-A7E0-40BB-8E74-5D051D0B578B`, display name
   Mehran Zahiroddini).
2. Reserve the name **Sonora**.
3. On the product's Product identity page, check the values against
   `[windows.msix]` in `giode.toml`:
   - **Package/Identity/Name** → `identity_name` (now
     `MehranZahir.Sonora`; change it if Partner Center shows another).
   - **Package/Identity/Publisher** → `publisher`.
   - **Package/Properties/PublisherDisplayName** →
     `publisher_display_name`.
4. Commit and publish a release. Upload `sonora-<tag>-windows-amd64.msix`
   and `sonora-<tag>-windows-arm64.msix` in one submission. The Store signs
   them.
5. Sonora is a full-trust desktop app. When the submission asks why it
   uses `runFullTrust`, explain: it installs speech engines (Python
   environments made with uv) in its data folder and runs them, and runs
   command-line engines the user adds.
6. Add the privacy policy URL, the listing below, and screenshots.

**In the Store package:** the data folder (`%LOCALAPPDATA%\Sonora`:
engines, models, Python environments, clips) is redirected into the
package's own storage, so it is removed with the app and not shared with
a zip copy of Sonora. The "Transcribe with Sonora" and "Read aloud with
Sonora" Explorer entries come from the package (`context_actions`), not
from the zip build's registry entries. Test installing a large Python
engine (IndexTTS or Chatterbox) from the Store build before the first
submission: deep virtualenv paths in the package's redirected folder are
the likeliest thing to break.

## macOS (GitHub)

1. Join the Apple Developer Program.
2. Create a "Developer ID Application" certificate, export it with its key
   as a `.p12`, and add `MACOS_CERT_BASE64` and `MACOS_CERT_PASS`.
3. Create an app-specific password for your Apple ID and add
   `GIODE_NOTARY_ID`, `GIODE_NOTARY_TEAM_ID` and `GIODE_NOTARY_PASS`.
4. Publish a release; it gets `sonora-<tag>-macos-universal.dmg`, which
   opens without the quarantine workaround. Once it does, the README's and
   the website's "isn't notarized yet" notes can go, and the website's
   macOS card can point at the `.dmg`.

## Store listing

Accurate to the current code; copy as is.

**Name:** Sonora

**Short description** (Play, ≤ 80 characters):

> Text to speech and speech to text, with on-device models and voice cloning.

**Short description** (Microsoft Store, desktop):

> A speech studio: text to speech and speech to text with one-click engines.

**Full description (Android):**

> Sonora is a speech studio in your pocket. Type or open some text, pick an
> engine and a voice, and press Generate. Or pick a recording, record one,
> or share a voice memo or video to Sonora, and get the text back with
> timestamps.
>
> On-device engines run on your phone, offline, after a one-time download
> of the model you choose (from 26 MB to about 2 GB; nothing downloads
> until you pick one):
> • Speak with Kitten TTS Lite, Kokoro or Piper (145 voices in 43 languages).
> • Clone a voice with ZipVoice, from a short recording of yourself.
> • Transcribe with Whisper (up to Large v3), Parakeet, Underdog Bark,
>   SenseVoice or Moonshine.
>
> Connect any OpenAI-compatible speech or transcription server, on your
> computer or in the cloud, under Engines → Add engine.
>
> Every clip, recording and transcript is kept in the Library: replay,
> export, share, or send a transcript to the Studio to be spoken. Export
> transcripts as text or SRT subtitles. Long jobs keep running when you
> switch apps.
>
> Sonora reads WAV, MP3, FLAC, Ogg Vorbis and Opus audio, and text,
> Markdown, subtitles, HTML, Word, OpenDocument, EPUB, PDF and RTF
> documents. The app is translated into 27 languages and has dark and
> light themes.
>
> No accounts, no ads, no tracking. Each model has its own license, shown
> on its engine card; some are for non-commercial use only.

**Full description (Windows):**

> Sonora is a speech studio: text to speech and speech to text, with no
> code, no terminal and no Python setup.
>
> Install engines like Kitten TTS 2, IndexTTS, Chatterbox, Kokoro, Piper,
> Coqui XTTS and Whisper with one click: Sonora downloads its own Python,
> makes a private environment for each engine and picks the right PyTorch
> for your GPU. Or use your system's voices right away.
>
> • Studio: a large script editor, a searchable voice picker, speed and
>   every engine setting as proper controls. Open a document as the script:
>   text, Markdown, subtitles, HTML, Word, OpenDocument, EPUB, PDF or RTF.
> • Transcribe: pick or record audio or video, choose the language or let
>   it be detected, and get an editable transcript with timestamps.
>   Translate into English, export as text or SRT subtitles.
> • Voice cloning: record yourself reading a short text, or import a
>   recording, then clone it with Kitten TTS 2, Audio8, IndexTTS,
>   Chatterbox or Coqui.
> • Library: every clip and transcript is kept with its settings.
> • Any model: OpenAI-compatible API servers, command-line programs and
>   Python plugins appear beside the built-in engines.
> • Right-click an audio file or document in File Explorer to transcribe
>   it or read it aloud.
>
> Engines and models download only when you choose them. No accounts, no
> ads, no tracking. Each model has its own license, shown on its engine
> card; some are for non-commercial use only.

**Category:** Productivity (Play and Microsoft Store). Secondary for
Microsoft: Music.

**Keywords / search terms** (Microsoft Store, up to 7): text to speech,
speech to text, transcription, voice cloning, TTS, Whisper, dictation.

**Content rating (IARC questionnaire):** utility app; no violence, sexual
content, gambling, drugs or profanity in the app itself; users don't
interact or share content with each other through Sonora; no purchases;
no location sharing. It can download models and connect to servers the
user chooses (unrestricted internet access: yes). Expected rating:
Everyone / PEGI 3.

**Data safety (Play) and Microsoft's privacy questions:**

- Data collected: **none**. Sonora sends nothing to its developer: no
  analytics, crash reports, accounts or ads.
- Data shared: **none**. Text or audio goes to a third party only when the
  user adds an API server and sends to it, which is a user-initiated
  transfer to a service the user chose.
- Microphone access starts when the user records or starts live Talk.
  Mobile Talk processes live audio locally without saving it.
- Data deletion: everything is local; uninstalling removes it.

**Export compliance:** Sonora uses only standard HTTPS through the OS and
Go's standard library (`ITSAppUsesNonExemptEncryption = false` is set for
macOS). Microsoft and Google: no export-controlled encryption.

## Screenshots

- **Microsoft Store:** `docs/screenshots/studio.png`, `engines.png`,
  `voices.png` and `library-light.png` show the right pages, but they are
  1280 × 820; the Store wants desktop screenshots of at least 1366 × 768.
  Recapture them at 1920 × 1080 (`giode run -mcp`, then its window tool's
  resize) with the same pages.
- **Google Play:** there are no phone screenshots yet. Capture at least
  four on a phone or emulator (Studio, Transcribe with a transcript,
  Engines with an on-device model installed, Library), plus a 1024 × 500
  feature graphic (the icon's S on the navy `#15163a`, as on the website).
  The 512 × 512 icon is `site/img/icon.png`.

## Before the first store upload

- `giode test -vet=all ./...` passes and `giode build msix` packs
  locally.
- An Android 16 device or emulator runs the APK from the release: install
  an on-device engine, generate, record, transcribe, leave a long job
  running in the background, and check the back gesture (see above).
- The Store MSIX installs on Windows (sideload it with
  `Add-AppxPackage -AllowUnsigned` from an admin PowerShell, Windows 11
  with developer mode), installs a Python engine and generates speech.
