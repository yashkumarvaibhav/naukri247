#!/usr/bin/env python3
"""Freeze the 02c-16 admission manifest from the reconciled registries.

This script does not contact any employer. It writes the candidate manifest,
the live seed the isolated binary will read, and the input hashes.
"""

from __future__ import annotations

import csv
import hashlib
import re
from collections import Counter
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
REG_PATH = ROOT.parent / "naukri247-02c-10" / "docs" / "reports" / "02c-10-existing-connector-registry.csv"
ROSTER_PATH = ROOT.parent / "naukri247-02c-13" / "docs" / "reports" / "02c-13-recruitee-teamtailor-roster.csv"
COHORT_PATH = ROOT.parent / "naukri247-02c-13" / "docs" / "reports" / "02c-13-validation-cohort.csv"
SEED_PATH = ROOT / "data" / "seed_boards.csv"
OUT_DIR = ROOT / "docs" / "reports"

SAFE_TOKEN = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]{0,120}$")
SAFE_WD = re.compile(r"^wd[0-9]{1,3}$")
KEKA = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$")
ZOHO_HOST = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.zohorecruit\.(?:com|in)$")
ZOHO_PORTAL = re.compile(r"^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$")
FRESHTEAM = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.freshteam\.com$")
RECRUITEE = re.compile(r"^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.recruitee\.com$")
RECRUITEE_RESERVED = {
    "www", "api", "app", "help", "support", "status", "docs", "blog", "cdn",
    "static", "assets", "mail", "careers", "jobs", "offers",
}
KEKA_RESERVED = {"www", "cdn", "careers", "keka", "api", "app", "developers", "help"}
ALPHA_TOKEN = re.compile(r"^[A-Za-z][A-Za-z0-9-]{2,40}$")
INDIA_HINT = re.compile(r"india", re.I)
PHENON_PATH = re.compile(r"^/(?:[a-z]{2}|global)/[a-z]{2}/[a-zA-Z0-9-]+/?$")

HOLD_NEXT = {
    "hold_dead", "hold_access", "hold_relocated", "hold_inactive_seed",
    "retain_checked_no_listing",
}
# Boards already given a conclusive listing check. Do not request them again
# for this pilot. A row is carried only when this script names it as a receipt.
CHECKED_DISPOSITION = {"no_india_tech", "dead", "access_held", "relocated", "seeded_inactive", "seeded"}

# 02c-10-d batch 1 is a separate eligibility run. Leave those identities to it.
BATCH1 = {
    ("greenhouse", "zetaglobal"),
    ("greenhouse", "endorlabs"),
    ("greenhouse", "emergentlabsinc"),
    ("greenhouse", "lookout"),
    ("lever", "hevodata"),
    ("lever", "acceldata"),
    ("lever", "portcast"),
    ("keka", "theomdata"),
}

MANIFEST_FIELDS = [
    "sample_member", "slot", "platform", "canonical_key", "employer", "domain",
    "evidence_band", "evidence_basis", "admission_mode", "route",
    "token", "tenant", "site", "wd", "india_based", "how_found",
    "source_registry", "source_id", "receipt_outcome", "receipt_detail",
    "exclude_reason",
]

SEED_FIELDS = [
    "company", "domain", "platform", "token", "tenant", "site", "wd",
    "india_based", "how_found", "inactive_reason",
]


def load_csv(path: Path) -> list[dict[str, str]]:
    with path.open(newline="") as handle:
        return list(csv.DictReader(handle))


def canonical(platform: str, board_id: str) -> str:
    return platform + ":" + board_id


def blank_row() -> dict[str, str]:
    return {name: "" for name in MANIFEST_FIELDS}


def member(platform: str, board_id: str, **fields: str) -> dict[str, str]:
    row = blank_row()
    row.update(fields)
    row["sample_member"] = "yes"
    row["platform"] = platform
    row["canonical_key"] = canonical(platform, board_id)
    row["india_based"] = "false"
    row["how_found"] = "02c-16|" + row["canonical_key"]
    row["source_id"] = board_id
    return row


def preserved(platform: str, board_id: str, employer: str, reason: str, basis: str) -> dict[str, str]:
    row = blank_row()
    row.update({
        "sample_member": "no",
        "platform": platform,
        "canonical_key": canonical(platform, board_id),
        "employer": employer,
        "evidence_band": "held",
        "evidence_basis": basis,
        "admission_mode": "preserved_hold",
        "source_registry": "02c-10",
        "source_id": board_id,
        "exclude_reason": reason,
    })
    return row


def seed_identities(rows: list[dict[str, str]]) -> set[tuple[str, str]]:
    found = set()
    for row in rows:
        platform = row["platform"]
        if platform == "workday":
            found.add((platform, "|".join((row["tenant"], row["site"], row["wd"]))))
        elif platform == "zohorecruit":
            found.add((platform, row["token"] + "/" + (row["site"] or "Careers")))
        else:
            found.add((platform, row["token"]))
    return found


def registry_index(rows: list[dict[str, str]]) -> dict[tuple[str, str], dict[str, str]]:
    return {(row["platform"], row["board_id"]): row for row in rows}


def require_unchecked(reg: dict[str, str], label: str) -> None:
    if reg["disposition"] in CHECKED_DISPOSITION or reg["next_verification_step"] in HOLD_NEXT:
        raise SystemExit("refusing checked or held board " + label)
    if (reg["platform"], reg["board_id"]) in BATCH1:
        raise SystemExit("refusing 02c-10-d batch-1 board " + label)


def from_registry(reg: dict[str, str], band: str, basis: str, route: str = "", mode: str = "live") -> dict[str, str]:
    platform = reg["platform"]
    board_id = reg["board_id"]
    token, tenant, site, wd = "", "", "", ""
    if platform == "workday":
        tenant, site, wd = board_id.split("|")
        if not (SAFE_TOKEN.match(tenant) and SAFE_TOKEN.match(site) and SAFE_WD.match(wd)):
            raise SystemExit("workday id is not a permitted route " + board_id)
        route = "https://{0}.{1}.myworkdayjobs.com/wday/cxs/{0}/{2}/jobs".format(tenant, wd, site)
    elif platform == "zohorecruit":
        token, portal = board_id.split("/", 1)
        if not (ZOHO_HOST.match(token) and ZOHO_PORTAL.match(portal)):
            raise SystemExit("zoho id is not a permitted route " + board_id)
        site = portal
        route = "https://" + token + "/jobs/" + portal
    elif platform == "keka":
        token = board_id
        if not (KEKA.match(token) and token not in KEKA_RESERVED):
            raise SystemExit("keka id is not a permitted route " + board_id)
        route = "https://" + token + ".keka.com/careers"
    elif platform == "freshteam":
        token = board_id
        if not FRESHTEAM.match(token):
            raise SystemExit("freshteam id is not a permitted route " + board_id)
        route = "https://" + token + "/jobs"
    elif platform in {"greenhouse", "lever", "ashby", "workable"}:
        token = board_id
        if not SAFE_TOKEN.match(token):
            raise SystemExit(platform + " id is not a permitted route " + board_id)
    else:
        raise SystemExit("unsupported registry platform " + platform)
    if mode == "live":
        require_unchecked(reg, platform + ":" + board_id)
    row = member(
        platform, board_id,
        employer=reg["employer"] or board_id,
        domain=reg["canonical_domain"] or token or tenant,
        evidence_band=band,
        evidence_basis=basis,
        admission_mode=mode,
        route=route,
        token=token, tenant=tenant, site=site, wd=wd,
        source_registry="02c-10",
    )
    return row


def phenom_token(url: str) -> str:
    from urllib.parse import urlparse
    parsed = urlparse(url)
    if parsed.scheme != "https" or not PHENON_PATH.match(parsed.path):
        raise SystemExit("phenom url is not a permitted list " + url)
    query = parsed.query
    if query not in ("", "qcountry=India"):
        raise SystemExit("phenom query is not the India list " + url)
    return url


def recruitee_row(source: dict[str, str], band: str, basis: str, mode: str, registry: str) -> dict[str, str]:
    board_id = source["canonical_board_id"].split("/", 1)[1]
    host = board_id + ".recruitee.com"
    if not RECRUITEE.match(host) or board_id in RECRUITEE_RESERVED:
        raise SystemExit("recruitee host is not permitted " + host)
    feed = "https://" + host + "/api/offers.xml"
    if source.get("feed_url") not in ("", feed):
        raise SystemExit("recruitee feed is not the documented XML route " + source.get("feed_url", ""))
    return member(
        "recruitee", board_id,
        employer=source.get("employer_or_label") or source.get("employer") or board_id,
        domain=host,
        evidence_band=band,
        evidence_basis=basis,
        admission_mode=mode,
        route=feed,
        token=host,
        source_registry=registry,
    )


def teamtailor_row(source: dict[str, str], band: str, basis: str, mode: str, registry: str) -> dict[str, str]:
    from urllib.parse import urlparse
    feed = source["feed_url"]
    parsed = urlparse(feed)
    host = parsed.hostname or ""
    path = parsed.path
    if parsed.scheme != "https" or parsed.query or host.startswith("api.") or not host.endswith("teamtailor.com"):
        raise SystemExit("teamtailor feed is not a public jobs.rss route " + feed)
    if path not in ("/jobs.rss",) and not re.fullmatch(r"/[a-z]{2}(?:-[a-z]{2})?/jobs\.rss", path):
        raise SystemExit("teamtailor path is not jobs.rss " + feed)
    board_id = source["canonical_board_id"].split("/", 1)[1]
    return member(
        "teamtailor", board_id,
        employer=source.get("employer_or_label") or board_id,
        domain=host,
        evidence_band=band,
        evidence_basis=basis,
        admission_mode=mode,
        route=feed,
        token=feed,
        source_registry=registry,
    )


def first_archive(rows: list[dict[str, str]], platform: str, count: int, seeded: set[tuple[str, str]]) -> list[dict[str, str]]:
    chosen = []
    for reg in sorted(rows, key=lambda item: item["board_id"]):
        if reg["platform"] != platform or reg["disposition"] != "discovered_unverified":
            continue
        if reg["india_tech_evidence"] != "unknown":
            continue
        if INDIA_HINT.search(reg["board_id"] + " " + reg["employer"] + " " + reg["canonical_domain"]):
            continue
        if (platform, reg["board_id"]) in seeded or (platform, reg["board_id"]) in BATCH1:
            continue
        if platform == "workday":
            parts = reg["board_id"].split("|")
            if len(parts) != 3 or not (SAFE_TOKEN.match(parts[0]) and SAFE_TOKEN.match(parts[1]) and SAFE_WD.match(parts[2])):
                continue
        elif not ALPHA_TOKEN.match(reg["board_id"]):
            continue
        chosen.append(reg)
        if len(chosen) == count:
            return chosen
    raise SystemExit("not enough weak archive rows for " + platform)


def main() -> None:
    registry = load_csv(REG_PATH)
    if len(registry) != 15749:
        raise SystemExit("registry rows %s" % len(registry))
    roster = load_csv(ROSTER_PATH)
    cohort = {row["canonical_board_id"]: row for row in load_csv(COHORT_PATH)}
    seeded = seed_identities(load_csv(SEED_PATH))
    by_id = registry_index(registry)
    rows: list[dict[str, str]] = []

    def add_reg(platform: str, board_id: str, band: str, basis: str, route: str = "") -> None:
        rows.append(from_registry(by_id[(platform, board_id)], band, basis, route))

    for board_id, basis in (
        ("project44", "shortlist batch 2 indexed Bengaluru software titles"),
        ("smartsheet", "shortlist batch 2 indexed Bengaluru software posting"),
    ):
        add_reg("greenhouse", board_id, "stronger", basis, "https://boards-api.greenhouse.io/v1/boards/" + board_id + "/jobs")
    for reg in first_archive(registry, "greenhouse", 2, seeded):
        rows.append(from_registry(reg, "weaker", "recovered archive identity; India evidence unknown", "https://boards-api.greenhouse.io/v1/boards/" + reg["board_id"] + "/jobs"))

    for board_id, basis in (
        ("neuron7", "shortlist batch 2 indexed Bengaluru backend posting"),
        ("safe", "shortlist batch 2 indexed Bengaluru engineering titles"),
    ):
        add_reg("lever", board_id, "stronger", basis, "https://api.lever.co/v0/postings/" + board_id + "?mode=json")
    for board_id in ("paytm", "paytmpayments"):
        add_reg("lever", board_id, "weaker", "prior body timeout; none_observed; no conclusive receipt", "https://api.lever.co/v0/postings/" + board_id + "?mode=json")

    for reg in first_archive(registry, "ashby", 4, seeded):
        rows.append(from_registry(reg, "unknown", "recovered archive identity; no stronger India evidence in the registry", "https://api.ashbyhq.com/posting-api/job-board/" + reg["board_id"] + "?includeCompensation=true"))
    for reg in first_archive(registry, "workable", 4, seeded):
        rows.append(from_registry(reg, "unknown", "recovered archive identity; no stronger India evidence in the registry", "https://apply.workable.com/" + reg["board_id"]))

    for board_id in ("aliaxis|aliaxis_indiaashirvad1|wd3", "alliancedata|breadfinancial_india|wd5"):
        add_reg("workday", board_id, "stronger", "official Workday site id names an India career site; listing check still unchecked")
    for reg in first_archive(registry, "workday", 2, seeded):
        rows.append(from_registry(reg, "weaker", "recovered archive identity; India evidence unknown"))

    for board_id, basis in (
        ("automios", "shortlist batch 2 indexed Chennai backend posting"),
        ("metaplore", "shortlist batch 2 indexed Bengaluru software postings"),
        ("pointo", "shortlist batch 2 indexed Bengaluru backend posting"),
    ):
        add_reg("keka", board_id, "stronger", basis)

    fresh = [
        reg for reg in registry
        if reg["platform"] == "freshteam" and reg["disposition"] == "incomplete"
        and reg["notes"].startswith("missing_list_envelope") and FRESHTEAM.match(reg["board_id"])
        and (reg["platform"], reg["board_id"]) not in seeded
    ]
    fresh.sort(key=lambda item: item["board_id"])
    if len(fresh) < 4:
        raise SystemExit("not enough freshteam rows")
    for reg in fresh[:4]:
        rows.append(from_registry(reg, "unknown", "incomplete missing list; India evidence unknown; no conclusive receipt"))

    zoho = []
    for reg in registry:
        if reg["platform"] != "zohorecruit" or reg["disposition"] != "incomplete":
            continue
        host, _, portal = reg["board_id"].partition("/")
        if portal == "careers" and ZOHO_HOST.match(host) and (reg["platform"], reg["board_id"]) not in seeded:
            zoho.append(reg)
    zoho.sort(key=lambda item: item["board_id"])
    if len(zoho) < 4:
        raise SystemExit("not enough zoho rows")
    for reg in zoho[:4]:
        rows.append(from_registry(reg, "weaker", "prior deadline; none_observed; official /jobs/careers route; no conclusive receipt"))

    # Eightfold and Phenom stronger rows already have a listing receipt.
    # Carry those receipts. Do not request the board again.
    for platform, board_id, employer, domain, token, site, route, detail in (
        ("eightfold", "astrazeneca.eightfold.ai", "AstraZeneca", "astrazeneca.com",
         "https://astrazeneca.eightfold.ai", "astrazeneca.com",
         "https://astrazeneca.eightfold.ai/api/pcsx/search",
         "02f-e live receipt 2026-12-04: 16 India-tech rows, eligible_checked"),
        ("eightfold", "fortive.eightfold.ai", "Fortive", "fortive.com",
         "https://fortive.eightfold.ai", "fortive.com",
         "https://fortive.eightfold.ai/api/pcsx/search",
         "02f-e live receipt 2026-12-04: 34 India-tech rows, eligible_checked"),
    ):
        reg = by_id[(platform, board_id)]
        if reg["disposition"] != "seeded" or reg["listing_eligibility"] != "eligible_checked":
            raise SystemExit("missing eightfold receipt " + board_id)
        row = member(
            platform, board_id, employer=employer, domain=domain,
            evidence_band="stronger", evidence_basis=detail,
            admission_mode="cached_reuse", route=route, token=token, site=site,
            source_registry="02c-10", receipt_outcome="confirmed_eligible_witness",
            receipt_detail=detail,
        )
        rows.append(row)

    adobe = by_id[("phenom", "careers.adobe.com")]
    if adobe["disposition"] != "seeded":
        raise SystemExit("missing Adobe phenom receipt")
    rows.append(member(
        "phenom", "careers.adobe.com", employer="Adobe", domain="adobe.com",
        evidence_band="stronger",
        evidence_basis="eligible_checked observed_by_filter; seed verified 2026-12-04",
        admission_mode="cached_reuse",
        route="https://careers.adobe.com/us/en/search-results?qcountry=India",
        token="https://careers.adobe.com/us/en/search-results?qcountry=India",
        source_registry="02c-10", receipt_outcome="confirmed_eligible_witness",
        receipt_detail="registry eligible_checked; job count was not stored on the registry row",
    ))
    cvs = by_id[("phenom", "jobs.cvshealth.com")]
    require_unchecked(cvs, "phenom:jobs.cvshealth.com")
    cvs_url = phenom_token(cvs["evidence_url"])
    rows.append(member(
        "phenom", "jobs.cvshealth.com", employer=cvs["employer"], domain=cvs["canonical_domain"],
        evidence_band="weaker",
        evidence_basis="survey list is primarily US; India total was not visible",
        admission_mode="live", route=cvs_url, token=cvs_url,
        source_registry="02c-10",
    ))

    roster_by = {row["canonical_board_id"]: row for row in roster}

    def cohort_feed(key: str) -> dict[str, str]:
        if key not in cohort or key not in roster_by:
            raise SystemExit("validation roster missing " + key)
        found = dict(cohort[key])
        found["feed_url"] = roster_by[key]["feed_url"]
        return found

    # 02c-9 already read these four feeds. Carry the receipts.
    for key, band, outcome, detail in (
        ("recruitee/tether", "stronger", "confirmed_eligible_witness",
         "02c-9 pass 3: offers.xml HTTP 200, 21 India-eligible tech rows"),
        ("recruitee/framestore", "stronger", "confirmed_eligible_witness",
         "02c-9 pass 3: offers.xml HTTP 200, 1 India-located tech row"),
    ):
        source = cohort_feed(key)
        row = recruitee_row(source, band, source["india_evidence_detail"], "cached_reuse", "02c-13-b")
        row["receipt_outcome"] = outcome
        row["receipt_detail"] = detail
        rows.append(row)
    source = cohort_feed("recruitee/adalvo")
    rows.append(recruitee_row(source, "stronger", source["india_evidence_detail"], "live", "02c-13-b"))
    weak_rec = next(
        row for row in roster
        if row["platform"] == "recruitee" and row["india_hiring_evidence"] == "none_in_saved_index"
        and row["exclusion_reason"] == "" and row["canonical_board_id"] not in cohort
    )
    rows.append(recruitee_row(weak_rec, "weaker", "saved index has no India hiring evidence", "live", "02c-13-b"))

    for key, band, outcome, detail in (
        ("teamtailor/tinubu", "stronger", "confirmed_eligible_witness",
         "02c-9 pass 3: /en/jobs.rss HTTP 200, 1 India-located tech row"),
        ("teamtailor/fabricgroup-1734393624", "weaker", "complete_empty",
         "02c-9 pass 3: jobs.rss HTTP 200, 4 current rows, 0 India tech"),
    ):
        source = cohort_feed(key)
        row = teamtailor_row(source, band, source["india_hiring_evidence"] + "; " + source["india_evidence_detail"], "cached_reuse", "02c-13-b")
        row["receipt_outcome"] = outcome
        row["receipt_detail"] = detail
        rows.append(row)
    source = cohort_feed("teamtailor/veoneerin")
    rows.append(teamtailor_row(source, "stronger", source["india_evidence_detail"], "live", "02c-13-b"))
    weak_tt = next(
        row for row in roster
        if row["platform"] == "teamtailor" and row["india_hiring_evidence"] == "none_in_saved_index"
        and row["exclusion_reason"] == "" and row["canonical_board_id"] not in cohort
        and row["feed_url"].endswith("/jobs.rss")
    )
    rows.append(teamtailor_row(weak_tt, "weaker", "saved index has no India hiring evidence", "live", "02c-13-b"))

    for reg in registry:
        if reg["next_verification_step"] == "hold_access" or reg["disposition"] == "access_held":
            rows.append(preserved(
                reg["platform"], reg["board_id"], reg["employer"],
                "access or terms hold preserved: " + reg["notes"][:180],
                reg["evidence_url"],
            ))
    gf = by_id[("eightfold", "gf.com")]
    rows.append(preserved(
        "eightfold", "gf.com", gf["employer"],
        "not a permitted complete route: 02f-e PCSX list returned 404 and the row stays hold_unverified_list",
        gf["notes"],
    ))

    members = [row for row in rows if row["sample_member"] == "yes"]
    counts = Counter(row["platform"] for row in members)
    if len(members) > 48 or any(value > 4 for value in counts.values()):
        raise SystemExit("sample cap exceeded %s" % counts)
    if len({row["canonical_key"] for row in members}) != len(members):
        raise SystemExit("duplicate canonical key")
    live = [row for row in members if row["admission_mode"] == "live"]
    cached = [row for row in members if row["admission_mode"] == "cached_reuse"]
    if any(row["receipt_outcome"] == "" for row in cached):
        raise SystemExit("cached row missing receipt")
    if any(row["admission_mode"] == "live" and row["route"] == "" for row in live):
        raise SystemExit("live row missing route")
    held_keys = {row["canonical_key"] for row in rows if row["admission_mode"] == "preserved_hold"}
    if held_keys & {row["canonical_key"] for row in members}:
        raise SystemExit("sample overlaps a preserved hold")

    # Number live and cached slots in platform order for the report.
    slot = 0
    for row in members:
        slot += 1
        row["slot"] = str(slot)

    manifest_path = OUT_DIR / "02c-16-pilot-manifest.csv"
    seed_path = OUT_DIR / "02c-16-pilot-seed.csv"
    hash_path = OUT_DIR / "02c-16-pilot-inputs.sha256"
    write_csv(manifest_path, MANIFEST_FIELDS, rows)
    write_csv(seed_path, SEED_FIELDS, [seed_of(row) for row in live])
    digest = hashlib.sha256(manifest_path.read_bytes()).hexdigest() + "  02c-16-pilot-manifest.csv\n"
    digest += hashlib.sha256(seed_path.read_bytes()).hexdigest() + "  02c-16-pilot-seed.csv\n"
    hash_path.write_text(digest)
    print("members", len(members), "live", len(live), "cached", len(cached), "preserved", len(rows) - len(members))
    print("by platform", dict(counts))
    print("bands", dict(Counter((row["platform"], row["evidence_band"]) for row in members)))
    for row in members:
        print("{0:3} {1:12} {2:14} {3:8} {4}".format(row["slot"], row["platform"], row["admission_mode"], row["evidence_band"], row["canonical_key"]))


def seed_of(row: dict[str, str]) -> dict[str, str]:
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
        writer = csv.DictWriter(handle, fieldnames=fields, lineterminator="\n")
        writer.writeheader()
        for row in rows:
            writer.writerow({name: row.get(name, "") for name in fields})


if __name__ == "__main__":
    main()
