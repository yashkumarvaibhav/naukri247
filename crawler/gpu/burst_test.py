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
import time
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
        with self.assertRaises(RuntimeError):
            burst.drop_unsupported({"revision": "abc", "tokenizer_revision": "abc"}, "revision")
        with self.assertRaises(RuntimeError):
            burst.drop_unsupported({"revision": "abc", "tokenizer_revision": "abc"}, "tokenizer_revision")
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
        self.assertIn("539535859b135b0244c91f3e59816150c8056698", payload.get("model_version", ""))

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

    def test_non_finite_limit_is_rejected(self):
        for bad in (float("nan"), float("inf"), float("-inf")):
            with self.assertRaises(ValueError):
                burst.burst_limit_seconds(bad)
        self.assertEqual(burst.burst_limit_seconds(60), 3600)
        self.assertEqual(burst.burst_limit_seconds(90), 3600)

    def _spawn(self, gpu, engine, minutes="1"):
        src = self.home / "in.jsonl"
        dst = self.home / "out.jsonl"
        summary = self.home / "summary.json"
        src.write_text('{"inference_key":"abc","system":"s","user":"u"}\n', encoding="utf-8")
        proc = subprocess.Popen(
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
        )
        self.addCleanup(lambda: proc.poll() is not None or proc.kill())
        return proc, summary, dst

    def test_orphan_after_leader_exit_is_reaped(self):
        gpu = script("print('100, 40960, 0')\n")
        pidfile = self.home / "child.pid"
        engine = script(
            f"""
            import subprocess
            from pathlib import Path
            child = subprocess.Popen(['sleep', '30'])
            Path({str(pidfile)!r}).write_text(str(child.pid), encoding='utf-8')
            """
        )
        neighbor = subprocess.Popen(["sleep", "30"], start_new_session=True)
        self.addCleanup(lambda: neighbor.poll() is not None or neighbor.kill())
        proc, payload, _ = self.run_burst(gpu, engine, minutes="1")
        self.addCleanup(self._kill_pidfile, pidfile)
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertIsNone(neighbor.poll(), "a process outside the burst was killed")
        grandchild = int(pidfile.read_text(encoding="utf-8"))
        with self.assertRaises(ProcessLookupError):
            os.kill(grandchild, 0)
        neighbor.kill()
        neighbor.wait(timeout=5)

    def test_parent_signal_reaps_owned_group(self):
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
        proc, summary, dst = self._spawn(gpu, engine)
        self.addCleanup(self._kill_pidfile, pidfile)
        for _ in range(50):
            if pidfile.exists():
                break
            time_sleep()
        proc.send_signal(signal.SIGINT)
        proc.wait(timeout=15)
        payload = json.loads(summary.read_text(encoding="utf-8")) if summary.exists() else {}
        self.assertNotEqual(proc.returncode, 0)
        self.assertEqual(payload.get("outcome"), "interrupted")
        self.assertTrue(dst.exists())
        grandchild = int(pidfile.read_text(encoding="utf-8"))
        with self.assertRaises(ProcessLookupError):
            os.kill(grandchild, 0)
        self.assertIsNone(neighbor.poll(), "a process outside the burst was killed")
        neighbor.kill()
        neighbor.wait(timeout=5)

    def test_cleanup_failure_keeps_partial_output(self):
        gpu = script("print('100, 40960, 0')\n")
        engine = script(
            """
            import sys
            out = sys.argv[sys.argv.index('--out') + 1]
            with open(out, 'w', encoding='utf-8') as handle:
                handle.write('{"inference_key":"abc","text":"partial"}\\n')
            raise SystemExit(2)
            """
        )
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
                "1",
            ],
            env=self.env(
                N247_GPU_CMD=f"{sys.executable} {gpu}",
                N247_ENGINE_CMD=f"{sys.executable} {engine}",
                N247_BURST_KILL_FAIL="1",
            ),
            text=True,
            capture_output=True,
            timeout=20,
        )
        payload = json.loads(summary.read_text(encoding="utf-8")) if summary.exists() else {}
        self.assertNotEqual(proc.returncode, 0, proc.stderr)
        self.assertEqual(payload.get("outcome"), "cleanup_failed")
        self.assertIn("partial", dst.read_text(encoding="utf-8"))

    def test_fresh_run_does_not_keep_old_answers(self):
        old = '{"inference_key":"old","text":"previous"}\n'
        cases = {
            "success": script(
                """
                import sys
                out = sys.argv[sys.argv.index('--out') + 1]
                with open(out, 'w', encoding='utf-8') as handle:
                    handle.write('{"inference_key":"abc","text":"new"}\\n')
                """
            ),
            "busy": script("raise SystemExit('engine should not run')\n"),
            "failed": script("raise SystemExit(2)\n"),
            "timeout": script(
                """
                import sys, time
                out = sys.argv[sys.argv.index('--out') + 1]
                with open(out, 'w', encoding='utf-8') as handle:
                    handle.write('{"inference_key":"abc","text":"partial"}\\n')
                    handle.flush()
                time.sleep(30)
                """
            ),
        }
        gpus = {
            "success": script("print('100, 40960, 0')\n"),
            "busy": script("print('3000, 40960, 80')\n"),
            "failed": script("print('100, 40960, 0')\n"),
            "timeout": script("print('100, 40960, 0')\n"),
        }
        for name in ("success", "busy", "failed", "timeout"):
            with self.subTest(name=name):
                dst = self.home / f"{name}.jsonl"
                summary = self.home / f"{name}-summary.json"
                src = self.home / f"{name}-in.jsonl"
                dst.write_text(old, encoding="utf-8")
                src.write_text('{"inference_key":"abc","system":"s","user":"u"}\n', encoding="utf-8")
                minutes = "0.03" if name == "timeout" else "1"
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
                    env=self.env(
                        N247_GPU_CMD=f"{sys.executable} {gpus[name]}",
                        N247_ENGINE_CMD=f"{sys.executable} {cases[name]}",
                    ),
                    text=True,
                    capture_output=True,
                    timeout=20,
                )
                body = dst.read_text(encoding="utf-8") if dst.exists() else ""
                self.assertNotIn("previous", body, proc.stderr)
                preserved = list(self.home.glob(f"{name}.jsonl.previous*"))
                self.assertTrue(preserved, "old answers were not kept separately")
                self.assertIn("previous", preserved[0].read_text(encoding="utf-8"))
                if name == "busy":
                    self.assertEqual(proc.returncode, 0, proc.stderr)
                elif name == "success":
                    self.assertEqual(proc.returncode, 0, proc.stderr)
                    self.assertIn('"text":"new"', body)
                else:
                    self.assertNotEqual(proc.returncode, 0, proc.stderr)

    def _kill_pidfile(self, path):
        if not path.exists():
            return
        try:
            os.kill(int(path.read_text(encoding="utf-8")), signal.SIGKILL)
        except (OSError, ValueError):
            return


    def test_rejecting_loader_keeps_snapshot_revisions(self):
        for pinned in ("revision", "tokenizer_revision"):
            calls = []

            def load(pinned=pinned, bucket=calls, **kwargs):
                bucket.append(dict(kwargs))
                raise TypeError(f"LLM.__init__() got an unexpected keyword argument '{pinned}'")

            src = self.home / f"reject-{pinned}-in.jsonl"
            dst = self.home / f"reject-{pinned}-out.jsonl"
            summary = self.home / f"reject-{pinned}-summary.json"
            src.write_text('{"system":"s","user":"u"}\n', encoding="utf-8")
            args = burst.parse_args(["--in", str(src), "--out", str(dst), "--summary", str(summary)])
            version = burst.resolve_model(args)
            burst.prepare_output(dst, False, burst.input_identity(src, version))
            os.environ["HF_HOME"] = str(self.home / "hf")
            with self.assertRaises(RuntimeError) as caught:
                burst.run_vllm(args, [{"system": "s", "user": "u"}], version, time.time(), 0.6, load_llm=load)
            self.assertIn(pinned, str(caught.exception))
            self.assertEqual(len(calls), 1)
            self.assertEqual(calls[0]["revision"], "539535859b135b0244c91f3e59816150c8056698")
            self.assertEqual(calls[0]["tokenizer_revision"], calls[0]["revision"])

    def test_loader_pins_snapshot_and_rejects_mismatch(self):
        captured = {}

        class _Out:
            def __init__(self):
                self.outputs = [type("Text", (), {"text": '{"keep":false}'})()]

        class _Engine:
            def chat(self, conversations, sampling_params=None, use_tqdm=False):
                return [_Out() for _ in conversations]

        def load(**kwargs):
            captured.update(kwargs)
            return _Engine()

        src = self.home / "pin-in.jsonl"
        dst = self.home / "pin-out.jsonl"
        summary = self.home / "pin-summary.json"
        src.write_text('{"system":"s","user":"u"}\n', encoding="utf-8")
        args = burst.parse_args(["--in", str(src), "--out", str(dst), "--summary", str(summary)])
        version = burst.resolve_model(args)
        burst.prepare_output(dst, False, burst.input_identity(src, version))
        os.environ["HF_HOME"] = str(self.home / "hf")
        code = burst.run_vllm(args, [{"system": "s", "user": "u"}], version, time.time(), 0.6, load_llm=load)
        self.assertEqual(code, 0)
        self.assertEqual(captured["revision"], "539535859b135b0244c91f3e59816150c8056698")
        self.assertEqual(captured["tokenizer_revision"], captured["revision"])
        self.assertEqual(captured["tensor_parallel_size"], 1)
        self.assertEqual(captured["quantization"], "awq")
        self.assertIs(captured["trust_remote_code"], False)
        self.assertIn("gpu_memory_utilization", captured)
        self.assertIn("max_model_len", captured)
        args.model_version = "Qwen/Qwen2.5-14B-Instruct-AWQ@not-the-snapshot+p1+2026-11-03"
        with self.assertRaises(ValueError):
            burst.resolve_model(args)

    def test_resume_rejects_a_different_run(self):
        dst = self.home / "resume.jsonl"
        src = self.home / "resume-in.jsonl"
        summary = self.home / "resume-summary.json"
        dst.write_text('{"text":"previous"}\n', encoding="utf-8")
        src.write_text('{"system":"s","user":"u"}\n', encoding="utf-8")
        (self.home / "resume.jsonl.run.json").write_text(
            '{"run_id":"other","model_version":"nope","input_sha256":"0"}\n',
            encoding="utf-8",
        )
        gpu = script("print('100, 40960, 0')\n")
        engine = script("raise SystemExit('engine should not run')\n")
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
                "--resume",
            ],
            env=self.env(N247_GPU_CMD=f"{sys.executable} {gpu}", N247_ENGINE_CMD=f"{sys.executable} {engine}"),
            text=True,
            capture_output=True,
            timeout=20,
        )
        self.assertEqual(proc.returncode, 2, proc.stderr)
        self.assertIn("previous", dst.read_text(encoding="utf-8"))
        self.assertFalse(list(self.home.glob("resume.jsonl.previous*")))


def time_sleep():
    import time

    time.sleep(0.1)


if __name__ == "__main__":
    unittest.main()
