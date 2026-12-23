"""No model downloads or real recording devices needed."""

import array
import json
import sys
import unittest
from pathlib import Path
from queue import Queue
from types import SimpleNamespace
from unittest.mock import patch

PYTHON = Path(__file__).parents[1]
sys.path.insert(0, str(PYTHON / "runtime"))

from sonora.duplex import capture_id, exchange
from sonora.loader import load_adapter


class DuplexTests(unittest.TestCase):
    def test_device_callback_never_waits_for_inference(self):
        incoming, outgoing = Queue(1), Queue(2)
        audio = exchange(incoming, outgoing)
        next(audio)
        samples = array.array("f", [0.5] * 4)
        self.assertEqual(audio.send(samples), bytes(16))
        self.assertEqual(incoming.get_nowait(), samples.tobytes())
        outgoing.put_nowait(samples.tobytes() * 2)
        self.assertEqual(audio.send(samples), samples.tobytes())
        self.assertEqual(audio.send(samples), samples.tobytes())
        self.assertEqual(audio.send(samples), bytes(16))
        self.assertEqual(incoming.qsize(), 1)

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
