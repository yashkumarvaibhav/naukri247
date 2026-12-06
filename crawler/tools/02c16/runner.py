#!/usr/bin/env python3
"""Detached 02c-16 fast-admission runner.

The live command is `seeds verify` without `--count-tech`. This process holds
the shared crawl lock, writes an append-only checkpoint, and on resume skips
board attempts that this pilot already finished.
"""

from __future__ import annotations

import argparse
import csv
import hashlib
import json
import os
import subprocess
import sys
import time
from collections import Counter
from datetime import datetime, timedelta
from pathlib import Path
from zoneinfo import ZoneInfo

IST = ZoneInfo("Asia/Kolkata")
PILOT_SECONDS = 25 * 60
SLOT_BUFFER = timedelta(minutes=15)
SEED_FIELDS = [
    "company", "domain", "platform", "token", "tenant", "site", "wd",
    "india_based", "how_found", "inactive_reason",
]
STOP_STATUSES = {
    "challenged", "workday_challenge_stop", "forbidden", "http_403", "http_429",
}


def canonical_of(line: dict) -> str:
    if line.get("canonical_key"):
        return line["canonical_key"]
    board = line.get("Board") or {}
    how = line.get("HowFound") or line.get("how_found") or board.get("HowFound") or ""
    prefix = "02c-16|"
    if how.startswith(prefix):
        return how[len(prefix):]
    return ""


def read_jsonl(path: Path) -> list[dict]:
    if not path.exists():
        return []
    rows = []
    for line in path.read_text().splitlines():
        if line.strip():
            rows.append(json.loads(line))
    return rows


def append_jsonl(path: Path, row: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("a") as handle:
        handle.write(json.dumps(row, sort_keys=True) + "\n")
        handle.flush()
        os.fsync(handle.fileno())


def finished_keys(lines: list[dict]) -> set[str]:
    return {key for key in (canonical_of(line) for line in lines) if key}


def plan_remaining(members: list[dict], checkpoint_lines: list[dict], attempt_lines: list[dict]) -> tuple[list[dict], list[str]]:
    """Return live boards still unstarted, and keys started without a finish line.

    A finished checkpoint row is never requested again. An interrupted start is
    preserved and is not sent a second time.
    """
    finished = finished_keys(checkpoint_lines)
    started: list[str] = []
    for row in attempt_lines:
        key = row.get("canonical_key", "")
        if row.get("event") == "start" and key and key not in started:
            started.append(key)
    interrupted = [key for key in started if key not in finished]
    pending = [
        row for row in members
        if row["admission_mode"] == "live"
        and row["sample_member"] == "yes"
        and row["canonical_key"] not in finished
        and row["canonical_key"] not in interrupted
    ]
    return pending, interrupted


def classify_verify(line: dict) -> dict:
    status = line.get("Status") or ""
    detail = line.get("Detail") or ""
    tech = int(line.get("Tech") or 0)
    truncated = bool(line.get("Truncated"))
    stop = status in STOP_STATUSES or status.endswith("_cooldown") or "http_403" in detail or "http_429" in detail
    if status == "ok" and tech > 0:
        outcome, conclusive = "confirmed_eligible_witness", True
    elif status == "empty" and not truncated and "capped" not in detail:
        outcome, conclusive = "complete_empty", True
    elif status == "empty":
        outcome, conclusive = "deferred_capped", False
    elif status == "forbidden" or status.startswith("robots") or "http_401" in detail:
        outcome, conclusive = "disallowed_access", True
    elif "http_404" in detail:
        outcome, conclusive = "board_absent", True
    elif stop or status in {"challenged", "workday_challenge_stop"}:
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
        "pilot_outcome": outcome,
        "conclusive": conclusive,
        "stop_pilot": stop or status in {"challenged", "workday_challenge_stop"},
    }


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    digest.update(path.read_bytes())
    return digest.hexdigest()


def load_members(path: Path) -> list[dict]:
    with path.open(newline="") as handle:
        return list(csv.DictReader(handle))


def check_hashes(manifest: Path, seed: Path, hash_file: Path) -> None:
    expected = {}
    for line in hash_file.read_text().splitlines():
        digest, name = line.split(None, 1)
        expected[name.strip()] = digest
    found = {
        manifest.name: sha256_file(manifest),
        seed.name: sha256_file(seed),
    }
    for name, digest in found.items():
        if expected.get(name) != digest:
            raise SystemExit("immutable input hash mismatch for " + name)


def next_slot(now: datetime) -> datetime:
    now = now.astimezone(IST)
    for hour, minute in ((5, 30), (13, 30), (21, 30)):
        slot = now.replace(hour=hour, minute=minute, second=0, microsecond=0)
        if slot > now:
            return slot
    tomorrow = (now + timedelta(days=1)).replace(hour=5, minute=30, second=0, microsecond=0)
    return tomorrow


def slot_open(now: datetime) -> tuple[bool, str]:
    slot = next_slot(now)
    if now.astimezone(IST) >= slot - SLOT_BUFFER:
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
        if task in line or "02c16/runner.py" in line or "02c-16-fast-admission-pilot" in line:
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


def write_seed(path: Path, member: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("w", newline="") as handle:
        writer = csv.DictWriter(handle, fieldnames=SEED_FIELDS, lineterminator="\n")
        writer.writeheader()
        writer.writerow(seed_row(member))


def http_totals(path: Path) -> tuple[int, dict]:
    if not path.exists():
        return 0, {}
    data = json.loads(path.read_text())
    total = 0
    statuses: Counter = Counter()
    for metrics in data.values():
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
    # Non-empty placeholders stop the crawler env file from loading the
    # production database URL or the healthchecks ping into this process.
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
        "HowFound": member["how_found"],
    }


def mark(checkpoint: Path, row: dict) -> None:
    row = dict(row)
    row["recorded_at"] = datetime.now(IST).isoformat()
    append_jsonl(checkpoint, row)


def run(args: argparse.Namespace) -> int:
    root = Path(args.root)
    manifest = Path(args.manifest)
    seed = Path(args.seed)
    check_hashes(manifest, seed, Path(args.hashes))
    members = load_members(manifest)
    live_keys = [row["canonical_key"] for row in members if row["admission_mode"] == "live"]
    cached_keys = [row["canonical_key"] for row in members if row["admission_mode"] == "cached_reuse"]
    if set(live_keys) & set(cached_keys):
        raise SystemExit("a cached board is also queued live")
    root.mkdir(parents=True, exist_ok=True)
    status_path = root / "status.json"
    checkpoint = root / "checkpoint.jsonl"
    attempts = root / "attempts.jsonl"
    status = load_status(status_path)
    if status.get("state") == "running" and pid_alive(int(status.get("pid") or 0)) and int(status.get("pid") or 0) != os.getpid():
        print("runner already live")
        return 0

    now = datetime.now(IST)
    open_slot, slot_note = (True, "schedule check skipped") if args.skip_schedule else slot_open(now)
    if not open_slot:
        status.update({"state": "blocked", "blocker": slot_note, "ended_at": now.isoformat()})
        write_status(status_path, status)
        print(slot_note)
        return 0
    if not args.skip_pgrep:
        hits = other_crawlers(root)
        if hits:
            status.update({
                "state": "blocked",
                "blocker": "another naukri247 process is running",
                "processes": hits[:5],
                "ended_at": now.isoformat(),
            })
            write_status(status_path, status)
            print(status["blocker"])
            return 0

    lock_file = open(args.lock, "a")  # noqa: SIM115 — held until the process exits.
    try:
        import fcntl
        fcntl.flock(lock_file.fileno(), fcntl.LOCK_EX | fcntl.LOCK_NB)
    except OSError:
        status.update({
            "state": "blocked",
            "blocker": "shared crawl lock is held: " + args.lock,
            "ended_at": datetime.now(IST).isoformat(),
        })
        write_status(status_path, status)
        print(status["blocker"])
        return 0

    binary_sha = sha256_file(Path(args.binary)) if not args.dry_run else "dry-run"
    started = status.get("started_at") or datetime.now(IST).isoformat()
    status.update({
        "state": "running",
        "pid": os.getpid(),
        "started_at": started,
        "binary_sha256": status.get("binary_sha256") or binary_sha,
        "source_sha": args.source_sha,
        "input_manifest_sha256": sha256_file(manifest),
        "input_seed_sha256": sha256_file(seed),
        "next_slot": slot_note,
        "blocker": "",
    })
    write_status(status_path, status)

    existing = read_jsonl(checkpoint)
    present = finished_keys(existing)
    for member in members:
        if member["admission_mode"] == "cached_reuse" and member["canonical_key"] not in present:
            mark(checkpoint, cached_line(member))
            present.add(member["canonical_key"])

    pending, interrupted = plan_remaining(members, read_jsonl(checkpoint), read_jsonl(attempts))
    for key in interrupted:
        mark(checkpoint, {
            "canonical_key": key,
            "pilot_outcome": "interrupted",
            "conclusive": False,
            "admission_mode": "live",
            "requests": 0,
        })
    pending, interrupted = plan_remaining(members, read_jsonl(checkpoint), read_jsonl(attempts))
    if interrupted:
        raise SystemExit("interrupted keys were not preserved")

    deadline = datetime.fromisoformat(started) + timedelta(seconds=PILOT_SECONDS)
    stop_reason = ""
    for member in pending:
        now = datetime.now(IST)
        if not args.skip_schedule:
            open_slot, slot_note = slot_open(now)
            if not open_slot:
                stop_reason = slot_note
                status["state"] = "deferred_slot"
                break
        if now >= deadline:
            stop_reason = "25 minute pilot cap"
            status["state"] = "stopped_cap"
            for rest in pending[pending.index(member):]:
                if rest["canonical_key"] not in finished_keys(read_jsonl(checkpoint)):
                    mark(checkpoint, {
                        "canonical_key": rest["canonical_key"],
                        "platform": rest["platform"],
                        "pilot_outcome": "deferred_cap",
                        "conclusive": False,
                        "admission_mode": "live",
                        "requests": 0,
                    })
            break
        if execute_board(args, root, checkpoint, attempts, member, deadline) == "stop":
            stop_reason = "block or challenge"
            status["state"] = "stopped_block"
            for rest in pending[pending.index(member) + 1:]:
                if rest["canonical_key"] not in finished_keys(read_jsonl(checkpoint)):
                    mark(checkpoint, {
                        "canonical_key": rest["canonical_key"],
                        "platform": rest["platform"],
                        "pilot_outcome": "deferred_after_block",
                        "conclusive": False,
                        "admission_mode": "live",
                        "requests": 0,
                    })
            break
    else:
        status["state"] = "completed"
    status["ended_at"] = datetime.now(IST).isoformat()
    status["stop_reason"] = stop_reason
    status["pid"] = os.getpid()
    write_status(status_path, status)
    summary = summarize(root, members)
    (root / "summary.json").write_text(json.dumps(summary, indent=2, sort_keys=True) + "\n")
    print(json.dumps({"state": status["state"], "stop_reason": stop_reason, "attempted": summary["live_attempted"]}))
    return 0


def execute_board(args: argparse.Namespace, root: Path, checkpoint: Path, attempts: Path, member: dict, deadline: datetime) -> str:
    key = member["canonical_key"]
    batch = root / "batches" / ("%02d-%s" % (int(member["slot"]), key.replace("|", "_").replace(":", "-")))
    batch.mkdir(parents=True, exist_ok=True)
    write_seed(batch / "seed.csv", member)
    append_jsonl(attempts, {"event": "start", "canonical_key": key, "at": datetime.now(IST).isoformat()})
    report = batch / "verify.json"
    http_report = batch / "http.json"
    log_path = batch / "verify.log"
    before = checkpoint.stat().st_size if checkpoint.exists() else 0
    if args.dry_run:
        mark(checkpoint, {
            "canonical_key": key,
            "platform": member["platform"],
            "pilot_outcome": "dry_run",
            "conclusive": False,
            "admission_mode": "live",
            "requests": 0,
            "HowFound": member["how_found"],
        })
        return "continue"
    remaining = max(1, int((deadline - datetime.now(IST)).total_seconds()))
    if not args.skip_schedule:
        slot_left = int((next_slot(datetime.now(IST)) - SLOT_BUFFER - datetime.now(IST)).total_seconds())
        remaining = max(1, min(remaining, slot_left))
    command = [
        args.binary, "seeds", "verify",
        "--seed", str(batch / "seed.csv"),
        "--checkpoint", str(checkpoint),
        "--report", str(report),
        "--http-report", str(http_report),
        "--workers", "1",
    ]
    env = child_env(root / "robots-cache", args.env_file)
    with log_path.open("w") as log:
        try:
            proc = subprocess.run(
                command, cwd=args.workdir, env=env, stdout=log, stderr=subprocess.STDOUT,
                timeout=remaining, check=False,
            )
            code = proc.returncode
            timed_out = False
        except subprocess.TimeoutExpired:
            code = 124
            timed_out = True
    requests, statuses = http_totals(http_report)
    grew = checkpoint.exists() and checkpoint.stat().st_size > before
    if not grew:
        outcome = "interrupted" if timed_out or code != 0 else "deferred_inconclusive"
        mark(checkpoint, {
            "canonical_key": key,
            "platform": member["platform"],
            "pilot_outcome": outcome,
            "conclusive": False,
            "admission_mode": "live",
            "requests": requests,
            "exit_code": code,
            "http_statuses": statuses,
            "HowFound": member["how_found"],
        })
        return "stop" if any(code in statuses for code in ("403", "429")) else "continue"
    # The binary appended its own VerifyLine. Record the pilot classification
    # beside it only when that line did not already carry pilot_outcome.
    verify_lines = [row for row in read_jsonl(checkpoint) if canonical_of(row) == key and "pilot_outcome" not in row]
    if not verify_lines:
        return "continue"
    classified = classify_verify(verify_lines[-1])
    classified.update({
        "canonical_key": key,
        "platform": member["platform"],
        "admission_mode": "live",
        "requests": requests,
        "http_statuses": statuses,
        "exit_code": code,
        "HowFound": member["how_found"],
    })
    mark(checkpoint, classified)
    blocked = classified["stop_pilot"] or any(code in statuses for code in ("403", "429"))
    return "stop" if blocked else "continue"


def summarize(root: Path, members: list[dict]) -> dict:
    lines = read_jsonl(root / "checkpoint.jsonl")
    by_key: dict[str, dict] = {}
    for line in lines:
        key = canonical_of(line)
        if key:
            by_key[key] = line
    status = load_status(root / "status.json")
    started = status.get("started_at")
    ended = status.get("ended_at") or datetime.now(IST).isoformat()
    wall = 0
    if started:
        wall = max(0, int((datetime.fromisoformat(ended) - datetime.fromisoformat(started)).total_seconds()))
    platforms: dict[str, Counter] = {}
    requests = 0
    live_attempted = 0
    cached = 0
    witnesses = 0
    conclusive = 0
    for member in members:
        if member["sample_member"] != "yes":
            continue
        line = by_key.get(member["canonical_key"], {})
        outcome = line.get("pilot_outcome") or "not_run"
        bucket = platforms.setdefault(member["platform"], Counter())
        bucket[outcome] += 1
        bucket["evidence_" + member["evidence_band"]] += 1
        if member["admission_mode"] == "cached_reuse":
            cached += 1
            bucket["cached_reuse"] += 1
        elif outcome not in {"not_run", "deferred_cap", "deferred_after_block", "deferred_slot"}:
            live_attempted += 1
            bucket["live_attempted"] += 1
        if outcome == "confirmed_eligible_witness":
            witnesses += 1
            if member["admission_mode"] == "live":
                bucket["live_witness"] += 1
        requests += int(line.get("requests") or 0)
        if line.get("conclusive") is True or outcome in {
            "confirmed_eligible_witness", "complete_empty", "disallowed_access", "board_absent",
        }:
            conclusive += 1
            bucket["conclusive"] += 1
    hours = wall / 3600 if wall else 0
    return {
        "state": status.get("state"),
        "stop_reason": status.get("stop_reason", ""),
        "wall_seconds": wall,
        "requests": requests,
        "live_attempted": live_attempted,
        "cached_reuse": cached,
        "confirmed_eligible_witness": witnesses,
        "conclusive": conclusive,
        "attempted_boards_per_hour": (live_attempted / hours) if hours else None,
        "conclusive_decisions_per_hour": (conclusive / hours) if hours else None,
        "by_platform": {name: dict(counts) for name, counts in sorted(platforms.items())},
        "binary_sha256": status.get("binary_sha256"),
        "source_sha": status.get("source_sha"),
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
    parser.add_argument("--skip-schedule", action="store_true")
    parser.add_argument("--skip-pgrep", action="store_true")
    parser.add_argument("--dry-run", action="store_true")
    return parser.parse_args(argv)


def main(argv: list[str]) -> int:
    return run(parse_args(argv))


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
