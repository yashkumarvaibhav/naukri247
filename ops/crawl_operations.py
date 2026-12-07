#!/usr/bin/env python3
"""Read saved crawler Summary reports and print one dashboard summary.

The input files are the JSON objects written by ``json.MarshalIndent`` of
``crawler/internal/crawl.Summary``. Field names are the Go names. A scheduled
file is named ``report-YYYYMMDD-HHMM.json``. The stamp is the run's wall
time in the caller-supplied zone (the crawler default is Asia/Kolkata).

This tool only reads a caller-supplied directory. It does not crawl, publish,
or contact a server.
"""

import argparse
import json
import re
import sys
from datetime import datetime, timezone
from pathlib import Path
from zoneinfo import ZoneInfo, ZoneInfoNotFoundError

SCHEMA_VERSION = 1
GENERATOR = "naukri247-crawl-operations"
DEFAULT_LIMIT = 48
MAX_LIMIT = 336
MAX_REPORT_BYTES = 8 * 1024 * 1024
MAX_INT = 2**63 - 1
MAX_REASON_LENGTH = 80
DEFAULT_TIMEZONE = "Asia/Kolkata"

# report-YYYYMMDD-HHMM.json, or a same-slot copy "report-YYYYMMDD-HHMM (N).json".
_NAME = re.compile(r"^report-(\d{8}-\d{4})(?: \(([1-9]\d{0,3})\))?\.json$")
_REASON = re.compile(r"^[A-Za-z0-9_.:-]{1,%d}$" % MAX_REASON_LENGTH)

_BOARD_FIELDS = (
    ("ok", "BoardsOK"),
    ("not_modified", "BoardsNotModified"),
    ("failed", "BoardsFailed"),
    ("truncated", "BoardsTruncated"),
    ("challenged", "Challenged"),
)
_JOB_FIELDS = (
    ("added", "New"),
    ("updated", "Updated"),
    ("expired", "Expired"),
)


def main(argv=None):
    parser = argparse.ArgumentParser(
        prog="naukri247-crawl-operations",
        description="Summarise saved naukri247 crawler report JSON files.",
    )
    parser.add_argument("--reports", required=True, help="directory of report-YYYYMMDD-HHMM.json files")
    parser.add_argument("--limit", type=int, default=DEFAULT_LIMIT, help="newest runs to read (1-%d, default %d)" % (MAX_LIMIT, DEFAULT_LIMIT))
    parser.add_argument("--timezone", default=DEFAULT_TIMEZONE, help="wall-clock zone of the filename stamp (default %s)" % DEFAULT_TIMEZONE)
    args = parser.parse_args(argv)
    if type(args.limit) is not int or args.limit < 1 or args.limit > MAX_LIMIT:
        print("naukri247-crawl-operations: --limit must be an integer from 1 to %d" % MAX_LIMIT, file=sys.stderr)
        return 2
    try:
        zone = ZoneInfo(args.timezone)
    except ZoneInfoNotFoundError:
        print("naukri247-crawl-operations: unknown timezone", file=sys.stderr)
        return 2
    directory = Path(args.reports)
    try:
        summary = summarise(directory, args.limit, zone)
    except NotADirectoryError:
        print("naukri247-crawl-operations: --reports must be an existing directory", file=sys.stderr)
        return 1
    except OSError:
        print("naukri247-crawl-operations: cannot read the reports directory", file=sys.stderr)
        return 1
    sys.stdout.write(dumps(summary))
    return 0


def dumps(summary):
    return json.dumps(summary, indent=2, sort_keys=True, ensure_ascii=True) + "\n"


def summarise(directory, limit, zone):
    """Return the versioned summary for report files directly inside directory."""
    if isinstance(zone, str):
        zone = ZoneInfo(zone)
    path = Path(directory)
    if not path.is_dir():
        raise NotADirectoryError(str(path))
    grouped, invalid_names, skipped_symlinks, ignored_entries = _scan(path)
    stamps = sorted(grouped, reverse=True)
    selected = stamps[:limit]
    omitted = stamps[limit:]
    runs = []
    duplicates = []
    malformed = []
    for stamp in selected:
        copies = grouped[stamp]
        winner = copies[0]
        for extra in copies[1:]:
            duplicates.append({"file": extra["name"], "kept": winner["name"], "stamp": stamp})
        started = _parse_stamp(stamp, zone)
        loaded, reason = _load_object(winner["path"])
        if reason is not None:
            malformed.append({"file": winner["name"], "reason": reason, "stamp": stamp})
            continue
        runs.append(_run(winner["name"], stamp, started, loaded))
    for name in invalid_names:
        malformed.append({"file": name, "reason": "invalid_stamp"})
    malformed.sort(key=lambda item: (item["file"], item["reason"]))
    duplicates.sort(key=lambda item: item["file"])
    # Stable sort: filename ascending, then run time descending.
    runs.sort(key=lambda item: item["file"])
    runs.sort(key=lambda item: item["started_at"], reverse=True)
    return {
        "schema_version": SCHEMA_VERSION,
        "generator": GENERATOR,
        "timezone": getattr(zone, "key", str(zone)),
        "limit": limit,
        "selection": {
            "duplicate_files": len(duplicates),
            "ignored_entries": ignored_entries,
            "malformed_files": len(malformed),
            "matched_stamps": len(stamps),
            "omitted_stamps": len(omitted),
            "selected_stamps": len(selected),
            "skipped_symlinks": skipped_symlinks,
        },
        "runs": runs,
        "totals": {
            "boards": {name: _rollup([run["boards"][name] for run in runs]) for name, _ in _BOARD_FIELDS},
            "duration_ms": _rollup([_duration_metric(run["duration"]) for run in runs]),
            "jobs": {name: _rollup([run["jobs"][name] for run in runs]) for name, _ in _JOB_FIELDS},
        },
        "failure_categories": _rollup_failures(runs),
        "duplicates": duplicates,
        "malformed": malformed,
    }


def _scan(path):
    grouped = {}
    invalid_names = []
    skipped_symlinks = 0
    ignored_entries = 0
    try:
        entries = list(path.iterdir())
    except OSError:
        raise
    for entry in entries:
        name = entry.name
        try:
            is_link = entry.is_symlink()
        except OSError:
            ignored_entries += 1
            continue
        match = _NAME.match(name)
        if is_link:
            if match is not None:
                skipped_symlinks += 1
            else:
                ignored_entries += 1
            continue
        if match is None or not entry.is_file():
            ignored_entries += 1
            continue
        stamp = match.group(1)
        if _parse_stamp(stamp, timezone.utc) is None:
            invalid_names.append(name)
            continue
        copy_index = 0 if match.group(2) is None else int(match.group(2))
        grouped.setdefault(stamp, []).append({"name": name, "path": entry, "copy_index": copy_index})
    for copies in grouped.values():
        copies.sort(key=lambda item: (item["copy_index"], item["name"]))
    invalid_names.sort()
    return grouped, invalid_names, skipped_symlinks, ignored_entries


def _parse_stamp(stamp, zone):
    try:
        wall = datetime.strptime(stamp, "%Y%m%d-%H%M")
    except ValueError:
        return None
    return wall.replace(tzinfo=zone)


def _load_object(path):
    try:
        size = path.stat().st_size
    except OSError:
        return None, "unreadable"
    if size > MAX_REPORT_BYTES:
        return None, "too_large"
    try:
        raw = path.read_bytes()
    except OSError:
        return None, "unreadable"
    if raw.startswith(b"\xef\xbb\xbf"):
        raw = raw[3:]
    try:
        text = raw.decode("utf-8")
    except UnicodeDecodeError:
        return None, "invalid_encoding"
    try:
        value = json.loads(text)
    except json.JSONDecodeError:
        return None, "invalid_json"
    if type(value) is not dict:
        return None, "not_object"
    return value, None


def _run(name, stamp, started, payload):
    utc = started.astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    local = started.isoformat()
    boards = {label: _count(payload, key) for label, key in _BOARD_FIELDS}
    jobs = {label: _count(payload, key) for label, key in _JOB_FIELDS}
    return {
        "boards": boards,
        "duration": _duration(payload),
        "failure_categories": _failure_categories(payload, boards["failed"]),
        "file": name,
        "jobs": jobs,
        "stamp": stamp,
        "started_at": utc,
        "started_at_local": local,
        "time_source": "filename",
    }


def _count(payload, key):
    if key not in payload or payload[key] is None:
        return {"state": "unavailable"}
    value = payload[key]
    if type(value) is not int or value < 0 or value > MAX_INT:
        return {"state": "malformed"}
    return {"state": "recorded", "value": value}


def _duration(payload):
    if "Duration" not in payload or payload["Duration"] is None:
        return {"state": "unavailable"}
    value = payload["Duration"]
    if type(value) is not int or value < 0 or value > MAX_INT:
        return {"state": "malformed"}
    return {"milliseconds": value // 1_000_000, "nanoseconds": value, "state": "recorded"}


def _duration_metric(duration):
    if duration["state"] != "recorded":
        return {"state": duration["state"]}
    return {"state": "recorded", "value": duration["milliseconds"]}


def _failure_categories(payload, boards_failed):
    """Count Summary.Failures by Reason.

    A missing list was not recorded. JSON null with a recorded zero failure
    count is an empty list (Go encodes a nil slice as null). Null alongside
    a positive failure count is the older report shape that stored no reasons.
    """
    if "Failures" not in payload:
        return {"state": "unavailable"}
    value = payload["Failures"]
    if value is None:
        if boards_failed.get("state") == "recorded" and boards_failed.get("value") == 0:
            return {"categories": [], "listed": 0, "malformed_rows": 0, "matches_boards_failed": True, "state": "recorded"}
        return {"state": "unavailable"}
    if type(value) is not list:
        return {"state": "malformed"}
    counts = {}
    malformed_rows = 0
    for row in value:
        reason = _reason(row)
        if reason is None:
            malformed_rows += 1
            continue
        counts[reason] = counts.get(reason, 0) + 1
    categories = [{"count": counts[reason], "reason": reason} for reason in sorted(counts)]
    listed = sum(counts.values())
    state = "recorded" if malformed_rows == 0 else ("partial" if listed else "malformed")
    result = {"categories": categories, "listed": listed, "malformed_rows": malformed_rows, "state": state}
    if boards_failed.get("state") == "recorded":
        result["matches_boards_failed"] = listed == boards_failed["value"] and malformed_rows == 0
    return result


def _reason(row):
    if type(row) is not dict or "Reason" not in row or type(row["Reason"]) is not str:
        return None
    if _REASON.fullmatch(row["Reason"]) is None:
        return None
    return row["Reason"]


def _rollup(metrics):
    recorded = [item["value"] for item in metrics if item["state"] == "recorded"]
    unavailable = sum(1 for item in metrics if item["state"] == "unavailable")
    malformed = sum(1 for item in metrics if item["state"] == "malformed")
    if recorded and not unavailable and not malformed:
        state = "complete"
        total = sum(recorded)
    elif recorded:
        state = "partial"
        total = sum(recorded)
    elif malformed and not unavailable:
        state = "malformed"
        total = None
    elif unavailable and malformed:
        state = "partial"
        total = None
    else:
        state = "unavailable"
        total = None
    return {
        "malformed_runs": malformed,
        "recorded_runs": len(recorded),
        "state": state,
        "sum": total,
        "unavailable_runs": unavailable,
    }


def _rollup_failures(runs):
    counts = {}
    recorded = partial = unavailable = malformed = 0
    for run in runs:
        item = run["failure_categories"]
        state = item["state"]
        if state == "unavailable":
            unavailable += 1
            continue
        if state == "malformed":
            malformed += 1
            continue
        if state == "partial":
            partial += 1
        else:
            recorded += 1
        for category in item["categories"]:
            counts[category["reason"]] = counts.get(category["reason"], 0) + category["count"]
    if recorded and not partial and not unavailable and not malformed:
        state = "complete"
    elif not runs or (unavailable and not recorded and not partial and not malformed):
        state = "unavailable"
    elif malformed and not recorded and not partial and not unavailable:
        state = "malformed"
    elif recorded or partial:
        state = "partial"
    else:
        state = "partial"
    return {
        "categories": [{"count": counts[reason], "reason": reason} for reason in sorted(counts)],
        "malformed_runs": malformed,
        "partial_runs": partial,
        "recorded_runs": recorded,
        "state": state,
        "unavailable_runs": unavailable,
    }


if __name__ == "__main__":
    sys.exit(main())
