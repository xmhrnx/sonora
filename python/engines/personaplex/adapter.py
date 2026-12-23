"""NVIDIA PersonaPlex with NVIDIA's own pinned Moshi fork."""

import io
import re
import tarfile

from sonora.duplex import Duplex

REPO = "nvidia/personaplex-7b-v1"


class Engine(Duplex):
    def load(self, options):
        from huggingface_hub import hf_hub_download
        from huggingface_hub.utils import HfHubHTTPError
        from moshi.models import loaders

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

        self.text = sentencepiece.SentencePieceProcessor(model_file=self.tokenizer)
        mimi = loaders.get_mimi(self.codec, self.device)
        lm = loaders.get_moshi_lm(self.weights, device=self.device).eval()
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
