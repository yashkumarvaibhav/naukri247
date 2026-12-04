"""Run the database-free seeds verifier with checkpoints on Mudit's server."""
import csv
import datetime as dt
from itertools import zip_longest
import json
import os
from pathlib import Path
import resource
import subprocess
import sys
import time
from zoneinfo import ZoneInfo


RUN = Path("run02b")
RECEIPTS = RUN / "receipts"
IST = ZoneInfo("Asia/Kolkata")
CAP = 3000
CHECKPOINT = RECEIPTS / "progress.jsonl"


def board_key(row):
    platform = row.get("platform", row.get("Platform", ""))
    token = row.get("token", row.get("Token", ""))
    site = row.get("site", row.get("Site", ""))
    return platform.lower(), token.lower(), (site or "Careers").lower() if platform == "zohorecruit" else ""


def safe_window():
    now = dt.datetime.now(IST)
    minute = now.hour * 60 + now.minute
    # The 05:30 slot has the same five-minute buffer as the afternoon slots.
    if any(hour * 60 + 25 <= minute < hour * 60 + 32 for hour in (5, 13, 21)):
        return False
    return subprocess.run(
        ["pgrep", "-x", "naukri247-crawl"], stdout=subprocess.DEVNULL, check=False
    ).returncode == 1


def saved_lines():
    for receipt in RECEIPTS.glob("*.json"):
        yield from json.loads(receipt.read_text())
    if CHECKPOINT.exists():
        with CHECKPOINT.open() as f:
            for line in f:
                yield json.loads(line)


def verify(candidate_file):
    resource.setrlimit(resource.RLIMIT_AS, (1_900_000 * 1024, 1_900_000 * 1024))
    if not safe_window():
        print("paused for scheduled crawl", flush=True)
        return
    RECEIPTS.mkdir(parents=True, exist_ok=True)
    saved = list(saved_lines())
    checked = {board_key(line["Board"]) for line in saved}
    with candidate_file.open(newline="") as f:
        reader = csv.DictReader(f)
        columns = reader.fieldnames
        queue = [row for row in reader if board_key(row) not in checked]
    queue = queue[: max(0, CAP - len(checked))]
    if not queue:
        print(f"checkpoint has {len(checked)} verified boards and no pending input", flush=True)
        return

    env = dict(os.environ, HOST_RPS="1", HOST_CONCURRENCY="1", GLOBAL_CONCURRENCY="8",
               HTTP_TIMEOUT_SECONDS="12", WORKDAY_MIN_GAP_MILLIS="2000",
               ROBOTS_CACHE_DIR=str((RUN / "robots").resolve()), GOMAXPROCS="2", GOMEMLIMIT="1200MiB")
    for var in ("NAUKRI247_ENV_FILE", "DATABASE_URL", "HEALTHCHECKS_PING_URL"):
        env.pop(var, None)
    # Keep each platform's discovery ranking, but service their independent
    # hosts together so slow family queues do not stall the entire inventory.
    by_platform = {}
    for row in queue:
        by_platform.setdefault(row["platform"], []).append(row)
    pending = RUN / "verify-pending.csv"
    with pending.open("w", newline="") as f:
        writer = csv.DictWriter(f, fieldnames=columns)
        writer.writeheader()
        for wave in zip_longest(*by_platform.values()):
            writer.writerows(row for row in wave if row is not None)

    next_start = max((line.get("RetryAtUnix", 0) for line in saved), default=0)
    while time.time() < next_start and safe_window():
        time.sleep(min(1, max(0, next_start - time.time())))
    if not safe_window():
        print("paused for scheduled crawl", flush=True)
        return
    print(f"{dt.datetime.now(IST).isoformat(timespec='seconds')} already_checked={len(checked)} pending={len(queue)}",
          flush=True)
    with (RUN / "verify-lines.log").open("a") as log:
        process = subprocess.Popen(
            [str(RUN / "bin" / "naukri247-verify-live"), "seeds", "verify", "--count-tech",
             "--seed", str(pending), "--workers", "24", "--checkpoint", str(CHECKPOINT)],
            env=env, stdout=log, stderr=subprocess.STDOUT,
        )
        while process.poll() is None:
            if not safe_window():
                process.terminate()
                process.wait(timeout=10)
                print("paused for scheduled crawl; completed boards are checkpointed", flush=True)
                return
            time.sleep(1)
    if process.returncode:
        raise SystemExit(f"verifier exited {process.returncode}; completed receipts remain valid")
    now_checked = {board_key(line["Board"]) for line in saved_lines()}
    if len(now_checked) != len(checked) + len(queue):
        raise SystemExit("verification checkpoint does not cover its input")
    print(f"{dt.datetime.now(IST).isoformat(timespec='seconds')} completed={len(now_checked)}", flush=True)


if __name__ == "__main__":
    verify(Path(sys.argv[1]))
