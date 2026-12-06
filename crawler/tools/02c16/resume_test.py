#!/usr/bin/env python3
"""Resume checks for the admission runner. No employer requests."""

from __future__ import annotations

import csv
import hashlib
import json
import os
import subprocess
import sys
import tempfile
from pathlib import Path

TOOLS = Path(__file__).resolve().parent
RUNNER = TOOLS / "runner.py"
sys.path.insert(0, str(TOOLS))
import runner  # noqa: E402


def member(slot: str, platform: str, board: str, mode: str = "live") -> dict[str, str]:
    key = platform + ":" + board
    return {
        "sample_member": "yes",
        "slot": slot,
        "platform": platform,
        "canonical_key": key,
        "employer": board,
        "domain": board + ".example",
        "evidence_band": "weaker",
        "evidence_basis": "fixture",
        "admission_mode": mode,
        "route": "https://example.invalid/" + board,
        "token": board,
        "tenant": "",
        "site": "",
        "wd": "",
        "india_based": "false",
        "how_found": "02c-16|" + key,
        "source_registry": "fixture",
        "source_id": board,
        "receipt_outcome": "confirmed_eligible_witness" if mode == "cached_reuse" else "",
        "receipt_detail": "fixture receipt" if mode == "cached_reuse" else "",
        "exclude_reason": "",
    }


def test_plan_skips_finished_and_keeps_interrupted() -> None:
    members = [member("1", "greenhouse", "done"), member("2", "lever", "cut"), member("3", "ashby", "next")]
    checkpoint = [{"Board": {"HowFound": "02c-16|greenhouse:done"}, "Status": "ok", "Tech": 1}]
    attempts = [{"event": "start", "canonical_key": "lever:cut"}]
    pending, interrupted = runner.plan_remaining(members, checkpoint, attempts)
    assert [row["canonical_key"] for row in pending] == ["ashby:next"], pending
    assert interrupted == ["lever:cut"]


def test_classify_buckets() -> None:
    witness = runner.classify_verify({"Status": "ok", "Tech": 1, "Truncated": False, "Detail": ""})
    empty = runner.classify_verify({"Status": "empty", "Tech": 0, "Truncated": False, "Detail": "no_india_tech_witness"})
    capped = runner.classify_verify({"Status": "empty", "Tech": 0, "Truncated": True, "Detail": "capped_without_india_tech_witness"})
    robots = runner.classify_verify({"Status": "robots", "Tech": 0, "Detail": "robots.txt disallows this path"})
    challenge = runner.classify_verify({"Status": "challenged", "Tech": 0, "Detail": "challenge"})
    assert witness["pilot_outcome"] == "confirmed_eligible_witness" and witness["conclusive"] and not witness["stop_pilot"]
    assert empty["pilot_outcome"] == "complete_empty" and empty["conclusive"]
    assert capped["pilot_outcome"] == "deferred_capped" and not capped["conclusive"]
    assert robots["pilot_outcome"] == "disallowed_access" and not robots["stop_pilot"]
    assert challenge["stop_pilot"] and challenge["pilot_outcome"] == "disallowed_access"


def write_inputs(directory: Path, members: list[dict]) -> tuple[Path, Path, Path]:
    manifest = directory / "manifest.csv"
    seed = directory / "seed.csv"
    hashes = directory / "inputs.sha256"
    fields = list(members[0].keys())
    with manifest.open("w", newline="") as handle:
        writer = csv.DictWriter(handle, fieldnames=fields, lineterminator="\n")
        writer.writeheader()
        writer.writerows(members)
    live = [row for row in members if row["admission_mode"] == "live"]
    with seed.open("w", newline="") as handle:
        writer = csv.DictWriter(handle, fieldnames=runner.SEED_FIELDS, lineterminator="\n")
        writer.writeheader()
        for row in live:
            writer.writerow(runner.seed_row(row))
    hashes.write_text(
        hashlib.sha256(manifest.read_bytes()).hexdigest() + "  manifest.csv\n"
        + hashlib.sha256(seed.read_bytes()).hexdigest() + "  seed.csv\n"
    )
    return manifest, seed, hashes


def test_resume_does_not_call_completed_or_interrupted() -> None:
    with tempfile.TemporaryDirectory() as raw:
        directory = Path(raw)
        members = [
            member("1", "greenhouse", "done"),
            member("2", "lever", "cut"),
            member("3", "ashby", "next"),
            member("4", "phenom", "kept", mode="cached_reuse"),
        ]
        manifest, seed, hashes = write_inputs(directory, members)
        root = directory / "run"
        root.mkdir()
        runner.append_jsonl(root / "checkpoint.jsonl", {
            "Board": {"HowFound": "02c-16|greenhouse:done", "Platform": "greenhouse"},
            "Status": "empty", "Tech": 0, "Detail": "no_india_tech_witness", "Truncated": False,
        })
        runner.append_jsonl(root / "attempts.jsonl", {"event": "start", "canonical_key": "lever:cut"})
        binary = directory / "fake-verify"
        calls = directory / "calls.txt"
        binary.write_text("""#!/bin/sh
set -eu
printf '%s\\n' "$@" >> "$CALLS"
checkpoint=""
seed=""
http_report=""
while [ $# -gt 0 ]; do
  case "$1" in
    --checkpoint) checkpoint="$2"; shift 2 ;;
    --seed) seed="$2"; shift 2 ;;
    --http-report) http_report="$2"; shift 2 ;;
    *) shift ;;
  esac
done
how=$(python3 -c 'import csv,sys; print(list(csv.DictReader(open(sys.argv[1], newline="")))[0]["how_found"])' "$seed")
python3 -c 'import json,sys; open(sys.argv[1],"a").write(json.dumps({"Board":{"HowFound":sys.argv[2]},"Status":"ok","Tech":1,"India":1,"Total":1,"Detail":"","Truncated":False})+"\\n")' "$checkpoint" "$how"
python3 -c 'import json,sys; open(sys.argv[1],"w").write(json.dumps({"example.invalid":{"Requests":2,"Statuses":{"200":2}}}))' "$http_report"
"""
        )
        binary.chmod(0o755)
        lock = directory / "crawl.lock"
        env = os.environ.copy()
        env["CALLS"] = str(calls)
        base = [
            sys.executable, str(RUNNER),
            "--root", str(root),
            "--manifest", str(manifest),
            "--seed", str(seed),
            "--hashes", str(hashes),
            "--binary", str(binary),
            "--lock", str(lock),
            "--skip-schedule", "--skip-pgrep",
            "--source-sha", "fixture",
        ]
        first = subprocess.run(base, check=False, capture_output=True, text=True, env=env)
        assert first.returncode == 0, first.stderr + first.stdout
        called = calls.read_text()
        assert "ashby-next" in called
        assert "greenhouse:done" not in called
        assert "lever:cut" not in called
        assert "phenom:kept" not in called
        # The fake binary is one invocation: four flag pairs plus the subcommand words.
        assert called.count("--seed") == 1, called
        checkpoint = runner.read_jsonl(root / "checkpoint.jsonl")
        outcomes = {}
        for line in checkpoint:
            key = runner.canonical_of(line)
            if line.get("pilot_outcome"):
                outcomes[key] = line["pilot_outcome"]
        assert outcomes["lever:cut"] == "interrupted"
        assert outcomes["phenom:kept"] == "confirmed_eligible_witness"
        assert outcomes["ashby:next"] == "confirmed_eligible_witness"
        calls.write_text("")
        second = subprocess.run(base, check=False, capture_output=True, text=True, env=env)
        assert second.returncode == 0, second.stderr + second.stdout
        assert calls.read_text() == ""
        status = json.loads((root / "status.json").read_text())
        assert status["state"] == "completed"


def main() -> None:
    test_plan_skips_finished_and_keeps_interrupted()
    test_classify_buckets()
    test_resume_does_not_call_completed_or_interrupted()
    print("resume checks passed")


if __name__ == "__main__":
    main()
