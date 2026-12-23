"""Run in either the Moshi or PersonaPlex environment without downloading a checkpoint."""

import os
import sys
import unittest
from pathlib import Path
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).parents[1] / "runtime"))
from sonora.placement import auto_layers, configure_stream, load_model, place
from sonora.weights import PackedWeight, supported


class MemoryTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        try:
            import torch
        except ImportError:
            raise unittest.SkipTest("requires PyTorch")
        cls.torch = torch
        old = torch.get_num_threads()
        cls.addClassCleanup(torch.set_num_threads, old)
        torch.set_num_threads(2)

    def test_cpu_auto_precision_and_override(self):
        torch = self.torch

        def load(device):
            model = torch.nn.Module()
            model.transformer = torch.nn.Module()
            layer = torch.nn.Module()
            layer.linear_in = torch.nn.Linear(128, 32, bias=False, device=device).bfloat16()
            model.transformer.layers = torch.nn.ModuleList([layer])
            return model

        with torch.inference_mode():
            for option, packed in (("auto", True), ("full", False)):
                model = load_model(load, "cpu", {"precision": option}, lambda msg: None)
                linear = model.transformer.layers[0].linear_in
                self.assertEqual(isinstance(linear.weight, PackedWeight), packed)
                self.assertEqual(linear(torch.ones(1, 128).bfloat16()).shape, (1, 32))

    def test_packed_linear(self):
        torch = self.torch
        devices = ["cpu"]
        if torch.cuda.is_available():
            devices.append("cuda")
        if torch.backends.mps.is_available():
            devices.append("mps")
        for device in devices:
            with self.subTest(device=device), torch.inference_mode():
                if device == "mps" and not torch._C._dispatch_has_kernel_for_dispatch_key(
                    "aten::_convert_weight_to_int4pack", "MPS"
                ):
                    continue
                self.assertTrue(supported(device))
                w = torch.randn(64, 256, generator=torch.Generator().manual_seed(45)).bfloat16()
                x = torch.randn(2, 3, 256, generator=torch.Generator().manual_seed(46)).bfloat16()
                packed = PackedWeight(w, device)
                estimated = torch.nn.functional.linear(x.to(device), packed).cpu().float()
                expected = torch.nn.functional.linear(x, w).float()
                self.assertLess((estimated - expected).norm() / expected.norm(), 0.12)
                self.assertLess(packed.data.nbytes + packed.stats.nbytes, w.nbytes / 2)

    @patch.dict(os.environ, NO_TORCH_COMPILE="1")
    def test_streaming_and_reset(self):
        torch = self.torch
        try:
            from moshi.models import loaders
            from moshi.models.lm import LMGen, LMModel
        except ImportError:
            self.skipTest("requires Moshi or PersonaPlex")
        persona = not hasattr(loaders, "CheckpointInfo")
        config = dict(loaders._lm_kwargs)
        if persona:
            config.update(dep_q=16)
        device = "cuda" if torch.cuda.is_available() else "cpu"
        with torch.inference_mode():
            with torch.device("meta"):
                full = LMModel(**config).eval().bfloat16()
            ten_gib = 10 * 1024**3
            self.assertEqual(auto_layers(full, True, ten_gib), 0)
            self.assertGreater(auto_layers(full, False, ten_gib), 0)
            config.update(dim=128, num_heads=2, num_layers=2, depformer_dim=128,
                          depformer_dim_feedforward=384, depformer_num_heads=2, depformer_num_layers=1)
            for count in (0, 1, 2):
                model = place(LMModel(**config).eval().bfloat16(), device, count, True)
                if count:
                    self.assertEqual(next(model.transformer.layers[-1].parameters()).device.type, "cpu")
                if count < 2:
                    self.assertIsInstance(model.transformer.layers[0].gating.linear_in.weight, PackedWeight)
                gen = LMGen(model, **({"device": device, "pin_system_prompt": True} if persona else {}))
                gen.streaming_forever(1)
                if count:
                    configure_stream(gen)
                    self.assertTrue(gen._streaming_state.graphed_main.disable)
                    if persona:
                        self.assertTrue(gen._streaming_state.graphed_embeddings.disable)
                for _ in range(2):
                    gen.reset_streaming()
                    for _ in range(4):
                        out = gen.step(torch.zeros((1, 8, 1), dtype=torch.long, device=device))
                    self.assertIsNotNone(out)

    def test_streamed_bfloat16_checkpoint(self):
        import tempfile
        try:
            import ml_dtypes
            from safetensors.torch import save_file
        except ImportError:
            self.skipTest("requires Windows Moshi dependencies")
        from sonora.moshi_cpu import assign_packed

        torch = self.torch

        def network(device):
            model = torch.nn.Module()
            model.transformer = torch.nn.Module()
            layer = torch.nn.Module()
            layer.linear_in = torch.nn.Linear(128, 32, device=device).bfloat16()
            model.transformer.layers = torch.nn.ModuleList([layer])
            return model

        with torch.inference_mode(), tempfile.TemporaryDirectory() as tmp:
            path = str(Path(tmp) / "test.safetensors")
            source = network("cpu")
            save_file(source.state_dict(), path)
            model = assign_packed(network("meta"), path)
            layer = model.transformer.layers[0].linear_in
            original = source.transformer.layers[0].linear_in
            self.assertIsInstance(layer.weight, PackedWeight)
            torch.testing.assert_close(layer.bias, original.bias)
            x = torch.ones(1, 128, dtype=torch.bfloat16)
            expected = torch.nn.functional.linear(x, PackedWeight(original.weight, "cpu"), original.bias)
            torch.testing.assert_close(layer(x), expected)
