# Native desktop speech verification

These results cover attempts to install and run every bundled desktop engine on GitHub-hosted Apple silicon Macs and Windows x64 machines. Each job used a temporary Sonora installation. Each duration links to a generation run. Some jobs contain multiple engines and a failure for one engine can mark the whole job red. The individual annotations and transcripts give the per-engine result. GitHub retains the generated audio artifacts for seven days.

The test text was “Hello, the blue train arrives at nine.” The independent Qwen3-ASR check recovered that sentence from the generated WAVs except where indicated. This checks intelligibility using a second model. It does not evaluate naturalness, speaker similarity, live microphone input, real-time latency, or physical GPU compatibility.

| Engine | macOS | Windows |
| --- | --- | --- |
| System voice | [2.39 s][mac1] | [3.26 s][win1] |
| Audio8 | [2.28 s][mac1] | [2.83 s][win2] |
| Chatterbox | [2.12 s][chat] | [2.04 s][chat] |
| Coqui | [Runaway audio][mac2] | [3.61 s][win1] |
| IndexTTS | [2.15 s][mac2] | [2.83 s][index] |
| Kitten TTS 2 | [3.46 s][mac2] | [3.46 s][win2] |
| Kitten TTS Lite | [3.29 s][mac1] | [3.29 s][win1] |
| Kokoro 82M | [2.70 s][kokoro] | [2.70 s][win1] |
| Piper | [2.39 s][mac1] | [2.25 s][win1] |
| Qwen3-TTS | [Invalid probabilities][mac2] | [4.48 s][win2] |
| Transformers (MMS English) | [3.60 s][mac2] | [4.82 s][vits] · review opening |
| Underdog Woof | [2.68 s][mac1] | [2.68 s][win1] |
| Hibiki | [5.36 s][mhib] | [5.04 s][whib] |
| Moshi | [Timed out][moshicpu] | [13.84 s][moshiwin] |
| PersonaPlex | [License gate][masr] | [License gate][win1] |
| Faster Whisper | [Recognized][masr] | [Recognized][win1] |
| Qwen3-ASR | [Recognized][masr2] | [Recognized][win2] |
| Transformers ASR | [Recognized][masr2] | [Recognized][win1] |

- Coqui used the public LJSpeech Tacotron2-DDC model. The default XTTS model requires separate license acceptance. IndexTTS cloned a synthetic reference voice from the operating system.
- The [Windows MMS transcript](https://github.com/xmhrnx/sonora/actions/runs/51332524905) began with “Hell of” instead of “Hello.” Recognition alone cannot establish whether the speaker or the recognizer made that error.
- Hibiki translated a French Piper recording of “Bonjour, comment allez-vous aujourd’hui ?” into “Hello, how are you today?” on [macOS](https://github.com/xmhrnx/sonora/actions/runs/51342636657) and [Windows](https://github.com/xmhrnx/sonora/actions/runs/51335798745).
- [Windows Moshi](https://github.com/xmhrnx/sonora/actions/runs/51353725412) answered “The capital of France is Paris” and began an unrelated sentence. The clean install and file generation took about 39 minutes on the Windows CPU runner. Mac CPU generation reached 38% before the initial 35-minute timeout. Neither result demonstrates real-time suitability.
- PersonaPlex could not download NVIDIA’s gated weights. The public runners did not have a licensed Hugging Face token.
- Mac virtual Metal produced a 116.67-second Coqui file with no recognized words, and Qwen3-TTS failed with invalid probabilities. Automatic device selection now prefers the CPU on virtual Macs. The CPU reruns were delayed by runner capacity.
- The three transcription engines received synthesized speech. All recognized the sentence, including “nine” or “9”. The Mac Qwen3 and Transformers recognition checks used the CPU after virtual Metal produced invalid results.
- The checks cover the named default engine settings, with the Coqui exception above. User-configured API servers, shell commands, additional model variants, and mobile-only backends were outside this test.

## Independent speech transcripts

Review the individual annotations on [Mac group 1](https://github.com/xmhrnx/sonora/actions/runs/51341890046), [Mac group 2](https://github.com/xmhrnx/sonora/actions/runs/51349765465), [Mac Kokoro](https://github.com/xmhrnx/sonora/actions/runs/51342646628), [Windows group 1](https://github.com/xmhrnx/sonora/actions/runs/51331870124), [Windows group 2](https://github.com/xmhrnx/sonora/actions/runs/51332533889), [Windows IndexTTS](https://github.com/xmhrnx/sonora/actions/runs/51333457028), and [both Chatterbox runs](https://github.com/xmhrnx/sonora/actions/runs/51334974425). The early review workflow could report success despite a transcript mismatch. Later runs require the complete normalized sentence and propagate failures.

[mac1]: https://github.com/xmhrnx/sonora/actions/runs/51338755777
[mac2]: https://github.com/xmhrnx/sonora/actions/runs/51338762169
[win1]: https://github.com/xmhrnx/sonora/actions/runs/51330338510
[win2]: https://github.com/xmhrnx/sonora/actions/runs/51331127146
[chat]: https://github.com/xmhrnx/sonora/actions/runs/51331443730
[index]: https://github.com/xmhrnx/sonora/actions/runs/51331621727
[kokoro]: https://github.com/xmhrnx/sonora/actions/runs/51342055430
[vits]: https://github.com/xmhrnx/sonora/actions/runs/51331986207
[mhib]: https://github.com/xmhrnx/sonora/actions/runs/51334966847
[whib]: https://github.com/xmhrnx/sonora/actions/runs/51334955864
[masr]: https://github.com/xmhrnx/sonora/actions/runs/51332170704
[masr2]: https://github.com/xmhrnx/sonora/actions/runs/51342777467
[moshiwin]: https://github.com/xmhrnx/sonora/actions/runs/51345253788
[moshicpu]: https://github.com/xmhrnx/sonora/actions/runs/51342785657
