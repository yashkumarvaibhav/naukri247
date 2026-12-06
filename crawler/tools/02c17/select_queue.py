#!/usr/bin/env python3
"""Freeze the 02c-17 queue from the ten-system registry and the directory.

This script does not contact any employer. It reconciles canonical board
identities, carries forward saved receipts, and writes the live manifest.
"""

from __future__ import annotations

import csv
import hashlib
import json
import re
from collections import Counter, defaultdict
from pathlib import Path
from urllib.parse import urlparse

ROOT = Path(__file__).resolve().parents[3]
ORCH = ROOT.parent
REG_PATH = ORCH / "naukri247-02c-10" / "docs" / "reports" / "02c-10-existing-connector-registry.csv"
ROSTER_PATH = ORCH / "naukri247-02c-13" / "docs" / "reports" / "02c-13-recruitee-teamtailor-roster.csv"
SEED_PATH = ROOT / "data" / "seed_boards.csv"
PILOT_MANIFEST = ROOT / "docs" / "reports" / "02c-16-pilot-manifest.csv"
PILOT_CHECKPOINT = ORCH / "logs" / "cursor" / "2026-12-06" / "02c-16-evidence" / "run" / "checkpoint.jsonl"
BATCH_CHECKPOINT = ORCH / "naukri247-02c-10-d" / "docs" / "reports" / "02c-10-d" / "live" / "checkpoint.jsonl"
OUT_DIR = ROOT / "docs" / "reports"

LIVE_CAP = 240
WORKDAY_CAP = 60
PREFIX = "02c-17|"

SAFE_TOKEN = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]{0,120}$")
SAFE_WD = re.compile(r"^wd[0-9]{1,3}$")
KEKA = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$")
ZOHO_HOST = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.zohorecruit\.(?:com|in)$")
ZOHO_PORTAL = re.compile(r"^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$")
FRESHTEAM = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.freshteam\.com$")
RECRUITEE = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.recruitee\.com$")
PHENON_PATH = re.compile(r"^/(?:[a-z]{2}|global)/[a-z]{2}/[a-zA-Z0-9-]+/?$")
TEAMTAILOR_PATH = re.compile(r"^/(?:[a-z]{2}(?:-[a-z]{2})?/)?jobs\.rss$")
KEKA_RESERVED = {"www", "cdn", "careers", "keka", "api", "app", "developers", "help"}
RECRUITEE_RESERVED = {
    "www", "api", "app", "help", "support", "status", "docs", "blog", "cdn",
    "static", "assets", "mail", "careers", "jobs", "offers",
}
TEN = {
    "greenhouse", "lever", "ashby", "workable", "workday", "keka", "freshteam",
    "zohorecruit", "eightfold", "phenom",
}

MANIFEST_FIELDS = [
    "sample_member", "phase", "workers", "slot", "platform", "canonical_key",
    "employer", "domain", "evidence_band", "evidence_basis", "ownership_evidence",
    "admission_mode", "route", "token", "tenant", "site", "wd", "india_based",
    "how_found", "source_registry", "source_id", "receipt_outcome", "receipt_detail",
    "exclude_reason",
]
SEED_FIELDS = [
    "company", "domain", "platform", "token", "tenant", "site", "wd",
    "india_based", "how_found", "inactive_reason",
]
QUEUE_FIELDS = [
    "queue_ordinal", "platform", "canonical_key", "employer", "domain",
    "ownership_evidence", "evidence_basis", "route", "token", "tenant", "site", "wd",
]
RECON_FIELDS = [
    "platform", "canonical_key", "employer", "domain", "source_registry",
    "disposition", "listing_eligibility", "ownership_evidence", "class", "reason",
    "phase", "queue_ordinal", "receipt_outcome", "receipt_source",
]


def load_csv(path: Path) -> list[dict[str, str]]:
    with path.open(newline="") as handle:
        return list(csv.DictReader(handle))


def read_jsonl(path: Path) -> list[dict]:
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


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    digest.update(path.read_bytes())
    return digest.hexdigest()


def clean(value: str, limit: int = 300) -> str:
    text = " ".join((value or "").split())
    return text[:limit]


def blank() -> dict[str, str]:
    return {
        "platform": "", "board_id": "", "canonical_key": "", "employer": "", "domain": "",
        "source_registry": "", "disposition": "", "listing_eligibility": "",
        "ownership_evidence": "", "evidence_basis": "", "evidence_band": "unknown",
        "route": "", "token": "", "tenant": "", "site": "", "wd": "",
        "class": "", "reason": "", "phase": "", "workers": "", "queue_ordinal": "",
        "receipt_outcome": "", "receipt_detail": "", "receipt_source": "",
    }


def seed_identities(rows: list[dict[str, str]]) -> set[tuple[str, str]]:
    found = set()
    for row in rows:
        platform = row["platform"]
        if platform == "workday":
            found.add((platform, "|".join((row["tenant"], row["site"], row["wd"]))))
        elif platform == "zohorecruit":
            found.add((platform, row["token"] + "/" + (row["site"] or "Careers")))
        elif platform in {"phenom", "eightfold"}:
            host = (urlparse(row["token"]).hostname or "").lower()
            found.add((platform, host))
        elif platform == "jsonld":
            continue
        else:
            found.add((platform, row["token"]))
    return found


def pilot_receipts(path: Path) -> dict[str, dict]:
    found = {}
    for line in read_jsonl(path):
        key = line.get("canonical_key") or ""
        if key and line.get("pilot_outcome"):
            found[key] = line
    return found


def batch_receipts(path: Path) -> dict[str, dict]:
    found = {}
    for line in read_jsonl(path):
        board = line.get("Board") or {}
        platform = board.get("Platform") or ""
        token = board.get("Token") or ""
        if not platform or not token or line.get("Status") != "ok":
            continue
        found[platform + ":" + token] = line
    return found


def valid_career(raw: str) -> bool:
    parsed = urlparse(raw)
    host = (parsed.hostname or "").lower()
    if parsed.scheme != "https" or not host or parsed.username or parsed.port or parsed.fragment:
        return False
    if host.replace(".", "").isdigit() or "." not in host or host.endswith(".local") or host.endswith(".localhost"):
        return False
    return not any(host == banned or host.endswith("." + banned) for banned in ("linkedin.com", "indeed.com", "naukri.com"))


def valid_teamtailor(raw: str) -> bool:
    if not valid_career(raw):
        return False
    parsed = urlparse(raw)
    host = (parsed.hostname or "").lower()
    if parsed.query or host in {"api.teamtailor.com", "api.na.teamtailor.com", "api.au.teamtailor.com"}:
        return False
    return bool(TEAMTAILOR_PATH.fullmatch(parsed.path or ""))


def valid_phenom(raw: str) -> bool:
    if not valid_career(raw):
        return False
    parsed = urlparse(raw)
    if not PHENON_PATH.fullmatch(parsed.path or "") or parsed.fragment:
        return False
    query = parsed.query
    return query in ("", "qcountry=India")


def route_registry(row: dict[str, str]) -> tuple[dict[str, str], str]:
    platform = row["platform"]
    board_id = row["board_id"]
    fields = {"token": "", "tenant": "", "site": "", "wd": "", "route": ""}
    if platform == "workday":
        parts = board_id.split("|")
        if len(parts) != 3 or not (SAFE_TOKEN.fullmatch(parts[0]) and SAFE_TOKEN.fullmatch(parts[1]) and SAFE_WD.fullmatch(parts[2])):
            return fields, "workday id is not a permitted route"
        fields.update(tenant=parts[0], site=parts[1], wd=parts[2])
        fields["route"] = "https://{0}.{1}.myworkdayjobs.com/wday/cxs/{0}/{2}/jobs".format(parts[0], parts[2], parts[1])
        return fields, ""
    if platform == "zohorecruit":
        host, sep, portal = board_id.partition("/")
        if not sep or not (ZOHO_HOST.fullmatch(host) and ZOHO_PORTAL.fullmatch(portal)):
            return fields, "zoho id is not a permitted route"
        fields.update(token=host, site=portal, route="https://" + host + "/jobs/" + portal)
        return fields, ""
    if platform == "keka":
        if not (KEKA.fullmatch(board_id) and board_id not in KEKA_RESERVED):
            return fields, "keka id is not a permitted employer route"
        fields.update(token=board_id, route="https://" + board_id + ".keka.com/careers")
        return fields, ""
    if platform == "freshteam":
        if not FRESHTEAM.fullmatch(board_id):
            return fields, "freshteam id is not a permitted route"
        fields.update(token=board_id, route="https://" + board_id + "/jobs")
        return fields, ""
    if platform in {"greenhouse", "lever", "ashby", "workable"}:
        if not SAFE_TOKEN.fullmatch(board_id):
            return fields, platform + " id is not a permitted route"
        routes = {
            "greenhouse": "https://boards-api.greenhouse.io/v1/boards/" + board_id + "/jobs",
            "lever": "https://api.lever.co/v0/postings/" + board_id + "?mode=json",
            "ashby": "https://api.ashbyhq.com/posting-api/job-board/" + board_id + "?includeCompensation=true",
            "workable": "https://apply.workable.com/" + board_id,
        }
        fields.update(token=board_id, route=routes[platform])
        return fields, ""
    if platform == "phenom":
        raw = row["evidence_url"]
        if not valid_phenom(raw):
            return fields, "phenom url is not a permitted search list"
        fields.update(token=raw, route=raw)
        return fields, ""
    if platform == "eightfold":
        if board_id == "gf.com":
            return fields, "02f-e PCSX list returned 404; route stays unverified"
        host = board_id.lower()
        origin = "https://" + host
        domain = (row.get("canonical_domain") or "").lower()
        if not (valid_career(origin) and domain and valid_career("https://" + domain)):
            return fields, "eightfold id is not a permitted careers origin"
        fields.update(token=origin, site=domain, route=origin + "/api/pcsx/search")
        return fields, ""
    return fields, "platform is outside this verification"


def apportion(counts: dict[str, int], seats: int, caps: dict[str, int] | None = None) -> dict[str, int]:
    """Largest-remainder seats. caps limits a platform, then the rest is renormalized."""
    caps = caps or {}
    platforms = [name for name, count in counts.items() if count > 0]
    if not platforms or seats <= 0:
        return {name: 0 for name in counts}
    population = sum(counts[name] for name in platforms)
    raw = {name: seats * counts[name] / population for name in platforms}
    capped = {}
    free = []
    for name in platforms:
        limit = min(counts[name], caps.get(name, counts[name]))
        if raw[name] > limit:
            capped[name] = limit
        else:
            free.append(name)
    if capped:
        used = sum(capped.values())
        remain_seats = seats - used
        remain_pop = sum(counts[name] for name in free)
        raw = {}
        for name in free:
            raw[name] = (remain_seats * counts[name] / remain_pop) if remain_pop else 0
        raw.update(capped)
    floors = {}
    for name in platforms:
        limit = min(counts[name], caps.get(name, counts[name]))
        floors[name] = min(limit, int(raw[name]))
    left = seats - sum(floors.values())
    order = sorted(platforms, key=lambda name: (raw[name] - floors[name], counts[name]), reverse=True)
    for name in order:
        if left <= 0:
            break
        limit = min(counts[name], caps.get(name, counts[name]))
        if floors[name] >= limit:
            continue
        floors[name] += 1
        left -= 1
    for name in ("recruitee", "teamtailor"):
        if counts.get(name, 0) > 0 and floors.get(name, 0) == 0:
            donors = [item for item in floors if item != name and floors[item] > 1 and item not in capped]
            if not donors:
                continue
            donor = max(donors, key=lambda item: floors[item])
            floors[donor] -= 1
            floors[name] = 1
    for name in counts:
        floors.setdefault(name, 0)
    return floors


def apply_receipt(item: dict[str, str], source: str, outcome: str, detail: str) -> None:
    item["receipt_source"] = source
    item["receipt_outcome"] = outcome
    item["receipt_detail"] = clean(detail)
    if outcome in {"confirmed_eligible_witness", "complete_empty", "disallowed_access", "board_absent"}:
        item["class"] = "reused_receipt"
        item["reason"] = source + " conclusive receipt: " + outcome
    else:
        item["class"] = "carried_deferred"
        item["reason"] = source + " unfinished receipt: " + outcome


def classify_registry(row: dict[str, str], seeded: set[tuple[str, str]], pilot: dict[str, dict], batch: dict[str, dict]) -> dict[str, str]:
    item = blank()
    platform = row["platform"]
    board_id = row["board_id"]
    item.update({
        "platform": platform,
        "board_id": board_id,
        "canonical_key": platform + ":" + board_id,
        "employer": row["employer"] or board_id,
        "domain": row["canonical_domain"] or board_id,
        "source_registry": "02c-10",
        "disposition": row["disposition"],
        "listing_eligibility": row["listing_eligibility"],
        "ownership_evidence": row["evidence_url"],
        "evidence_basis": clean(row["evidence_source"] + " " + row["evidence_date"] + " " + row["notes"]),
        "evidence_band": "unknown" if row["india_tech_evidence"] in {"", "unknown", "none_observed"} else "recorded",
    })
    key = item["canonical_key"]
    if key in pilot:
        receipt = pilot[key]
        apply_receipt(item, "02c-16", receipt["pilot_outcome"], receipt.get("receipt_detail") or receipt.get("detail") or "")
        return item
    if key in batch:
        receipt = batch[key]
        tech = receipt.get("Tech") or 0
        apply_receipt(item, "02c-10-d", "confirmed_eligible_witness", "checkpoint India tech count %s" % tech)
        return item
    if row["next_verification_step"] == "hold_access" or row["disposition"] == "access_held":
        item["class"] = "excluded_hold"
        item["reason"] = "access or terms hold: " + clean(row["notes"] or row["evidence_url"])
        return item
    if row["disposition"] in {"dead", "relocated", "seeded_inactive"} or row["next_verification_step"] in {"hold_dead", "hold_relocated", "hold_inactive_seed"}:
        item["class"] = "excluded_settled"
        item["reason"] = "previously settled " + row["disposition"] + " / " + row["next_verification_step"]
        return item
    if (platform, board_id) in seeded or row["disposition"] == "seeded" or row["listing_eligibility"] == "eligible_checked":
        item["class"] = "reused_receipt"
        item["receipt_outcome"] = "confirmed_eligible_witness" if row["listing_eligibility"] == "eligible_checked" else ""
        item["receipt_source"] = "registry"
        item["reason"] = "already on the production seed" if row["disposition"] == "seeded" or (platform, board_id) in seeded else "registry eligible_checked"
        if row["listing_eligibility"] != "eligible_checked":
            item["class"] = "excluded_settled"
        return item
    if row["disposition"] == "no_india_tech" or row["next_verification_step"] == "retain_checked_no_listing" or row["listing_eligibility"] == "not_eligible_checked":
        item["class"] = "reused_receipt"
        item["receipt_outcome"] = "complete_empty"
        item["receipt_source"] = "registry"
        item["reason"] = "previously checked with no qualifying listing"
        return item
    if platform == "eightfold" and board_id == "gf.com":
        item["class"] = "excluded_uncertain"
        item["reason"] = "02f-e PCSX list returned 404; route stays unverified"
        return item
    if not row["evidence_url"]:
        item["class"] = "excluded_uncertain"
        item["reason"] = "no official ownership evidence on the registry row"
        return item
    fields, error = route_registry(row)
    item.update(fields)
    if error:
        item["class"] = "excluded_uncertain"
        item["reason"] = error
        return item
    if platform not in TEN:
        item["class"] = "excluded_uncertain"
        item["reason"] = "platform is outside this verification"
        return item
    item["class"] = "permitted"
    item["reason"] = "unchecked permitted route"
    return item


def classify_roster(row: dict[str, str], pilot: dict[str, dict]) -> dict[str, str]:
    platform, _, label = row["canonical_board_id"].partition("/")
    item = blank()
    item.update({
        "platform": platform,
        "board_id": label,
        "canonical_key": platform + ":" + label,
        "employer": row["employer_or_label"] or label,
        "domain": row["board_host"] or label,
        "source_registry": "02c-13",
        "disposition": row["record_kind"],
        "listing_eligibility": row["eligibility_status"],
        "ownership_evidence": row["careers_url"],
        "evidence_basis": clean(row["route_evidence"] + " " + row["feed_url_basis"] + " " + row["archive_observation_date"]),
        "evidence_band": "unknown" if row["india_hiring_evidence"] in {"", "none_in_saved_index"} else "recorded",
    })
    key = item["canonical_key"]
    if key in pilot:
        receipt = pilot[key]
        apply_receipt(item, "02c-16", receipt["pilot_outcome"], receipt.get("receipt_detail") or receipt.get("detail") or "")
        return item
    if row["eligibility_status"] == "sample_india_eligible_tech":
        apply_receipt(item, "02c-9", "confirmed_eligible_witness", clean(row["india_evidence_detail"] or row["notes"]))
        return item
    if row["eligibility_status"] == "sample_no_current_india_tech":
        apply_receipt(item, "02c-9", "complete_empty", clean(row["india_evidence_detail"] or "sample found no current India tech"))
        return item
    if row["record_kind"] == "exclusion" or row["exclusion_reason"]:
        item["class"] = "excluded_uncertain"
        item["reason"] = clean(row["exclusion_reason"] or "directory exclusion")
        return item
    if not row["careers_url"]:
        item["class"] = "excluded_uncertain"
        item["reason"] = "no official careers URL on the directory row"
        return item
    if platform == "recruitee":
        host = label + ".recruitee.com"
        documented = "https://" + host + "/api/offers.xml"
        alternate = "https://" + host + "/api/feeds/offers.xml"
        if not RECRUITEE.fullmatch(host) or label in RECRUITEE_RESERVED:
            item["class"] = "excluded_uncertain"
            item["reason"] = "recruitee host is not a permitted employer route"
            return item
        if row["feed_url"] not in ("", documented, alternate):
            item["class"] = "excluded_uncertain"
            item["reason"] = "recruitee feed is not the documented XML route"
            return item
        item.update(token=host, route=documented, domain=host)
    elif platform == "teamtailor":
        feed = row["feed_url"]
        if feed in ("", "unresolved") or not valid_teamtailor(feed):
            item["class"] = "excluded_uncertain"
            item["reason"] = "teamtailor feed is not a public jobs.rss route"
            return item
        item.update(token=feed, route=feed, domain=urlparse(feed).hostname or item["domain"])
    else:
        item["class"] = "excluded_uncertain"
        item["reason"] = "directory platform is outside Recruitee and Teamtailor"
        return item
    item["class"] = "permitted"
    item["reason"] = "unchecked permitted route"
    return item


def manifest_row(item: dict[str, str], mode: str) -> dict[str, str]:
    return {
        "sample_member": "yes",
        "phase": item["phase"] if mode == "live" else "",
        "workers": item["workers"] if mode == "live" else "",
        "slot": "",
        "platform": item["platform"],
        "canonical_key": item["canonical_key"],
        "employer": item["employer"],
        "domain": item["domain"],
        "evidence_band": item["evidence_band"],
        "evidence_basis": item["evidence_basis"],
        "ownership_evidence": item["ownership_evidence"],
        "admission_mode": mode,
        "route": item["route"],
        "token": item["token"],
        "tenant": item["tenant"],
        "site": item["site"],
        "wd": item["wd"],
        "india_based": "false",
        "how_found": PREFIX + item["canonical_key"],
        "source_registry": item["source_registry"],
        "source_id": item["board_id"],
        "receipt_outcome": item["receipt_outcome"],
        "receipt_detail": item["receipt_detail"],
        "exclude_reason": "" if mode == "live" else item["reason"],
    }


def seed_row(row: dict[str, str]) -> dict[str, str]:
    return {
        "company": row["employer"],
        "domain": row["domain"],
        "platform": row["platform"],
        "token": row["token"],
        "tenant": row["tenant"],
        "site": row["site"],
        "wd": row["wd"],
        "india_based": "false",
        "how_found": row["how_found"],
        "inactive_reason": "",
    }


def write_csv(path: Path, fields: list[str], rows: list[dict[str, str]]) -> None:
    with path.open("w", newline="") as handle:
        writer = csv.DictWriter(handle, fieldnames=fields, lineterminator="\n", extrasaction="ignore")
        writer.writeheader()
        for row in rows:
            writer.writerow({name: row.get(name, "") for name in fields})


def main() -> None:
    for path in (REG_PATH, ROSTER_PATH, SEED_PATH, PILOT_MANIFEST, PILOT_CHECKPOINT, BATCH_CHECKPOINT):
        if not path.is_file():
            raise SystemExit("missing input " + str(path))
    registry = load_csv(REG_PATH)
    roster = load_csv(ROSTER_PATH)
    if len(registry) != 15749 or len(roster) != 2045:
        raise SystemExit("unexpected registry sizes %s %s" % (len(registry), len(roster)))
    seeded = seed_identities(load_csv(SEED_PATH))
    pilot = pilot_receipts(PILOT_CHECKPOINT)
    batch = batch_receipts(BATCH_CHECKPOINT)
    required = [row["canonical_key"] for row in load_csv(PILOT_MANIFEST) if row["sample_member"] == "yes"]
    missing = [key for key in required if key not in pilot]
    if missing:
        raise SystemExit("pilot receipt missing for " + ", ".join(missing))
    if len(batch) != 8:
        raise SystemExit("02c-10-d receipts %s" % len(batch))

    items: list[dict[str, str]] = []
    seen: set[str] = set()
    for row in registry:
        item = classify_registry(row, seeded, pilot, batch)
        if item["canonical_key"] in seen:
            item["class"] = "excluded_duplicate"
            item["reason"] = "duplicate canonical platform and board id"
        seen.add(item["canonical_key"])
        items.append(item)
    for row in roster:
        item = classify_roster(row, pilot)
        if item["canonical_key"] in seen:
            item["class"] = "excluded_duplicate"
            item["reason"] = "duplicate canonical platform and board id"
            item["phase"] = ""
            item["receipt_outcome"] = ""
        seen.add(item["canonical_key"])
        items.append(item)

    permitted: dict[str, list[dict[str, str]]] = defaultdict(list)
    for item in items:
        if item["class"] == "permitted":
            permitted[item["platform"]].append(item)
    for rows in permitted.values():
        rows.sort(key=lambda item: item["board_id"])
    counts = {name: len(rows) for name, rows in permitted.items()}
    seats = apportion(counts, min(LIVE_CAP, sum(counts.values())), {"workday": WORKDAY_CAP})
    if sum(seats.values()) > LIVE_CAP or seats.get("workday", 0) > WORKDAY_CAP:
        raise SystemExit("seat assignment exceeds the cap %s" % seats)
    if counts.get("recruitee", 0) and seats.get("recruitee", 0) < 1:
        raise SystemExit("recruitee has no live seat")
    if counts.get("teamtailor", 0) and seats.get("teamtailor", 0) < 1:
        raise SystemExit("teamtailor has no live seat")

    for platform, rows in permitted.items():
        for index, item in enumerate(rows):
            if index < seats.get(platform, 0):
                item["class"] = "live_batch"
                item["phase"] = "w4" if index % 2 == 0 else "w8"
                item["workers"] = "4" if item["phase"] == "w4" else "8"
                item["reason"] = "first stratified batch"
            else:
                item["class"] = "queued"
                item["reason"] = "remaining permitted lead"

    queued = [item for item in items if item["class"] == "queued"]
    queued.sort(key=lambda item: (item["platform"], item["board_id"]))
    for ordinal, item in enumerate(queued, start=1):
        item["queue_ordinal"] = str(ordinal)

    live_items = [item for item in items if item["class"] == "live_batch"]
    live_items.sort(key=lambda item: (item["platform"], item["board_id"]))
    manifest = [manifest_row(item, "live") for item in live_items]
    for slot, row in enumerate(manifest, start=1):
        row["slot"] = str(slot)
    cached_items = [
        item for item in items
        if item["receipt_source"] in {"02c-16", "02c-10-d", "02c-9"} and item["class"] in {"reused_receipt", "carried_deferred"}
    ]
    cached_items.sort(key=lambda item: item["canonical_key"])
    manifest.extend(manifest_row(item, "cached_reuse") for item in cached_items)
    live_keys = [row["canonical_key"] for row in manifest if row["admission_mode"] == "live"]
    cached_keys = [row["canonical_key"] for row in manifest if row["admission_mode"] == "cached_reuse"]
    if len(live_keys) != len(set(live_keys)) or set(live_keys) & set(cached_keys):
        raise SystemExit("live manifest is not distinct from carried receipts")
    if any(row["route"] == "" or row["ownership_evidence"] == "" for row in manifest if row["admission_mode"] == "live"):
        raise SystemExit("live row missing route or ownership evidence")
    phase_counts = Counter((row["platform"], row["phase"]) for row in manifest if row["admission_mode"] == "live")
    for platform in {row["platform"] for row in manifest if row["admission_mode"] == "live"}:
        difference = abs(phase_counts[(platform, "w4")] - phase_counts[(platform, "w8")])
        if difference > 1:
            raise SystemExit("phases are not similarly weighted for " + platform)

    recon = []
    for item in items:
        recon.append({name: item.get(name, "") for name in RECON_FIELDS})
    queue_rows = []
    for item in queued:
        queue_rows.append({
            "queue_ordinal": item["queue_ordinal"],
            "platform": item["platform"],
            "canonical_key": item["canonical_key"],
            "employer": item["employer"],
            "domain": item["domain"],
            "ownership_evidence": item["ownership_evidence"],
            "evidence_basis": item["evidence_basis"],
            "route": item["route"],
            "token": item["token"],
            "tenant": item["tenant"],
            "site": item["site"],
            "wd": item["wd"],
        })
    summary = {
        "live_cap": LIVE_CAP,
        "workday_cap": WORKDAY_CAP,
        "identities": len(items),
        "by_class": dict(Counter(item["class"] for item in items)),
        "permitted_by_platform": dict(sorted(counts.items())),
        "live_by_platform": dict(sorted(Counter(item["platform"] for item in live_items).items())),
        "live_by_phase": dict(sorted(Counter(item["phase"] for item in live_items).items())),
        "queue_by_platform": dict(sorted(Counter(item["platform"] for item in queued).items())),
        "inputs": {
            "registry_sha256": sha256_file(REG_PATH),
            "roster_sha256": sha256_file(ROSTER_PATH),
            "seed_sha256": sha256_file(SEED_PATH),
            "pilot_checkpoint_sha256": sha256_file(PILOT_CHECKPOINT),
            "batch_checkpoint_sha256": sha256_file(BATCH_CHECKPOINT),
        },
    }
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    manifest_path = OUT_DIR / "02c-17-manifest.csv"
    seed_path = OUT_DIR / "02c-17-live-seed.csv"
    queue_path = OUT_DIR / "02c-17-queue.csv"
    recon_path = OUT_DIR / "02c-17-reconciliation.csv"
    summary_path = OUT_DIR / "02c-17-selection-summary.json"
    hash_path = OUT_DIR / "02c-17-inputs.sha256"
    write_csv(manifest_path, MANIFEST_FIELDS, manifest)
    write_csv(seed_path, SEED_FIELDS, [seed_row(row) for row in manifest if row["admission_mode"] == "live"])
    write_csv(queue_path, QUEUE_FIELDS, queue_rows)
    write_csv(recon_path, RECON_FIELDS, recon)
    summary_path.write_text(json.dumps(summary, indent=2, sort_keys=True) + "\n")
    hashed = [manifest_path, seed_path, queue_path, recon_path, summary_path]
    hash_path.write_text("".join(sha256_file(path) + "  " + path.name + "\n" for path in hashed))
    print(json.dumps({
        "live": len(live_keys),
        "cached": len(cached_keys),
        "queued": len(queue_rows),
        "classes": summary["by_class"],
        "live_by_platform": summary["live_by_platform"],
        "permitted_by_platform": summary["permitted_by_platform"],
    }, sort_keys=True))


if __name__ == "__main__":
    main()
