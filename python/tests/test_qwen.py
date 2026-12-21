"""Check the desktop adapters without downloading weights or importing torch."""

import runpy
import sys
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import Mock, patch


class QwenAdapters(unittest.TestCase):
    def load(self, engine, options):
        self.audio = Mock()
        self.runtime = Mock()
        torch = SimpleNamespace(float32="float32", float16="float16")
        modules = {"torch": torch, "sonora": self.audio, "qwen_tts": self.runtime, "qwen_asr": self.runtime}
        path = Path(__file__).parents[1] / "engines" / engine / "adapter.py"
        with patch.dict(sys.modules, modules):
            adapter = runpy.run_path(str(path))["Engine"](SimpleNamespace(device=lambda: "cpu", log=Mock()))
            adapter.load(options)
        return adapter

    def test_synthesis(self):
        adapter = self.load("qwen3-tts", {})
        self.runtime.Qwen3TTSModel.from_pretrained.assert_called_once_with(
            "Qwen/Qwen3-TTS-12Hz-0.6B-CustomVoice", device_map="cpu", dtype="float32"
        )
        adapter.model.generate_custom_voice.return_value = (["samples"], 24000)
        adapter.synthesize({"text": "Hello", "voice": "Ono_Anna", "output": "test.wav"})
        adapter.model.generate_custom_voice.assert_called_once_with(
            text="Hello", speaker="Ono_Anna", language="Auto"
        )
        self.audio.save_wav.assert_called_once_with("test.wav", "samples", 24000)

    def test_transcription(self):
        adapter = self.load("qwen3-asr", {"model": "1.7B"})
        self.assertEqual(self.runtime.Qwen3ASRModel.from_pretrained.call_args.args[0], "Qwen/Qwen3-ASR-1.7B")
        self.audio.read_wav.return_value = ("samples", 16000)
        adapter.model.transcribe.return_value = [SimpleNamespace(language="German", text=" Hallo ")]
        result = adapter.transcribe({"audio": "test.wav"})
        adapter.model.transcribe.assert_called_once_with(audio=("samples", 16000), language=None)
        self.assertEqual(result, {"language": "German", "text": "Hallo", "segments": []})
