"""Run a streaming Mimi model on a local audio device or a Sonora WAV."""

import os
from time import perf_counter

from .live import live


class Duplex:
    def __init__(self, ctx):
        self.ctx = ctx
        # Set before importing the hub. Removing the engine removes its weights.
        os.environ["HF_HUB_CACHE"] = ctx.models_dir
        self.memory_options = {}
        self.mimi = None
        self.frame_time = None

    def conversation(self, req):
        import torch

        with torch.inference_mode():
            if self.mimi is None:
                self.device = self.ctx.device()
                self.device_name = self.device.upper()
                if self.device == "cuda":
                    self.device_name = f"CUDA · {torch.cuda.get_device_name()}"
                self.ctx.log(f"Loading model on {self.device_name}…")
                self.mimi, self.generator = self.open_model()
                self.mimi.streaming_forever(1)
                self.generator.streaming_forever(1)
                if getattr(self.generator.lm_model, "_sonora_offload", False):
                    from .placement import configure_stream

                    configure_stream(self.generator)
                self.rate = self.mimi.sample_rate
                self.frame = int(self.rate / self.mimi.frame_rate)
            if req.get("live") and self.frame_time is None:
                self.ctx.log(f"Warming up on {self.device_name}…")
                self.frame_time = self.warmup()
            self.mimi.reset_streaming()
            self.generator.reset_streaming()
            self.input_ended = self.finished = False
            self.prepare(req["options"])
            if req.get("live"):
                live(self.rate, self.frame, self.step, self.ctx.log, req.get("microphone"),
                     self.device_name, self.frame_time)
            else:
                self.respond(req["audio"], req["output"])

    def warmup(self):
        """Capture GPU graphs and initialize the codec before opening the mic."""
        import torch

        self.mimi.reset_streaming()
        self.generator.reset_streaming()
        chunk = torch.zeros(1, 1, self.frame, device=self.device)
        for i in range(6):
            if i == 4:
                start = perf_counter()
            tokens = self.generator.step(self.mimi.encode(chunk))
            if tokens is not None:
                self.mimi.decode(tokens[:, 1:1 + self.mimi.num_codebooks]).cpu()
        return (perf_counter() - start) / 2

    def prepare(self, options):
        """Optional conditioning before the microphone opens."""

    def step(self, pcm):
        import torch

        chunk = torch.from_numpy(pcm).view(1, 1, -1).to(self.device)
        codes = self.mimi.encode(chunk)
        tokens = self.generate(codes)
        if tokens is not None:
            # PersonaPlex also predicts the other speaker. Decode only
            # the first audio stream, after the text token.
            speech = tokens[:, 1:1 + self.mimi.num_codebooks]
            return self.mimi.decode(speech).detach().float().cpu().numpy().reshape(-1)

    def generate(self, codes):
        return self.generator.step(codes)

    def respond(self, source, destination):
        import soundfile as sf

        # These models only speak while receiving frames. Leave room for
        # the response after the user stops, even for very short recordings.
        with sf.SoundFile(source) as src, sf.SoundFile(destination, "w", self.rate, 1, "PCM_16") as dst:
            if not len(src) or src.channels != 1 or src.samplerate != self.rate:
                raise ValueError("Expected a nonempty mono recording at the model sample rate")
            frames = (len(src) + self.frame - 1) // self.frame
            total = frames + round(10 * self.rate / self.frame)
            for i in range(total):
                self.input_ended = i >= frames
                pcm = src.read(self.frame, dtype="float32", fill_value=0)
                output = self.step(pcm)
                if output is not None:
                    dst.write(output)
                if self.finished:
                    break
                if i % 12 == 0:
                    self.ctx.progress(i / total, "Generating…")
            if dst.tell() == 0:
                raise RuntimeError("The model produced no audio")
