"""Bounded microphone capture and continuous playback for desktop Talk."""

import math
from queue import Empty, Full, Queue
from time import perf_counter


class Audio:
    """Only the device callback accesses the partial input and output blocks."""

    def __init__(self, rate, frame):
        self.frame_bytes = frame * 4
        self.period = frame / rate
        self.inputs = Queue(maxsize=math.ceil(6 / self.period))
        self.outputs = Queue(maxsize=12)
        self.capture = bytearray()
        self.pending = bytearray()
        self.playing = False
        self.buffered = False
        self.target = 2
        self.underruns = self.overruns = 0

    def exchange(self):
        samples = yield b""
        while True:
            data = samples.tobytes()
            self.capture.extend(data)
            while len(self.capture) >= self.frame_bytes:
                block = self.capture[:self.frame_bytes]
                del self.capture[:self.frame_bytes]
                try:
                    self.inputs.put_nowait(block)
                except Full:
                    # Keep the current microphone position on prolonged overload.
                    try:
                        self.inputs.get_nowait()
                        self.overruns += 1
                    except Empty:
                        pass
                    self.inputs.put_nowait(block)
            samples = yield self.render(len(data))

    def render(self, size):
        # Keep a small reserve for scheduling jitter. After a stall rebuild
        # the reserve instead of playing each late 80 ms fragment on arrival.
        needed = size if self.playing else max(size, self.target * self.frame_bytes)
        while len(self.pending) < needed:
            try:
                packet, self.buffered = self.outputs.get_nowait()
                self.pending.extend(packet)
                if self.buffered:
                    break
            except Empty:
                break
        if not self.playing and not self.buffered and len(self.pending) < needed:
            return bytes(size)
        self.playing = True
        if len(self.pending) < size:
            if not self.buffered:
                self.underruns += 1
                self.target = min(5, self.target + 1)
            self.buffered = False
            self.playing = False
        block = bytes(self.pending[:size]).ljust(size, b"\0")
        del self.pending[:size]
        return block


class Phrases:
    """On slower machines play whole phrases at their original sample rate."""

    def __init__(self, period):
        self.limit = math.ceil(6 / period)
        self.pause = math.ceil(0.20 / period)
        self.blocks = []
        self.quiet = 0
        self.previous = None

    def push(self, block, quiet):
        if not self.blocks and quiet:
            # Preserve a frame of pre-roll for soft consonants.
            self.previous = block
            return None
        if not self.blocks and self.previous is not None:
            self.blocks.append(self.previous)
            self.previous = None
        self.blocks.append(block)
        self.quiet = self.quiet + 1 if quiet else 0
        if len(self.blocks) < self.limit and self.quiet < self.pause:
            return None
        result = b"".join(self.blocks)
        self.blocks.clear()
        self.quiet = 0
        return result


def process(audio, stream, step, log, device, initial):
    import numpy as np

    period = audio.period
    phrase = Phrases(period)
    slow = initial > period * 1.12
    elapsed = count = 0
    last = None
    while stream.running:
        try:
            data = audio.inputs.get(timeout=2)
        except Empty as exc:
            raise RuntimeError("No microphone input. Check the default audio device and permissions.") from exc
        pcm = np.frombuffer(data, dtype=np.float32)
        # Collapse idle input when behind. Never skip a voiced frame to
        # catch up with the wall clock.
        if audio.inputs.qsize() > (1 if slow else 6) and np.mean(pcm * pcm) < 1e-6:
            continue
        start = perf_counter()
        output = step(pcm)
        elapsed += perf_counter() - start
        count += 1
        if count >= 8:
            average = elapsed / count
            # Even a small sustained deficit eventually exhausts the reserve.
            if average > period * 1.12 or (audio.underruns and average > period):
                slow = True
            elif average < period * 0.92 and not phrase.blocks:
                slow = False
            status = (slow, audio.underruns, audio.overruns)
            if status != last:
                mode = "Buffered speech" if slow else "Live"
                log(f"{mode} · {device} · {average * 1000:.0f} ms per {period * 1000:.0f} ms frame"
                    f" · {audio.underruns} playback gaps · {audio.overruns} input drops")
                last = status
            elapsed = count = 0
        if output is None:
            continue
        block = output.tobytes()
        if slow:
            block = phrase.push(block, np.mean(output * output) < 1e-5)
            if block is None:
                continue
        # Backpressure is confined to inference. The callback never waits.
        try:
            audio.outputs.put((block, slow), timeout=2)
        except Full as exc:
            raise RuntimeError("Playback stopped consuming audio. Check the output device.") from exc
    raise RuntimeError("Audio device disconnected")


def live(rate, frame, step, log, microphone, device, initial):
    import miniaudio

    selected = capture_id(miniaudio.Devices().get_captures(), microphone) if microphone else None
    audio = Audio(rate, frame)
    callback = audio.exchange()
    next(callback)
    with miniaudio.DuplexStream(
        sample_rate=rate, capture_device_id=selected, capture_channels=1, playback_channels=1,
        capture_format=miniaudio.SampleFormat.FLOAT32, playback_format=miniaudio.SampleFormat.FLOAT32,
        buffersize_msec=80, callback_periods=2, app_name="Sonora",
    ) as stream:
        if stream.backend.lower() == "null":
            raise RuntimeError("No microphone or playback device available")
        stream.start(callback)
        log(f"Microphone on · {device}")
        process(audio, stream, step, log, device, initial)


def capture_id(devices, name):
    # Windows recording names can be truncated by WinMM. Accept a unique
    # prefix, but do not silently open another mic if the chosen one is gone.
    exact = [d for d in devices if d["name"] == name]
    matches = exact or [d for d in devices if d["name"].startswith(name)]
    if len(matches) != 1:
        raise RuntimeError("Select an available microphone in Settings.")
    return matches[0]["id"]
