"""Qwen3-TTS CustomVoice, using Qwen's Transformers runtime."""

from sonora import save_wav


class Engine:
    def __init__(self, ctx):
        self.ctx = ctx
        self.model = None

    def load(self, options):
        import torch
        from qwen_tts import Qwen3TTSModel

        size = options.get("model") or "0.6B"
        device = self.ctx.device()
        self.ctx.log(f"Loading Qwen3-TTS {size} on {device}…")
        self.model = Qwen3TTSModel.from_pretrained(
            f"Qwen/Qwen3-TTS-12Hz-{size}-CustomVoice",
            device_map=device,
            dtype=torch.float32 if device == "cpu" else torch.float16,
        )
        return {}

    def synthesize(self, req):
        waves, rate = self.model.generate_custom_voice(
            text=req["text"], speaker=req.get("voice") or "Ryan", language="Auto"
        )
        if not waves:
            raise RuntimeError("Qwen3-TTS returned no audio")
        return save_wav(req["output"], waves[0], rate)
