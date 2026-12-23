"""Run a streaming Mimi model on a local audio device or a Sonora WAV."""

import os
from queue import Empty, Full, Queue


class Duplex:
    def __init__(self, ctx):
        self.ctx = ctx
        # Set before importing the hub. Removing the engine removes its weights.
        os.environ["HF_HUB_CACHE"] = ctx.models_dir
        self.mimi = None

    def conversation(self, req):
        import torch

        with torch.inference_mode():
            if self.mimi is None:
                self.ctx.log("Loading model…")
                self.device = self.ctx.device()
                self.mimi, self.generator = self.open_model()
                self.mimi.streaming_forever(1)
                self.generator.streaming_forever(1)
                self.rate = self.mimi.sample_rate
                self.frame = int(self.rate / self.mimi.frame_rate)
            self.mimi.reset_streaming()
            self.generator.reset_streaming()
            self.input_ended = self.finished = False
            self.prepare(req["options"])
            if req.get("live"):
                live(self.rate, self.frame, self.step, self.ctx.log, req.get("microphone"))
            else:
                self.respond(req["audio"], req["output"])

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


def exchange(inputs, outputs):
    """Audio callback. Never wait on inference or allow unbounded latency."""
    pending = bytearray()
    samples = yield b""
    while True:
        data = samples.tobytes()
        try:
            inputs.put_nowait(data)
        except Full:
            pass
        while len(pending) < len(data):
            try:
                pending.extend(outputs.get_nowait())
            except Empty:
                break
        block = bytes(pending[:len(data)]).ljust(len(data), b"\0")
        del pending[:len(data)]
        samples = yield block


def capture_id(devices, name):
    # Windows recording names can be truncated by WinMM. Accept a unique
    # prefix, but do not silently open another mic if the chosen one is gone.
    exact = [d for d in devices if d["name"] == name]
    matches = exact or [d for d in devices if d["name"].startswith(name)]
    if len(matches) != 1:
        raise RuntimeError("Select an available microphone in Settings.")
    return matches[0]["id"]


def live(rate, frame, step, log, microphone):
    import miniaudio
    import numpy as np

    selected = capture_id(miniaudio.Devices().get_captures(), microphone) if microphone else None
    inputs, outputs = Queue(8), Queue(4)
    callback = exchange(inputs, outputs)
    next(callback)
    with miniaudio.DuplexStream(
        sample_rate=rate, capture_device_id=selected, capture_channels=1, playback_channels=1,
        capture_format=miniaudio.SampleFormat.FLOAT32, playback_format=miniaudio.SampleFormat.FLOAT32,
        buffersize_msec=80, callback_periods=2, app_name="Sonora",
    ) as stream:
        if stream.backend.lower() == "null":
            raise RuntimeError("No microphone or playback device available")
        stream.start(callback)
        log("Microphone on")
        pending = bytearray()
        while stream.running:
            try:
                pending.extend(inputs.get(timeout=2))
            except Empty as exc:
                raise RuntimeError("No microphone input. Check the default audio device and permissions.") from exc
            while len(pending) >= frame * 4:
                pcm = np.frombuffer(pending[:frame * 4], dtype=np.float32)
                del pending[:frame * 4]
                output = step(pcm)
                if output is not None:
                    try:
                        outputs.put_nowait(output.tobytes())
                    except Full:
                        pass
        raise RuntimeError("Audio device disconnected")
