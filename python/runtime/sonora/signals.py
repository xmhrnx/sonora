"""Monitor the live device independently of model speed."""

import math
from collections import deque
from contextlib import contextmanager
from threading import Event, Thread


def peak(block):
    samples = memoryview(block).cast("f")
    return max(abs(min(samples)), abs(max(samples))) if samples else 0.0


def meter(value):
    # Scale -72..0 dBFS into the visible range of the two level meters.
    return min(1.0, max(0.0, 1 + 20 * math.log10(max(value, 1e-6)) / 72))


def db(value):
    return f"{20 * math.log10(value):.0f} dBFS" if value > 0 else "silent"


class Signals:
    def __init__(self):
        # Keep only peaks. A blocked UI must never stall the audio callback.
        self.peaks = deque(maxlen=128)
        self.frames = deque(maxlen=256)
        self.ticks = 0
        self.heard = False
        self.input_peak = self.playback_peak = 0.0
        self.quiet = 0
        self.warned = False

    def report(self, ctx):
        count = len(self.peaks)
        mic = speaker = 0.0
        for _ in range(count):
            incoming, outgoing = self.peaks.popleft()
            mic, speaker = max(mic, incoming), max(speaker, outgoing)
        ctx.levels(meter(mic), meter(speaker))
        self.input_peak = max(self.input_peak, mic)
        self.playback_peak = max(self.playback_peak, speaker)
        self.ticks += 1
        # After the first signal, pauses are expected. Many headsets mute
        # themselves completely between turns.
        self.heard |= mic >= 1e-5
        self.quiet = 0 if self.heard else self.quiet + 1
        if self.quiet >= 15 and not self.warned:
            ctx.log("No microphone signal. Check mute, input device and microphone permissions.")
            self.warned = True
        elif self.warned and not self.quiet:
            ctx.log("Microphone signal restored")
            self.warned = False

        if self.ticks >= 20:
            frames = len(self.frames)
            model_in = model_out = 0.0
            for _ in range(frames):
                incoming, outgoing = self.frames.popleft()
                model_in, model_out = max(model_in, incoming), max(model_out, outgoing)
            if not self.warned:
                ctx.log(f"Mic {db(self.input_peak)} · Model in {db(model_in)} · Out {db(model_out)}"
                        f" · Playback {db(self.playback_peak)} · {frames} model frames in 4 s")
            self.ticks = 0
            self.input_peak = self.playback_peak = 0.0

    @contextmanager
    def monitor(self, ctx):
        stop = Event()

        def run():
            while not stop.wait(0.2):
                self.report(ctx)

        thread = Thread(target=run, daemon=True)
        thread.start()
        try:
            yield
        finally:
            stop.set()
            thread.join()
