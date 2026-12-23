"""Audio8 TTS via the project's own inference script.

The repository (downloaded at install time into ctx.source_dir) ships
audio8_tts_infer.py, whose batch mode loads the model once for all
chunks of a request. Inputs over ~150 characters lose quality, so text
is split into sentences first and the pieces are joined afterwards.
"""

import json
import os
import re
import subprocess
import sys
import tempfile
from collections import deque
from pathlib import Path

from sonora import concat, read_wav, save_wav, split_text


MODEL = "Edge0/Audio8-TTS-Preview-0.6b"
OLD_MODEL = "Audio8/Audio8-TTS-Preview-0.6b"


def failure_reason(directory, tail, code):
    # The CLI catches per-item exceptions, then exits with a generic summary.
    # Prefer the original error, including when tqdm has scrolled it away.
    try:
        with (Path(directory) / "failures.jsonl").open(encoding="utf-8") as f:
            failure = json.loads(f.readline())
        if isinstance(failure, dict) and failure.get("error"):
            return f"{failure.get('error_type', 'Error')}: {failure['error']}".splitlines()[0]
    except (OSError, ValueError):
        pass
    for line in reversed(tail):
        if re.match(r"^[\w.]+(?:Error|Exception):", line):
            return line
    if code < 0:
        return f"worker terminated by signal {-code}"
    return tail[-1] if tail else f"worker exited with code {code}"


class Engine:
    def __init__(self, ctx):
        self.ctx = ctx
        self.model = None

    def load(self, options):
        self.model = (options.get("model") or "").strip() or MODEL
        if self.model == OLD_MODEL:
            self.model = MODEL
        script = os.path.join(self.ctx.source_dir, "audio8_tts_infer.py")
        if not os.path.exists(script):
            raise RuntimeError("Audio8 sources are missing; reinstall the engine")
        return {}

    def synthesize(self, req):
        chunks = split_text(req["text"], 150)
        if not chunks:
            raise ValueError("nothing to say")
        if req.get("reference") and not (req.get("reference_text") or "").strip():
            raise ValueError("Audio8 needs the transcript of the reference recording")
        opts = req.get("options") or {}
        with tempfile.TemporaryDirectory(prefix="audio8-") as work:
            return self._batch(req, chunks, opts, work)

    def _batch(self, req, chunks, opts, work):
        manifest = os.path.join(work, "prompts.jsonl")
        out_dir = os.path.join(work, "out")
        with open(manifest, "w", encoding="utf-8") as f:
            for i, chunk in enumerate(chunks):
                row = {"id": f"chunk_{i:04d}", "text": chunk}
                if req.get("reference"):
                    row["reference_audio"] = os.path.abspath(req["reference"])
                    row["reference_text"] = req["reference_text"].strip()
                f.write(json.dumps(row, ensure_ascii=False) + "\n")
        device = self.ctx.device()
        cmd = [
            sys.executable, "audio8_tts_infer.py",
            "--model", self.model,
            "--input-jsonl", manifest,
            "--batch-size", "1",
            "--temperature", str(float(opts.get("temperature") or 0.8)),
            "--top-p", str(float(opts.get("top_p") or 0.95)),
        ]
        seed = str(opts.get("seed") or "").strip()
        if seed.isdigit():
            cmd += ["--seed", seed]
        reason = self._run(cmd, device, out_dir)
        # The upstream script targets CPU and CUDA. Retry a Metal failure
        # in Automatic mode without reusing partially written audio.
        if (reason and device == "mps" and os.environ.get("SONORA_DEVICE") != "gpu"
                and re.search(r"\b(?:mps\w*|metal)\b", reason, re.I)):
            self.ctx.log(f"Audio8 failed on MPS ({reason}). Retrying on CPU…")
            device = "cpu"
            out_dir = os.path.join(work, "cpu")
            reason = self._run(cmd, device, out_dir)
        if reason:
            raise RuntimeError(f"Audio8 inference failed on {device}: {reason}")
        parts = []
        for i in range(len(chunks)):
            path = os.path.join(out_dir, f"chunk_{i:04d}.wav")
            if not os.path.exists(path):
                raise RuntimeError(f"Audio8 produced no audio for chunk {i + 1}; see the engine log")
            parts.append(read_wav(path))
        rate = parts[0][1]
        return save_wav(req["output"], concat([p[0] for p in parts], rate), rate)

    def _run(self, cmd, device, out_dir):
        with subprocess.Popen(
            [*cmd, "--device", device, "--output-dir", out_dir],
            cwd=self.ctx.source_dir, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
            text=True, encoding="utf-8", errors="replace",
        ) as proc:
            tail = deque(maxlen=30)
            for line in proc.stdout:
                line = line.rstrip()
                if line:
                    tail.append(line)
                    self.ctx.log(line)
        if proc.returncode:
            return failure_reason(out_dir, tail, proc.returncode)
        return None
