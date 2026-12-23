"""Kokoro-82M (https://github.com/hexgrad/kokoro)."""

import os
from pathlib import Path
import sys
import tempfile

from sonora import concat, save_wav

REPO = "hexgrad/Kokoro-82M"


class Engine:
    def __init__(self, ctx):
        self.ctx = ctx
        self.pipelines = {}
        self.model = None
        self._espeak_dir = None

    def _prepare_espeak(self):
        # The macOS wheel can fall back to its build machine's path when
        # the resolved venv path exceeds the native data path buffer.
        import espeakng_loader

        data = Path(espeakng_loader.get_data_path())
        if not (data / "phontab").is_file():
            raise RuntimeError("Kokoro is missing eSpeak pronunciation data. Reinstall the engine.")
        self._espeak_dir = tempfile.TemporaryDirectory(prefix="espeak-")
        short = Path(self._espeak_dir.name) / "espeak-ng-data"
        short.symlink_to(data, target_is_directory=True)
        os.environ["ESPEAK_DATA_PATH"] = self._espeak_dir.name

    def load(self, options):
        self._pipeline("a")  # load the model now so the first request is quick
        return {}

    def _pipeline(self, lang):
        if lang not in self.pipelines:
            import torch

            # Misaki loads spaCy's curated-transformers plugin, which decorates
            # its output class with torch.jit.script (removed in PyTorch 2.16).
            if not hasattr(torch.jit, "script"):
                raise RuntimeError(
                    "Reinstall Kokoro 82M from Engines to replace the incompatible PyTorch build."
                )
            if sys.platform == "darwin" and self._espeak_dir is None:
                self._prepare_espeak()
            from kokoro import KModel, KPipeline

            if self.model is None:
                self.ctx.log("Loading Kokoro (the first run downloads the model)…")
                self.model = KModel(repo_id=REPO).to(self.ctx.device()).eval()
            try:
                self.pipelines[lang] = KPipeline(lang_code=lang, repo_id=REPO, model=self.model)
            except ImportError as exc:
                if lang not in ("j", "z"):
                    raise
                raise RuntimeError(
                    "Reinstall Kokoro 82M to add Japanese and Mandarin pronunciation support."
                ) from exc
        return self.pipelines[lang]

    def synthesize(self, req):
        voice = req.get("voice") or "af_heart"
        pipeline = self._pipeline(voice[0])
        results = pipeline(req["text"], voice=voice, speed=float(req.get("speed") or 1.0))
        chunks = [audio for _, _, audio in results if audio is not None]
        if not chunks:
            raise RuntimeError("Kokoro returned no audio")
        return save_wav(req["output"], concat(chunks, 24000, gap=0.05), 24000)
