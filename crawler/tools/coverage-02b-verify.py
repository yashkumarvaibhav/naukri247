"""Run the database-free seeds verifier in resumable batches on Mudit's server."""
import csv
import datetime as dt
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
BATCH = 48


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
    return [
        line
        for receipt in RECEIPTS.glob("*.json")
        for line in json.loads(receipt.read_text())
    ]


def verify(candidate_file):
    resource.setrlimit(resource.RLIMIT_AS, (1_900_000 * 1024, 1_900_000 * 1024))
    if not safe_window():
        print("paused for scheduled crawl", flush=True)
        return
    RECEIPTS.mkdir(parents=True, exist_ok=True)
    saved = saved_lines()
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
               HTTP_TIMEOUT_SECONDS="30", WORKDAY_MIN_GAP_MILLIS="2000",
               ROBOTS_CACHE_DIR=str((RUN / "robots").resolve()), GOMAXPROCS="2", GOMEMLIMIT="1200MiB")
    for var in ("NAUKRI247_ENV_FILE", "DATABASE_URL", "HEALTHCHECKS_PING_URL"):
        env.pop(var, None)
    batch_file = RUN / "verify-batch.csv"
    temp_receipt = RUN / "verify-batch.json"
    next_start = max((line.get("RetryAtUnix", 0) for line in saved), default=0)
    for offset in range(0, len(queue), BATCH):
        while time.time() < next_start and safe_window():
            time.sleep(min(1, max(0, next_start - time.time())))
        if not safe_window():
            print("paused for scheduled crawl", flush=True)
            return
        batch = queue[offset:offset + BATCH]
        with batch_file.open("w", newline="") as f:
            writer = csv.DictWriter(f, fieldnames=columns)
            writer.writeheader()
            writer.writerows(batch)
        temp_receipt.unlink(missing_ok=True)
        with (RUN / "verify-lines.log").open("a") as log:
            process = subprocess.Popen(
                [str(RUN / "bin" / "naukri247-verify"), "seeds", "verify", "--count-tech",
                 "--seed", str(batch_file), "--report", str(temp_receipt)],
                env=env, stdout=log, stderr=subprocess.STDOUT,
            )
            while process.poll() is None:
                if not safe_window():
                    process.terminate()
                    process.wait(timeout=10)
                    print("paused for scheduled crawl; incomplete batch will resume", flush=True)
                    return
                time.sleep(1)
        if process.returncode:
            raise SystemExit(f"verifier exited {process.returncode}; completed receipts remain valid")
        lines = json.loads(temp_receipt.read_text())
        if {board_key(line["Board"]) for line in lines} != {board_key(row) for row in batch}:
            raise SystemExit("verification receipt does not cover its input batch")
        filename = dt.datetime.now(IST).strftime("%Y%m%d-%H%M%S-%f.json")
        temp_receipt.rename(RECEIPTS / filename)
        checked.update(board_key(line["Board"]) for line in lines)
        ok = sum(line["Status"] == "ok" for line in lines)
        print(f"{dt.datetime.now(IST).isoformat(timespec='seconds')} completed={len(checked)} batch={len(lines)} ok={ok}", flush=True)
        # Preserve the server's 429 deadline across verification processes.
        next_start = max(time.time() + 2, *(line.get("RetryAtUnix", 0) for line in lines))


if __name__ == "__main__":
    verify(Path(sys.argv[1]))
