"""GPU-free tests for the classify burst supervisor.

These drive fake GPU and engine processes. They do not import vLLM.
"""

import json
import os
import signal
import subprocess
import sys
import tempfile
import textwrap
import unittest
from pathlib import Path

import burst


ROOT = Path(__file__).resolve().parent


def script(body):
    path = Path(tempfile.mkstemp(suffix=".py")[1])
    path.write_text(textwrap.dedent(body), encoding="utf-8")
    return path


class BurstSafetyTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.home = Path(self.tmp.name) / "naukri247"
        self.home.mkdir()
        self.addCleanup(self.tmp.cleanup)

    def env(self, **extra):
        env = os.environ.copy()
        env["N247_HOME"] = str(self.home)
        env["N247_BURST_TEST"] = "1"
        env.update(extra)
        return env

    def run_burst(self, gpu, engine, minutes="0.03"):
        src = self.home / "in.jsonl"
        dst = self.home / "out.jsonl"
        summary = self.home / "summary.json"
        src.write_text('{"inference_key":"abc","system":"s","user":"u"}\n', encoding="utf-8")
        proc = subprocess.run(
            [
                sys.executable,
                str(ROOT / "burst.py"),
                "--in",
                str(src),
                "--out",
                str(dst),
                "--summary",
                str(summary),
                "--max-minutes",
                minutes,
            ],
            env=self.env(N247_GPU_CMD=f"{sys.executable} {gpu}", N247_ENGINE_CMD=f"{sys.executable} {engine}"),
            text=True,
            capture_output=True,
            timeout=20,
        )
        payload = {}
        if summary.exists():
            payload = json.loads(summary.read_text(encoding="utf-8"))
        return proc, payload, dst

    def test_limit_is_capped_at_one_hour(self):
        self.assertEqual(burst.burst_limit_seconds(2), 120)
        self.assertEqual(burst.burst_limit_seconds(90), 3600)
        self.assertEqual(burst.burst_limit_seconds(60), 3600)

    def test_required_options_are_not_dropped(self):
        kwargs = {
            "model": "Qwen/Qwen2.5-14B-Instruct-AWQ",
            "gpu_memory_utilization": 0.6,
            "tensor_parallel_size": 1,
            "download_dir": "/tmp/hf",
            "enforce_eager": True,
        }
        with self.assertRaises(RuntimeError):
            burst.drop_unsupported(dict(kwargs), "gpu_memory_utilization")
        with self.assertRaises(RuntimeError):
            burst.drop_unsupported(dict(kwargs), "tensor_parallel_size")
        kept = burst.drop_unsupported(dict(kwargs), "download_dir")
        self.assertNotIn("download_dir", kept)
        self.assertEqual(kept["gpu_memory_utilization"], 0.6)
        self.assertEqual(kept["tensor_parallel_size"], 1)
        pinned = burst.pin_cuda_device({"CUDA_VISIBLE_DEVICES": "1"})
        self.assertEqual(pinned["CUDA_VISIBLE_DEVICES"], "0")

    def test_busy_gpu_skips_without_engine(self):
        gpu = script("print('3000, 40960, 80')\n")
        engine = script("raise SystemExit('engine should not run')\n")
        proc, payload, _ = self.run_burst(gpu, engine)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertTrue(payload.get("skipped"))
        self.assertEqual(payload.get("skip_reason"), "gpu_busy")
        self.assertEqual(payload.get("outcome"), "skipped")
        self.assertEqual(payload.get("items"), 0)

    def test_unavailable_gpu_skips(self):
        gpu = script("raise SystemExit(1)\n")
        engine = script("raise SystemExit('engine should not run')\n")
        proc, payload, _ = self.run_burst(gpu, engine)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertTrue(payload.get("skipped"))
        self.assertEqual(payload.get("skip_reason"), "gpu_check_failed")
        self.assertEqual(payload.get("outcome"), "skipped")

    def test_stuck_load_is_killed(self):
        gpu = script("print('100, 40960, 0')\n")
        engine = script(
            """
            import time
            time.sleep(30)
            """
        )
        proc, payload, dst = self.run_burst(gpu, engine)
        self.assertNotEqual(proc.returncode, 0)
        self.assertFalse(payload.get("skipped"))
        self.assertEqual(payload.get("skip_reason"), "timeout")
        self.assertEqual(payload.get("outcome"), "timeout")
        self.assertEqual(payload.get("items"), 0)
        self.assertTrue(dst.exists())

    def test_stuck_generation_keeps_partial_output(self):
        gpu = script("print('100, 40960, 0')\n")
        engine = script(
            """
            import sys, time
            out = sys.argv[sys.argv.index('--out') + 1]
            with open(out, 'w', encoding='utf-8') as handle:
                handle.write('{"inference_key":"abc","text":"ok"}\\n')
                handle.flush()
            time.sleep(30)
            """
        )
        proc, payload, dst = self.run_burst(gpu, engine)
        self.assertNotEqual(proc.returncode, 0)
        self.assertEqual(payload.get("outcome"), "timeout")
        self.assertEqual(payload.get("items"), 1)
        self.assertIn('"text":"ok"', dst.read_text(encoding="utf-8"))

    def test_cleanup_kills_only_the_owned_tree(self):
        gpu = script("print('100, 40960, 0')\n")
        pidfile = self.home / "child.pid"
        engine = script(
            f"""
            import subprocess, time
            from pathlib import Path
            child = subprocess.Popen(['sleep', '30'])
            Path({str(pidfile)!r}).write_text(str(child.pid), encoding='utf-8')
            time.sleep(30)
            """
        )
        neighbor = subprocess.Popen(["sleep", "30"], start_new_session=True)
        self.addCleanup(lambda: neighbor.poll() is not None or neighbor.kill())
        proc, payload, _ = self.run_burst(gpu, engine)
        self.assertEqual(payload.get("outcome"), "timeout")
        self.assertNotEqual(proc.returncode, 0)
        self.assertIsNone(neighbor.poll(), "a process outside the burst was killed")
        grandchild = int(pidfile.read_text(encoding="utf-8"))
        with self.assertRaises(ProcessLookupError):
            os.kill(grandchild, 0)
        neighbor.kill()
        neighbor.wait(timeout=5)

    def test_engine_failure_is_not_a_skip(self):
        gpu = script("print('100, 40960, 0')\n")
        engine = script("raise SystemExit(2)\n")
        proc, payload, _ = self.run_burst(gpu, engine)
        self.assertNotEqual(proc.returncode, 0)
        self.assertFalse(payload.get("skipped"))
        self.assertEqual(payload.get("skip_reason"), "failed")
        self.assertEqual(payload.get("outcome"), "failed")


if __name__ == "__main__":
    unittest.main()
