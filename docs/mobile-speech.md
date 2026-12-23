# Hands-free speech on phones

[Sonora’s mobile packs](../README.md#speech-to-speech-on-android-and-ios)
combine local speech recognition, optional text generation and speech
synthesis. The microphone and speaker run at the same time. Recognition
starts after a pause, so the assistant cannot reason about intonation,
overlapping speakers or unfinished sentences the way a native audio model can.

## Candidates for direct speech input and output

| Model | Mobile evidence | Integration limits |
| --- | --- | --- |
| Liquid AI LFM2.5-Audio-1.5B | The [Android demo](https://github.com/Liquid4All/LeapSDK-Examples/tree/main/Android/LeapAudioDemo) and [iOS demo](https://github.com/Liquid4All/LeapSDK-Examples/tree/main/iOS/LeapAudioDemo) demonstrate local audio input and streamed replies. | The Android example processes independent recordings. The examples target Android 12 and iOS 17 or newer. Sonora would need the audio encoder and decoder in addition to the language model. |
| [Kyutai Moshi Swift](https://github.com/kyutai-labs/moshi-swift) | The experimental Apple implementation uses MLX Swift and the Mimi codec for simultaneous speech input and output. | It is a promising iOS prototype. The Swift project supplies no equivalent Android runtime. |
| [OpenBMB MiniCPM-o 5.5](https://github.com/OpenBMB/MiniCPM-o) | The authors report full-duplex mobile inference using 7.58 GiB of memory with their expert scheduling optimizations. | That memory requirement excludes many phones. The [specialized runtime](https://github.com/OpenBMB/llama.cpp-omni) also differs from the text-only llama.cpp integration in Sonora. |

These are research candidates. None is included in the mobile downloads.
[NVIDIA PersonaPlex](https://github.com/NVIDIA/personaplex) remains a desktop
option. A phone integration needs device measurements for memory, sustained
audio processing, time to first audible reply and interruption delay. A
streamed reply to a finished recording alone does not demonstrate simultaneous
listening and speaking.
