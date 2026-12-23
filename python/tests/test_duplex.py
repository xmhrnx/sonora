"""No model downloads or real recording devices needed."""

import array
import json
import sys
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

PYTHON = Path(__file__).parents[1]
sys.path.insert(0, str(PYTHON / "runtime"))

from sonora.live import Audio, Phrases, capture_id, process
from sonora.loader import load_adapter


class DuplexTests(unittest.TestCase):
    def test_device_callback_never_waits_for_inference(self):
        audio = Audio(100, 8)
        callback = audio.exchange()
        next(callback)
        samples = array.array("f", [0.5] * 4)
        self.assertEqual(callback.send(samples), bytes(16))
        self.assertEqual(callback.send(samples), bytes(16))
        self.assertEqual(audio.inputs.get_nowait(), samples.tobytes() * 2)
        for _ in range(200):
            callback.send(samples)
        self.assertTrue(audio.inputs.full())
        self.assertEqual(audio.overruns, 25)

    def test_jitter_and_recovery(self):
        audio = Audio(100, 8)
        frame = b"x" * audio.frame_bytes
        # 40 ms callbacks. Vary delivery between 40 and 120 ms.
        received = []
        for tick in range(42):
            if tick % 4 in (0, 1) and tick < 40:
                audio.outputs.put_nowait((frame, False))
            received.append(audio.render(16))
        self.assertEqual(received[0], bytes(16))
        self.assertEqual(b"".join(received[1:41]), frame * 20)
        self.assertEqual(audio.underruns, 1)
        for _ in range(2):
            audio.outputs.put_nowait((frame, False))
            self.assertEqual(audio.render(16), bytes(16))
        audio.outputs.put_nowait((frame, False))
        self.assertEqual(audio.render(16), frame[:16])

    def test_slow_inference_plays_unbroken_speech(self):
        audio = Audio(100, 8)
        phrases = Phrases(audio.period)
        frame = b"x" * audio.frame_bytes
        heard = bytearray()
        # Model produces 80 ms of audio every 240 ms.
        for block in [frame] * 15 + [bytes(32)] * 3:
            packet = phrases.push(block, not any(block))
            if packet:
                audio.outputs.put_nowait((packet, True))
            for _ in range(6):
                heard.extend(audio.render(16))
        for _ in range(40):
            heard.extend(audio.render(16))
        self.assertEqual(heard.strip(b"\0"), frame * 15)
        self.assertEqual(audio.underruns, 0)

    def test_sustained_delay_switches_to_phrases_after_a_gap(self):
        try:
            import numpy as np
        except ImportError:
            self.skipTest("requires numpy")
        audio = Audio(100, 8)
        audio.underruns = 1
        stream = SimpleNamespace(running=True)
        voice = np.full(8, 0.25, dtype=np.float32)
        silence = np.zeros_like(voice)
        for _ in range(13):
            audio.inputs.put_nowait(voice.tobytes())
        replies = [voice] * 10 + [silence] * 3

        def step(pcm):
            block = replies.pop(0)
            stream.running = bool(replies)
            return block

        # Generation takes 85 ms per 80 ms of speech after a fast warmup.
        logs = []
        times = [i * 0.085 for i in range(26)]
        with patch("sonora.live.perf_counter", side_effect=times):
            with self.assertRaisesRegex(RuntimeError, "disconnected"):
                process(audio, stream, step, logs.append, "test", 0.04)
        self.assertIn("Buffered speech", logs[0])
        for _ in range(7):
            self.assertEqual(audio.outputs.get_nowait(), (voice.tobytes(), False))
        self.assertEqual(audio.outputs.get_nowait(), (voice.tobytes() * 3 + silence.tobytes() * 3, True))
        self.assertTrue(audio.outputs.empty())

    def test_microphone_selection(self):
        devices = [{"name": "USB mic 1", "id": 1}, {"name": "USB mic 2", "id": 2}]
        self.assertEqual(capture_id(devices, "USB mic 2"), 2)
        for name in ("USB", "missing"):
            with self.assertRaises(RuntimeError):
                capture_id(devices, name)

    def test_checkpoint_choices(self):
        loaders = SimpleNamespace(CheckpointInfo=SimpleNamespace(from_hf_repo=lambda repo: repo))
        with patch.dict(sys.modules, {"moshi.models.loaders": loaders}), patch.dict("os.environ"):
            for name in ("moshi", "hibiki"):
                folder = PYTHON / "engines" / name
                adapter = load_adapter(str(folder / "adapter.py"), SimpleNamespace(models_dir="models"))
                manifest = json.loads((folder / "engine.json").read_text(encoding="utf-8"))
                for choice in manifest["options"][0]["choices"]:
                    model = choice["value"]
                    adapter.load({"model": model})
                    self.assertEqual(adapter.checkpoint, f"kyutai/{model}-pytorch-bf16")
                    self.assertIsNone(adapter.mimi)
                with self.assertRaises(ValueError):
                    adapter.load({"model": "unknown"})

    def test_hibiki_recording_ends_once_and_waits_for_translation(self):
        calls = []
        codes = SimpleNamespace(shape=(1, 8, 1), new_full=lambda shape, value: value)

        class Tokens:
            def __getitem__(self, index):
                return SimpleNamespace(item=lambda: 2 if len(calls) == 4 else 0)

        def step(value):
            calls.append(value)
            return Tokens()

        with patch.dict("os.environ"):
            engine = load_adapter(str(PYTHON / "engines/hibiki/adapter.py"), SimpleNamespace(models_dir="models"))
            engine.checkpoint = SimpleNamespace(get_text_tokenizer=lambda: SimpleNamespace(eos_id=lambda: 2))
            engine.mimi = SimpleNamespace(cardinality=2048)
            engine.generator = SimpleNamespace(step=step)
            engine.prepare({})
            engine.input_ended = False
            engine.generate(codes)
            engine.input_ended = True
            engine.generate(codes)
            self.assertFalse(engine.finished)
            engine.generate(codes)
            self.assertTrue(engine.finished)
            self.assertEqual(calls, [codes, codes, 2048, codes])
