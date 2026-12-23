"""Desktop TTS compatibility checks without model downloads."""

import json
import os
import sys
import tempfile
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import Mock, patch

PYTHON = Path(__file__).parents[1]
sys.path.insert(0, str(PYTHON / "runtime"))
from sonora.loader import load_adapter


def engine(name, ctx):
    folder = PYTHON / "engines" / name
    manifest = json.loads((folder / "engine.json").read_text(encoding="utf-8"))
    return load_adapter(str(folder / "adapter.py"), ctx), manifest


class KokoroTests(unittest.TestCase):
    def test_existing_install_with_removed_jit_api(self):
        adapter, manifest = engine("kokoro", Mock())
        self.assertIn("torch<2.16", manifest["install"][0])
        with patch.dict(sys.modules, torch=SimpleNamespace(jit=SimpleNamespace())):
            with self.assertRaisesRegex(RuntimeError, "Reinstall Kokoro"):
                adapter.load({})


class Audio8Tests(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.script = Path(folder.name) / "audio8_tts_infer.py"
        self.script.touch()
        self.ctx = SimpleNamespace(source_dir=folder.name, log=Mock(), device=lambda: "mps")
        self.adapter, manifest = engine("audio8", self.ctx)
        self.option = next(o for o in manifest["options"] if o["id"] == "model")
        self.adapter.load({})
        self.req = {"text": "Test", "output": str(Path(folder.name) / "result.wav")}

    def test_model_setting_reaches_load(self):
        self.assertEqual(self.option["scope"], "load")
        self.assertEqual(self.adapter.model, self.option["default"])
        self.adapter.load({"model": "Audio8/Audio8-TTS-Preview-0.6b"})
        self.assertEqual(self.adapter.model, "Edge0/Audio8-TTS-Preview-0.6b")
        self.adapter.load({"model": self.ctx.source_dir})
        self.assertEqual(self.adapter.model, self.ctx.source_dir)

    def test_batch_failure_and_metal_retry(self):
        self.script.write_text("""
import json, sys
from pathlib import Path
out = Path(sys.argv[sys.argv.index('--output-dir') + 1])
device = sys.argv[sys.argv.index('--device') + 1]
out.mkdir()
if device == 'cpu':
    sys.exit('ValueError: CPU retry reached')
failure = dict(error_type='NotImplementedError', error='MPS unsupported operation')
(out / 'failures.jsonl').write_text(json.dumps(failure))
sys.exit('RuntimeError: inference failed for 1 sample(s)')
""", encoding="utf-8")
        with patch.dict(os.environ, SONORA_DEVICE="gpu"):
            with self.assertRaisesRegex(RuntimeError, "^Audio8 inference failed on mps: NotImplementedError: MPS"):
                self.adapter.synthesize(self.req)
        with patch.dict(os.environ, SONORA_DEVICE="auto"):
            with self.assertRaisesRegex(RuntimeError, "^Audio8 inference failed on cpu: ValueError: CPU retry reached"):
                self.adapter.synthesize(self.req)

    def test_non_device_error_preserved_without_retry(self):
        self.script.write_text("import sys\nsys.exit('OSError: missing checkpoint\\nSee documentation')", encoding="utf-8")
        with patch.dict(os.environ, SONORA_DEVICE="auto"):
            with self.assertRaisesRegex(RuntimeError, "^Audio8 inference failed on mps: OSError: missing checkpoint"):
                self.adapter.synthesize(self.req)

    def test_empty_stderr_reports_exit_status(self):
        self.script.write_text("raise SystemExit(3)", encoding="utf-8")
        with self.assertRaisesRegex(RuntimeError, "worker exited with code 3"):
            self.adapter.synthesize(self.req)
