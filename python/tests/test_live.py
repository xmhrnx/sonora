"""Desktop live input, inference and playback with no recording device."""

import array
import sys
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).parents[1] / "runtime"))
from sonora.live import Audio, process


class LiveTests(unittest.TestCase):
    def test_pause_retained_under_backpressure(self):
        audio = Audio(100, 8)
        callback = audio.exchange()
        next(callback)
        speech = array.array("f", [0.0005, -0.0005] * 4)
        quiet = array.array("f", [0.0] * 8)
        for _ in range(4):
            callback.send(speech)
        # Even several seconds of digital silence must not displace the
        # question or erase the gap before the next question.
        for _ in range(120):
            callback.send(quiet)
        callback.send(speech)
        self.assertEqual(audio.overruns, 0)
        for _ in range(4):
            self.assertEqual(audio.inputs.get_nowait(), speech.tobytes())
        for _ in range(8):
            self.assertEqual(audio.inputs.get_nowait(), quiet.tobytes())
        self.assertEqual(audio.inputs.get_nowait(), speech.tobytes())

    def test_independent_meters_and_muted_input_recovery(self):
        ctx = Mock()
        audio = Audio(100, 8)
        callback = audio.exchange()
        next(callback)
        silent = array.array("f", [0.0] * 8)
        voice = array.array("f", [0.25] * 8)
        for _ in range(20):
            callback.send(silent)
            audio.signals.report(ctx)
        ctx.levels.assert_called_with(0, 0)
        self.assertEqual(ctx.log.call_count, 1)
        self.assertIn("No microphone signal", ctx.log.call_args.args[0])
        callback.send(voice)
        audio.signals.report(ctx)
        mic, playback = ctx.levels.call_args.args
        self.assertTrue(0 < mic <= 1)
        self.assertEqual(playback, 0)
        ctx.log.assert_called_with("Microphone signal restored")
        audio.outputs.put((voice.tobytes(), True))
        callback.send(silent)
        audio.signals.report(ctx)
        ctx.levels.assert_called_with(0, mic)
        for _ in range(18):
            callback.send(silent)
            audio.signals.report(ctx)
        self.assertIn("0 model frames", ctx.log.call_args.args[0])
        self.assertEqual(ctx.log.call_count, 3)

    def test_quiet_question_and_quiet_answer_survive_slow_model(self):
        try:
            import numpy as np
        except ImportError:
            self.skipTest("requires numpy")
        audio = Audio(24000, 1920)
        callback = audio.exchange()
        next(callback)
        question = np.tile(np.array([0.0005, -0.0005], dtype=np.float32), 960)
        silence = np.zeros_like(question)
        for block in [question] * 4 + [silence] * 8:
            callback.send(block)
        stream = SimpleNamespace(running=True)
        heard = []
        reply = question * 4

        def step(frame):
            heard.append(frame)
            stream.running = len(heard) < 12
            return reply if len(heard) >= 6 else silence

        # At 400 ms per frame the old six-second buffer took 30 seconds
        # to fill. A soft response below its threshold never played at all.
        with patch("sonora.live.perf_counter", side_effect=[i * 0.4 for i in range(24)]):
            with self.assertRaisesRegex(RuntimeError, "disconnected"):
                process(audio, stream, step, Mock(), "test", 0.4)
        np.testing.assert_allclose(heard[:4], [question * 8] * 4)
        np.testing.assert_array_equal(heard[4:], [silence] * 8)
        self.assertEqual(callback.send(silence), silence.tobytes())
        self.assertEqual(callback.send(silence), reply.tobytes())
