"""PersonaPlex prompt cache checks. No weights or audio device required."""

import os
import sys
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import Mock, patch

PYTHON = Path(__file__).parents[1]
sys.path.insert(0, str(PYTHON / "runtime"))

from sonora.loader import load_adapter


class PersonaPlexTests(unittest.TestCase):
    def open_engine(self, device, transformer):
        models = Mock()
        models.loaders.get_mimi.return_value = SimpleNamespace(sample_rate=24000, frame_rate=12.5)
        modules = {
            "sentencepiece": Mock(),
            "moshi.models": models,
            "moshi.modules": SimpleNamespace(transformer=transformer),
        }
        with patch.dict(sys.modules, modules), patch.dict(os.environ):
            adapter = PYTHON / "engines/personaplex/adapter.py"
            engine = load_adapter(str(adapter), SimpleNamespace(models_dir="models", log=Mock()))
            engine.tokenizer = engine.codec = engine.weights = "fixture"
            engine.memory_options = {"precision": "full", "ram_layers": "0"}
            engine.device = device
            engine.open_model()
        self.assertTrue(models.LMGen.call_args.kwargs["pin_system_prompt"])

    def test_only_mps_replaces_the_prompt_rotation(self):
        original = object()
        transformer = SimpleNamespace(_rotate_rope_keys=original, RingKVCache=object, PinnedRingKVCache=object, KVCacheResult=tuple)
        for device in ("cpu", "cuda"):
            self.open_engine(device, transformer)
            self.assertIs(transformer._rotate_rope_keys, original)
        self.open_engine("mps", transformer)
        self.assertIsNot(transformer._rotate_rope_keys, original)

    @patch.dict(os.environ, NO_TORCH_COMPILE="1")
    def test_pinned_keys_after_cache_wrap(self):
        try:
            import torch
            from moshi.modules import transformer
            from moshi.modules.transformer import PinnedRingKVCache
        except ImportError:
            self.skipTest("requires the PersonaPlex Python environment")

        keys = torch.arange(32).view(1, 2, 2, 8).half() / 32

        def run_cache():
            cache = transformer.PinnedRingKVCache(1, 2, 8, 5, 2, 10000, device=torch.device("cpu"), dtype=torch.float16)
            cache.complete(keys, keys)
            cache.pin(2)
            for _ in range(4):
                result = cache.complete(keys, keys)
            return result

        expected = run_cache()
        original = transformer._rotate_rope_keys
        with (
            patch.object(transformer, "_rotate_rope_keys", original),
            patch.object(transformer, "RingKVCache", transformer.RingKVCache),
            patch.object(transformer, "PinnedRingKVCache", PinnedRingKVCache),
            patch.object(torch.Tensor, "double", side_effect=AssertionError("MPS cannot use float64")),
        ):
            self.open_engine("mps", transformer)
            actual = run_cache()
            if torch.backends.mps.is_available():
                offset = expected.positions[:1]
                rotated = transformer._rotate_rope_keys(keys.to("mps"), offset.to("mps"), 10000)
                torch.testing.assert_close(rotated.cpu(), expected.keys[:, :, :2])
        torch.testing.assert_close(actual, expected)
