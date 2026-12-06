#!/usr/bin/env python3
"""Fixture stand-in for git, gh, the Mudit remote, and coverage counts.

The enrollment driver tests point --commands at wrappers that set FIXTURE_ROLE.
Nothing here contacts GitHub, Azure, or Mudit's server.
"""

from __future__ import annotations

import base64
import hashlib
import json
import os
import sys
from pathlib import Path


def state_path() -> Path:
    return Path(os.environ["STUB_STATE"])


def load() -> dict:
    return json.loads(state_path().read_text())


def save(state: dict) -> None:
    path = state_path()
    temporary = path.with_suffix(".tmp")
    temporary.write_text(json.dumps(state, sort_keys=True))
    os.replace(temporary, path)


def record(state: dict, argv: list[str]) -> None:
    state.setdefault("calls", []).append([os.environ.get("FIXTURE_ROLE", ""), *argv])
    save(state)


def blob(text: str) -> bytes:
    return base64.b64decode(text.encode())


def pack(data: bytes) -> str:
    return base64.b64encode(data).decode()


def seed_file() -> bytes:
    return Path("data/seed_boards.csv").read_bytes()


def fail(code: int, message: str) -> None:
    print(message, file=sys.stderr)
    raise SystemExit(code)


def coverage(boards: int, companies: int, jobs: int) -> str:
    return (
        " companies | india_based \n"
        "-----------+-------------\n"
        "%8d |          1\n"
        "\n"
        "  platform   | boards | enabled | failing |   last_run_ist   \n"
        "-------------+--------+---------+---------+------------------\n"
        " greenhouse  | %6d | %6d |       0 | 2026-12-06 10:00\n"
        "\n"
        " jobs | companies_with_jobs \n"
        "------+---------------------\n"
        "%6d | %6d\n"
    ) % (companies, boards, boards, jobs, companies)


def git(state: dict, argv: list[str]) -> None:
    scenario = state["scenario"]
    if argv[:2] == ["rev-parse", "HEAD"]:
        print(state["head"])
        return
    if argv[:2] == ["rev-parse", "origin/main"]:
        print(state["origin"])
        return
    if argv[:2] == ["rev-parse", "HEAD^"]:
        parent = state["parents"].get(state["head"]) or ""
        if not parent:
            fail(1, "no parent")
        print(parent)
        return
    if argv[:2] == ["status", "--porcelain"]:
        lines = []
        if seed_file() != blob(state["seeds"][state["head"]]):
            lines.append(" M data/seed_boards.csv")
        if scenario.get("dirty"):
            lines.append(" M README.md")
        if lines:
            print("\n".join(lines))
        return
    if argv[:1] == ["show"] and len(argv) == 2 and argv[1].endswith(":data/seed_boards.csv"):
        sha = argv[1].split(":", 1)[0]
        if sha == "HEAD":
            sha = state["head"]
        if sha not in state["seeds"]:
            fail(1, "unknown seed commit")
        sys.stdout.buffer.write(blob(state["seeds"][sha]))
        return
    if argv == ["add", "--", "data/seed_boards.csv"]:
        state["index"] = pack(seed_file())
        save(state)
        return
    if argv == ["diff", "--cached", "--name-only"]:
        names = []
        if state.get("index") and state["index"] != state["seeds"][state["head"]]:
            names.append("data/seed_boards.csv")
        if scenario.get("extra_cached"):
            names.append("README.md")
        if names:
            print("\n".join(names))
        return
    if argv[:2] == ["commit", "-m"] and len(argv) == 3:
        if not state.get("index") or state["index"] == state["seeds"][state["head"]]:
            fail(1, "nothing to commit")
        new = hashlib.sha256(blob(state["index"])).hexdigest()[:40]
        if new in state["seeds"]:
            new = hashlib.sha256(b"\0" + blob(state["index"])).hexdigest()[:40]
        state["parents"][new] = state["head"]
        state["seeds"][new] = state["index"]
        state["head"] = new
        state["index"] = ""
        state["commits"] = state.get("commits", 0) + 1
        save(state)
        print(new)
        return
    if argv[:2] == ["ls-remote", "origin"] and argv[2:] == ["refs/heads/main"]:
        print("%s\trefs/heads/main" % state.get("remote_main", state["origin"]))
        return
    if argv[:3] == ["push", "--porcelain", "origin"] and len(argv) == 4 and argv[3].endswith(":refs/heads/main"):
        sha = argv[3].split(":", 1)[0]
        state["pushes"] = state.get("pushes", 0) + 1
        save(state)
        parent = state.get("remote_main", state["origin"])
        # Real git writes the human line to stderr and abbreviates both SHAs.
        print("To https://github.com/yashkumarvaibhav/naukri247.git", file=sys.stderr)
        print("   %s..%s  %s -> main" % (parent[:12], sha[:12], sha[:12]), file=sys.stderr)
        if scenario.get("push_ambiguous"):
            print(" \t%s:refs/heads/main\t%s..%s" % (sha, parent[:12], sha[:12]))
            print(" \t%s:refs/heads/main\t%s..%s" % ("c" * 40, "c" * 12, "d" * 12))
            print("Done")
            return
        if sha != state["head"]:
            fail(1, "push sha is not HEAD")
        if parent not in {state["parents"].get(sha, ""), sha}:
            print("!\t%s:refs/heads/main\t[rejected] (non-fast-forward)" % sha)
            print("Done")
            fail(1, "origin/main is not the parent")
        state["origin"] = sha
        state["remote_main"] = sha
        save(state)
        print(" \t%s:refs/heads/main\t%s..%s" % (sha, parent[:12], sha[:12]))
        print("Done")
        return
    fail(2, "unexpected git argv: %s" % argv)


def gh(state: dict, argv: list[str]) -> None:
    if "--workflow" not in argv or "crawler.yml" not in argv or "--commit" not in argv:
        fail(2, "ci gate must be the crawler workflow for one commit")
    commit = argv[argv.index("--commit") + 1]
    state["ci_calls"] = state.get("ci_calls", 0) + 1
    save(state)
    mode = state["scenario"].get("ci", "success")
    if mode == "fail-then-pass" and state["ci_calls"] == 1:
        conclusion, status = "failure", "completed"
    elif mode == "pending":
        conclusion, status = "", "in_progress"
    elif mode == "failure":
        conclusion, status = "failure", "completed"
    else:
        conclusion, status = "success", "completed"
    print(json.dumps([{
        "conclusion": conclusion,
        "databaseId": 47000000000 + state["ci_calls"],
        "event": "push",
        "headSha": commit,
        "status": status,
    }]))


def remote(state: dict, argv: list[str]) -> None:
    scenario = state["scenario"]
    command = argv[0]
    if scenario.get("lock") == "held" and command in {"show", "install", "crawl"}:
        fail(3, "Policy stop: shared crawl lock is held. Resume after the current crawl exits.")
    if command == "show":
        print("source_sha=%s" % state["source_sha"])
        print("seed_sha256=%s" % state["seed_hash"])
        print("seed_commit=%s" % (state["seed_commit"] or "-"))
        print("lock=free")
        return
    if command == "stage" and len(argv) == 3:
        data = sys.stdin.buffer.read()
        digest = hashlib.sha256(data).hexdigest()
        if digest != argv[2]:
            fail(4, "Drift: staged bytes do not match the frozen hash")
        state.setdefault("staged", {})[argv[1]] = pack(data)
        save(state)
        return
    if command == "install":
        prior, candidate, parent, commit, source, _budget = argv[1:7]
        if state["source_sha"] != source:
            fail(4, "Drift: SOURCE_SHA is %s, expected %s. The checked seed was not installed." % (state["source_sha"], source))
        staged = state.get("staged", {}).get("candidate-seed.csv")
        if not staged or hashlib.sha256(blob(staged)).hexdigest() != candidate:
            fail(4, "Drift: staged seed is not the CI-checked seed.")
        if state["seed_hash"] == candidate and state["seed_commit"] == commit:
            print("already-installed")
            return
        if state["seed_hash"] == candidate:
            fail(6, "Write ambiguity: the live seed matches the candidate but SEED_SHA does not.")
        if state["seed_hash"] != prior:
            fail(4, "Drift: live seed sha256 is %s, expected prior %s. The checked seed was not installed." % (state["seed_hash"], prior))
        if state["seed_commit"] and state["seed_commit"] != parent:
            fail(4, "Drift: SEED_SHA is %s, expected prior commit %s." % (state["seed_commit"], parent))
        if not state["seed_commit"] and parent != source:
            fail(4, "Drift: SEED_SHA is absent and the prior commit is not the deployed source.")
        state["seed_hash"] = candidate
        state["seed_commit"] = commit
        state["installs"] = state.get("installs", 0) + 1
        save(state)
        print("installed")
        return
    if command == "crawl":
        source, seed_hash, seed_commit, limit, _budget, wave, wave_hash = argv[1:8]
        if state["source_sha"] != source or state["seed_hash"] != seed_hash or state["seed_commit"] != seed_commit:
            fail(4, "Drift: refusing to crawl before the checked seed is installed.")
        staged = state.get("staged", {}).get("wave.csv")
        if not staged or hashlib.sha256(blob(staged)).hexdigest() != wave_hash:
            fail(4, "Drift: staged wave file does not match the frozen manifest.")
        rows = blob(staged).decode().strip().splitlines()
        if len(rows) - 1 != int(limit):
            fail(4, "Drift: wave file does not match the crawl limit.")
        state["crawls"] = state.get("crawls", 0) + 1
        if scenario.get("crawl_fails_once") and state["crawls"] == 1:
            save(state)
            fail(7, "scoped crawl exited before writing a report. Resume to retry this wave.")
        if state.get("report"):
            print("report-exists")
            save(state)
            return
        admitted = int(limit)
        report = {
            "BoardsOK": admitted,
            "BoardsFailed": 0,
            "BoardsNotModified": 0,
            "BoardsTruncated": 0,
            "Challenged": 0,
            "Merged": int(scenario.get("merged", 0)),
            "Expired": int(scenario.get("expired", 0)),
            "Deferred429": [],
        }
        state["report"] = report
        if not state.get("counts_applied"):
            state["boards"] += admitted
            companies_delta = scenario.get("companies_delta")
            state["companies"] += admitted if companies_delta is None else int(companies_delta)
            state["jobs"] += int(scenario.get("jobs_delta", 3))
            state["counts_applied"] = True
        save(state)
        print("crawled")
        return
    if command == "report":
        if not state.get("report"):
            fail(6, "Write ambiguity: the scoped crawl finished without a report.")
        print(json.dumps(state["report"]))
        return
    fail(2, "unexpected remote argv: %s" % argv)


def counts(state: dict) -> None:
    print(coverage(state["boards"], state["companies"], state["jobs"]))


def main() -> int:
    role = os.environ.get("FIXTURE_ROLE", "")
    state = load()
    record(state, sys.argv[1:])
    state = load()
    if role == "git":
        git(state, sys.argv[1:])
    elif role == "gh":
        gh(state, sys.argv[1:])
    elif role == "remote":
        remote(state, sys.argv[1:])
    elif role == "counts":
        counts(state)
    else:
        fail(2, "unknown fixture role")
    return 0


if __name__ == "__main__":
    sys.exit(main())
