#!/usr/bin/env python3
"""Detached 02c-17 parallel board verification.

One `seeds verify` process per phase shares that process's HTTP client across
its board workers. The runner holds the crawl lock, skips completed and
in-flight identities, and tolerates a cut-off final checkpoint line.
"""

from __future__ import annotations

import argparse
import csv
import hashlib
import json
import os
import shutil
import signal
import subprocess
import sys
import time
from collections import Counter
from datetime import datetime, timedelta, timezone
from pathlib import Path

IST = timezone(timedelta(hours=5, minutes=30))
LIVE_SECONDS = 90 * 60
PHASE_SECONDS = 45 * 60
SLOT_BUFFER = timedelta(minutes=15)
PREFIX = "02c-17|"


def now_ist() -> datetime:
    return datetime.now(IST)


def canonical_of(line: dict) -> str:
    if line.get("canonical_key"):
        return line["canonical_key"]
    how = line.get("HowFound") or ""
    board = line.get("Board") or {}
    if not how:
        how = board.get("HowFound") or ""
    if how.startswith(PREFIX):
        return how[len(PREFIX):]
    return ""


def repair_partial_tail(path: Path) -> bool:
    """Drop a final line that was cut off before its newline."""
    if not path.exists():
        return False
    data = path.read_bytes()
    if not data or data.endswith(b"\n"):
        return False
    newline = data.rfind(b"\n")
    path.write_bytes(data[: newline + 1] if newline >= 0 else b"")
    return True


def read_jsonl(path: Path) -> list[dict]:
    if not path.exists():
        return []
    rows = []
    lines = path.read_text(errors="replace").splitlines()
    for index, line in enumerate(lines):
        if not line.strip():
            continue
        try:
            rows.append(json.loads(line))
        except json.JSONDecodeError:
            if index == len(lines) - 1:
                continue
            raise
    return rows


def append_jsonl(path: Path, row: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("a") as handle:
        handle.write(json.dumps(row, sort_keys=True, default=str) + "\n")
        handle.flush()
        os.fsync(handle.fileno())


def index_lines(lines: list[dict]) -> tuple[dict[str, dict], list[str]]:
    finished: dict[str, dict] = {}
    started: list[str] = []
    for line in lines:
        key = canonical_of(line)
        if not key:
            continue
        if line.get("event") == "start":
            started.append(key)
            continue
        finished[key] = line
    seen = set()
    inflight = []
    for key in started:
        if key not in finished and key not in seen:
            inflight.append(key)
            seen.add(key)
    return finished, inflight


def is_hard_stop(line: dict) -> bool:
    if line.get("event") == "start":
        return False
    status = line.get("Status") or ""
    detail = line.get("Detail") or ""
    if status in {"challenged", "workday_challenge_stop", "forbidden"}:
        return True
    if status.endswith("_cooldown"):
        return True
    blob = status + " " + detail
    return "http_403" in blob or "http_429" in blob


def classify_verify(line: dict) -> dict:
    status = line.get("Status") or ""
    detail = line.get("Detail") or ""
    tech = int(line.get("Tech") or 0)
    truncated = bool(line.get("Truncated"))
    hard = is_hard_stop(line)
    if status == "ok" and tech > 0:
        outcome, conclusive = "confirmed_eligible_witness", True
    elif status == "empty" and not truncated and "capped" not in detail:
        outcome, conclusive = "complete_empty", True
    elif status == "empty":
        outcome, conclusive = "deferred_capped", False
    elif status == "cancelled":
        outcome, conclusive = "deferred_inconclusive", False
    elif status == "forbidden" or status.startswith("robots") or "http_401" in detail:
        outcome, conclusive = "disallowed_access", True
    elif status == "http_404" or "http_404" in detail:
        outcome, conclusive = "board_absent", True
    elif hard:
        outcome, conclusive = "disallowed_access", True
    else:
        outcome, conclusive = "deferred_inconclusive", False
    return {
        "verify_status": status,
        "detail": detail[:300],
        "tech": tech,
        "india": int(line.get("India") or 0),
        "total": int(line.get("Total") or 0),
        "truncated": truncated,
        "requests": int(line.get("Requests") or 0),
        "duration_millis": int(line.get("DurationMillis") or 0),
        "pilot_outcome": outcome,
        "conclusive": conclusive,
        "stop_run": hard,
    }


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    digest.update(path.read_bytes())
    return digest.hexdigest()


def check_hashes(manifest: Path, hash_file: Path) -> None:
    directory = manifest.parent
    for line in hash_file.read_text().splitlines():
        if not line.strip():
            continue
        digest, name = line.split(None, 1)
        path = directory / name.strip()
        if not path.is_file() or sha256_file(path) != digest:
            raise SystemExit("immutable input hash mismatch for " + name.strip())


def load_members(path: Path) -> list[dict[str, str]]:
    with path.open(newline="") as handle:
        return list(csv.DictReader(handle))


def next_slot(moment: datetime) -> datetime:
    moment = moment.astimezone(IST)
    for hour, minute in ((5, 30), (13, 30), (21, 30)):
        slot = moment.replace(hour=hour, minute=minute, second=0, microsecond=0)
        if slot > moment:
            return slot
    return (moment + timedelta(days=1)).replace(hour=5, minute=30, second=0, microsecond=0)


def slot_open(moment: datetime) -> tuple[bool, str]:
    slot = next_slot(moment)
    if moment.astimezone(IST) >= slot - SLOT_BUFFER:
        return False, "inside 15 minutes of the next scheduled crawl at " + slot.isoformat()
    return True, slot.isoformat()


def other_crawlers(task_dir: Path) -> list[str]:
    try:
        proc = subprocess.run(["pgrep", "-af", "naukri247"], check=False, capture_output=True, text=True)
    except FileNotFoundError:
        return []
    if proc.returncode not in (0, 1):
        return ["pgrep failed"]
    task = str(task_dir)
    hits = []
    for line in proc.stdout.splitlines():
        if task in line or "02c17/runner.py" in line or "02c-17-parallel-board-verification" in line:
            continue
        hits.append(line[:200])
    return hits


def pid_alive(pid: int) -> bool:
    if pid <= 0:
        return False
    try:
        os.kill(pid, 0)
    except OSError:
        return False
    return True


def write_status(path: Path, payload: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(".tmp")
    temporary.write_text(json.dumps(payload, indent=2, sort_keys=True) + "\n")
    temporary.replace(path)


def load_status(path: Path) -> dict:
    if not path.exists():
        return {}
    return json.loads(path.read_text())


def seed_row(member: dict) -> dict[str, str]:
    return {
        "company": member["employer"],
        "domain": member["domain"],
        "platform": member["platform"],
        "token": member["token"],
        "tenant": member["tenant"],
        "site": member["site"],
        "wd": member["wd"],
        "india_based": "false",
        "how_found": member["how_found"],
        "inactive_reason": "",
    }


def write_seed(path: Path, members: list[dict]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    fields = list(seed_row(members[0]).keys()) if members else []
    with path.open("w", newline="") as handle:
        writer = csv.DictWriter(handle, fieldnames=fields, lineterminator="\n")
        writer.writeheader()
        for member in members:
            writer.writerow(seed_row(member))


def http_totals(path: Path) -> tuple[int, dict]:
    if not path.exists():
        return 0, {}
    data = json.loads(path.read_text())
    total = 0
    statuses: Counter = Counter()
    for metrics in data.values():
        if not isinstance(metrics, dict):
            continue
        total += int(metrics.get("Requests") or 0)
        for code, count in (metrics.get("Statuses") or {}).items():
            statuses[str(code)] += int(count)
    return total, dict(statuses)


def child_env(robots_dir: Path, env_file: str) -> dict[str, str]:
    env = os.environ.copy()
    env["GOMAXPROCS"] = "2"
    env["GOMEMLIMIT"] = "768MiB"
    env["GLOBAL_CONCURRENCY"] = "16"
    env["HOST_CONCURRENCY"] = "2"
    env["HOST_RPS"] = "1"
    env["WORKDAY_PAGE_CAP"] = "100"
    env["HTTP_TIMEOUT_SECONDS"] = "60"
    env["ROBOTS_CACHE_DIR"] = str(robots_dir)
    env["DATABASE_URL"] = "postgres://pilot:pilot@127.0.0.1:1/pilot?sslmode=disable"
    env["HEALTHCHECKS_PING_URL"] = "disabled"
    env.pop("NAUKRI247_WBA_KEY_FILE", None)
    if env_file:
        env["NAUKRI247_ENV_FILE"] = env_file
    else:
        env.pop("NAUKRI247_ENV_FILE", None)
    return env


def cached_line(member: dict) -> dict:
    return {
        "canonical_key": member["canonical_key"],
        "platform": member["platform"],
        "admission_mode": "cached_reuse",
        "pilot_outcome": member["receipt_outcome"],
        "conclusive": member["receipt_outcome"] in {
            "confirmed_eligible_witness", "complete_empty", "disallowed_access", "board_absent",
        },
        "evidence_band": member["evidence_band"],
        "receipt_detail": member["receipt_detail"],
        "requests": 0,
        "duration_millis": 0,
        "HowFound": member["how_found"],
    }


def mark(checkpoint: Path, row: dict) -> None:
    row = dict(row)
    row["recorded_at"] = now_ist().isoformat()
    append_jsonl(checkpoint, row)


def process_tree(pid: int) -> list[int]:
    children: dict[int, list[int]] = {}
    proc = Path("/proc")
    if not proc.is_dir():
        return [pid]
    for entry in proc.iterdir():
        if not entry.name.isdigit():
            continue
        try:
            stat = (entry / "stat").read_text()
            end = stat.rfind(")")
            fields = stat[end + 2:].split()
            parent = int(fields[1])
        except (OSError, IndexError, ValueError):
            continue
        children.setdefault(parent, []).append(int(entry.name))
    found = []
    stack = [pid]
    while stack:
        current = stack.pop()
        found.append(current)
        stack.extend(children.get(current, []))
    return found


def sample_tree(pid: int) -> tuple[int, int]:
    rss = 0
    cpu = 0
    for current in process_tree(pid):
        try:
            status = Path("/proc/%s/status" % current).read_text()
            stat = Path("/proc/%s/stat" % current).read_text()
        except OSError:
            continue
        for line in status.splitlines():
            if line.startswith("VmRSS:"):
                rss += int(line.split()[1])
                break
        end = stat.rfind(")")
        fields = stat[end + 2:].split()
        cpu += int(fields[11]) + int(fields[12])
    return rss, cpu


def classify_existing(checkpoint: Path, phase: str) -> bool:
    """Append an outcome for a verify line that was durable before classification."""
    finished, _ = index_lines(read_jsonl(checkpoint))
    hard = False
    for key, line in list(finished.items()):
        if line.get("pilot_outcome") or "Status" not in line:
            continue
        classified = classify_verify(line)
        classified.update({
            "canonical_key": key,
            "platform": (line.get("Board") or {}).get("Platform") or "",
            "admission_mode": "live",
            "phase": phase or line.get("phase") or "",
            "HowFound": (line.get("Board") or {}).get("HowFound") or "",
        })
        mark(checkpoint, classified)
        hard = hard or classified["stop_run"]
    return hard


def finalize_checkpoint(checkpoint: Path, members: list[dict], phase: str, reason: str) -> str:
    """Classify new verify lines and defer boards this phase did not finish."""
    repair_partial_tail(checkpoint)
    hard = classify_existing(checkpoint, phase)
    finished, inflight = index_lines(read_jsonl(checkpoint))
    for key in inflight:
        mark(checkpoint, {
            "canonical_key": key,
            "pilot_outcome": "interrupted",
            "conclusive": False,
            "admission_mode": "live",
            "phase": phase,
            "requests": 0,
        })
    finished, _ = index_lines(read_jsonl(checkpoint))
    outcome = "deferred_after_block" if hard else reason
    for member in members:
        key = member["canonical_key"]
        if key in finished:
            continue
        mark(checkpoint, {
            "canonical_key": key,
            "platform": member["platform"],
            "pilot_outcome": outcome if outcome else "deferred_inconclusive",
            "conclusive": False,
            "admission_mode": "live",
            "phase": phase,
            "requests": 0,
        })
    if hard:
        return "block"
    if reason:
        return "cap"
    return "ok"


def execute_phase(args: argparse.Namespace, root: Path, checkpoint: Path, members: list[dict], workers: int, phase: str, deadline: datetime) -> str:
    if not members:
        return "ok"
    phase_dir = root / "phases" / phase
    phase_dir.mkdir(parents=True, exist_ok=True)
    seed_path = phase_dir / "seed.csv"
    write_seed(seed_path, members)
    allowed = set()
    with Path(args.seed).open(newline="") as handle:
        allowed = {row["how_found"] for row in csv.DictReader(handle)}
    phase_found = {member["how_found"] for member in members}
    if not phase_found <= allowed:
        raise SystemExit("phase seed is not a subset of the frozen live seed")
    report = phase_dir / "verify.json"
    http_report = phase_dir / "http.json"
    log_path = phase_dir / "verify.log"
    command = [
        args.binary, "seeds", "verify",
        "--seed", str(seed_path),
        "--checkpoint", str(checkpoint),
        "--report", str(report),
        "--http-report", str(http_report),
        "--workers", str(workers),
    ]
    if args.apply_host_limits:
        if shutil.which("taskset") is None or shutil.which("nice") is None:
            raise SystemExit("taskset and nice are required for a limited live run")
        command = ["taskset", "-c", "0,1", "nice", "-n", "19", *command]
    if args.dry_run:
        for member in members:
            mark(checkpoint, {
                "canonical_key": member["canonical_key"],
                "platform": member["platform"],
                "pilot_outcome": "dry_run",
                "conclusive": False,
                "admission_mode": "live",
                "phase": phase,
                "requests": 0,
                "HowFound": member["how_found"],
            })
        return "ok"
    offset = checkpoint.stat().st_size if checkpoint.exists() else 0
    pending_bytes = b""
    env = child_env(root / "robots-cache", args.env_file)
    started = time.monotonic()
    resources = root / "resources.jsonl"
    with log_path.open("w") as log:
        proc = subprocess.Popen(
            command, cwd=args.workdir, env=env, stdout=log, stderr=subprocess.STDOUT,
            start_new_session=True,
        )
        reason = ""
        watcher_hard = False
        last_cpu = None
        last_wall = started
        next_sample = started
        clocks = os.sysconf("SC_CLK_TCK") if hasattr(os, "sysconf") else 100
        while proc.poll() is None:
            moment = now_ist()
            if moment >= deadline:
                reason = "phase or aggregate cap"
                _stop_process(proc)
                break
            watcher_hard, offset, pending_bytes = read_new_stops(checkpoint, offset, pending_bytes)
            if watcher_hard:
                _stop_process(proc)
                break
            if time.monotonic() >= next_sample:
                rss, cpu = sample_tree(proc.pid)
                wall = time.monotonic()
                percent = None
                if last_cpu is not None and wall > last_wall and clocks:
                    percent = ((cpu - last_cpu) / clocks) / (wall - last_wall) * 100
                last_cpu, last_wall = cpu, wall
                append_jsonl(resources, {
                    "at": moment.isoformat(),
                    "phase": phase,
                    "pid": proc.pid,
                    "rss_kb": rss,
                    "cpu_percent": percent,
                })
                next_sample = wall + 2
            time.sleep(0.2)
        try:
            proc.wait(timeout=20)
        except subprocess.TimeoutExpired:
            _stop_process(proc, signal.SIGKILL)
            proc.wait(timeout=10)
    elapsed = round(time.monotonic() - started, 3)
    requests, statuses = http_totals(http_report)
    append_jsonl(root / "phases.jsonl", {
        "phase": phase,
        "workers": workers,
        "boards": len(members),
        "wall_seconds": elapsed,
        "http_requests": requests,
        "http_statuses": statuses,
        "exit_code": proc.returncode,
    })
    if watcher_hard:
        finalize_checkpoint(checkpoint, members, phase, "deferred_after_block")
        return "block"
    if reason:
        return finalize_checkpoint(checkpoint, members, phase, "deferred_cap")
    return finalize_checkpoint(checkpoint, members, phase, "")


def _stop_process(proc: subprocess.Popen, sig: int = signal.SIGTERM) -> None:
    try:
        os.killpg(proc.pid, sig)
    except OSError:
        try:
            proc.send_signal(sig)
        except OSError:
            return


def read_new_stops(checkpoint: Path, offset: int, pending: bytes) -> tuple[bool, int, bytes]:
    """Read newly durable checkpoint bytes. A partial tail stays pending."""
    if not checkpoint.exists():
        return False, offset, pending
    with checkpoint.open("rb") as handle:
        handle.seek(offset)
        data = handle.read()
    offset += len(data)
    parts = (pending + data).split(b"\n")
    pending = parts[-1]
    for raw in parts[:-1]:
        if not raw.strip():
            continue
        try:
            row = json.loads(raw)
        except json.JSONDecodeError:
            continue
        if is_hard_stop(row):
            return True, offset, pending
    return False, offset, pending


def run(args: argparse.Namespace) -> int:
    if not args.dry_run and not args.skip_host_limits and not args.apply_host_limits:
        raise SystemExit("refusing a live run without the two-core host limit")
    root = Path(args.root)
    manifest_path = Path(args.manifest)
    check_hashes(manifest_path, Path(args.hashes))
    members = load_members(manifest_path)
    live = [row for row in members if row["admission_mode"] == "live" and row["sample_member"] == "yes"]
    cached = [row for row in members if row["admission_mode"] == "cached_reuse"]
    if set(row["canonical_key"] for row in live) & set(row["canonical_key"] for row in cached):
        raise SystemExit("a cached board is also queued live")
    phases = {row["phase"] for row in live}
    if not phases <= {"w4", "w8"}:
        raise SystemExit("live phase is not w4 or w8")
    by_phase: dict[str, set[str]] = {"w4": set(), "w8": set()}
    for row in live:
        by_phase[row["phase"]].add(row["canonical_key"])
    if by_phase["w4"] & by_phase["w8"]:
        raise SystemExit("a board is in both phases")
    root.mkdir(parents=True, exist_ok=True)
    status_path = root / "status.json"
    checkpoint = root / "checkpoint.jsonl"
    status = load_status(status_path)
    if status.get("state") == "running" and pid_alive(int(status.get("pid") or 0)) and int(status.get("pid") or 0) != os.getpid():
        print("runner already live")
        return 0
    moment = now_ist()
    open_slot, slot_note = (True, "schedule check skipped") if args.skip_schedule else slot_open(moment)
    if not open_slot:
        write_status(status_path, {"state": "blocked", "blocker": slot_note, "ended_at": moment.isoformat()})
        print(slot_note)
        return 0
    if not args.skip_pgrep:
        hits = other_crawlers(root)
        if hits:
            write_status(status_path, {
                "state": "blocked",
                "blocker": "another naukri247 process is running",
                "processes": hits[:5],
                "ended_at": moment.isoformat(),
            })
            print("another naukri247 process is running")
            return 0
    lock_file = open(args.lock, "a")  # noqa: SIM115 — held until this process exits.
    try:
        import fcntl
        fcntl.flock(lock_file.fileno(), fcntl.LOCK_EX | fcntl.LOCK_NB)
    except OSError:
        write_status(status_path, {
            "state": "blocked",
            "blocker": "shared crawl lock is held: " + args.lock,
            "ended_at": now_ist().isoformat(),
        })
        print("shared crawl lock is held")
        return 0
    binary_sha = sha256_file(Path(args.binary)) if not args.dry_run and Path(args.binary).is_file() else "dry-run"
    started = status.get("started_at") or now_ist().isoformat()
    status.update({
        "state": "running",
        "pid": os.getpid(),
        "started_at": started,
        "binary_sha256": status.get("binary_sha256") or binary_sha,
        "source_sha": args.source_sha,
        "input_manifest_sha256": sha256_file(manifest_path),
        "next_slot": slot_note,
        "blocker": "",
    })
    write_status(status_path, status)
    repair_partial_tail(checkpoint)
    finished, inflight = index_lines(read_jsonl(checkpoint))
    for key in inflight:
        mark(checkpoint, {
            "canonical_key": key,
            "pilot_outcome": "interrupted",
            "conclusive": False,
            "admission_mode": "live",
            "requests": 0,
        })
    finished, inflight = index_lines(read_jsonl(checkpoint))
    if inflight:
        raise SystemExit("in-flight identities were not preserved")
    stop_reason = ""
    state = "completed"
    if classify_existing(checkpoint, ""):
        state = "stopped_block"
        stop_reason = "block or challenge recorded before this start"
    for member in cached:
        if member["canonical_key"] not in finished:
            mark(checkpoint, cached_line(member))
    aggregate_deadline = datetime.fromisoformat(started) + timedelta(seconds=args.live_seconds)
    for phase, workers in (("w4", 4), ("w8", 8)):
        repair_partial_tail(checkpoint)
        finished, _ = index_lines(read_jsonl(checkpoint))
        pending = [
            row for row in live
            if row["phase"] == phase and row["canonical_key"] not in finished
        ]
        moment = now_ist()
        if not args.skip_schedule:
            open_slot, slot_note = slot_open(moment)
        else:
            open_slot = True
        if not open_slot or moment >= aggregate_deadline or state != "completed":
            reason = "deferred_slot" if not open_slot else ("deferred_after_block" if state == "stopped_block" else "deferred_cap")
            for member in pending:
                if member["canonical_key"] not in finished:
                    mark(checkpoint, {
                        "canonical_key": member["canonical_key"],
                        "platform": member["platform"],
                        "pilot_outcome": reason,
                        "conclusive": False,
                        "admission_mode": "live",
                        "phase": phase,
                        "requests": 0,
                    })
            if not open_slot:
                state = "deferred_slot"
                stop_reason = slot_note
            elif state != "stopped_block":
                state = "stopped_cap"
                stop_reason = stop_reason or "90 minute live cap"
            continue
        phase_deadline = min(
            moment + timedelta(seconds=args.phase_seconds),
            aggregate_deadline,
        )
        if not args.skip_schedule:
            phase_deadline = min(phase_deadline, next_slot(moment) - SLOT_BUFFER)
        result = execute_phase(args, root, checkpoint, pending, workers, phase, phase_deadline)
        if result == "block":
            state = "stopped_block"
            stop_reason = "block or challenge"
        elif result == "cap" and phase == "w8":
            state = "stopped_cap"
            stop_reason = stop_reason or "phase cap"
    status["state"] = state
    status["ended_at"] = now_ist().isoformat()
    status["stop_reason"] = stop_reason
    status["pid"] = os.getpid()
    summary = summarize(root, members)
    status["peak_rss_kb"] = summary.get("peak_rss_kb")
    status["peak_cpu_percent"] = summary.get("peak_cpu_percent")
    write_status(status_path, status)
    (root / "summary.json").write_text(json.dumps(summary, indent=2, sort_keys=True) + "\n")
    print(json.dumps({
        "state": state,
        "stop_reason": stop_reason,
        "live_attempted": summary["live_attempted"],
        "live_conclusive": summary["live_conclusive"],
    }))
    return 0


def summarize(root: Path, members: list[dict]) -> dict:
    finished, _ = index_lines(read_jsonl(root / "checkpoint.jsonl"))
    phases = read_jsonl(root / "phases.jsonl")
    resources = read_jsonl(root / "resources.jsonl")
    peak_rss = max((int(row.get("rss_kb") or 0) for row in resources), default=0)
    peak_cpu = max((float(row["cpu_percent"]) for row in resources if row.get("cpu_percent") is not None), default=0)
    wall = sum(float(row.get("wall_seconds") or 0) for row in phases)
    http_requests = sum(int(row.get("http_requests") or 0) for row in phases)
    platforms: dict[str, dict] = {}
    live_attempted = 0
    live_conclusive = 0
    reused = 0
    counts: Counter = Counter()
    for member in members:
        if member.get("sample_member") != "yes":
            continue
        line = finished.get(member["canonical_key"], {})
        outcome = line.get("pilot_outcome") or "not_run"
        mode = member["admission_mode"]
        if mode == "cached_reuse":
            reused += 1
            counts["reused_" + (outcome or "unrecorded")] += 1
            continue
        phase = member.get("phase") or line.get("phase") or ""
        bucket = platforms.setdefault(member["platform"], {
            "phase_w4": Counter(), "phase_w8": Counter(), "requests": 0, "duration_millis": 0,
        })
        side = "phase_w4" if phase == "w4" else "phase_w8" if phase == "w8" else ""
        if side:
            bucket[side][outcome] += 1
        bucket["requests"] += int(line.get("requests") or 0)
        bucket["duration_millis"] += int(line.get("duration_millis") or 0)
        counts[outcome] += 1
        if outcome not in {"not_run", "deferred_cap", "deferred_after_block", "deferred_slot"}:
            live_attempted += 1
        if line.get("conclusive") is True or outcome in {
            "confirmed_eligible_witness", "complete_empty", "disallowed_access", "board_absent",
        }:
            live_conclusive += 1
    hours = wall / 3600 if wall else 0
    encoded = {}
    for name, bucket in sorted(platforms.items()):
        encoded[name] = {
            "requests": bucket["requests"],
            "duration_millis": bucket["duration_millis"],
            "w4": dict(bucket["phase_w4"]),
            "w8": dict(bucket["phase_w8"]),
        }
    return {
        "wall_seconds": round(wall, 3),
        "http_requests": http_requests,
        "live_attempted": live_attempted,
        "live_conclusive": live_conclusive,
        "reused_not_requested": reused,
        "live_outcomes": dict(counts),
        "attempted_boards_per_hour": (live_attempted / hours) if hours else None,
        "conclusive_boards_per_hour": (live_conclusive / hours) if hours else None,
        "by_platform": encoded,
        "phases": phases,
        "peak_rss_kb": peak_rss,
        "peak_cpu_percent": round(peak_cpu, 2),
        "binary_sha256": load_status(root / "status.json").get("binary_sha256"),
    }


def parse_args(argv: list[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser()
    parser.add_argument("--root", required=True)
    parser.add_argument("--manifest", required=True)
    parser.add_argument("--seed", required=True)
    parser.add_argument("--hashes", required=True)
    parser.add_argument("--binary", required=True)
    parser.add_argument("--lock", required=True)
    parser.add_argument("--workdir", default=".")
    parser.add_argument("--env-file", default="")
    parser.add_argument("--source-sha", default="")
    parser.add_argument("--live-seconds", type=int, default=LIVE_SECONDS)
    parser.add_argument("--phase-seconds", type=int, default=PHASE_SECONDS)
    parser.add_argument("--skip-schedule", action="store_true")
    parser.add_argument("--skip-pgrep", action="store_true")
    parser.add_argument("--skip-host-limits", action="store_true")
    parser.add_argument("--apply-host-limits", action="store_true")
    parser.add_argument("--dry-run", action="store_true")
    return parser.parse_args(argv)


def main(argv: list[str]) -> int:
    return run(parse_args(argv))


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
