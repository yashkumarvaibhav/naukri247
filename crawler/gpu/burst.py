#!/usr/bin/env python3
"""Classify a JSONL of prompts on GPU 0, then exit.

CR-15: one A100, and only when it is idle. The process caps memory, unloads
before it exits, and writes a summary the crawler stores. Model files and
caches stay under N247_HOME. Nothing here is committed to git.
"""

import argparse
import json
import os
import subprocess
import sys
import time
from pathlib import Path

HOME = os.environ.get("N247_HOME") or os.path.expanduser("~/Crypto_Paper_2/naukri247")
if not HOME.rstrip("/").endswith("naukri247"):
    sys.exit("refusing to run outside the naukri247 folder")

os.environ["N247_HOME"] = HOME
os.environ["CUDA_VISIBLE_DEVICES"] = "0"
os.environ["HF_HOME"] = os.path.join(HOME, "hf")
os.environ["HUGGINGFACE_HUB_CACHE"] = os.path.join(HOME, "hf", "hub")
os.environ["TRANSFORMERS_CACHE"] = os.path.join(HOME, "hf", "transformers")
os.environ["VLLM_CACHE_ROOT"] = os.path.join(HOME, "cache", "vllm")
os.environ["XDG_CACHE_HOME"] = os.path.join(HOME, "cache")
os.environ["XDG_CONFIG_HOME"] = os.path.join(HOME, "xdg-config")
os.environ["TMPDIR"] = os.path.join(HOME, "tmp")
os.environ["HF_HUB_DISABLE_TELEMETRY"] = "1"
os.environ["HF_HUB_DISABLE_XET"] = "1"
# The multiprocess V1 engine hung after the weights loaded on this host.
# In-process eager mode finishes the burst and still releases the card on exit.
os.environ["VLLM_ENABLE_V1_MULTIPROCESSING"] = "0"
os.environ["PYTHONUNBUFFERED"] = "1"
# Same redirects as env.sh. Libraries must not fall back to the home directory.
os.environ["UV_CACHE_DIR"] = os.path.join(HOME, "cache", "uv")
os.environ["UV_PYTHON_INSTALL_DIR"] = os.path.join(HOME, "python")
os.environ["UV_TOOL_DIR"] = os.path.join(HOME, "cache", "uv-tools")
os.environ["XDG_DATA_HOME"] = os.path.join(HOME, "xdg-data")
os.environ["PIP_CACHE_DIR"] = os.path.join(HOME, "cache", "pip")
os.environ["TRITON_HOME"] = os.path.join(HOME, "cache", "triton-home")
os.environ["TRITON_CACHE_DIR"] = os.path.join(HOME, "cache", "triton")
os.environ["FLASHINFER_WORKSPACE_BASE"] = os.path.join(HOME, "cache")
os.environ["TORCH_HOME"] = os.path.join(HOME, "cache", "torch")
os.environ["TORCHINDUCTOR_CACHE_DIR"] = os.path.join(HOME, "cache", "torchinductor")
os.environ["CUDA_CACHE_PATH"] = os.path.join(HOME, "cache", "nv-compute")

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
    os.path.join(HOME, "logs"),
    os.path.join(HOME, "out"),
):
    os.makedirs(path, exist_ok=True)

try:
    os.nice(19)
except OSError:
    pass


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


OUTSIDE_BEFORE = snapshot_outside()


def outside_leaks():
    return sorted(snapshot_outside() - OUTSIDE_BEFORE)


def refuse_home_leaks():
    leaks = outside_leaks()
    if not leaks:
        return 0
    sys.stderr.write(f"cache leaked outside naukri247: {len(leaks)} new paths\n")
    for path in leaks[:30]:
        sys.stderr.write(path + "\n")
    return 1


def gpu0():
    """Memory and utilisation of physical GPU 0. Never queries GPU 1."""
    out = subprocess.check_output(
        [
            "nvidia-smi",
            "--id=0",
            "--query-gpu=memory.used,memory.total,utilization.gpu",
            "--format=csv,noheader,nounits",
        ],
        text=True,
    ).strip()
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
    log = os.path.join(HOME, "logs", "classify.log")
    with open(log, "a", encoding="utf-8") as handle:
        handle.write(
            "items={items} gpu_min={gpu_min:.2f} per_min={per_min:.2f} "
            "cpu_pct={cpu:.1f} rss_kb={rss} skipped={skipped} reason={reason}\n".format(
                items=payload["items"],
                gpu_min=payload["gpu_seconds"] / 60,
                per_min=payload["items_per_minute"],
                cpu=payload["host_cpu_pct"],
                rss=payload["host_rss_kb"],
                skipped=int(payload["skipped"]),
                reason=payload.get("skip_reason") or "-",
            )
        )
    print(
        "burst items={items} gpu_seconds={gpu:.1f} per_min={per:.2f} "
        "cpu_pct={cpu:.1f} rss_kb={rss} skipped={skipped}".format(
            items=payload["items"],
            gpu=payload["gpu_seconds"],
            per=payload["items_per_minute"],
            cpu=payload["host_cpu_pct"],
            rss=payload["host_rss_kb"],
            skipped=str(payload["skipped"]).lower(),
        )
    )


def finish(path, started, items, skipped, reason, notes, model_version, rss, cpu_pct):
    finished = time.time()
    seconds = max(0.0, finished - started)
    per_min = (items / (seconds / 60)) if seconds > 0 and items else 0.0
    payload = {
        "started_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(started)),
        "finished_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(finished)),
        "model_version": model_version,
        "skipped": skipped,
        "skip_reason": reason,
        "items": items,
        "gpu_seconds": round(seconds, 2),
        "items_per_minute": round(per_min, 2),
        "host_cpu_pct": round(cpu_pct, 1),
        "host_rss_kb": int(rss),
        "notes": notes,
    }
    write_summary(path, payload)


def main():
    parser = argparse.ArgumentParser(description="CR-15 classify burst on GPU 0")
    parser.add_argument("--in", dest="src", required=True)
    parser.add_argument("--out", dest="dst", required=True)
    parser.add_argument("--summary", required=True)
    parser.add_argument("--model", default="Qwen/Qwen2.5-14B-Instruct-AWQ")
    parser.add_argument("--model-version", default="")
    parser.add_argument("--max-minutes", type=float, default=60)
    args = parser.parse_args()
    version = args.model_version or args.model
    started = time.time()
    rows = read_jsonl(args.src)
    if not rows:
        finish(args.summary, started, 0, False, "", "empty", version, 0, 0)
        return 0
    try:
        used, total, util = gpu0()
    except (OSError, subprocess.CalledProcessError, ValueError) as exc:
        finish(args.summary, started, 0, True, "gpu_check_failed", str(exc)[:200], version, 0, 0)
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
        )
        return 0

    from vllm import LLM

    cap = memory_cap(total)
    params = sampling(schema())
    kwargs = {
        "model": args.model,
        "tensor_parallel_size": 1,
        "gpu_memory_utilization": cap,
        "max_model_len": 5120,
        "enable_prefix_caching": True,
        "enforce_eager": True,
        "download_dir": os.environ["HF_HOME"],
        "trust_remote_code": False,
    }
    if "awq" in args.model.lower():
        kwargs["quantization"] = "awq"
    print(f"loading {args.model} cap={cap:.3f}", flush=True)
    # vLLM drops constructor arguments between releases. HF_HOME already
    # pins the download, so an unknown cache argument is safe to skip.
    dropped = []
    while True:
        try:
            llm = LLM(**kwargs)
            break
        except TypeError as exc:
            message = str(exc)
            if "unexpected keyword argument" not in message:
                raise
            name = message.rsplit(" ", 1)[-1].strip("'\"")
            if name not in kwargs:
                raise
            kwargs.pop(name)
            dropped.append(name)
            print(f"dropped unsupported argument {name}", flush=True)
    print("loaded", flush=True)
    clk = os.sysconf("SC_CLK_TCK")
    _, cpu0 = group_stats(os.getpid())
    peak_rss = 0
    done = 0
    limit = args.max_minutes * 60
    # Leave a couple of minutes to unload inside the 60 minute cap.
    deadline = started + max(30, limit - 120)
    try:
        with open(args.dst, "w", encoding="utf-8") as out:
            for start in range(0, len(rows), 32):
                if time.time() > deadline:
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
                    line = {"description_hash": row.get("description_hash", ""), "text": text}
                    if "id" in row:
                        line["id"] = row["id"]
                    out.write(json.dumps(line, ensure_ascii=False) + "\n")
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
    finish(args.summary, started, done, False, "", note, version, peak_rss, cpu_pct)
    return 0


if __name__ == "__main__":
    code = 1
    try:
        code = main()
    except Exception as exc:
        # The card must not stay loaded if startup fails after the check.
        sys.stderr.write(f"burst failed: {type(exc).__name__}: {exc}\n")
        code = 1
    leak = refuse_home_leaks()
    sys.exit(code or leak)
