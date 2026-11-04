#!/usr/bin/env python3
"""Pick unlabelled development postings for 01f-s.

Reads a crawl decisions file and two already-labelled CSVs. Writes company,
platform, title, department, and requirements only. Rule labels in the crawl
file are not copied. The seed is fixed. This does not call a model.
"""

import csv
import hashlib
import os
import random
import re
import sys
from pathlib import Path

BUCKETS = [
    ("data_science", re.compile(r"data scientist|data science", re.I)),
    ("data_engineering", re.compile(r"data engineer|analytics engineer|etl", re.I)),
    ("data_analytics", re.compile(r"data analyst|business intelligence|power bi|tableau", re.I)),
    ("devops", re.compile(r"devops|site reliability|\bsre\b|platform engineer|kubernetes", re.I)),
    ("backend", re.compile(r"backend|back-end|\bjava\b|golang|api engineer", re.I)),
    ("frontend", re.compile(r"frontend|front-end|full[- ]stack|react", re.I)),
    ("qa", re.compile(r"\bqa\b|\bsdet\b|test engineer|automation test", re.I)),
    ("chips", re.compile(r"asic|verification|physical design|\brtl\b|analog|firmware|embedded|fpga|\bdft\b", re.I)),
    ("cad", re.compile(r"\beda\b|\bcad\b|design methodology|\bpdk\b", re.I)),
    ("it_systems", re.compile(r"service desk|servicenow|it support|system administrator|sysadmin", re.I)),
    ("management", re.compile(r"engineering manager|director of engineering|head of engineering", re.I)),
    ("architecture", re.compile(r"architect", re.I)),
    ("ambiguous", re.compile(r"\b(associate|analyst|specialist|consultant|project manager)\b", re.I)),
    ("other_work", re.compile(r"\b(sales|nurse|accountant|mechanical|recruiter|pharmacist)\b", re.I)),
]


def norm(title):
    return re.sub(r"\s+", " ", (title or "").strip().lower())


def load_titles(path):
    out = set()
    with open(path, newline="") as f:
        for row in csv.DictReader(f):
            out.add(norm(row.get("title", "")))
    return out


def length_class(text):
    n = len(text or "")
    if n < 200:
        return "short"
    if n < 750:
        return "mid"
    return "long"


def main():
    if len(sys.argv) < 5:
        sys.exit("usage: sample_dev.py decisions.csv exclude.csv ... out.csv")
    decisions, dest = sys.argv[1], sys.argv[-1]
    excludes = sys.argv[2:-1]
    banned = set()
    for path in excludes:
        banned |= load_titles(path)
    seed = int(os.environ.get("N247_SAMPLE_SEED", "20261104"))
    with open(decisions, newline="") as f:
        rows = list(csv.DictReader(f))
    seen = set()
    pool = {name: [] for name, _ in BUCKETS}
    for row in rows:
        title = row.get("title") or ""
        key = norm(title)
        if not key or key in banned or key in seen:
            continue
        seen.add(key)
        item = {
            "company": row.get("company") or "",
            "platform": row.get("platform") or "",
            "title": title,
            "department": row.get("department") or "",
            "requirements": row.get("requirements") or "",
        }
        for name, pat in BUCKETS:
            if pat.search(title):
                pool[name].append(item)
                break
    rng = random.Random(seed)
    picked = []
    used = set()
    for name, _ in BUCKETS:
        group = pool[name]
        rng.shuffle(group)
        by_len = {"short": [], "mid": [], "long": []}
        for item in group:
            by_len[length_class(item["requirements"])].append(item)
        choose = []
        for kind in ("short", "long", "mid"):
            if by_len[kind]:
                choose.append(by_len[kind][0])
        for item in choose:
            title_key = norm(item["title"])
            if title_key in used:
                continue
            used.add(title_key)
            picked.append(item)
    picked.sort(key=lambda item: (norm(item["company"]), norm(item["title"])))
    out = Path(dest)
    out.parent.mkdir(parents=True, exist_ok=True)
    with out.open("w", newline="") as f:
        w = csv.DictWriter(f, ["company", "platform", "title", "department", "requirements"])
        w.writeheader()
        w.writerows(picked)
    digest = hashlib.sha256(out.read_bytes()).hexdigest()
    print(f"rows={len(picked)} seed={seed} sha256={digest} bytes={out.stat().st_size}")


if __name__ == "__main__":
    main()
