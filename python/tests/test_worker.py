"""Check worker startup without requiring a Mac or a PyTorch installation."""

import os
import runpy
import sys
import unittest
from pathlib import Path
from unittest.mock import patch


class WorkerEnvironment(unittest.TestCase):
    def test_mps_fallback_default(self):
        worker = Path(__file__).parents[1] / "runtime" / "worker.py"
        key = "PYTORCH_ENABLE_MPS_FALLBACK"
        for platform, inherited, expected in (
            ("darwin", None, "1"),
            ("darwin", "0", "0"),
            ("linux", None, None),
            ("win32", None, None),
        ):
            env = {} if inherited is None else {key: inherited}
            with (
                self.subTest(platform=platform, inherited=inherited),
                patch.dict(os.environ, env, clear=True),
                patch.object(sys, "platform", platform),
                patch.object(sys, "path", sys.path.copy()),
            ):
                runpy.run_path(str(worker))
                self.assertEqual(os.environ.get(key), expected)

    def test_download_timeout_respects_user_setting(self):
        worker = Path(__file__).parents[1] / "runtime" / "worker.py"
        key = "HF_HUB_DOWNLOAD_TIMEOUT"
        for env, expected in (({}, "120"), ({key: "300"}, "300")):
            with patch.dict(os.environ, env, clear=True), patch.object(sys, "path", sys.path.copy()):
                runpy.run_path(str(worker))
                self.assertEqual(os.environ[key], expected)

    def test_virtual_metal_auto_selection(self):
        from unittest.mock import Mock
        with patch.object(sys, "path", sys.path.copy()):
            sys.path.insert(0, str(Path(__file__).parents[1] / "runtime"))
            from sonora.context import Context

        torch = Mock()
        torch.cuda.is_available.return_value = False
        torch.backends.mps.is_available.return_value = True
        with patch.dict(sys.modules, torch=torch), patch.object(sys, "platform", "darwin"), \
                patch("subprocess.check_output", return_value=b"Mac16,1"), patch.dict(os.environ, SONORA_DEVICE="auto"):
            ctx = Mock()
            torch.backends.mps.get_name.return_value = "Apple M4"
            self.assertEqual(Context.device(ctx), "mps")
            torch.backends.mps.get_name.return_value = "Apple Paravirtual device"
            self.assertEqual(Context.device(ctx), "cpu")
            os.environ["SONORA_DEVICE"] = "gpu"
            self.assertEqual(Context.device(ctx), "mps")
