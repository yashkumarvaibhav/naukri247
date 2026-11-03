#!/usr/bin/env python3
"""Classify a JSONL of prompts on GPU 0, then exit.

CR-15: one A100, and only when it is idle. A parent process enforces a hard
60 minute ceiling and kills only this burst's process group. The worker caps
memory, unloads before it exits, and writes a summary the crawler stores.
Model files and caches stay under N247_HOME. Nothing here is committed to git.
"""

import argparse
import hashlib
import json
import math
import os
import shlex
import signal
import subprocess
import sys
import time
from pathlib import Path

# These constructor options keep the burst on one device, inside the memory cap,
# and on the pinned snapshot. An unknown name fails the run; it is never removed
# to make loading start. revision and tokenizer_revision are part of that set.
REQUIRED_LLM_OPTIONS = (
    "gpu_memory_utilization",
    "tensor_parallel_size",
    "max_model_len",
    "quantization",
    "trust_remote_code",
    "revision",
    "tokenizer_revision",
)

HARD_LIMIT_SECONDS = 60 * 60


def burst_limit_seconds(max_minutes):
    """Wall-clock ceiling for one burst. Never longer than 60 minutes.

    NaN and infinities are rejected. A missing or non-positive value stays at 60.
    """
    if max_minutes is None:
        return float(HARD_LIMIT_SECONDS)
    try:
        minutes = float(max_minutes)
    except (TypeError, ValueError) as exc:
        raise ValueError("max-minutes must be a finite number") from exc
    if not math.isfinite(minutes):
        raise ValueError("max-minutes must be finite")
    if minutes <= 0:
        minutes = 60
    return min(minutes * 60, float(HARD_LIMIT_SECONDS))


def pin_cuda_device(env):
    """Force the process onto physical GPU 0. GPU 1 belongs to someone else."""
    env["CUDA_VISIBLE_DEVICES"] = "0"
    return env


def drop_unsupported(kwargs, name):
    """Remove one optional constructor argument. Required safety options stay."""
    if name in REQUIRED_LLM_OPTIONS:
        raise RuntimeError(f"refusing to drop required option {name}")
    kwargs.pop(name, None)
    return kwargs


def home_dir():
    home = os.environ.get("N247_HOME") or os.path.expanduser("~/Crypto_Paper_2/naukri247")
    if not str(home).rstrip("/").endswith("naukri247"):
        sys.exit("refusing to run outside the naukri247 folder")
    return home


def configure_environment():
    """Point caches into the project folder. Safe to call more than once."""
    home = home_dir()
    os.environ["N247_HOME"] = home
    pin_cuda_device(os.environ)
    os.environ["HF_HOME"] = os.path.join(home, "hf")
    os.environ["HUGGINGFACE_HUB_CACHE"] = os.path.join(home, "hf", "hub")
    os.environ["TRANSFORMERS_CACHE"] = os.path.join(home, "hf", "transformers")
    os.environ["VLLM_CACHE_ROOT"] = os.path.join(home, "cache", "vllm")
    os.environ["XDG_CACHE_HOME"] = os.path.join(home, "cache")
    os.environ["XDG_CONFIG_HOME"] = os.path.join(home, "xdg-config")
    os.environ["TMPDIR"] = os.path.join(home, "tmp")
    os.environ["HF_HUB_DISABLE_TELEMETRY"] = "1"
    os.environ["HF_HUB_DISABLE_XET"] = "1"
    # The multiprocess V1 engine hung after the weights loaded on this host.
    # In-process eager mode finishes the burst and still releases the card on exit.
    os.environ["VLLM_ENABLE_V1_MULTIPROCESSING"] = "0"
    os.environ["PYTHONUNBUFFERED"] = "1"
    os.environ["UV_CACHE_DIR"] = os.path.join(home, "cache", "uv")
    os.environ["UV_PYTHON_INSTALL_DIR"] = os.path.join(home, "python")
    os.environ["UV_TOOL_DIR"] = os.path.join(home, "cache", "uv-tools")
    os.environ["XDG_DATA_HOME"] = os.path.join(home, "xdg-data")
    os.environ["PIP_CACHE_DIR"] = os.path.join(home, "cache", "pip")
    os.environ["TRITON_HOME"] = os.path.join(home, "cache", "triton-home")
    os.environ["TRITON_CACHE_DIR"] = os.path.join(home, "cache", "triton")
    os.environ["FLASHINFER_WORKSPACE_BASE"] = os.path.join(home, "cache")
    os.environ["TORCH_HOME"] = os.path.join(home, "cache", "torch")
    os.environ["TORCHINDUCTOR_CACHE_DIR"] = os.path.join(home, "cache", "torchinductor")
    os.environ["CUDA_CACHE_PATH"] = os.path.join(home, "cache", "nv-compute")
    for path in (
        os.environ["HF_HOME"],
        os.environ["VLLM_CACHE_ROOT"],
        os.environ["XDG_CACHE_HOME"],
        os.environ["XDG_DATA_HOME"],
        os.environ["TMPDIR"],
        os.environ["TRITON_CACHE_DIR"],
        os.environ["TRITON_HOME"],
        os.environ["TORCH_HOME"],
        os.environ["TORCHINDUCTOR_CACHE_DIR"],
        os.environ["CUDA_CACHE_PATH"],
        os.environ["UV_CACHE_DIR"],
        os.path.join(home, "logs"),
        os.path.join(home, "out"),
    ):
        os.makedirs(path, exist_ok=True)
    try:
        os.nice(19)
    except OSError:
        pass
    return home


def outside_roots():
    """Home directories the GPU libraries must not create."""
    home = Path.home()
    return [
        home / ".cache",
        home / ".triton",
        home / ".nv",
        home / ".local" / "share",
    ]


def snapshot_outside():
    found = set()
    for root in outside_roots():
        if not root.exists():
            continue
        found.add(str(root))
        for dirpath, dirnames, filenames in os.walk(root, followlinks=False):
            for name in dirnames:
                found.add(os.path.join(dirpath, name))
            for name in filenames:
                found.add(os.path.join(dirpath, name))
    return found


def outside_leaks(before):
    return sorted(snapshot_outside() - before)


def refuse_home_leaks(before):
    leaks = outside_leaks(before)
    if not leaks:
        return 0
    sys.stderr.write(f"cache leaked outside naukri247: {len(leaks)} new paths\n")
    for path in leaks[:30]:
        sys.stderr.write(path + "\n")
    return 1


def gpu_command():
    if os.environ.get("N247_BURST_TEST") == "1" and os.environ.get("N247_GPU_CMD"):
        return shlex.split(os.environ["N247_GPU_CMD"])
    return [
        "nvidia-smi",
        "--id=0",
        "--query-gpu=memory.used,memory.total,utilization.gpu",
        "--format=csv,noheader,nounits",
    ]


def gpu0():
    """Memory and utilisation of physical GPU 0. Never queries GPU 1."""
    out = subprocess.check_output(gpu_command(), text=True).strip()
    parts = [p.strip() for p in out.split(",")]
    used = float(parts[0])
    total = float(parts[1])
    util_raw = parts[2]
    util = 0.0 if util_raw in {"", "[N/A]", "N/A"} else float(util_raw)
    return used, total, util


def free_enough(used, util):
    return used < 2048 and util < 10


def memory_cap(total_mib):
    """60% of the card, and never more than about 24 GB."""
    cap = 0.60
    if total_mib * cap > 24 * 1024:
        cap = (24 * 1024) / total_mib
    return cap


def read_jsonl(path):
    rows = []
    with open(path, encoding="utf-8") as handle:
        for line in handle:
            line = line.strip()
            if line:
                rows.append(json.loads(line))
    return rows


def count_lines(path):
    if not os.path.exists(path):
        return 0
    n = 0
    with open(path, encoding="utf-8", errors="replace") as handle:
        for line in handle:
            if line.strip():
                n += 1
    return n


def schema():
    raw = json.loads((Path(__file__).with_name("schema.json")).read_text(encoding="utf-8"))
    return {
        "type": "object",
        "properties": {
            "keep": {"type": "boolean"},
            "domains": {"type": "array", "items": {"type": "string", "enum": raw["domains"]}},
            "subdomains": {"type": "array", "items": {"type": "string", "enum": raw["subdomains"]}},
            "confidence": {"type": "number"},
            "reason": {"type": "string"},
        },
        "required": ["keep", "domains", "subdomains", "confidence", "reason"],
    }


def sampling(spec):
    from vllm import SamplingParams

    try:
        from vllm.sampling_params import StructuredOutputsParams

        return SamplingParams(
            temperature=0,
            max_tokens=220,
            seed=1,
            structured_outputs=StructuredOutputsParams(json=spec),
        )
    except (ImportError, TypeError):
        return SamplingParams(temperature=0, max_tokens=220, seed=1, guided_json=spec)


def group_stats(root):
    """RSS in KiB and CPU jiffies for this process and its children."""
    children = {}
    stats = {}
    for name in os.listdir("/proc"):
        if not name.isdigit():
            continue
        pid = int(name)
        try:
            data = open(f"/proc/{pid}/stat", encoding="utf-8").read()
            status = open(f"/proc/{pid}/status", encoding="utf-8").read()
        except OSError:
            continue
        rest = data.rsplit(")", 1)[-1].split()
        if len(rest) < 13:
            continue
        ppid = int(rest[1])
        children.setdefault(ppid, []).append(pid)
        rss = 0
        for row in status.splitlines():
            if row.startswith("VmRSS:"):
                rss = int(row.split()[1])
                break
        stats[pid] = (rss, int(rest[11]) + int(rest[12]))
    out = []
    stack = [root]
    seen = set()
    while stack:
        pid = stack.pop()
        if pid in seen or pid not in stats:
            continue
        seen.add(pid)
        out.append(pid)
        stack.extend(children.get(pid, []))
    rss = sum(stats[pid][0] for pid in out)
    cpu = sum(stats[pid][1] for pid in out)
    return rss, cpu


def write_summary(path, payload):
    Path(path).write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
    home = os.environ.get("N247_HOME") or home_dir()
    log = os.path.join(home, "logs", "classify.log")
    os.makedirs(os.path.dirname(log), exist_ok=True)
    with open(log, "a", encoding="utf-8") as handle:
        handle.write(
            "items={items} gpu_min={gpu_min:.2f} per_min={per_min:.2f} "
            "cpu_pct={cpu:.1f} rss_kb={rss} skipped={skipped} reason={reason} outcome={outcome}\n".format(
                items=payload["items"],
                gpu_min=payload["gpu_seconds"] / 60,
                per_min=payload["items_per_minute"],
                cpu=payload["host_cpu_pct"],
                rss=payload["host_rss_kb"],
                skipped=int(payload["skipped"]),
                reason=payload.get("skip_reason") or "-",
                outcome=payload.get("outcome") or "-",
            )
        )
    print(
        "burst items={items} gpu_seconds={gpu:.1f} per_min={per:.2f} "
        "cpu_pct={cpu:.1f} rss_kb={rss} skipped={skipped} outcome={outcome}".format(
            items=payload["items"],
            gpu=payload["gpu_seconds"],
            per=payload["items_per_minute"],
            cpu=payload["host_cpu_pct"],
            rss=payload["host_rss_kb"],
            skipped=str(payload["skipped"]).lower(),
            outcome=payload.get("outcome") or "",
        )
    )


def finish(path, started, items, skipped, reason, notes, model_version, rss, cpu_pct, outcome):
    finished = time.time()
    seconds = max(0.0, finished - started)
    per_min = (items / (seconds / 60)) if seconds > 0 and items else 0.0
    payload = {
        "started_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(started)),
        "finished_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(finished)),
        "model_version": model_version,
        "skipped": skipped,
        "skip_reason": reason,
        "outcome": outcome,
        "items": items,
        "gpu_seconds": round(seconds, 2),
        "items_per_minute": round(per_min, 2),
        "host_cpu_pct": round(cpu_pct, 1),
        "host_rss_kb": int(rss),
        "notes": notes,
    }
    write_summary(path, payload)


def answer_line(row, text, model_version, run_id):
    key = row.get("inference_key") or row.get("description_hash") or ""
    line = {
        "inference_key": key,
        "description_hash": key,
        "text": text,
        "model_version": model_version,
        "run_id": row.get("run_id") or run_id,
    }
    if "id" in row:
        line["id"] = row["id"]
    return line


def model_identity():
    path = Path(__file__).resolve().parents[1] / "internal" / "filter" / "model_identity.json"
    return json.loads(path.read_text(encoding="utf-8"))


def approved_version(model_id):
    """Return (model id, snapshot revision, cache version) for an approved model."""
    ident = model_identity()
    model_id = (model_id or ident["default_model"]).strip()
    revision = ident["revisions"].get(model_id, "")
    if len(revision) != 40:
        raise ValueError(f"no approved snapshot for {model_id}")
    version = f"{model_id}@{revision}+{ident['prompt_version']}+{ident['taxonomy_version']}"
    return model_id, revision, version


def resolve_model(args):
    """Fail before inference when --model or --model-version is not the approved snapshot."""
    _, _, version = approved_version(args.model)
    supplied = (args.model_version or "").strip()
    if supplied and supplied != version:
        raise ValueError(f"model version mismatch: {supplied} != {version}")
    return version


def llm_kwargs(model, cap):
    """Constructor arguments for the real loader, including the pinned snapshot."""
    model_id, revision, _ = approved_version(model)
    kwargs = {
        "model": model_id,
        "revision": revision,
        "tokenizer_revision": revision,
        "tensor_parallel_size": 1,
        "gpu_memory_utilization": cap,
        "max_model_len": 5120,
        "enable_prefix_caching": True,
        "enforce_eager": True,
        "download_dir": os.environ.get("HF_HOME", ""),
        "trust_remote_code": False,
    }
    if "awq" in model_id.lower():
        kwargs["quantization"] = "awq"
    missing = [name for name in REQUIRED_LLM_OPTIONS if name not in kwargs]
    if missing:
        raise RuntimeError("refusing to load without " + ",".join(missing))
    return kwargs


def manifest_path(dst):
    return str(dst) + ".run.json"


def input_identity(path, model_version):
    raw = Path(path).read_bytes()
    rows = []
    run_ids = set()
    for line in raw.decode("utf-8").splitlines():
        if not line.strip():
            continue
        row = json.loads(line)
        rows.append(row)
        supplied = (row.get("model_version") or "").strip()
        if supplied and supplied != model_version:
            raise ValueError("input model_version does not match the approved snapshot")
        run_ids.add((row.get("run_id") or "").strip())
    if len(run_ids) > 1:
        raise ValueError("input rows do not share one run_id")
    run_id = next(iter(run_ids)) if run_ids else ""
    if not run_id:
        run_id = hashlib.sha256(model_version.encode("utf-8") + b"\n" + raw).hexdigest()[:16]
    return {
        "run_id": run_id,
        "model_version": model_version,
        "input_sha256": hashlib.sha256(raw).hexdigest(),
    }


def prepare_output(dst, resume, identity):
    """Fresh runs move an existing file aside. Resume appends only for the same identity."""
    path = Path(dst)
    path.parent.mkdir(parents=True, exist_ok=True)
    manifest = Path(manifest_path(dst))
    if resume:
        if not manifest.exists():
            raise ValueError("resume requires a run manifest")
        got = json.loads(manifest.read_text(encoding="utf-8"))
        for key in ("run_id", "model_version", "input_sha256"):
            if got.get(key) != identity.get(key):
                raise ValueError("resume identity mismatch")
        return
    if path.exists() and path.stat().st_size > 0:
        preserved = Path(str(path) + ".previous")
        if preserved.exists():
            preserved = Path(str(path) + ".previous-" + time.strftime("%Y%m%dT%H%M%SZ", time.gmtime()))
        os.replace(path, preserved)
    path.write_text("", encoding="utf-8")
    manifest.write_text(json.dumps(identity) + "\n", encoding="utf-8")


def kill_owned_group(pgid):
    """Signal a process group recorded at start. A dead leader does not hide the group."""
    if os.environ.get("N247_BURST_TEST") == "1" and os.environ.get("N247_BURST_KILL_FAIL") == "1":
        return False
    if not isinstance(pgid, int) or pgid <= 1:
        return False
    try:
        os.killpg(pgid, 0)
    except ProcessLookupError:
        return True
    except OSError:
        return False
    for sig in (signal.SIGTERM, signal.SIGKILL):
        try:
            os.killpg(pgid, sig)
        except ProcessLookupError:
            return True
        except OSError:
            return False
        if sig == signal.SIGTERM:
            time.sleep(0.2)
    _reap_group(pgid)
    return True


def _reap_group(pgid):
    """Reap direct children in the owned group. Descendants reparented to init are only signalled."""
    deadline = time.monotonic() + 1
    while time.monotonic() < deadline:
        try:
            pid, _ = os.waitpid(-pgid, os.WNOHANG)
        except ChildProcessError:
            return
        except OSError:
            return
        if pid == 0:
            return


def parse_args(argv):
    parser = argparse.ArgumentParser(description="CR-15 classify burst on GPU 0")
    parser.add_argument("--in", dest="src", required=True)
    parser.add_argument("--out", dest="dst", required=True)
    parser.add_argument("--summary", required=True)
    parser.add_argument("--model", default="Qwen/Qwen2.5-14B-Instruct-AWQ")
    parser.add_argument("--model-version", default="")
    parser.add_argument("--max-minutes", type=float, default=60)
    parser.add_argument("--resume", action="store_true")
    return parser.parse_args(argv)


def supervise(args):
    """Run the worker in its own session and reap that session on every exit."""
    try:
        limit = burst_limit_seconds(args.max_minutes)
        version = resolve_model(args)
        identity = input_identity(args.src, version)
        prepare_output(args.dst, args.resume, identity)
    except (ValueError, OSError, json.JSONDecodeError) as exc:
        sys.stderr.write(f"{exc}\n")
        return 2
    env = pin_cuda_device(os.environ.copy())
    env["N247_BURST_WORKER"] = "1"
    env["N247_BURST_RESUME"] = "1" if args.resume else "0"
    cmd = [sys.executable, os.path.abspath(__file__), *sys.argv[1:]]
    proc = subprocess.Popen(cmd, env=env, start_new_session=True)
    try:
        pgid = os.getpgid(proc.pid)
    except ProcessLookupError:
        pgid = proc.pid
    if pgid != proc.pid:
        proc.kill()
        proc.wait(timeout=5)
        return 1
    stop = {"sig": None}

    def handle(signum, _frame):
        stop["sig"] = signum

    previous_int = signal.signal(signal.SIGINT, handle)
    previous_term = signal.signal(signal.SIGTERM, handle)
    outcome = "worker-exit"
    try:
        deadline = time.monotonic() + limit
        while proc.poll() is None:
            if stop["sig"] is not None:
                outcome = "interrupted"
                break
            if time.monotonic() >= deadline:
                outcome = "timeout"
                break
            time.sleep(0.05)
        cleanup_ok = kill_owned_group(pgid)
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            cleanup_ok = False
        if not cleanup_ok:
            finish(args.summary, time.time(), count_lines(args.dst), False, "cleanup_failed", "could not reap the owned process group", version, 0, 0, "cleanup_failed")
            return 1
        if outcome == "interrupted":
            finish(args.summary, time.time(), count_lines(args.dst), False, "interrupted", "parent signal; partial items kept", version, 0, 0, "interrupted")
            return 1
        if outcome == "timeout":
            finish(args.summary, time.time() - limit, count_lines(args.dst), False, "timeout", f"hard ceiling {limit:.0f}s; partial items kept", version, 0, 0, "timeout")
            return 1
        return proc.returncode if proc.returncode is not None else 1
    finally:
        signal.signal(signal.SIGINT, previous_int)
        signal.signal(signal.SIGTERM, previous_term)
        kill_owned_group(pgid)


def run_fake_engine(args):
    cmd = shlex.split(os.environ["N247_ENGINE_CMD"]) + ["--in", args.src, "--out", args.dst]
    proc = subprocess.Popen(cmd)
    return proc.wait()


def run_vllm(args, rows, version, started, cap, load_llm=None):
    params = object() if load_llm is not None else sampling(schema())
    kwargs = llm_kwargs(args.model, cap)
    print(f"loading {kwargs['model']} revision={kwargs['revision']} cap={cap:.3f}", flush=True)
    dropped = []
    while True:
        try:
            if load_llm is None:
                from vllm import LLM

                loader = LLM
            else:
                loader = load_llm
            llm = loader(**kwargs)
            break
        except TypeError as exc:
            message = str(exc)
            if "unexpected keyword argument" not in message:
                raise
            name = message.rsplit(" ", 1)[-1].strip("'\"")
            if name not in kwargs:
                raise
            drop_unsupported(kwargs, name)
            dropped.append(name)
            print(f"dropped unsupported argument {name}", flush=True)
    print("loaded", flush=True)
    clk = os.sysconf("SC_CLK_TCK")
    _, cpu0 = group_stats(os.getpid())
    peak_rss = 0
    done = 0
    limit = burst_limit_seconds(args.max_minutes)
    # Leave a few seconds so a healthy run can unload before the parent kills it.
    soft = started + max(1.0, limit - 5)
    run_id = ""
    manifest = Path(manifest_path(args.dst))
    if manifest.exists():
        run_id = json.loads(manifest.read_text(encoding="utf-8")).get("run_id") or ""
    mode = "a" if os.environ.get("N247_BURST_RESUME") == "1" else "w"
    try:
        with open(args.dst, mode, encoding="utf-8") as out:
            for start in range(0, len(rows), 32):
                if time.time() > soft:
                    break
                chunk = rows[start : start + 32]
                conversations = [
                    [
                        {"role": "system", "content": row.get("system", "")},
                        {"role": "user", "content": row.get("user", "")},
                    ]
                    for row in chunk
                ]
                try:
                    outputs = llm.chat(conversations, sampling_params=params, use_tqdm=False)
                except TypeError:
                    outputs = llm.chat(conversations, sampling_params=params)
                for row, output in zip(chunk, outputs):
                    text = output.outputs[0].text if output.outputs else ""
                    out.write(json.dumps(answer_line(row, text, version, run_id), ensure_ascii=False) + "\n")
                    done += 1
                out.flush()
                rss, _ = group_stats(os.getpid())
                peak_rss = max(peak_rss, rss)
    finally:
        del llm
        import gc

        gc.collect()
        try:
            import torch

            torch.cuda.empty_cache()
        except Exception:
            pass
    _, cpu1 = group_stats(os.getpid())
    wall = max(time.time() - started, 0.001)
    cpu_pct = ((cpu1 - cpu0) / clk) / wall * 100
    note = f"gpu_memory_utilization={cap:.3f}"
    if dropped:
        note += " dropped=" + ",".join(dropped)
    if done < len(rows):
        note += f" stopped={done}/{len(rows)}"
    finish(args.summary, started, done, False, "", note, version, peak_rss, cpu_pct, "ok")
    return 0


def worker(args):
    try:
        version = resolve_model(args)
        input_identity(args.src, version)
    except (ValueError, OSError, json.JSONDecodeError) as exc:
        sys.stderr.write(f"{exc}\n")
        return 2
    started = time.time()
    Path(args.dst).touch()
    rows = read_jsonl(args.src)
    if not rows:
        finish(args.summary, started, 0, False, "", "empty", version, 0, 0, "ok")
        return 0
    try:
        used, total, util = gpu0()
    except (OSError, subprocess.CalledProcessError, ValueError, IndexError) as exc:
        finish(args.summary, started, 0, True, "gpu_check_failed", str(exc)[:200], version, 0, 0, "skipped")
        return 0
    print(f"gpu0 used_mib={used:.0f} util_pct={util:.0f} total_mib={total:.0f}", flush=True)
    if not free_enough(used, util):
        finish(
            args.summary,
            started,
            0,
            True,
            "gpu_busy",
            f"gpu0 used_mib={used:.0f} util_pct={util:.0f}",
            version,
            0,
            0,
            "skipped",
        )
        return 0
    if os.environ.get("N247_BURST_TEST") == "1" and os.environ.get("N247_ENGINE_CMD"):
        code = run_fake_engine(args)
        if code != 0:
            finish(args.summary, started, count_lines(args.dst), False, "failed", f"engine exit {code}", version, 0, 0, "failed")
            return code or 1
        finish(args.summary, started, count_lines(args.dst), False, "", "test engine", version, 0, 0, "ok")
        return 0
    cap = memory_cap(total)
    return run_vllm(args, rows, version, started, cap)


def main(argv=None):
    args = parse_args(argv)
    worker_mode = os.environ.get("N247_BURST_WORKER") == "1"
    if worker_mode:
        # The parent may kill this process while libraries are still loading.
        # The output file has to exist before that, even if it is still empty.
        Path(args.dst).parent.mkdir(parents=True, exist_ok=True)
        Path(args.dst).touch()
    configure_environment()
    testing = os.environ.get("N247_BURST_TEST") == "1"
    before = set() if testing else snapshot_outside()
    if worker_mode:
        code = 1
        try:
            code = worker(args)
        except Exception as exc:
            sys.stderr.write(f"burst failed: {type(exc).__name__}: {exc}\n")
            try:
                version = resolve_model(args)
            except ValueError:
                version = ""
            try:
                finish(args.summary, time.time(), 0, False, "failed", f"{type(exc).__name__}: {exc}"[:200], version, 0, 0, "failed")
            except Exception:
                pass
            code = 1
        leak = 0 if testing else refuse_home_leaks(before)
        return code or leak
    code = supervise(args)
    leak = 0 if testing else refuse_home_leaks(before)
    return code or leak


if __name__ == "__main__":
    sys.exit(main())
