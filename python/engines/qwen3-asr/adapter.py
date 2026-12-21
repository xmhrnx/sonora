"""Qwen3-ASR with automatic language detection."""

from sonora import read_wav


class Engine:
    def __init__(self, ctx):
        self.ctx = ctx
        self.model = None

    def load(self, options):
        import torch
        from qwen_asr import Qwen3ASRModel

        size = options.get("model") or "0.6B"
        device = self.ctx.device()
        self.ctx.log(f"Loading Qwen3-ASR {size} on {device}…")
        self.model = Qwen3ASRModel.from_pretrained(
            f"Qwen/Qwen3-ASR-{size}",
            device_map=device,
            dtype=torch.float32 if device == "cpu" else torch.float16,
            max_inference_batch_size=1,
            max_new_tokens=512,
        )
        return {}

    def transcribe(self, req):
        results = self.model.transcribe(audio=read_wav(req["audio"]), language=None)
        if not results:
            raise RuntimeError("Qwen3-ASR returned no result")
        result = results[0]
        return {"text": result.text.strip(), "language": result.language, "segments": []}
