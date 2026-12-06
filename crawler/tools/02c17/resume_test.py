#!/usr/bin/env python3
"""Checkpoint and phase checks. No employer requests."""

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
import select_queue  # noqa: E402


def member(slot: str, platform: str, board: str, phase: str, mode: str = "live") -> dict[str, str]:
    key = platform + ":" + board
    return {
        "sample_member": "yes",
        "phase": phase if mode == "live" else "",
        "workers": "4" if phase == "w4" else "8" if phase == "w8" else "",
        "slot": slot,
        "platform": platform,
        "canonical_key": key,
        "employer": board,
        "domain": board + ".example",
        "evidence_band": "unknown",
        "evidence_basis": "fixture",
        "ownership_evidence": "https://example.invalid/" + board,
        "admission_mode": mode,
        "route": "https://example.invalid/" + board,
        "token": board,
        "tenant": "",
        "site": "",
        "wd": "",
        "india_based": "false",
        "how_found": "02c-17|" + key,
        "source_registry": "fixture",
        "source_id": board,
        "receipt_outcome": "confirmed_eligible_witness" if mode == "cached_reuse" else "",
        "receipt_detail": "fixture receipt" if mode == "cached_reuse" else "",
        "exclude_reason": "",
    }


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
        writer = csv.DictWriter(handle, fieldnames=list(runner.seed_row(live[0]).keys()), lineterminator="\n")
        writer.writeheader()
        for row in live:
            writer.writerow(runner.seed_row(row))
    hashes.write_text(
        hashlib.sha256(manifest.read_bytes()).hexdigest() + "  manifest.csv\n"
        + hashlib.sha256(seed.read_bytes()).hexdigest() + "  seed.csv\n"
    )
    return manifest, seed, hashes


FAKE = r"""#!/bin/sh
set -eu
python3 - "$@" << 'PY'
import csv, json, os, sys, time
args = sys.argv[1:]
found = {}
index = 0
while index < len(args):
    if args[index].startswith("--") and index + 1 < len(args):
        found[args[index][2:]] = args[index + 1]
        index += 2
    else:
        index += 1
rows = list(csv.DictReader(open(found["seed"], newline="")))
record = {"workers": found.get("workers"), "keys": [row["how_found"] for row in rows]}
open(os.environ["CALLS"], "a").write(json.dumps(record) + "\n")
checkpoint = open(found["checkpoint"], "a")
if os.environ.get("STOP") == "1":
    how = rows[0]["how_found"]
    checkpoint.write(json.dumps({"Board": {"HowFound": how, "Platform": rows[0]["platform"]}, "Status": "challenged", "Detail": "challenge", "Tech": 0, "Truncated": False}) + "\n")
    checkpoint.flush()
    os.fsync(checkpoint.fileno())
    time.sleep(30)
    raise SystemExit(0)
for row in rows:
    how = row["how_found"]
    checkpoint.write(json.dumps({"event": "start", "HowFound": how, "platform": row["platform"]}) + "\n")
    checkpoint.write(json.dumps({"Board": {"HowFound": how, "Platform": row["platform"]}, "Status": "ok", "Tech": 1, "India": 1, "Total": 1, "Detail": "", "Truncated": False, "Requests": 2, "DurationMillis": 50}) + "\n")
checkpoint.flush()
os.fsync(checkpoint.fileno())
open(found["http-report"], "w").write(json.dumps({"example.invalid": {"Requests": 2, "Statuses": {"200": 2}}}))
PY
"""


def install_fake(directory: Path, calls: Path, stop: bool = False) -> Path:
    binary = directory / ("fake-stop" if stop else "fake-verify")
    binary.write_text(FAKE)
    binary.chmod(0o755)
    return binary


def launch(directory: Path, members: list[dict], binary: Path, calls: Path, stop: bool = False) -> subprocess.CompletedProcess:
    manifest, seed, hashes = write_inputs(directory, members)
    root = directory / "run"
    env = os.environ.copy()
    env["CALLS"] = str(calls)
    if stop:
        env["STOP"] = "1"
    return subprocess.run(
        [
            sys.executable, str(RUNNER),
            "--root", str(root),
            "--manifest", str(manifest),
            "--seed", str(seed),
            "--hashes", str(hashes),
            "--binary", str(binary),
            "--lock", str(directory / "crawl.lock"),
            "--skip-schedule", "--skip-pgrep", "--skip-host-limits",
            "--source-sha", "fixture",
            "--live-seconds", "600",
            "--phase-seconds", "600",
        ],
        check=False, capture_output=True, text=True, env=env,
    )


def test_partial_line_and_disjoint_phases() -> None:
    with tempfile.TemporaryDirectory() as raw:
        directory = Path(raw)
        members = [
            member("1", "greenhouse", "done", "w4"),
            member("2", "greenhouse", "inflight", "w4"),
            member("3", "lever", "alpha", "w4"),
            member("4", "lever", "beta", "w4"),
            member("5", "ashby", "gamma", "w8"),
            member("6", "ashby", "delta", "w8"),
            member("7", "phenom", "kept", "", mode="cached_reuse"),
        ]
        calls = directory / "calls.txt"
        binary = install_fake(directory, calls)
        manifest, seed, hashes = write_inputs(directory, members)
        root = directory / "run"
        root.mkdir()
        checkpoint = root / "checkpoint.jsonl"
        checkpoint.write_text(
            json.dumps({"Board": {"HowFound": "02c-17|greenhouse:done", "Platform": "greenhouse"}, "Status": "empty", "Tech": 0, "Detail": "no_india_tech_witness", "Truncated": False}) + "\n"
            + json.dumps({"event": "start", "HowFound": "02c-17|greenhouse:inflight", "platform": "greenhouse"}) + "\n"
            + '{"partial":'
        )
        env = os.environ.copy()
        env["CALLS"] = str(calls)
        result = subprocess.run(
            [
                sys.executable, str(RUNNER),
                "--root", str(root),
                "--manifest", str(manifest),
                "--seed", str(seed),
                "--hashes", str(hashes),
                "--binary", str(binary),
                "--lock", str(directory / "crawl.lock"),
                "--skip-schedule", "--skip-pgrep", "--skip-host-limits",
                "--source-sha", "fixture",
            ],
            check=False, capture_output=True, text=True, env=env,
        )
        assert result.returncode == 0, result.stderr + result.stdout
        invocations = [json.loads(line) for line in calls.read_text().splitlines()]
        assert [item["workers"] for item in invocations] == ["4", "8"], invocations
        seen = [key for item in invocations for key in item["keys"]]
        assert "02c-17|greenhouse:done" not in seen
        assert "02c-17|greenhouse:inflight" not in seen
        assert "02c-17|phenom:kept" not in seen
        assert seen == [
            "02c-17|lever:alpha", "02c-17|lever:beta",
            "02c-17|ashby:gamma", "02c-17|ashby:delta",
        ], seen
        assert set(invocations[0]["keys"]).isdisjoint(invocations[1]["keys"])
        finished, inflight = runner.index_lines(runner.read_jsonl(root / "checkpoint.jsonl"))
        assert not inflight
        assert finished["greenhouse:done"]["pilot_outcome"] == "complete_empty"
        assert finished["greenhouse:inflight"]["pilot_outcome"] == "interrupted"
        assert finished["phenom:kept"]["admission_mode"] == "cached_reuse"
        assert finished["lever:alpha"]["pilot_outcome"] == "confirmed_eligible_witness"


def test_block_does_not_start_the_second_phase() -> None:
    with tempfile.TemporaryDirectory() as raw:
        directory = Path(raw)
        members = [
            member("1", "greenhouse", "blocked", "w4"),
            member("2", "greenhouse", "later", "w4"),
            member("3", "ashby", "other", "w8"),
        ]
        calls = directory / "calls.txt"
        binary = install_fake(directory, calls, stop=True)
        result = launch(directory, members, binary, calls, stop=True)
        assert result.returncode == 0, result.stderr + result.stdout
        invocations = [json.loads(line) for line in calls.read_text().splitlines()]
        assert len(invocations) == 1, invocations
        assert invocations[0]["workers"] == "4"
        status = json.loads((directory / "run" / "status.json").read_text())
        assert status["state"] == "stopped_block"
        finished, _ = runner.index_lines(runner.read_jsonl(directory / "run" / "checkpoint.jsonl"))
        assert finished["ashby:other"]["pilot_outcome"] == "deferred_after_block"
        assert finished["greenhouse:later"]["pilot_outcome"] == "deferred_after_block"


def test_hash_mismatch_refuses() -> None:
    with tempfile.TemporaryDirectory() as raw:
        directory = Path(raw)
        members = [member("1", "lever", "alpha", "w4")]
        manifest, seed, hashes = write_inputs(directory, members)
        hashes.write_text("0" * 64 + "  manifest.csv\n" + hashlib.sha256(seed.read_bytes()).hexdigest() + "  seed.csv\n")
        result = subprocess.run(
            [sys.executable, str(RUNNER), "--root", str(directory / "run"), "--manifest", str(manifest),
             "--seed", str(seed), "--hashes", str(hashes), "--binary", str(directory / "missing"),
             "--lock", str(directory / "crawl.lock"), "--skip-schedule", "--skip-pgrep", "--skip-host-limits"],
            check=False, capture_output=True, text=True,
        )
        assert result.returncode != 0
        assert "hash mismatch" in result.stderr + result.stdout


def test_reader_and_apportion() -> None:
    with tempfile.TemporaryDirectory() as raw:
        path = Path(raw) / "checkpoint.jsonl"
        path.write_bytes(b'{"ok": true}\n{"event": "start", "HowFound": "02c-17|lever:cut"}\n{"cut":')
        assert runner.repair_partial_tail(path)
        rows = runner.read_jsonl(path)
        assert rows == [{"ok": True}, {"event": "start", "HowFound": "02c-17|lever:cut"}]
        path.write_text('{"ok": true}\n{"bad"\n{"ok": false}\n')
        try:
            runner.read_jsonl(path)
        except json.JSONDecodeError:
            pass
        else:
            raise AssertionError("a damaged middle line was accepted")
    seats = select_queue.apportion({"workday": 300, "greenhouse": 200, "recruitee": 1, "teamtailor": 1}, 20, {"workday": 6})
    assert seats["workday"] == 6
    assert seats["recruitee"] >= 1 and seats["teamtailor"] >= 1
    assert sum(seats.values()) == 20
    stopped, offset, pending = runner.read_new_stops(path, 0, b"")
    assert stopped is False or pending is not None
    assert offset >= 0


def main() -> None:
    test_reader_and_apportion()
    test_hash_mismatch_refuses()
    test_partial_line_and_disjoint_phases()
    test_block_does_not_start_the_second_phase()
    print("resume checks passed")


if __name__ == "__main__":
    main()
