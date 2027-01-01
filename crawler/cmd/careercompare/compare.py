#!/usr/bin/env python3
"""Replay the saved lists without contacting any employer. Run from the repo root."""

import argparse
import csv
import json
import subprocess
import sys
import tempfile
from collections import defaultdict
from pathlib import Path


def snapshot(crawler, data):
    command = ["go", "run", "./cmd/careercompare", str(data)]
    output = subprocess.check_output(command, cwd=crawler, text=True)
    return {row["Page"]: row for row in map(json.loads, output.splitlines())}


def compare(data, before, after):
    def rows(name):
        with (data / name).open(encoding="utf-8-sig", newline="") as f:
            return list(csv.DictReader(f))

    reviews = {r["id"]: r for r in rows("duet-pages-result-all.csv")}
    pages = defaultdict(lambda: defaultdict(list))
    for row in rows("duet-pages.csv"):
        answer = reviews[row["id"]]
        pair = (answer["visible"], answer["still_open"])
        group = "good" if pair == ("yes", "yes") else "bad" if "no" in pair else "unclear"
        pages[row["page_no"]][group].append(row["title"].lower())
    for row in rows("duet-pages-missing.csv"):
        pages[row["page_no"]]["missing"].append(row["title"].lower())

    if before.keys() != after.keys():
        raise ValueError("different sets of captured pages")
    out = csv.writer(sys.stdout)
    groups = ["good", "bad", "unclear", "missing"]
    out.writerow(["page", "kept_before", "kept_after", "requests_before", "requests_after",
                  *[f"{g}_{k}" for g in groups for k in ("survey", "before", "after")],
                  "lost_good_ids", "error_before", "error_after"])
    lost = 0
    for number in sorted(pages.keys() | before.keys(), key=int):
        survey = pages[number]
        if number not in before:
            out.writerow([number, "", "", "", "",
                          *[v for g in groups for v in (len(survey[g]), "", "")],
                          "", "no capture", "no capture"])
            continue
        a, b = before[number], after[number]
        left, right = a["Open"], b["Open"]
        titles = [{v.lower() for v in jobs.values()} for jobs in (left, right)]
        counts = []
        for g in groups:
            counts.append(len(survey[g]))
            counts.extend(sum(name in values for name in survey[g]) for values in titles)
        dropped = [key for key, name in left.items()
                   if name.lower() in survey["good"] and right.get(key, "").lower() != name.lower()]
        lost += len(dropped)
        out.writerow([number, len(left), len(right), a["Requests"], b["Requests"],
                      *counts, " ".join(dropped), a["Error"], b["Error"]])
    if lost:
        raise SystemExit(f"{lost} previously matched open source IDs lost or renamed")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("input", type=Path)
    parser.add_argument("--base", default="b67d91658c9f9ad5fedd60f1c85a63b9ae2c2a9e")
    args = parser.parse_args()
    data = args.input.resolve()
    with tempfile.TemporaryDirectory(prefix="naukri247-") as temp:
        files = ["crawler/go.mod", "crawler/go.sum", "crawler/internal"]
        with tempfile.TemporaryFile() as archive:
            subprocess.run(["git", "archive", args.base, *files], stdout=archive, check=True)
            archive.seek(0)
            subprocess.run(["tar", "-x", "-C", temp], stdin=archive, check=True)
        old = Path(temp) / "crawler"
        helper = Path("crawler/cmd/careercompare/main.go")
        dest = Path(temp) / helper
        dest.parent.mkdir(parents=True)
        dest.write_bytes(helper.read_bytes())
        before = snapshot(old, data)
    compare(data, before, snapshot("crawler", data))


if __name__ == "__main__":
    main()
