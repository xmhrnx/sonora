"""Kyutai's conversational and simultaneous translation checkpoints."""

from .duplex import Duplex


class Kyutai(Duplex):
    def load(self, options):
        from moshi.models.loaders import CheckpointInfo

        model = options.get("model") or self.models[0]
        if model not in self.models:
            raise ValueError("Unknown Kyutai model")
        self.checkpoint = CheckpointInfo.from_hf_repo(f"kyutai/{model}-pytorch-bf16")
        return {}

    def open_model(self):
        from moshi.models import LMGen
        from moshi.run_inference import get_condition_tensors

        info = self.checkpoint
        mimi = info.get_mimi(device=self.device)
        lm = info.get_moshi(device=self.device).eval()
        conditions = get_condition_tensors(info.model_type, lm, batch_size=1, cfg_coef=1.0)
        return mimi, LMGen(lm, condition_tensors=conditions, **info.lm_gen_config)

    def prepare(self, options):
        self.first_frame = True

    def generate(self, codes):
        # Kyutai replaces the first slice with start tokens. Prime the
        # generator once so the first speech frame is retained.
        if self.first_frame:
            self.generator.step(codes)
            self.first_frame = False
        return self.generator.step(codes)
