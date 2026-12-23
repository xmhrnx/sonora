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
