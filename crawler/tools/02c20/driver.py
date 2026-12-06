#!/usr/bin/env python3
"""Resumable seed-only enrollment for the fixed twelve-system queue.

Dry-run is the default. --execute is the only path that commits, pushes,
installs a seed, or crawls. This tool does not verify boards itself: it reads
02c-17 checkpoint receipts and an explicit employer-identity file, then reuses
the crawler's seed file and the existing crawl command.

Exit codes:
  0  planned, already reconciled, or nothing to enroll
  2  usage
  3  policy stop (schedule buffer, shared crawl lock, seed-only rule)
  4  drift (commit, seed hash, manifest, or deployed source)
  5  crawler CI is missing, still running, or failed
  6  write ambiguity
  7  unexpected board, company, or job loss, or an unexpected merge
"""

from __future__ import annotations

import argparse
import csv
import hashlib
import io
import json
import os
import re
import shlex
import subprocess
import sys
from datetime import datetime, timedelta, timezone
from pathlib import Path
from urllib.parse import urlparse

IST = timezone(timedelta(hours=5, minutes=30))
IST_OFFSET = 5 * 3600 + 30 * 60
SLOT_SECONDS = (5 * 3600 + 30 * 60, 13 * 3600 + 30 * 60, 21 * 3600 + 30 * 60)
BUFFER_SECONDS = 15 * 60
DEFAULT_MIN = 25
DEFAULT_MAX = 75
DEFAULT_BUDGET = 20 * 60
SEED_RELATIVE = Path("data") / "seed_boards.csv"
SEED_FIELDS = [
    "company", "domain", "platform", "token", "tenant", "site", "wd",
    "india_based", "how_found", "inactive_reason",
]
IDENTITY_FIELDS = [
    "canonical_key", "employer", "domain", "careers_url", "identity_status",
    "platform", "token", "tenant", "site", "wd", "route",
]
TWELVE = frozenset({
    "greenhouse", "lever", "ashby", "workable", "workday", "keka",
    "freshteam", "zohorecruit", "eightfold", "phenom", "recruitee", "teamtailor",
})
PLATFORM_HOSTS = (
    "greenhouse.io", "lever.co", "ashbyhq.com", "workable.com", "myworkdayjobs.com",
    "keka.com", "freshteam.com", "zohorecruit.com", "zohorecruit.in", "recruitee.com",
    "teamtailor.com", "eightfold.ai", "phenom.com", "smartrecruiters.com",
)
BANNED_HOSTS = ("linkedin.com", "indeed.com", "naukri.com")
SAFE_TOKEN = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]{0,120}$")
SAFE_WD = re.compile(r"^wd[0-9]{1,3}$")
KEKA = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$")
ZOHO_HOST = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.zohorecruit\.(?:com|in)$")
ZOHO_PORTAL = re.compile(r"^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$")
FRESHTEAM = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.freshteam\.com$")
RECRUITEE = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.recruitee\.com$")
PHENON_PATH = re.compile(r"^/(?:[a-z]{2}|global)/[a-z]{2}/[a-zA-Z0-9-]+/?$")
TEAMTAILOR_PATH = re.compile(r"^/(?:[a-z]{2}(?:-[a-z]{2})?/)?jobs\.rss$")
TEAMTAILOR_SUFFIX = ".teamtailor.com"
TEAMTAILOR_API = frozenset({
    "api.teamtailor.com", "api.na.teamtailor.com", "api.au.teamtailor.com",
})
KEKA_RESERVED = {"www", "cdn", "careers", "keka", "api", "app", "developers", "help"}
RECRUITEE_RESERVED = {
    "www", "api", "app", "help", "support", "status", "docs", "blog", "cdn",
    "static", "assets", "mail", "careers", "jobs", "offers",
}
SHA40 = re.compile(r"^[0-9a-f]{40}$")
SHA256 = re.compile(r"^[0-9a-f]{64}$")


def porcelain_updates(text: str) -> list[tuple[str, str]]:
    """Machine-readable git push --porcelain ref updates. Human output is ignored."""
    updates = []
    for line in text.splitlines():
        if len(line) < 2 or line[1] != "\t":
            continue
        spec = line[2:].split("\t", 1)[0]
        _src, sep, dst = spec.partition(":")
        if sep and dst:
            updates.append((line[0], dst))
    return updates
OPEN_STAGES = {
    "planned", "committed", "pushed", "ci_green", "installed", "crawling", "crawled",
}
COMPARE_FIELDS = (
    "prior_commit", "source_sha", "prior_seed_sha256", "candidate_seed_sha256",
    "receipts_sha256", "identities_sha256", "members", "min", "max", "admitted",
)

REMOTE_SCRIPT = r"""#!/usr/bin/env bash
# Seed-only install and scoped crawl. No website, API, cron, or binary update.
set -euo pipefail
umask 077
cmd=${1:?command}
shift
root="$HOME/Crypto_Paper_2/naukri247"
stage="$root/app/02c-20-rolling-onboarding"
cd "$root"
mkdir -p "$stage" run
exec 9>run/crawl.lock
flock -n 9 || { echo "Policy stop: shared crawl lock is held. Resume after the current crawl exits."; exit 3; }

hash_file() { sha256sum "$1" | awk '{print $1}'; }

# BEGIN SCHEDULE
check_schedule() {
  budget="$1"
  now="${NOW_EPOCH:-$(date -u +%s)}"
  ist=$((now + 19800))
  sec=$((ist % 86400))
  nearest=86400
  for slot in 19800 48600 77400; do
    delta=$((slot - sec))
    if [ "$delta" -le 0 ]; then
      delta=$((delta + 86400))
    fi
    if [ "$delta" -lt "$nearest" ]; then
      nearest=$delta
    fi
  done
  need=$((budget + 900))
  if [ "$nearest" -le "$need" ]; then
    echo "Policy stop: the next scheduled crawl is in ${nearest}s, inside the ${budget}s crawl budget plus the 15 minute buffer. Resume after that slot."
    exit 3
  fi
}
# END SCHEDULE

case "$cmd" in
  show)
    source_sha=$(tr -d '\n' < app/main/SOURCE_SHA)
    seed_hash=$(hash_file app/main/data/seed_boards.csv)
    seed_commit="-"
    if [ -f app/main/SEED_SHA ]; then
      seed_commit=$(tr -d '\n' < app/main/SEED_SHA)
    fi
    printf 'source_sha=%s\nseed_sha256=%s\nseed_commit=%s\nlock=free\n' "$source_sha" "$seed_hash" "$seed_commit"
    ;;
  install)
    prior=$1 candidate=$2 parent=$3 commit=$4 source=$5 budget=$6
    check_schedule "$budget"
    current_source=$(tr -d '\n' < app/main/SOURCE_SHA)
    [ "$current_source" = "$source" ] || { echo "Drift: SOURCE_SHA is $current_source, expected $source. The checked seed was not installed."; exit 4; }
    staged=$(hash_file "$stage/candidate-seed.csv")
    [ "$staged" = "$candidate" ] || { echo "Drift: staged seed is $staged, expected $candidate. The checked seed was not installed."; exit 4; }
    current_hash=$(hash_file app/main/data/seed_boards.csv)
    seed_commit=""
    if [ -f app/main/SEED_SHA ]; then
      seed_commit=$(tr -d '\n' < app/main/SEED_SHA)
    fi
    if [ "$current_hash" = "$candidate" ] && [ "$seed_commit" = "$commit" ]; then
      echo "already-installed"
      exit 0
    fi
    if [ "$current_hash" = "$candidate" ]; then
      echo "Write ambiguity: the live seed already matches the candidate but SEED_SHA is '${seed_commit:-absent}', not $commit."
      exit 6
    fi
    if [ "$current_hash" != "$prior" ]; then
      echo "Drift: live seed sha256 is $current_hash, expected prior $prior. The checked seed was not installed."
      exit 4
    fi
    if [ -n "$seed_commit" ] && [ "$seed_commit" != "$parent" ]; then
      echo "Drift: SEED_SHA is $seed_commit, expected prior commit $parent."
      exit 4
    fi
    if [ -z "$seed_commit" ] && [ "$parent" != "$source" ]; then
      echo "Drift: SEED_SHA is absent and prior commit $parent is not deployed source $source."
      exit 4
    fi
    tmp=$(mktemp "$stage/seed.XXXXXXXX")
    cp "$stage/candidate-seed.csv" "$tmp"
    mv -Tf "$tmp" app/main/data/seed_boards.csv
    tmpsha=$(mktemp "$stage/sha.XXXXXXXX")
    printf '%s\n' "$commit" > "$tmpsha"
    mv -Tf "$tmpsha" app/main/SEED_SHA
    [ "$(hash_file app/main/data/seed_boards.csv)" = "$candidate" ] || { echo "Write ambiguity: the live seed hash changed during install."; exit 6; }
    echo "installed"
    ;;
  crawl)
    source=$1 seed_hash=$2 seed_commit=$3 limit=$4 budget=$5 wave=$6 wave_hash=$7
    check_schedule "$budget"
    case "$wave" in
      02c20-[0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f]) ;;
      *) echo "Policy stop: refusing a crawl outside this enrollment driver."; exit 3 ;;
    esac
    [ "$budget" -ge 60 ] && [ "$budget" -le 1200 ] || { echo "Policy stop: crawl budget must stay between 60 and 1200 seconds."; exit 3; }
    [ "$limit" -ge 1 ] && [ "$limit" -le 75 ] || { echo "Policy stop: refusing a crawl outside the 1 to 75 board bound."; exit 3; }
    current_source=$(tr -d '\n' < app/main/SOURCE_SHA)
    [ "$current_source" = "$source" ] || { echo "Drift: SOURCE_SHA is $current_source, expected $source."; exit 4; }
    [ "$(hash_file app/main/data/seed_boards.csv)" = "$seed_hash" ] || { echo "Drift: installed seed is not the CI-checked seed."; exit 4; }
    [ "$(tr -d '\n' < app/main/SEED_SHA)" = "$seed_commit" ] || { echo "Drift: SEED_SHA does not match the CI-checked commit."; exit 4; }
    [ "$(hash_file "$stage/wave.csv")" = "$wave_hash" ] || { echo "Drift: staged wave file does not match the frozen manifest."; exit 4; }
    rows=$(($(wc -l < "$stage/wave.csv") - 1))
    [ "$rows" = "$limit" ] || { echo "Drift: wave file has $rows boards, expected $limit."; exit 4; }
    report="$stage/$wave-report.json"
    if [ -e "$report" ]; then
      echo "report-exists"
      exit 0
    fi
    # shellcheck disable=SC1091
    source env.sh
    config_copy=$(mktemp "$stage/crawler-env.XXXXXXXX")
    trap 'unlink "$config_copy"' EXIT
    sed -E '/^[[:space:]]*(export[[:space:]]+)?(HEALTHCHECKS_PING_URL|NAUKRI247_HEALTHCHECKS_URL)[[:space:]]*=/d' config/crawler.env > "$config_copy"
    unset HEALTHCHECKS_PING_URL NAUKRI247_HEALTHCHECKS_URL
    export NAUKRI247_ENV_FILE="$config_copy"
    export GOMAXPROCS=2 GOMEMLIMIT=768MiB GLOBAL_CONCURRENCY=1 HOST_CONCURRENCY=1 HOST_RPS=1
    timeout --kill-after=1m "$budget" nice -n 19 bin/naukri247-crawler crawl \
      --limit "$limit" --seed "$stage/wave.csv" --report "$report"
    ;;
  report)
    wave=$1
    case "$wave" in
      02c20-[0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f]) ;;
      *) echo "Policy stop: refusing a report path outside this enrollment driver."; exit 3 ;;
    esac
    cat "$stage/$wave-report.json"
    ;;
  *)
    echo "Policy stop: $cmd is not a seed-only enrollment command."
    exit 3
    ;;
esac
"""


class Stop(Exception):
    def __init__(self, code: int, message: str):
        super().__init__(message)
        self.code = code


class Result:
    def __init__(self, code: int, out: bytes, err: bytes):
        self.code = code
        self.out = out
        self.err = err

    @property
    def text(self) -> str:
        return self.out.decode()


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def nearest_slot_seconds(epoch: int) -> int:
    second = (epoch + IST_OFFSET) % 86400
    nearest = 86400
    for slot in SLOT_SECONDS:
        delta = slot - second
        if delta <= 0:
            delta += 86400
        if delta < nearest:
            nearest = delta
    return nearest


def schedule_block_reason(epoch: int, budget: int) -> str:
    nearest = nearest_slot_seconds(epoch)
    need = budget + BUFFER_SECONDS
    if nearest <= need:
        return (
            "Policy stop: the next scheduled crawl is in %ss, inside the %ss crawl budget "
            "plus the 15 minute buffer. Resume after that slot."
        ) % (nearest, budget)
    return ""


def parse_now(value: str) -> datetime:
    if not value:
        return datetime.now(IST)
    try:
        parsed = datetime.fromisoformat(value)
    except ValueError as err:
        raise Stop(2, "--now must be an ISO timestamp with a timezone offset") from err
    if parsed.tzinfo is None:
        raise Stop(2, "--now must include a timezone offset")
    return parsed.astimezone(IST)


def read_jsonl(path: Path) -> list[dict]:
    raw = path.read_bytes()
    if raw and not raw.endswith(b"\n"):
        newline = raw.rfind(b"\n")
        raw = raw[: newline + 1] if newline >= 0 else b""
    rows = []
    for index, line in enumerate(raw.decode(errors="replace").splitlines()):
        if not line.strip():
            continue
        try:
            rows.append(json.loads(line))
        except json.JSONDecodeError:
            if index == len(raw.decode(errors="replace").splitlines()) - 1:
                continue
            raise Stop(4, "receipt %s has a damaged line before the end" % path)
    return rows


def canonical_of(line: dict) -> str:
    if line.get("canonical_key"):
        return str(line["canonical_key"])
    board = line.get("Board") or {}
    how = str(line.get("HowFound") or board.get("HowFound") or "")
    for prefix in ("02c-17|", "02c-20|"):
        if how.startswith(prefix):
            return how[len(prefix):]
    platform = str(line.get("platform") or board.get("Platform") or "").strip().lower()
    if not platform:
        return ""
    if platform == "workday":
        tenant = str(line.get("tenant") or board.get("Tenant") or "")
        site = str(line.get("site") or board.get("Site") or "")
        wd = str(line.get("wd") or board.get("WD") or "")
        if tenant and site and wd:
            return "%s:%s|%s|%s" % (platform, tenant, site, wd)
        return ""
    token = str(line.get("token") or board.get("Token") or "")
    if not token:
        return ""
    if platform == "recruitee" and token.endswith(".recruitee.com"):
        return platform + ":" + token[: -len(".recruitee.com")]
    if platform in {"phenom", "eightfold"} and "://" in token:
        host = (urlparse(token).hostname or "").lower()
        return "%s:%s" % (platform, host) if host else ""
    if platform == "zohorecruit" and "/" not in token:
        site = str(line.get("site") or board.get("Site") or "Careers")
        return "%s:%s/%s" % (platform, token, site)
    return platform + ":" + token


def is_hard_stop(line: dict) -> bool:
    if line.get("event") == "start":
        return False
    status = str(line.get("Status") or line.get("verify_status") or "")
    detail = str(line.get("Detail") or line.get("detail") or "")
    if status in {"challenged", "workday_challenge_stop", "forbidden"}:
        return True
    if status.endswith("_cooldown"):
        return True
    blob = status + " " + detail
    return "http_403" in blob or "http_429" in blob


def classify_verify(line: dict) -> dict:
    """Same outcome names as the 02c-17 runner. This does not fetch a board."""
    status = str(line.get("Status") or "")
    detail = str(line.get("Detail") or "")
    tech = int(line.get("Tech") or 0)
    truncated = bool(line.get("Truncated"))
    hard = is_hard_stop(line)
    # 02c-17: an intentional early stop may set Truncated after a positive witness.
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
        "pilot_outcome": outcome,
        "conclusive": conclusive,
        "tech": tech,
        "truncated": truncated,
        "status": status,
        "detail": detail[:300],
        "hard": hard,
    }


def summarize_receipts(paths: list[Path]) -> dict[str, dict]:
    grouped: dict[str, list[dict]] = {}
    order: list[str] = []
    for path in paths:
        for line in read_jsonl(path):
            if line.get("event") == "start":
                continue
            key = canonical_of(line)
            if not key:
                continue
            if key not in grouped:
                order.append(key)
                grouped[key] = []
            grouped[key].append(line)
    found = {}
    for key in order:
        tech = 0
        saw_tech = False
        truncated = False
        outcome = ""
        conclusive = True
        status = ""
        detail = ""
        hard = False
        platform = ""
        token = ""
        for line in grouped[key]:
            board = line.get("Board") or {}
            platform = str(line.get("platform") or board.get("Platform") or platform).lower()
            token = str(line.get("token") or board.get("Token") or token)
            if "Status" in line and "pilot_outcome" not in line:
                classified = classify_verify(line)
                outcome = classified["pilot_outcome"]
                conclusive = classified["conclusive"]
                tech = classified["tech"]
                saw_tech = True
                truncated = classified["truncated"]
                status = classified["status"]
                detail = classified["detail"]
                hard = classified["hard"]
            elif line.get("pilot_outcome"):
                outcome = str(line["pilot_outcome"])
                if "conclusive" in line:
                    conclusive = bool(line["conclusive"])
                if "Tech" in line or "tech" in line:
                    tech = int(line.get("Tech") or line.get("tech") or 0)
                    saw_tech = True
                if "Truncated" in line or "truncated" in line:
                    truncated = bool(line.get("Truncated") or line.get("truncated"))
                status = str(line.get("verify_status") or line.get("Status") or status)
                detail = str(line.get("detail") or line.get("Detail") or line.get("receipt_detail") or detail)
                hard = hard or is_hard_stop(line)
        found[key] = {
            "canonical_key": key,
            "pilot_outcome": outcome,
            "conclusive": conclusive,
            "tech": tech,
            "saw_tech": saw_tech,
            "truncated": truncated,
            "status": status,
            "detail": detail,
            "hard": hard,
            "platform": platform,
            "token": token,
        }
    return found


def host_of(raw: str) -> str:
    return (urlparse(raw).hostname or "").lower().rstrip(".")


def valid_career(raw: str) -> bool:
    parsed = urlparse(raw)
    host = host_of(raw)
    if parsed.scheme != "https" or not host or parsed.username or parsed.port or parsed.fragment:
        return False
    if host.replace(".", "").isdigit() or "." not in host or host.endswith(".local") or host.endswith(".localhost"):
        return False
    return not any(host == banned or host.endswith("." + banned) for banned in BANNED_HOSTS)


def matches_domain(host: str, domain: str) -> bool:
    host = host.lower().rstrip(".")
    domain = domain.lower().rstrip(".")
    return bool(domain) and (host == domain or host.endswith("." + domain))


def teamtailor_label(host: str) -> str:
    """Registry label: drop a literal .teamtailor.com suffix and keep a regional label.

    A host that is not on teamtailor.com stays unchanged. That is the exact custom host.
    """
    if host.endswith(TEAMTAILOR_SUFFIX) and len(host) > len(TEAMTAILOR_SUFFIX):
        return host[: -len(TEAMTAILOR_SUFFIX)]
    return host


def platform_host(host: str) -> bool:
    host = host.lower().rstrip(".")
    return any(host == banned or host.endswith("." + banned) for banned in PLATFORM_HOSTS)


def permitted_route(row: dict[str, str]) -> str:
    """Return an error when the identity is outside the frozen twelve-system routes."""
    platform = row["platform"]
    key = row["canonical_key"]
    prefix = platform + ":"
    if platform not in TWELVE:
        return "platform is outside the fixed twelve-system queue"
    if not key.startswith(prefix) or not key[len(prefix):]:
        return "canonical key does not match the platform"
    board_id = key[len(prefix):]
    token, tenant, site, wd = row["token"], row["tenant"], row["site"], row["wd"]
    route = ""
    if platform == "workday":
        parts = board_id.split("|")
        if len(parts) != 3 or parts != [tenant, site, wd]:
            return "workday identity does not match its canonical key"
        if not (SAFE_TOKEN.fullmatch(tenant) and SAFE_TOKEN.fullmatch(site) and SAFE_WD.fullmatch(wd)) or token:
            return "workday id is not a permitted route"
        route = "https://%s.%s.myworkdayjobs.com/wday/cxs/%s/%s/jobs" % (tenant, wd, tenant, site)
    elif platform == "zohorecruit":
        host, sep, portal = board_id.partition("/")
        if not sep or token != host or site != portal or tenant or wd:
            return "zoho identity does not match its canonical key"
        if not (ZOHO_HOST.fullmatch(host) and ZOHO_PORTAL.fullmatch(portal)):
            return "zoho id is not a permitted route"
        route = "https://" + host + "/jobs/" + portal
    elif platform == "keka":
        if token != board_id or tenant or site or wd or not (KEKA.fullmatch(board_id) and board_id not in KEKA_RESERVED):
            return "keka id is not a permitted employer route"
        route = "https://" + board_id + ".keka.com/careers"
    elif platform == "freshteam":
        if token != board_id or tenant or site or wd or not FRESHTEAM.fullmatch(board_id):
            return "freshteam id is not a permitted route"
        route = "https://" + board_id + "/jobs"
    elif platform in {"greenhouse", "lever", "ashby", "workable"}:
        if token != board_id or tenant or site or wd or not SAFE_TOKEN.fullmatch(board_id):
            return platform + " id is not a permitted route"
        route = {
            "greenhouse": "https://boards-api.greenhouse.io/v1/boards/" + board_id + "/jobs",
            "lever": "https://api.lever.co/v0/postings/" + board_id + "?mode=json",
            "ashby": "https://api.ashbyhq.com/posting-api/job-board/" + board_id + "?includeCompensation=true",
            "workable": "https://apply.workable.com/" + board_id,
        }[platform]
    elif platform == "phenom":
        if tenant or site or wd or token != row["route"] or not valid_career(token):
            return "phenom url is not a permitted search list"
        parsed = urlparse(token)
        if not PHENON_PATH.fullmatch(parsed.path or "") or (parsed.query not in ("", "qcountry=India")):
            return "phenom url is not a permitted search list"
        if board_id != host_of(token):
            return "phenom identity does not match its canonical key"
        route = token
    elif platform == "eightfold":
        origin = "https://" + board_id
        if token != origin or site != row["domain"] or tenant or wd:
            return "eightfold identity does not match its canonical key"
        if not (valid_career(origin) and valid_career("https://" + row["domain"])):
            return "eightfold id is not a permitted careers origin"
        route = origin + "/api/pcsx/search"
    elif platform == "recruitee":
        host = board_id + ".recruitee.com"
        if token != host or tenant or site or wd or board_id in RECRUITEE_RESERVED or not RECRUITEE.fullmatch(host):
            return "recruitee host is not a permitted employer route"
        route = "https://" + host + "/api/offers.xml"
    elif platform == "teamtailor":
        if token != row["route"] or tenant or site or wd or not valid_career(token):
            return "teamtailor feed is not a public jobs.rss route"
        parsed = urlparse(token)
        host = host_of(token)
        if parsed.query or host in TEAMTAILOR_API or not TEAMTAILOR_PATH.fullmatch(parsed.path or ""):
            return "teamtailor feed is not a public jobs.rss route"
        if board_id != teamtailor_label(host):
            return "teamtailor identity does not match its canonical key"
        route = token
    if route != row["route"]:
        return "identity route is not the permitted source route"
    return ""


def official_identity_error(row: dict[str, str]) -> str:
    domain = row["domain"].lower().strip()
    if not row["employer"].strip():
        return "employer name is empty"
    if not valid_career("https://" + domain):
        return "official domain is not a public company host"
    if platform_host(domain):
        return "official domain is an ATS host, not an employer domain"
    if not valid_career(row["careers_url"]):
        return "careers URL is not a public https employer page"
    careers_host = host_of(row["careers_url"])
    if platform_host(careers_host):
        return "careers URL is on an ATS host, not the official employer domain"
    if not matches_domain(careers_host, domain):
        return "careers URL is not on the official employer domain"
    return ""


def receipt_disposition(receipt: dict | None) -> tuple[str, str]:
    if receipt is None:
        return "held", "no first-witness receipt for this identity"
    outcome = receipt["pilot_outcome"]
    if receipt["hard"] or outcome == "disallowed_access":
        return "held", "receipt is a policy stop (%s)" % (outcome or receipt["status"])
    if outcome == "confirmed_eligible_witness" and receipt["conclusive"] and receipt["tech"] > 0:
        return "eligible", "successful first-witness receipt"
    if outcome == "confirmed_eligible_witness":
        return "partial", "receipt is named eligible but has no positive first-witness count"
    if receipt["truncated"] or outcome in {"deferred_capped", "deferred_inconclusive", "interrupted", "dry_run"}:
        return "partial", "receipt is partial (%s)" % (outcome or "truncated")
    if outcome in {"complete_empty", "board_absent"} or receipt["status"]:
        return "failed", "receipt is not a successful first witness (%s)" % (outcome or receipt["status"])
    return "partial", "receipt has no conclusive first witness"


def seed_identity(platform: str, token: str, tenant: str, site: str, wd: str) -> tuple[str, ...]:
    if platform == "workday":
        return (platform, tenant, site, wd)
    if platform == "zohorecruit":
        return (platform, token, site or "Careers")
    if platform in {"phenom", "eightfold"}:
        return (platform, host_of(token) if "://" in token else token.lower())
    return (platform, token)


def load_seed(path: Path) -> tuple[bytes, list[dict[str, str]]]:
    data = path.read_bytes()
    text = data.decode()
    reader = csv.DictReader(io.StringIO(text))
    if reader.fieldnames is None or [name.strip() for name in reader.fieldnames][: len(SEED_FIELDS)] != SEED_FIELDS:
        raise Stop(4, "seed is missing the standard header")
    rows = []
    for row in reader:
        rows.append({name: (row.get(name) or "").strip() for name in SEED_FIELDS})
    return data, rows


def load_identities(path: Path) -> list[dict[str, str]]:
    with path.open(newline="") as handle:
        reader = csv.DictReader(handle)
        if reader.fieldnames is None or [name.strip() for name in reader.fieldnames] != IDENTITY_FIELDS:
            raise Stop(2, "identities CSV must use the official employer columns")
        return [{name: (row.get(name) or "").strip() for name in IDENTITY_FIELDS} for row in reader]


def parse_counts(text: str) -> dict[str, int]:
    companies = None
    jobs = None
    boards = 0
    in_platforms = False
    saw_platforms = False
    lines = text.splitlines()
    index = 0
    while index < len(lines):
        line = lines[index]
        if "companies" in line and "india_based" in line:
            index += 2
            if index < len(lines):
                companies = int(line_field(lines[index], 0))
        elif "platform" in line and "boards" in line and "companies_with_jobs" not in line:
            in_platforms = True
            saw_platforms = True
        elif in_platforms:
            if not line.strip():
                in_platforms = False
            else:
                cells = [cell.strip() for cell in line.split("|")]
                if len(cells) >= 2 and cells[1].isdigit():
                    boards += int(cells[1])
        elif "jobs" in line and "companies_with_jobs" in line:
            index += 2
            if index < len(lines):
                jobs = int(line_field(lines[index], 0))
        index += 1
    if companies is None or jobs is None or not saw_platforms:
        raise Stop(6, "coverage output did not include board, company, and visible job counts")
    return {"boards": boards, "companies": companies, "visible_jobs": jobs}


def line_field(line: str, position: int) -> str:
    return [cell.strip() for cell in line.split("|")][position]


def append_seed(original: bytes, rows: list[dict[str, str]]) -> bytes:
    if not original.endswith(b"\n"):
        raise Stop(4, "seed file has no trailing newline; refusing to rewrite it")
    buffer = io.StringIO()
    writer = csv.DictWriter(buffer, fieldnames=SEED_FIELDS, lineterminator="\n")
    for row in rows:
        writer.writerow(row)
    return original + buffer.getvalue().encode()


def wave_csv(rows: list[dict[str, str]]) -> bytes:
    buffer = io.StringIO()
    writer = csv.DictWriter(buffer, fieldnames=SEED_FIELDS, lineterminator="\n")
    writer.writeheader()
    writer.writerows(rows)
    return buffer.getvalue().encode()


def atomic_text(path: Path, text: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(path.suffix + ".tmp")
    temporary.write_text(text)
    fd = temporary.open("rb+")
    try:
        os.fsync(fd.fileno())
    finally:
        fd.close()
    os.replace(temporary, path)


def write_immutable(path: Path, text: str) -> None:
    if path.exists():
        current = path.read_text()
        if current != text:
            raise Stop(4, "refusing to overwrite the frozen wave manifest %s" % path.name)
        return
    atomic_text(path, text)


def dumps(payload: dict) -> str:
    return json.dumps(payload, indent=2, sort_keys=True) + "\n"


class Driver:
    def __init__(self, args: argparse.Namespace):
        self.args = args
        self.root = Path(args.state)
        self.repo = Path(args.repo)
        self.seed_path = Path(args.seed)
        self.now = parse_now(args.now)
        self.epoch = int(self.now.timestamp())
        self.budget = args.crawl_budget_seconds
        self.state: dict = {}
        self.manifest: dict | None = None

    def fail(self, code: int, message: str) -> None:
        message = message.strip()
        if self.root.exists():
            self.state["last_error"] = message
            self.state["last_code"] = code
            self.save()
            self.event("stop", {"code": code, "message": message})
        raise Stop(code, message)

    def save(self) -> None:
        atomic_text(self.root / "state.json", dumps(self.state))

    def event(self, name: str, detail: dict | None = None) -> None:
        row = {
            "at": self.now.isoformat(),
            "event": name,
            "wave_id": self.state.get("wave_id", ""),
        }
        if detail:
            row.update(detail)
        path = self.root / "events.jsonl"
        with path.open("a") as handle:
            handle.write(json.dumps(row, sort_keys=True) + "\n")
            handle.flush()
            os.fsync(handle.fileno())

    def load(self) -> None:
        self.root.mkdir(parents=True, exist_ok=True)
        path = self.root / "state.json"
        self.state = json.loads(path.read_text()) if path.exists() else {}
        manifest_path = self.root / "manifest.json"
        if manifest_path.exists():
            self.manifest = json.loads(manifest_path.read_text())

    def run(self, argv: list[str], data: bytes | None = None) -> Result:
        if argv and argv[0] == "ssh" and os.environ.get("NAUKRI247_ENROLL_FORBID_SSH") == "1":
            self.fail(2, "ssh is forbidden in the fixture run")
        completed = subprocess.run(argv, input=data, cwd=self.repo, capture_output=True, check=False)
        return Result(completed.returncode, completed.stdout, completed.stderr)

    def command(self, name: str) -> str:
        if self.args.commands:
            return str(Path(self.args.commands) / name)
        return name

    def git(self, *args: str) -> Result:
        result = self.run([self.command("git"), *args])
        if result.code != 0:
            detail = (result.err or result.out).decode().strip()
            self.fail(6, "git %s failed: %s" % (" ".join(args[:2]), detail))
        return result

    def counts(self) -> dict[str, int]:
        if self.args.commands:
            argv = [self.command("counts")]
        elif self.args.counts_command:
            argv = shlex.split(self.args.counts_command)
        else:
            self.fail(2, "execute requires --counts-command, for example bash ../tools/coverage-count.sh")
        result = self.run(argv)
        if result.code != 0:
            self.fail(6, "coverage count failed: %s" % (result.err or result.out).decode().strip())
        try:
            return parse_counts(result.text)
        except Stop as err:
            self.fail(err.code, str(err))
        raise AssertionError("counts")

    def remote(self, args: list[str], data: bytes | None = None) -> Result:
        for value in args[1:]:
            if not re.fullmatch(r"[A-Za-z0-9_.:-]{1,80}", value):
                self.fail(3, "refusing a remote argument outside the seed-only contract")
        if self.args.commands:
            result = self.run([self.command("remote"), *args], data)
        else:
            if args[0] == "stage":
                name = args[1]
                if name not in {"candidate-seed.csv", "wave.csv"} or data is None:
                    self.fail(3, "staging name is not part of the seed-only wave")
                remote = (
                    "umask 077 && mkdir -p \"$HOME/Crypto_Paper_2/naukri247/app/02c-20-rolling-onboarding\" && "
                    "cat > \"$HOME/Crypto_Paper_2/naukri247/app/02c-20-rolling-onboarding/%s\"" % name
                )
                result = self.run(["ssh", "collegeVM-Mudit", remote], data)
            else:
                env = "NOW_EPOCH=%s " % self.epoch
                result = self.run(
                    ["ssh", "collegeVM-Mudit", env + "bash -s -- " + " ".join(args)],
                    REMOTE_SCRIPT.encode(),
                )
        if result.code == 0:
            return result
        text = (result.err or result.out).decode().strip()
        if result.code in {3, 4, 5, 6, 7}:
            self.fail(result.code, text)
        self.fail(6, "remote %s failed (%s): %s" % (args[0], result.code, text))
        raise AssertionError("remote")

    def build(self) -> tuple[dict | None, list[dict[str, str]]]:
        if self.seed_path.resolve() != (self.repo / SEED_RELATIVE).resolve():
            raise Stop(2, "--seed must be data/seed_boards.csv inside --repo")
        if not SHA40.fullmatch(self.args.prior_commit) or not SHA40.fullmatch(self.args.source_sha):
            raise Stop(2, "--prior-commit and --source-sha must be 40 lowercase hex characters")
        if not 60 <= self.budget <= DEFAULT_BUDGET:
            raise Stop(2, "--crawl-budget-seconds must be between 60 and 1200")
        if not 1 <= self.args.min_boards <= self.args.max_boards <= DEFAULT_MAX:
            raise Stop(2, "a wave must stay inside 1 to 75 boards; the default is 25 to 75")
        original, seed_rows = load_seed(self.seed_path)
        identities = load_identities(Path(self.args.identities))
        receipts = summarize_receipts([Path(path) for path in self.args.receipts])
        domains = {row["domain"].lower() for row in seed_rows}
        names = {row["company"].casefold() for row in seed_rows}
        enrolled = {
            seed_identity(row["platform"], row["token"], row["tenant"], row["site"], row["wd"])
            for row in seed_rows
        }
        seen_keys: dict[str, int] = {}
        for row in identities:
            seen_keys[row["canonical_key"]] = seen_keys.get(row["canonical_key"], 0) + 1
        review: list[dict[str, str]] = []
        eligible: list[dict[str, str]] = []
        for row in identities:
            disposition, reason = self.classify_row(row, receipts, seen_keys, domains, names, enrolled)
            review.append({
                "canonical_key": row["canonical_key"],
                "employer": row["employer"],
                "domain": row["domain"],
                "platform": row["platform"],
                "disposition": disposition,
                "reason": reason,
            })
            if disposition == "eligible":
                eligible.append(row)
        eligible.sort(key=lambda row: (row["platform"], row["canonical_key"]))
        ambiguous_keys = set()
        claimed: dict[tuple, str] = {}
        for row in eligible:
            identity = seed_identity(row["platform"], row["token"], row["tenant"], row["site"], row["wd"])
            name = row["employer"].casefold()
            domain = row["domain"].lower()
            for marker in (identity, ("name", name), ("domain", domain)):
                previous = claimed.get(marker)
                if previous and previous != row["canonical_key"]:
                    ambiguous_keys.add(previous)
                    ambiguous_keys.add(row["canonical_key"])
                claimed[marker] = row["canonical_key"]
        if ambiguous_keys:
            kept = []
            for row in eligible:
                if row["canonical_key"] in ambiguous_keys:
                    for item in review:
                        if item["canonical_key"] == row["canonical_key"] and item["disposition"] == "eligible":
                            item["disposition"] = "ambiguous"
                            item["reason"] = "another candidate shares this employer, domain, or board"
                else:
                    kept.append(row)
            eligible = kept
        chosen = eligible[: self.args.max_boards]
        overflow = {row["canonical_key"] for row in eligible[self.args.max_boards:]}
        for item in review:
            if item["canonical_key"] in overflow and item["disposition"] == "eligible":
                item["disposition"] = "queued_next_wave"
                item["reason"] = "eligible after this wave reaches its maximum"
        self.write_review(review)
        if len(chosen) < self.args.min_boards:
            atomic_text(self.root / "plan.json", dumps({
                "wave": None,
                "eligible": len(eligible),
                "minimum": self.args.min_boards,
                "maximum": self.args.max_boards,
                "reason": "%d eligible boards is below the minimum %d" % (len(eligible), self.args.min_boards),
            }))
            print("%d eligible boards is below the minimum %d. Nothing was pushed." % (len(eligible), self.args.min_boards))
            return None, review
        members = []
        seed_additions = []
        for row in chosen:
            receipt = receipts[row["canonical_key"]]
            how = "02c-20|%s|tech=%d" % (row["canonical_key"], receipt["tech"])
            addition = {
                "company": row["employer"],
                "domain": row["domain"],
                "platform": row["platform"],
                "token": row["token"],
                "tenant": row["tenant"],
                "site": row["site"],
                "wd": row["wd"],
                "india_based": "false",
                "how_found": how,
                "inactive_reason": "",
            }
            seed_additions.append(addition)
            members.append({
                "canonical_key": row["canonical_key"],
                "employer": row["employer"],
                "domain": row["domain"],
                "platform": row["platform"],
                "token": row["token"],
                "tenant": row["tenant"],
                "site": row["site"],
                "wd": row["wd"],
                "route": row["route"],
                "careers_url": row["careers_url"],
                "how_found": how,
                "tech": receipt["tech"],
            })
        candidate = append_seed(original, seed_additions)
        parsed_old = [line for line in original.decode().splitlines()]
        parsed_new = candidate.decode().splitlines()
        if parsed_new[: len(parsed_old)] != parsed_old:
            raise Stop(7, "the candidate seed does not preserve every current seed row")
        prior_hash = sha256_bytes(original)
        candidate_hash = sha256_bytes(candidate)
        keys = [member["canonical_key"] for member in members]
        identity = self.args.prior_commit + "\n" + prior_hash + "\n" + "\n".join(keys)
        manifest = {
            "admitted": len(members),
            "candidate_seed_sha256": candidate_hash,
            "created_at": self.now.isoformat(),
            "identities_sha256": sha256_bytes(Path(self.args.identities).read_bytes()),
            "max": self.args.max_boards,
            "members": members,
            "min": self.args.min_boards,
            "prior_commit": self.args.prior_commit,
            "prior_seed_sha256": prior_hash,
            "receipts_sha256": sha256_bytes(b"".join(Path(path).read_bytes() for path in self.args.receipts)),
            "source_sha": self.args.source_sha,
            "wave_id": "02c20-" + hashlib.sha256(identity.encode()).hexdigest()[:12],
        }
        manifest["wave_csv_sha256"] = sha256_bytes(wave_csv(seed_additions))
        self.candidate_bytes = candidate
        self.wave_bytes = wave_csv(seed_additions)
        return manifest, review

    def classify_row(self, row, receipts, seen_keys, domains, names, enrolled) -> tuple[str, str]:
        if seen_keys[row["canonical_key"]] > 1:
            return "ambiguous", "more than one identity row uses this canonical key"
        status = row["identity_status"]
        if status == "held":
            return "held", "employer identity is explicitly held"
        if status != "verified":
            return "ambiguous", "employer identity is not explicitly verified"
        route_error = permitted_route(row)
        if route_error:
            if "outside the fixed" in route_error:
                return "held", route_error
            return "ambiguous", route_error
        official_error = official_identity_error(row)
        if official_error:
            return "ambiguous", official_error
        receipt = receipts.get(row["canonical_key"])
        disposition, reason = receipt_disposition(receipt)
        if disposition != "eligible":
            return disposition, reason
        if row["platform"] != receipt["platform"] and receipt["platform"]:
            return "ambiguous", "receipt platform does not match the verified identity"
        identity = seed_identity(row["platform"], row["token"], row["tenant"], row["site"], row["wd"])
        if identity in enrolled or row["domain"].lower() in domains or row["employer"].casefold() in names:
            return "duplicate", "already enrolled on the current seed"
        return "eligible", reason

    def write_review(self, review: list[dict[str, str]]) -> None:
        buffer = io.StringIO()
        writer = csv.DictWriter(
            buffer,
            fieldnames=["canonical_key", "employer", "domain", "platform", "disposition", "reason"],
            lineterminator="\n",
        )
        writer.writeheader()
        writer.writerows(review)
        atomic_text(self.root / "review.csv", buffer.getvalue())

    def freeze(self, fresh: dict) -> dict:
        path = self.root / "manifest.json"
        if self.manifest is not None:
            if any(self.manifest.get(field) != fresh.get(field) for field in COMPARE_FIELDS):
                self.fail(
                    4,
                    "Drift: frozen wave %s does not match the current receipts, identities, or seed. "
                    "The manifest was not overwritten." % self.manifest.get("wave_id"),
                )
            return self.manifest
        text = dumps(fresh)
        write_immutable(path, text)
        self.manifest = fresh
        self.state.update({
            "wave_id": fresh["wave_id"],
            "stage": "planned",
            "candidate_commit": "",
            "push_ambiguous": False,
        })
        self.save()
        self.event("planned", {"admitted": fresh["admitted"]})
        return fresh

    def advance(self) -> int:
        if self.state.get("push_ambiguous"):
            commit = self.state.get("candidate_commit") or ""
            if SHA40.fullmatch(commit) and self.remote_main() == commit:
                self.state["push_ambiguous"] = False
                self.state["stage"] = "pushed"
                self.save()
                self.event("seed_pushed", {"commit": commit, "confirmed": "ls-remote"})
            else:
                self.fail(
                    6,
                    "Write ambiguity: an earlier push did not name a single main update. "
                    "Inspect origin/main before resuming. This wave was not installed.",
                )
        stage = self.state.get("stage")
        if stage in {"planned", "committed"}:
            self.commit_and_push()
            stage = self.state["stage"]
        if stage == "pushed":
            self.wait_for_ci()
            stage = self.state["stage"]
        if stage == "ci_green":
            self.preflight()
            if "counts_before" not in self.state:
                self.state["counts_before"] = self.counts()
                self.save()
            self.install_seed()
            stage = self.state["stage"]
        if stage in {"installed", "crawling"}:
            self.preflight()
            self.crawl()
            stage = self.state["stage"]
        if stage == "crawled":
            self.reconcile()
        if self.state.get("stage") != "reconciled":
            self.fail(6, "wave %s stopped in stage %s" % (self.manifest["wave_id"], self.state.get("stage")))
        print("reconciled wave %s" % self.manifest["wave_id"])
        return 0

    def preflight(self) -> None:
        reason = schedule_block_reason(self.epoch, self.budget)
        if reason:
            self.fail(3, reason)
        result = self.remote(["show"])
        live = {}
        for line in result.text.splitlines():
            if "=" not in line:
                continue
            key, value = line.split("=", 1)
            live[key] = value
        manifest = self.manifest
        if live.get("lock") not in {None, "free"}:
            self.fail(3, "Policy stop: shared crawl lock is held. Resume after the current crawl exits.")
        if live.get("source_sha") != manifest["source_sha"]:
            self.fail(
                4,
                "Drift: deployed SOURCE_SHA is %s, expected %s. The checked seed was not installed."
                % (live.get("source_sha"), manifest["source_sha"]),
            )
        live_seed = live.get("seed_sha256")
        if live_seed not in {manifest["prior_seed_sha256"], manifest["candidate_seed_sha256"]}:
            self.fail(
                4,
                "Drift: live seed sha256 is %s; wave %s expected prior %s. The checked seed was not installed."
                % (live_seed, manifest["wave_id"], manifest["prior_seed_sha256"]),
            )

    def remote_main(self) -> str:
        result = self.run([self.command("git"), "ls-remote", "origin", "refs/heads/main"])
        if result.code != 0:
            detail = (result.err or result.out).decode().strip()
            self.fail(6, "git ls-remote origin refs/heads/main failed: %s" % detail)
        lines = [line for line in result.text.splitlines() if line.strip()]
        if len(lines) != 1 or "\t" not in lines[0]:
            self.fail(6, "Write ambiguity: git ls-remote did not return exactly one refs/heads/main id.")
        sha, ref = lines[0].split("\t", 1)
        if ref.strip() != "refs/heads/main" or not SHA40.fullmatch(sha):
            self.fail(6, "Write ambiguity: git ls-remote returned %r." % lines[0])
        return sha

    def confirm_pushed(self, commit: str) -> None:
        self.state["push_ambiguous"] = False
        self.state["candidate_commit"] = commit
        self.state["stage"] = "pushed"
        self.save()
        self.event("seed_pushed", {"commit": commit})

    def commit_and_push(self) -> None:
        manifest = self.manifest
        head = self.git("rev-parse", "HEAD").text.strip()
        origin = self.git("rev-parse", "origin/main").text.strip()
        remote = self.remote_main()
        shown = self.git("show", "HEAD:data/seed_boards.csv").out
        shown_hash = sha256_bytes(shown)
        candidate = manifest["candidate_seed_sha256"]
        prior = manifest["prior_commit"]
        if shown_hash == candidate and head != prior:
            parent = self.git("rev-parse", "HEAD^").text.strip()
            if parent != prior or origin not in {prior, head} or remote not in {prior, head}:
                self.fail(4, "Drift: candidate commit %s is not a direct child of prior %s." % (head, prior))
            self.state["candidate_commit"] = head
            self.state["stage"] = "committed"
            self.save()
        elif head != prior or origin != prior or remote != prior or shown_hash != manifest["prior_seed_sha256"]:
            self.fail(
                4,
                "Drift: HEAD is %s and origin/main is %s; frozen wave %s expected prior %s. No push was made."
                % (head, remote, manifest["wave_id"], prior),
            )
        if self.state.get("stage") != "committed":
            self.write_candidate_and_commit()
        if self.state.get("stage") == "pushed":
            return
        commit = self.state["candidate_commit"]
        remote = self.remote_main()
        if remote == commit:
            self.confirm_pushed(commit)
            return
        if remote != prior:
            self.fail(4, "Drift: origin/main is %s, expected prior %s. No further push was made." % (remote, prior))
        pushed = self.run([
            self.command("git"), "push", "--porcelain", "origin", "%s:refs/heads/main" % commit,
        ])
        updates = porcelain_updates(pushed.out.decode())
        if pushed.code != 0 or updates not in ([(" ", "refs/heads/main")], [("=", "refs/heads/main")]):
            self.state["push_ambiguous"] = True
            self.save()
            detail = (pushed.err or pushed.out).decode().strip()
            self.fail(
                6,
                "Write ambiguity: git push did not report exactly one update of %s to main. %s "
                "Inspect origin/main before resuming. This wave was not installed." % (commit, detail),
            )
        remote = self.remote_main()
        if remote != commit:
            self.state["push_ambiguous"] = True
            self.save()
            self.fail(6, "Write ambiguity: origin/main is %s after the push, not %s." % (remote, commit))
        self.confirm_pushed(commit)

    def write_candidate_and_commit(self) -> None:
        manifest = self.manifest
        status_result = self.git("status", "--porcelain")
        status = [line for line in status_result.text.splitlines() if line.strip()]
        unexpected = [line for line in status if not line.endswith("data/seed_boards.csv")]
        if unexpected:
            self.fail(
                6,
                "Write ambiguity: the worktree has changes other than data/seed_boards.csv (%s). Nothing was committed."
                % status_result.text.strip(),
            )
        worktree = self.seed_path.read_bytes()
        if status and sha256_bytes(worktree) != manifest["candidate_seed_sha256"]:
            self.fail(6, "Write ambiguity: data/seed_boards.csv is dirty and is not the frozen candidate.")
        if not status:
            if sha256_bytes(worktree) != manifest["prior_seed_sha256"]:
                self.fail(4, "Drift: the worktree seed does not match the frozen prior seed.")
            self.seed_path.write_bytes(self.candidate_bytes)
        added = self.git("add", "--", "data/seed_boards.csv")
        del added
        names = [line.strip() for line in self.git("diff", "--cached", "--name-only").text.splitlines() if line.strip()]
        if names != ["data/seed_boards.csv"]:
            self.fail(3, "Policy stop: the commit is not limited to data/seed_boards.csv (%s)." % ", ".join(names))
        message = "Enroll %d verified boards in seed-only wave %s." % (manifest["admitted"], manifest["wave_id"])
        self.git("commit", "-m", message)
        head = self.git("rev-parse", "HEAD").text.strip()
        if not SHA40.fullmatch(head) or sha256_bytes(self.git("show", "HEAD:data/seed_boards.csv").out) != manifest["candidate_seed_sha256"]:
            self.fail(6, "Write ambiguity: the new commit does not contain the frozen seed.")
        parent = self.git("rev-parse", "HEAD^").text.strip()
        if parent != manifest["prior_commit"]:
            self.fail(4, "Drift: the new commit parent is %s, expected %s." % (parent, manifest["prior_commit"]))
        self.state["candidate_commit"] = head
        self.state["stage"] = "committed"
        self.save()

    def wait_for_ci(self) -> None:
        commit = self.state["candidate_commit"]
        result = self.run([
            self.command("gh"), "run", "list", "-R", "yashkumarvaibhav/naukri247",
            "--commit", commit, "--workflow", "crawler.yml",
            "--json", "conclusion,databaseId,event,headSha,status",
        ])
        if result.code != 0:
            self.fail(5, "Crawler CI could not be read: %s" % (result.err or result.out).decode().strip())
        try:
            runs = json.loads(result.text or "[]")
        except json.JSONDecodeError:
            self.fail(6, "Write ambiguity: crawler CI response was not JSON")
        code, message = judge_ci(runs, commit)
        if code:
            self.fail(code, message)
        self.state["stage"] = "ci_green"
        self.save()
        self.event("ci_green", {"commit": commit, "run": runs[0].get("databaseId")})

    def install_seed(self) -> None:
        manifest = self.manifest
        self.remote(["stage", "candidate-seed.csv", manifest["candidate_seed_sha256"]], self.candidate_bytes)
        self.remote(["stage", "wave.csv", manifest["wave_csv_sha256"]], self.wave_bytes)
        self.remote([
            "install",
            manifest["prior_seed_sha256"],
            manifest["candidate_seed_sha256"],
            manifest["prior_commit"],
            self.state["candidate_commit"],
            manifest["source_sha"],
            str(self.budget),
        ])
        self.state["stage"] = "installed"
        self.save()
        self.event("installed", {"commit": self.state["candidate_commit"]})

    def crawl(self) -> None:
        manifest = self.manifest
        self.state["stage"] = "crawling"
        self.save()
        self.remote([
            "crawl",
            manifest["source_sha"],
            manifest["candidate_seed_sha256"],
            self.state["candidate_commit"],
            str(manifest["admitted"]),
            str(self.budget),
            manifest["wave_id"],
            manifest["wave_csv_sha256"],
        ])
        report = self.remote(["report", manifest["wave_id"]])
        try:
            summary = json.loads(report.text)
        except json.JSONDecodeError:
            self.fail(6, "Write ambiguity: the scoped crawl report is not JSON")
        self.state["report"] = {
            "BoardsOK": summary.get("BoardsOK"),
            "BoardsFailed": summary.get("BoardsFailed"),
            "BoardsNotModified": summary.get("BoardsNotModified"),
            "BoardsTruncated": summary.get("BoardsTruncated"),
            "Challenged": summary.get("Challenged"),
            "Merged": summary.get("Merged"),
            "Expired": summary.get("Expired"),
            "Deferred429": len(summary.get("Deferred429") or []),
        }
        self.state["stage"] = "crawled"
        self.save()
        self.event("crawled", self.state["report"])
        self.judge_report(self.state["report"])

    def judge_report(self, report: dict) -> None:
        admitted = self.manifest["admitted"]
        wave = self.manifest["wave_id"]
        if report["Challenged"] or report["Deferred429"]:
            self.fail(3, "Policy stop: wave %s crawl hit a challenge or rate limit. No further wave was started." % wave)
        if report["BoardsOK"] != admitted or report["BoardsFailed"] or report["BoardsNotModified"] or report["BoardsTruncated"]:
            self.fail(
                7,
                "Reconciliation stop: wave %s crawl did not finish all %d new boards cleanly (%s). "
                "No further wave was started." % (wave, admitted, json.dumps(report, sort_keys=True)),
            )
        if report["Merged"] or report["Expired"]:
            self.fail(
                7,
                "Reconciliation stop: wave %s crawl merged %s and expired %s existing jobs. "
                "No further wave was started." % (wave, report["Merged"], report["Expired"]),
            )

    def reconcile(self) -> None:
        self.judge_report(self.state["report"])
        after = self.counts()
        before = self.state.get("counts_before")
        if not before:
            self.fail(6, "Write ambiguity: board counts from before the wave were not recorded.")
        admitted = self.manifest["admitted"]
        self.state["counts_after"] = after
        self.save()
        self.event("counts", {"before": before, "after": after})
        if after["boards"] != before["boards"] + admitted:
            self.fail(
                7,
                "Reconciliation stop: visible boards went from %d to %d; wave %s admitted %d. "
                "No further wave was started."
                % (before["boards"], after["boards"], self.manifest["wave_id"], admitted),
            )
        if after["companies"] != before["companies"] + admitted:
            self.fail(
                7,
                "Reconciliation stop: companies went from %d to %d; wave %s expected %d new employers. "
                "No further wave was started."
                % (before["companies"], after["companies"], self.manifest["wave_id"], admitted),
            )
        if after["visible_jobs"] <= before["visible_jobs"]:
            self.fail(
                7,
                "Reconciliation stop: visible jobs went from %d to %d after wave %s. "
                "No further wave was started."
                % (before["visible_jobs"], after["visible_jobs"], self.manifest["wave_id"]),
            )
        self.state["stage"] = "reconciled"
        self.save()
        self.event("reconciled", {"commit": self.state["candidate_commit"]})

    def verify_open_inputs(self) -> None:
        manifest = self.manifest
        if manifest is None:
            self.fail(6, "Write ambiguity: the wave state is open but the manifest is missing.")
        if self.args.prior_commit != manifest["prior_commit"] or self.args.source_sha != manifest["source_sha"]:
            self.fail(4, "Drift: this command's prior commit or source SHA does not match frozen wave %s." % manifest["wave_id"])
        if self.args.min_boards != manifest["min"] or self.args.max_boards != manifest["max"]:
            self.fail(4, "Drift: wave bounds do not match frozen wave %s. The manifest was not overwritten." % manifest["wave_id"])
        identities = sha256_bytes(Path(self.args.identities).read_bytes())
        receipts = sha256_bytes(b"".join(Path(path).read_bytes() for path in self.args.receipts))
        if identities != manifest["identities_sha256"] or receipts != manifest["receipts_sha256"]:
            self.fail(4, "Drift: receipts or identities changed under frozen wave %s. The manifest was not overwritten." % manifest["wave_id"])
        seed_hash = sha256_bytes(self.seed_path.read_bytes())
        if seed_hash not in {manifest["prior_seed_sha256"], manifest["candidate_seed_sha256"]}:
            self.fail(4, "Drift: the seed file changed under frozen wave %s. The manifest was not overwritten." % manifest["wave_id"])

    def restore_candidate(self) -> None:
        manifest = self.manifest
        current = self.seed_path.read_bytes()
        current_hash = sha256_bytes(current)
        additions = wave_rows_from_manifest(manifest)
        if current_hash == manifest["prior_seed_sha256"]:
            prior = current
        elif current_hash == manifest["candidate_seed_sha256"]:
            prior = self.git("show", "%s:data/seed_boards.csv" % manifest["prior_commit"]).out
            if sha256_bytes(prior) != manifest["prior_seed_sha256"]:
                self.fail(4, "Drift: the parent seed is not the frozen prior seed.")
        else:
            self.fail(4, "Drift: the worktree seed matches neither the frozen prior nor the candidate.")
        self.candidate_bytes = append_seed(prior, additions)
        if sha256_bytes(self.candidate_bytes) != manifest["candidate_seed_sha256"]:
            self.fail(4, "Drift: rebuilding the candidate seed did not match the frozen hash.")
        self.wave_bytes = wave_csv(additions)
        if sha256_bytes(self.wave_bytes) != manifest["wave_csv_sha256"]:
            self.fail(4, "Drift: rebuilding the wave file did not match the frozen hash.")


def wave_rows_from_manifest(manifest: dict) -> list[dict[str, str]]:
    rows = []
    for member in manifest["members"]:
        rows.append({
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
        })
    return rows


def judge_ci(runs: list[dict], commit: str) -> tuple[int, str]:
    if not runs:
        return 5, (
            "Crawler CI has no run yet for %s. Resume after the push workflow is green. Do not install the seed."
            % commit
        )
    for run in runs:
        if run.get("headSha") != commit:
            return 4, "Drift: crawler CI run %s is for %s, not %s." % (run.get("databaseId"), run.get("headSha"), commit)
        if run.get("event") != "push":
            return 5, "Crawler CI run %s is %s, not the push gate for %s." % (run.get("databaseId"), run.get("event"), commit)
        if run.get("status") == "completed" and run.get("conclusion") == "success":
            continue
        if run.get("conclusion") == "failure":
            return 5, (
                "Crawler CI failed for %s (run %s). The seed commit was not installed. "
                "Fix that workflow and resume this wave; do not create a second commit."
                % (commit, run.get("databaseId"))
            )
        return 5, (
            "Crawler CI for %s is not green yet (run %s status %s). Resume after it succeeds; do not install the seed."
            % (commit, run.get("databaseId"), run.get("status"))
        )
    return 0, ""


def archive_reconciled(driver: Driver) -> None:
    manifest = driver.manifest
    if manifest is None:
        return
    destination = driver.root / "waves" / ("%s.json" % manifest["wave_id"])
    source = driver.root / "manifest.json"
    destination.parent.mkdir(parents=True, exist_ok=True)
    if destination.exists():
        if destination.read_text() != source.read_text():
            driver.fail(4, "Drift: archived wave %s does not match the manifest." % manifest["wave_id"])
    else:
        os.replace(source, destination)
    driver.manifest = None
    driver.state = {
        "completed": list(driver.state.get("completed") or []) + [manifest["wave_id"]],
        "stage": "",
    }
    driver.save()


def execute(args: argparse.Namespace) -> int:
    driver = Driver(args)
    try:
        driver.load()
        if driver.state.get("stage") in OPEN_STAGES and driver.manifest is None:
            driver.fail(6, "Write ambiguity: the wave state is open but the manifest is missing.")
        if driver.state.get("stage") == "reconciled" and driver.manifest is not None:
            archive_reconciled(driver)
        if driver.manifest is not None and driver.state.get("stage") in OPEN_STAGES:
            driver.verify_open_inputs()
            if not args.execute:
                print(
                    "Dry run only. Wave %s is at stage %s. Re-run the same command with --execute to resume it. Nothing was pushed or installed."
                    % (driver.manifest["wave_id"], driver.state.get("stage"))
                )
                return 0
            driver.restore_candidate()
            return driver.advance()
        fresh, _review = driver.build()
        if fresh is None:
            return 0
        manifest = driver.freeze(fresh)
        driver.manifest = manifest
        if not args.execute:
            print(
                "Dry run only. Wave %s would enroll %d boards. Re-run the same command with --execute to push, install, and crawl."
                % (manifest["wave_id"], manifest["admitted"])
            )
            return 0
        return driver.advance()
    except Stop as err:
        print(str(err), file=sys.stderr)
        return err.code
    return 0


def parse_args(argv: list[str]) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Plan or resume one seed-only enrollment wave.")
    parser.add_argument("--receipts", action="append", required=True, help="02c-17 checkpoint JSONL; repeatable")
    parser.add_argument("--identities", required=True, help="explicit official employer identities CSV")
    parser.add_argument("--seed", required=True, help="current data/seed_boards.csv")
    parser.add_argument("--repo", required=True, help="git checkout that contains data/seed_boards.csv")
    parser.add_argument("--prior-commit", required=True, help="commit whose seed is installed now")
    parser.add_argument("--source-sha", required=True, help="deployed crawler SOURCE_SHA; not changed by this driver")
    parser.add_argument("--state", required=True, help="durable local state directory")
    parser.add_argument("--execute", action="store_true", help="push, install, and crawl; omitted means dry-run")
    parser.add_argument("--commands", help="directory of git, gh, remote, and counts stubs")
    parser.add_argument("--counts-command", help="coverage command used when --commands is omitted")
    parser.add_argument("--min-boards", type=int, default=DEFAULT_MIN)
    parser.add_argument("--max-boards", type=int, default=DEFAULT_MAX)
    parser.add_argument("--crawl-budget-seconds", type=int, default=DEFAULT_BUDGET)
    parser.add_argument("--now", default="", help="ISO timestamp with offset; defaults to the current time")
    return parser.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    try:
        args = parse_args(sys.argv[1:] if argv is None else argv)
    except SystemExit as err:
        return int(err.code) if isinstance(err.code, int) else 2
    return execute(args)


if __name__ == "__main__":
    sys.exit(main())
