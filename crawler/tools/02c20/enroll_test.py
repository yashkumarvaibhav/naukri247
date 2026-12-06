#!/usr/bin/env python3
"""Fixture cases for the seed-only enrollment driver. No production calls."""

from __future__ import annotations

import csv
import hashlib
import json
import os
import subprocess
import sys
import tempfile
from datetime import datetime, timedelta, timezone
from pathlib import Path

TOOLS = Path(__file__).resolve().parent
DRIVER = TOOLS / "driver.py"
FIXTURE = TOOLS / "fixture_cmd.py"
sys.path.insert(0, str(TOOLS))
import driver  # noqa: E402

IST = timezone(timedelta(hours=5, minutes=30))
PRIOR = "a" * 40
OTHER = "b" * 40
SEED_HEADER = "company,domain,platform,token,tenant,site,wd,india_based,how_found,inactive_reason\n"
IDENTITY_HEADER = (
    "canonical_key,employer,domain,careers_url,identity_status,platform,token,tenant,site,wd,route\n"
)


def check(condition: bool, message: str) -> None:
    if not condition:
        raise SystemExit(message)


def epoch(hour: int, minute: int) -> int:
    return int(datetime(2026, 12, 6, hour, minute, tzinfo=IST).timestamp())


def sha(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def identity(**kwargs: str) -> dict[str, str]:
    row = {name: "" for name in driver.IDENTITY_FIELDS}
    row.update(kwargs)
    return row


def write_csv(path: Path, header: str, rows: list[dict[str, str]], fields: list[str]) -> None:
    with path.open("w", newline="") as handle:
        handle.write(header)
        writer = csv.DictWriter(handle, fieldnames=fields, lineterminator="\n")
        writer.writerows(rows)


def greenhouse(token: str, employer: str, domain: str, status: str = "verified") -> dict[str, str]:
    return identity(
        canonical_key="greenhouse:" + token,
        employer=employer,
        domain=domain,
        careers_url="https://www.%s/careers" % domain,
        identity_status=status,
        platform="greenhouse",
        token=token,
        route="https://boards-api.greenhouse.io/v1/boards/%s/jobs" % token,
    )


def witness(key: str, tech: int = 4, **extra) -> dict:
    platform, _, token = key.partition(":")
    row = {
        "canonical_key": key,
        "platform": platform,
        "token": token,
        "pilot_outcome": "confirmed_eligible_witness",
        "conclusive": True,
        "tech": tech,
        "Tech": tech,
        "truncated": False,
    }
    row.update(extra)
    return row


def run_driver(repo: Path, state: Path, extra: list[str], env: dict[str, str]) -> subprocess.CompletedProcess[str]:
    args = [
        sys.executable, str(DRIVER),
        "--receipts", str(repo / "receipts.jsonl"),
        "--identities", str(repo / "identities.csv"),
        "--seed", str(repo / "data" / "seed_boards.csv"),
        "--repo", str(repo),
        "--state", str(state / "driver"),
        "--commands", str(repo / "bin"),
        "--now", "2026-12-06T10:00:00+05:30",
        *extra,
    ]
    return subprocess.run(args, cwd=repo, env=env, capture_output=True, text=True, check=False)


def prepare(root: Path, seed: str, identities: list[dict[str, str]], receipts: list[dict], scenario: dict | None = None, prior: str = PRIOR) -> dict[str, str]:
    (root / "data").mkdir()
    seed_path = root / "data" / "seed_boards.csv"
    seed_path.write_text(seed)
    write_csv(root / "identities.csv", "", identities, driver.IDENTITY_FIELDS)
    # DictWriter would not have been given a header-only write above; rewrite with header.
    write_csv(root / "identities.csv", "", identities, driver.IDENTITY_FIELDS)
    with (root / "identities.csv").open("w", newline="") as handle:
        writer = csv.DictWriter(handle, fieldnames=driver.IDENTITY_FIELDS, lineterminator="\n")
        writer.writeheader()
        writer.writerows(identities)
    lines = [json.dumps(row, sort_keys=True) for row in receipts]
    (root / "receipts.jsonl").write_text(("\n".join(lines) + "\n") if lines else "")
    bin_dir = root / "bin"
    bin_dir.mkdir()
    for role in ("git", "gh", "remote", "counts"):
        path = bin_dir / role
        path.write_text("#!/bin/sh\nexport FIXTURE_ROLE=%s\nexec python3 %s \"$@\"\n" % (role, FIXTURE))
        path.chmod(0o755)
    stub = {
        "head": prior,
        "origin": prior,
        "remote_main": prior,
        "parents": {prior: ""},
        "seeds": {prior: __import__("base64").b64encode(seed.encode()).decode()},
        "index": "",
        "scenario": scenario or {},
        "source_sha": prior,
        "seed_hash": sha(seed.encode()),
        "seed_commit": prior,
        "boards": 10,
        "companies": 8,
        "jobs": 100,
        "calls": [],
        "pushes": 0,
        "installs": 0,
        "crawls": 0,
        "ci_calls": 0,
        "commits": 0,
    }
    state = root / "stub-state.json"
    state.write_text(json.dumps(stub))
    env = os.environ.copy()
    env["STUB_STATE"] = str(state)
    env["NAUKRI247_ENROLL_FORBID_SSH"] = "1"
    env["PATH"] = str(bin_dir) + os.pathsep + env.get("PATH", "")
    return env


def stub_of(root: Path) -> dict:
    return json.loads((root / "stub-state.json").read_text())


def test_parse_counts() -> None:
    text = """ companies | india_based 
-----------+-------------
       587 |          25

  platform   | boards | enabled | failing |   last_run_ist   
-------------+--------+---------+---------+------------------
 ashby       |     82 |      82 |       0 | 2026-12-06 13:39
 eightfold   |      3 |       3 |       0 | 2026-12-06 13:31
 freshteam   |     12 |      12 |       0 | 2026-12-06 13:40
 greenhouse  |    120 |     120 |       1 | 2026-12-06 13:39
 jsonld      |     10 |      10 |       1 | 2026-12-06 13:48
 keka        |    248 |     248 |       0 | 2026-12-06 14:29
 lever       |      8 |       8 |       0 | 2026-12-06 13:34
 phenom      |      7 |       7 |       0 | 2026-12-06 13:50
 workable    |     29 |      29 |       0 | 2026-12-06 13:39
 workday     |     52 |      52 |       1 | 2026-12-06 15:08
 zohorecruit |     33 |      33 |       0 | 2026-12-06 14:03

 jobs | companies_with_jobs 
------+---------------------
  7900 |                 564
"""
    parsed = driver.parse_counts(text)
    check(parsed == {"boards": 604, "companies": 587, "visible_jobs": 7900}, "coverage sample parsed as %s" % parsed)


def teamtailor_identity(key: str, route: str) -> dict[str, str]:
    return identity(
        canonical_key="teamtailor:" + key,
        employer="Registry",
        domain="registry.example",
        careers_url="https://www.registry.example/careers",
        identity_status="verified",
        platform="teamtailor",
        token=route,
        route=route,
    )


def test_teamtailor_registry_labels() -> None:
    # Real 02c-13 / 02c-17 keys. The suffix is the tenant label, not the full host.
    accepted = {
        "73strings": "https://73strings.teamtailor.com/jobs.rss",
        "bearingpointindia": "https://bearingpointindia.teamtailor.com/jobs.rss",
        "carcutter": "https://carcutter.teamtailor.com/jobs.rss",
        "iteriaus.na": "https://iteriaus.na.teamtailor.com/en/jobs.rss",
        "careers.northwind.example": "https://careers.northwind.example/jobs.rss",
    }
    for key, route in accepted.items():
        check(driver.permitted_route(teamtailor_identity(key, route)) == "", "%s should match %s" % (key, route))
    rejected = (
        ("73strings.teamtailor.com", "https://73strings.teamtailor.com/jobs.rss"),
        ("73strings", "https://73strings.teamtailor.com.evil.example/jobs.rss"),
        ("73strings", "https://not73strings.teamtailor.com/jobs.rss"),
        ("iteriaus", "https://iteriaus.na.teamtailor.com/jobs.rss"),
        ("northwind.example", "https://careers.northwind.example/jobs.rss"),
        ("api", "https://api.teamtailor.com/jobs.rss"),
        ("api.na", "https://api.na.teamtailor.com/jobs.rss"),
        ("api.au", "https://api.au.teamtailor.com/jobs.rss"),
        ("73strings", "https://73strings.teamtailor.com/jobs"),
    )
    for key, route in rejected:
        check(driver.permitted_route(teamtailor_identity(key, route)) != "", "%s should reject %s" % (key, route))
    mismatched = teamtailor_identity("73strings", "https://73strings.teamtailor.com/jobs.rss")
    mismatched["route"] = "https://73strings.teamtailor.com/en/jobs.rss"
    check(driver.permitted_route(mismatched) != "", "token and route must be the same jobs.rss URL")


def test_schedule_buffer() -> None:
    blocked = driver.schedule_block_reason(epoch(5, 16), 1200)
    check("15 minute" in blocked, blocked)
    check(driver.schedule_block_reason(epoch(5, 0), 1200), "30 minutes before the slot must wait for the budget")
    check(driver.schedule_block_reason(epoch(10, 0), 1200) == "", "10:00 IST is outside the buffer")
    script = driver.REMOTE_SCRIPT
    start = script.index("# BEGIN SCHEDULE\n")
    end = script.index("# END SCHEDULE\n")
    function = script[start + len("# BEGIN SCHEDULE\n"):end]
    for moment, budget, expect in ((epoch(5, 16), 1200, 3), (epoch(10, 0), 1200, 0), (epoch(5, 0), 1200, 3), (epoch(5, 20), 60, 3)):
        completed = subprocess.run(
            ["bash", "-c", function + "\ncheck_schedule \"$1\"", "check", str(budget)],
            env={**os.environ, "NOW_EPOCH": str(moment)},
            capture_output=True, text=True, check=False,
        )
        check(completed.returncode == expect, "bash schedule %s budget %s -> %s %s" % (moment, budget, completed.returncode, completed.stdout + completed.stderr))
        if expect == 3:
            check("15 minute" in completed.stdout + completed.stderr, completed.stdout + completed.stderr)


def test_remote_script_scope() -> None:
    script = driver.REMOTE_SCRIPT
    for banned in ("wrangler", "api-start", "systemctl", "release-worker", "crontab", "cloudflared", "go build", "migrate", "rsync"):
        check(banned not in script, "remote script contains %s" % banned)
    for required in ("app/02c-20-rolling-onboarding", "run/crawl.lock", "SEED_SHA", "candidate-seed.csv", "wave.csv"):
        check(required in script, "remote script is missing %s" % required)
    check("> app/main/SOURCE_SHA" not in script and "SOURCE_SHA>" not in script, "remote script must not replace SOURCE_SHA")
    completed = subprocess.run(["bash", "-n"], input=script, text=True, capture_output=True, check=False)
    check(completed.returncode == 0, completed.stderr)


def base_seed() -> str:
    return SEED_HEADER + "Old Co,oldco.example,lever,oldco,,,,false,verified,\n"


def sample_inputs() -> tuple[list[dict[str, str]], list[dict]]:
    rows = [
        greenhouse("endorlabs", "Endor Labs", "endorlabs.example"),
        greenhouse("oldco-jobs", "Old Co Jobs", "oldco.example"),
        greenhouse("heldco", "Held Co", "heldco.example", status="held"),
        greenhouse("atsco", "ATS Co", "atsco.example"),
        greenhouse("twin", "Twin Co", "twin.example"),
        greenhouse("twin", "Twin Co", "twin.example"),
        identity(
            canonical_key="lever:portcast",
            employer="Portcast",
            domain="portcast.example",
            careers_url="https://www.portcast.example/careers",
            identity_status="verified",
            platform="lever",
            token="portcast",
            route="https://api.lever.co/v0/postings/portcast?mode=json",
        ),
        identity(
            canonical_key="workday:accenture|avanadecareers|wd103",
            employer="Accenture",
            domain="accenture.example",
            careers_url="https://www.accenture.example/careers",
            identity_status="verified",
            platform="workday",
            tenant="accenture",
            site="avanadecareers",
            wd="wd103",
            route="https://accenture.wd103.myworkdayjobs.com/wday/cxs/accenture/avanadecareers/jobs",
        ),
        identity(
            canonical_key="workday:acme|External|wd5",
            employer="Acme Works",
            domain="acme.example",
            careers_url="https://acme.example/careers",
            identity_status="verified",
            platform="workday",
            tenant="acme",
            site="External",
            wd="wd5",
            route="https://acme.wd5.myworkdayjobs.com/wday/cxs/acme/External/jobs",
        ),
        identity(
            canonical_key="recruitee:northwind",
            employer="Northwind",
            domain="northwind.example",
            careers_url="https://northwind.example/careers",
            identity_status="verified",
            platform="recruitee",
            token="northwind.recruitee.com",
            route="https://northwind.recruitee.com/api/offers.xml",
        ),
        identity(
            canonical_key="eightfold:jobs.northwind.example",
            employer="Northwind Search",
            domain="northwind.example",
            careers_url="https://jobs.northwind.example/careers",
            identity_status="verified",
            platform="eightfold",
            token="https://jobs.northwind.example",
            site="northwind.example",
            route="https://jobs.northwind.example/api/pcsx/search",
        ),
        identity(
            canonical_key="smartrecruiters:outside",
            employer="Outside Co",
            domain="outside.example",
            careers_url="https://outside.example/careers",
            identity_status="verified",
            platform="smartrecruiters",
            token="outside",
            route="https://outside.example/jobs",
        ),
        identity(
            canonical_key="teamtailor:73strings",
            employer="73 Strings",
            domain="73strings.com",
            careers_url="https://www.73strings.com/company/",
            identity_status="verified",
            platform="teamtailor",
            token="https://73strings.teamtailor.com/jobs.rss",
            route="https://73strings.teamtailor.com/jobs.rss",
        ),
        greenhouse("partial", "Partial Co", "partial.example"),
        greenhouse("nocount", "No Count", "nocount.example"),
        greenhouse("missing", "Missing Board", "missing.example"),
        greenhouse("challenged", "Challenged Co", "challenged.example"),
    ]
    rows[3]["careers_url"] = "https://job-boards.greenhouse.io/atsco"
    receipts = [
        {
            "Board": {"Platform": "greenhouse", "Token": "endorlabs", "Company": "Endor Labs"},
            "Status": "ok", "Tech": 5, "India": 5, "Truncated": False, "Detail": "",
        },
        witness("greenhouse:oldco-jobs"),
        witness("greenhouse:heldco"),
        witness("greenhouse:atsco"),
        witness("greenhouse:twin"),
        witness("lever:portcast"),
        witness("workday:acme|External|wd5"),
        witness("teamtailor:73strings", tech=1),
        {
            "Board": {
                "Company": "accenture",
                "Domain": "accenture.wd103.myworkdayjobs.com",
                "Platform": "workday",
                "Token": "",
                "Tenant": "accenture",
                "Site": "avanadecareers",
                "WD": "wd103",
                "HowFound": "02c-17|workday:accenture|avanadecareers|wd103",
            },
            "Status": "ok",
            "Tech": 1,
            "India": 16,
            "Total": 20,
            "Detail": "",
            "Truncated": True,
        },
        witness("recruitee:northwind"),
        witness("eightfold:jobs.northwind.example", platform="eightfold", token="https://jobs.northwind.example"),
        witness("smartrecruiters:outside", platform="smartrecruiters"),
        {
            "canonical_key": "greenhouse:partial",
            "Status": "empty",
            "Tech": 0,
            "Truncated": True,
            "Detail": "capped_without_india_tech_witness",
        },
        {"canonical_key": "greenhouse:nocount", "pilot_outcome": "confirmed_eligible_witness", "conclusive": True},
        {"canonical_key": "greenhouse:missing", "Status": "http_404", "Tech": 0, "Truncated": False, "Detail": "http_404"},
        {"canonical_key": "greenhouse:challenged", "Status": "challenged", "Tech": 0, "Truncated": False, "Detail": "challenge"},
    ]
    return rows, receipts


def review_map(path: Path) -> dict[str, str]:
    with path.open(newline="") as handle:
        return {row["canonical_key"]: row["disposition"] for row in csv.DictReader(handle)}


def test_classification(tmp: Path) -> None:
    rows, receipts = sample_inputs()
    env = prepare(tmp, base_seed(), rows, receipts)
    # A cut-off final checkpoint line must not hide the witness above it.
    path = tmp / "receipts.jsonl"
    path.write_bytes(path.read_bytes() + b'{"Status": "ok", "Tech":')
    completed = run_driver(tmp, tmp, ["--min-boards", "1", "--max-boards", "20", "--prior-commit", PRIOR, "--source-sha", PRIOR], env)
    check(completed.returncode == 0, completed.stderr)
    check("calls" not in stub_of(tmp) or not any(call[0] == "git" for call in stub_of(tmp)["calls"]), "dry-run called git")
    found = review_map(tmp / "driver" / "review.csv")
    expect = {
        "greenhouse:endorlabs": "eligible",
        "lever:portcast": "eligible",
        "workday:acme|External|wd5": "eligible",
        "workday:accenture|avanadecareers|wd103": "eligible",
        "teamtailor:73strings": "eligible",
        "recruitee:northwind": "eligible",
        "eightfold:jobs.northwind.example": "ambiguous",
        "greenhouse:oldco-jobs": "duplicate",
        "greenhouse:heldco": "held",
        "greenhouse:atsco": "ambiguous",
        "greenhouse:twin": "ambiguous",
        "greenhouse:partial": "partial",
        "greenhouse:nocount": "partial",
        "greenhouse:missing": "failed",
        "greenhouse:challenged": "held",
        "smartrecruiters:outside": "held",
    }
    # Eightfold shares northwind.example with the Recruitee candidate, so both stay out.
    expect["recruitee:northwind"] = "ambiguous"
    for key, disposition in expect.items():
        check(found.get(key) == disposition, "%s is %s, expected %s" % (key, found.get(key), disposition))
    manifest = json.loads((tmp / "driver" / "manifest.json").read_text())
    check(manifest["admitted"] == 5, "expected the five unambiguous witnesses, got %s" % manifest["admitted"])
    check(stub_of(tmp)["pushes"] == 0 and stub_of(tmp)["installs"] == 0, "dry-run published a wave")


def generated(count: int) -> tuple[str, list[dict[str, str]], list[dict]]:
    rows = []
    receipts = []
    for index in range(count):
        token = "w%02d" % index
        rows.append(greenhouse(token, "Wave %02d" % index, "%s.example" % token))
        receipts.append(witness("greenhouse:" + token, tech=1))
    return base_seed(), rows, receipts


def test_bounds(tmp: Path) -> None:
    seed, rows, receipts = generated(24)
    env = prepare(tmp, seed, rows, receipts)
    completed = run_driver(tmp, tmp, ["--prior-commit", PRIOR, "--source-sha", PRIOR], env)
    check(completed.returncode == 0, completed.stderr)
    check("below the minimum 25" in completed.stdout, completed.stdout)
    check(not (tmp / "driver" / "manifest.json").exists(), "a short queue must not freeze a wave")
    wide = tmp / "wide"
    wide.mkdir()
    seed, rows, receipts = generated(76)
    env = prepare(wide, seed, rows, receipts)
    completed = run_driver(wide, wide, ["--prior-commit", PRIOR, "--source-sha", PRIOR], env)
    check(completed.returncode == 0, completed.stderr)
    manifest = json.loads((wide / "driver" / "manifest.json").read_text())
    check(manifest["admitted"] == 75 and manifest["min"] == 25 and manifest["max"] == 75, manifest["admitted"])
    found = review_map(wide / "driver" / "review.csv")
    check(found["greenhouse:w75"] == "queued_next_wave", found["greenhouse:w75"])
    check(found["greenhouse:w74"] == "eligible", found["greenhouse:w74"])


def test_append_preserves_seed() -> None:
    original = (
        SEED_HEADER
        + '"Acme, Inc",acme.example,lever,acme,,,,false,verified,\n'
    ).encode()
    added = append_row("New Co", "new.example", "lever", "newco")
    combined = driver.append_seed(original, [added])
    check(combined.startswith(original), "candidate seed rewrote an existing row")
    text = combined.decode()
    check("Acme, Inc" in text and "newco" in text, text)


def append_row(company: str, domain: str, platform: str, token: str) -> dict[str, str]:
    return {
        "company": company, "domain": domain, "platform": platform, "token": token,
        "tenant": "", "site": "", "wd": "", "india_based": "false",
        "how_found": "02c-20|%s:%s|tech=1" % (platform, token), "inactive_reason": "",
    }


def one_wave(root: Path, scenario: dict | None = None, prior: str = PRIOR) -> dict[str, str]:
    rows = [greenhouse("endorlabs", "Endor Labs", "endorlabs.example")]
    receipts = [witness("greenhouse:endorlabs", tech=5)]
    return prepare(root, base_seed(), rows, receipts, scenario, prior)


def execute_args(prior: str = PRIOR, now: str = "2026-12-06T10:00:00+05:30") -> list[str]:
    return [
        "--execute", "--min-boards", "1", "--max-boards", "5",
        "--prior-commit", prior, "--source-sha", PRIOR, "--now", now,
    ]


def test_happy_and_no_republish(tmp: Path) -> None:
    env = one_wave(tmp)
    before = (tmp / "data" / "seed_boards.csv").read_bytes()
    completed = run_driver(tmp, tmp, execute_args(), env)
    check(completed.returncode == 0, completed.stderr + completed.stdout)
    state = stub_of(tmp)
    check(state["pushes"] == 1 and state["commits"] == 1 and state["installs"] == 1 and state["crawls"] == 1, state)
    push_calls = [call for call in state["calls"] if call[:2] == ["git", "push"]]
    check(push_calls == [["git", "push", "--porcelain", "origin", "%s:refs/heads/main" % state["head"]]], push_calls)
    check(any(call[1:4] == ["ls-remote", "origin", "refs/heads/main"] for call in state["calls"]), state["calls"])
    check(state["remote_main"] == state["head"] and state["source_sha"] == PRIOR, "seed-only wave replaced SOURCE_SHA")
    check(state["boards"] == 11 and state["companies"] == 9 and state["jobs"] == 103, state)
    events = (tmp / "driver" / "events.jsonl").read_text()
    check(events.count("seed_pushed") == 1, events)
    check(state["origin"] != PRIOR, "main did not move")
    second = run_driver(tmp, tmp, execute_args(state["origin"]), env)
    check(second.returncode == 0, second.stderr + second.stdout)
    check("below the minimum" in second.stdout, second.stdout)
    check(stub_of(tmp)["pushes"] == 1 and stub_of(tmp)["installs"] == 1, "the reconciled wave was published again")
    check((tmp / "data" / "seed_boards.csv").read_bytes().startswith(before), "existing seed rows were not preserved")


def test_ci_retry_and_crawl_retry(tmp: Path) -> None:
    env = one_wave(tmp, {"ci": "fail-then-pass", "crawl_fails_once": True})
    first = run_driver(tmp, tmp, execute_args(), env)
    check(first.returncode == 5, first.stderr)
    check("do not create a second commit" in first.stderr, first.stderr)
    check(stub_of(tmp)["pushes"] == 1 and stub_of(tmp)["installs"] == 0, stub_of(tmp))
    second = run_driver(tmp, tmp, execute_args(), env)
    check(second.returncode == 7, second.stderr + second.stdout)
    check(stub_of(tmp)["pushes"] == 1 and stub_of(tmp)["installs"] == 1 and stub_of(tmp)["crawls"] == 1, stub_of(tmp))
    third = run_driver(tmp, tmp, execute_args(), env)
    check(third.returncode == 0, third.stderr + third.stdout)
    check(stub_of(tmp)["pushes"] == 1 and stub_of(tmp)["crawls"] == 2 and stub_of(tmp)["installs"] == 1, stub_of(tmp))


def test_mismatch_schedule_lock_and_ambiguity(tmp: Path) -> None:
    env = one_wave(tmp)
    planned = run_driver(tmp, tmp, ["--min-boards", "1", "--max-boards", "5", "--prior-commit", PRIOR, "--source-sha", PRIOR], env)
    check(planned.returncode == 0, planned.stderr)
    frozen = (tmp / "driver" / "manifest.json").read_bytes()
    # HEAD is not the frozen prior. Nothing may be pushed.
    state = stub_of(tmp)
    state["head"] = OTHER
    state["origin"] = OTHER
    state["remote_main"] = OTHER
    state["parents"] = {OTHER: ""}
    state["seeds"] = {OTHER: state["seeds"][PRIOR]}
    (tmp / "stub-state.json").write_text(json.dumps(state))
    mismatch = run_driver(tmp, tmp, execute_args(), env)
    check(mismatch.returncode == 4, mismatch.stderr)
    check("No push was made" in mismatch.stderr, mismatch.stderr)
    check(stub_of(tmp)["pushes"] == 0, "drift still pushed")
    check((tmp / "driver" / "manifest.json").read_bytes() == frozen, "drift rewrote the manifest")

    locked = tmp / "locked"
    locked.mkdir()
    env = one_wave(locked, {"lock": "held"})
    result = run_driver(locked, locked, execute_args(), env)
    check(result.returncode == 3 and "crawl lock" in result.stderr, result.stderr)
    check(stub_of(locked)["pushes"] == 1 and stub_of(locked)["installs"] == 0, "a held lock blocked the seed push or installed anyway: %s" % stub_of(locked))

    window = tmp / "window"
    window.mkdir()
    env = one_wave(window)
    result = run_driver(window, window, execute_args(now="2026-12-06T05:16:00+05:30"), env)
    check(result.returncode == 3 and "15 minute" in result.stderr, result.stderr)
    check(stub_of(window)["pushes"] == 1 and stub_of(window)["installs"] == 0, stub_of(window))
    check(not any(call[0] == "remote" for call in stub_of(window)["calls"]), "a closed window contacted the VM: %s" % stub_of(window)["calls"])

    dirty = tmp / "dirty"
    dirty.mkdir()
    env = one_wave(dirty, {"dirty": True})
    result = run_driver(dirty, dirty, execute_args(), env)
    check(result.returncode == 6 and "other than data/seed_boards.csv" in result.stderr, result.stderr)
    check(stub_of(dirty)["commits"] == 0, "a dirty tree was committed")

    extra = tmp / "extra"
    extra.mkdir()
    env = one_wave(extra, {"extra_cached": True})
    result = run_driver(extra, extra, execute_args(), env)
    check(result.returncode == 3 and "not limited to data/seed_boards.csv" in result.stderr, result.stderr)
    check(stub_of(extra)["pushes"] == 0, "a non-seed commit was pushed")

    ambiguous = tmp / "ambiguous"
    ambiguous.mkdir()
    env = one_wave(ambiguous, {"push_ambiguous": True})
    result = run_driver(ambiguous, ambiguous, execute_args(), env)
    check(result.returncode == 6 and "exactly one update" in result.stderr, result.stderr)
    again = run_driver(ambiguous, ambiguous, execute_args(), env)
    check(again.returncode == 6 and "earlier push" in again.stderr, again.stderr)
    check(stub_of(ambiguous)["pushes"] == 1 and stub_of(ambiguous)["installs"] == 0, stub_of(ambiguous))
    check(stub_of(ambiguous)["remote_main"] == PRIOR, "an ambiguous push moved main")

    moved = tmp / "moved"
    moved.mkdir()
    env = one_wave(moved)
    state = stub_of(moved)
    state["remote_main"] = OTHER
    (moved / "stub-state.json").write_text(json.dumps(state))
    result = run_driver(moved, moved, execute_args(), env)
    check(result.returncode == 4 and "No push was made" in result.stderr, result.stderr)
    check(stub_of(moved)["pushes"] == 0 and stub_of(moved)["commits"] == 0, "a moved main was still committed")

    resume = tmp / "resume-push"
    resume.mkdir()
    env = one_wave(resume, {"ci": "pending"})
    first = run_driver(resume, resume, execute_args(), env)
    check(first.returncode == 5, first.stderr)
    state = stub_of(resume)
    check(state["pushes"] == 1 and state["remote_main"] == state["head"], state)
    state["origin"] = PRIOR
    (resume / "stub-state.json").write_text(json.dumps(state))
    driver_state = json.loads((resume / "driver" / "state.json").read_text())
    driver_state["stage"] = "committed"
    driver_state["push_ambiguous"] = True
    (resume / "driver" / "state.json").write_text(json.dumps(driver_state))
    second = run_driver(resume, resume, execute_args(), env)
    check(second.returncode == 5 and "earlier push" not in second.stderr, second.stderr)
    check(stub_of(resume)["pushes"] == 1 and stub_of(resume)["installs"] == 0, stub_of(resume))


def test_manifest_immutable_and_losses(tmp: Path) -> None:
    env = one_wave(tmp)
    first = run_driver(tmp, tmp, ["--min-boards", "1", "--prior-commit", PRIOR, "--source-sha", PRIOR], env)
    check(first.returncode == 0, first.stderr)
    frozen = (tmp / "driver" / "manifest.json").read_bytes()
    identities = (tmp / "identities.csv").read_text().replace("Endor Labs", "Endor Changed")
    (tmp / "identities.csv").write_text(identities)
    second = run_driver(tmp, tmp, ["--min-boards", "1", "--prior-commit", PRIOR, "--source-sha", PRIOR], env)
    check(second.returncode == 4 and "was not overwritten" in second.stderr, second.stderr)
    check((tmp / "driver" / "manifest.json").read_bytes() == frozen, "manifest bytes changed")

    loss = tmp / "loss"
    loss.mkdir()
    env = one_wave(loss, {"jobs_delta": 0})
    result = run_driver(loss, loss, execute_args(), env)
    check(result.returncode == 7 and "visible jobs" in result.stderr, result.stderr)
    check(stub_of(loss)["crawls"] == 1, stub_of(loss))
    again = run_driver(loss, loss, execute_args(), env)
    check(again.returncode == 7, again.stderr)
    check(stub_of(loss)["crawls"] == 1 and stub_of(loss)["pushes"] == 1, "a failed reconciliation crawled or pushed again")

    merged = tmp / "merged"
    merged.mkdir()
    env = one_wave(merged, {"merged": 1})
    result = run_driver(merged, merged, execute_args(), env)
    check(result.returncode == 7 and "merged" in result.stderr, result.stderr)
    check(stub_of(merged)["installs"] == 1 and stub_of(merged)["crawls"] == 1, stub_of(merged))


if __name__ == "__main__":
    try:
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            test_parse_counts()
            test_teamtailor_registry_labels()
            test_schedule_buffer()
            test_remote_script_scope()
            test_append_preserves_seed()
            for name, function in (
                ("class", test_classification),
                ("bounds", test_bounds),
                ("happy", test_happy_and_no_republish),
                ("retry", test_ci_retry_and_crawl_retry),
                ("stops", test_mismatch_schedule_lock_and_ambiguity),
                ("loss", test_manifest_immutable_and_losses),
            ):
                path = root / name
                path.mkdir()
                function(path)
        print("ok enrollment fixture cases")
    except SystemExit as err:
        if err.code not in (0, None):
            print(err, file=sys.stderr)
            sys.exit(1)
        raise
