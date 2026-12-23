"""NVIDIA PersonaPlex with NVIDIA's own pinned Moshi fork."""

import io
import math
import re
import tarfile

from sonora.duplex import Duplex

REPO = "nvidia/personaplex-7b-v1"


def _rotate_mps_keys(keys, shift, max_period):
    """Rotate each pinned key by the same offset using Metal's float32 math."""
    import torch

    width = keys.shape[-1]
    pairs = torch.arange(width // 2, device=keys.device, dtype=torch.float32)
    frequencies = torch.exp(pairs * (-2 * math.log(max_period) / width))
    angle = frequencies * shift.float()
    cosine, sine = angle.cos(), angle.sin()
    real, imag = keys.float().unflatten(-1, (-1, 2)).unbind(-1)
    rotated = torch.stack((real * cosine - imag * sine, real * sine + imag * cosine), dim=-1)
    return rotated.flatten(-2).to(keys.dtype)


class Engine(Duplex):
    def load(self, options):
        from huggingface_hub import hf_hub_download
        from huggingface_hub.utils import HfHubHTTPError
        from moshi.models import loaders

        self.memory_options = options
        try:
            self.voices = hf_hub_download(REPO, "voices.tgz")
            self.tokenizer = hf_hub_download(REPO, loaders.TEXT_TOKENIZER_NAME)
            self.codec = hf_hub_download(REPO, loaders.MIMI_NAME)
            self.weights = hf_hub_download(REPO, loaders.MOSHI_NAME)
        except HfHubHTTPError as exc:
            if exc.response is not None and exc.response.status_code in (401, 403):
                raise RuntimeError(
                    "Accept NVIDIA's license at https://huggingface.co/nvidia/personaplex-7b-v1 "
                    "and add a Hugging Face read token in Settings."
                ) from exc
            raise
        return {}

    def open_model(self):
        import sentencepiece
        from moshi.models import loaders, LMGen

        if self.device == "mps":
            # NVIDIA's pinned cache calls this helper with explicit .double()
            # casts, which PyTorch's missing-op fallback cannot handle. The
            # substitution is local to this PersonaPlex worker process.
            from moshi.modules import transformer

            from pp_cache import install

            transformer._rotate_rope_keys = _rotate_mps_keys
            install(transformer, _rotate_mps_keys)

        self.text = sentencepiece.SentencePieceProcessor(model_file=self.tokenizer)
        mimi = loaders.get_mimi(self.codec, self.device)
        from sonora.placement import load_model

        lm = load_model(lambda device: loaders.get_moshi_lm(self.weights, device=device),
                        self.device, self.memory_options, self.ctx.log).eval()
        generator = LMGen(
            lm, device=self.device, sample_rate=mimi.sample_rate, frame_rate=mimi.frame_rate,
            audio_silence_frame_cnt=int(0.5 * mimi.frame_rate),
            prefill_system_prompt=True, pin_system_prompt=True,
        )
        return mimi, generator

    def prepare(self, options):
        import torch

        voice = options.get("voice") or "NATF2"
        if not re.fullmatch(r"(NAT[FM][0-3]|VAR[FM][0-4])", voice):
            raise ValueError("Unknown PersonaPlex voice")
        self.ctx.log(f"Preparing PersonaPlex voice {voice} and role prompt…")
        # Read only the requested tensor file, without extracting archive paths.
        with tarfile.open(self.voices, "r:gz") as archive:
            member = archive.getmember(f"voices/{voice}.pt")
            if not member.isfile():
                raise ValueError("Invalid PersonaPlex voice")
            data = archive.extractfile(member).read()
        state = torch.load(io.BytesIO(data), weights_only=True, map_location=self.device)
        gen = self.generator
        gen.voice_prompt = voice + ".pt"
        gen.voice_prompt_audio = None
        gen.voice_prompt_embeddings = state["embeddings"]
        gen.voice_prompt_cache = state["cache"]
        role = (options.get("role") or "").strip()
        gen.text_prompt_tokens = self.text.encode(f"<system> {role} <system>") if role else None
        gen.step_system_prompts(self.mimi)
        self.mimi.reset_streaming()
