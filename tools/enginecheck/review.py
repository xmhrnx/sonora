"""Transcribe generated speech with an independent, local recognizer."""

import math
from pathlib import Path
import re
import sys

import sherpa_onnx
import soundfile as sf
from scipy.signal import resample_poly


def review(model, evidence):
    recognizer = sherpa_onnx.OfflineRecognizer.from_qwen3_asr(
        str(model / "conv_frontend.onnx"),
        str(model / "encoder.int8.onnx"),
        str(model / "decoder.int8.onnx"),
        str(model / "tokenizer"),
        num_threads=3,
        max_new_tokens=64,
    )
    wavs = sorted(evidence.rglob("*.wav"))
    if not wavs:
        raise SystemExit("No speech artifacts to review")
    failures = []
    for path in wavs:
        audio, rate = sf.read(path, dtype="float32")
        divisor = math.gcd(rate, 16000)
        stream = recognizer.create_stream()
        stream.accept_waveform(16000, resample_poly(audio, 16000 // divisor, rate // divisor))
        recognizer.decode_stream(stream)
        text = stream.result.text.strip()
        words = set(re.findall(r"\w+", text.lower().replace("9", "nine")))
        if path.stem in ("moshi", "personaplex", "hibiki"):
            # A transcript is evidence for human review, not a semantic correctness test.
            ok = bool(words)
        else:
            ok = {"blue", "train", "arrives", "nine"} <= words
        if not ok:
            failures.append(str(path))
        print(f"{'PASS' if ok else 'CHECK'} {path.parent.name.split('-')[0]} {path.stem}: {text}", flush=True)
    if failures:
        raise SystemExit("Review required for " + ", ".join(failures))


if __name__ == "__main__":
    review(Path(sys.argv[1]), Path(sys.argv[2]))
