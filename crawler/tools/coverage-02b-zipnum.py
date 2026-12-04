"""Recover missing CDX pages from Common Crawl's published CDXJ shards."""
import csv
import gzip
import io
import json
import re
import sys
import time
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.request import HTTPRedirectHandler, ProxyHandler, Request, build_opener


RUN = Path("run02b")
DATA = "https://data.commoncrawl.org/cc-index/collections"
UA = "naukri247-bot/02b-lite (+https://naukri247.tech/bot)"
MAX_RANGE = 8 << 20


class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def check_register():
    with Path("sources.csv").open(newline="") as f:
        if not any(r["source"] == "commoncrawl-downloads" and r["decision"] == "allow_index_download"
                   for r in csv.DictReader(f)):
            raise SystemExit("Common Crawl index downloads lack a registered source decision")


def missing_patterns(crawl):
    script = Path("crawler/tools/coverage-02b-index.sh").read_text()
    patterns = script.split("<<'PATTERNS'\n", 1)[1].split("\nPATTERNS", 1)[0]
    for row in patterns.splitlines():
        label, pattern = row.split("|", 1)
        prefix = RUN / "index" / f"{crawl}.{label}.s1"
        metadata = Path(f"{prefix}.pages")
        if metadata.exists():
            n = json.loads(metadata.read_text())["pages"]
            if all(Path(f"{prefix}.{i}.cdx").exists() or Path(f"{prefix}.{i}.cdx.missing").exists()
                   for i in range(n)):
                continue
        host = pattern.removeprefix("*.").removesuffix("/*")
        surt = ",".join(reversed(host.split("."))) + ("," if pattern.startswith("*.") else ")/")
        yield label, surt


def manifest(crawl, patterns):
    path = RUN / "zipnum" / f"{crawl}.ranges.json"
    if path.exists():
        return json.loads(path.read_text())
    cluster = RUN / "zipnum" / f"{crawl}.cluster.idx"
    prefixes = sorted((surt.encode(), label) for label, surt in patterns)
    blocks = {label: [] for label, _ in patterns}
    i, last = 0, b""
    with cluster.open("rb") as f:
        for row in f:
            key = row.split(b"\t", 1)[0]
            while i < len(prefixes):
                prefix, label = prefixes[i]
                if key < prefix:
                    break
                if not blocks[label] and last:
                    blocks[label].append(block(last))
                if not key.startswith(prefix):
                    i += 1
                    continue
                blocks[label].append(block(row))
                break
            if i == len(prefixes):
                break
            last = row
    result = {label: merge_ranges(rows) for label, rows in blocks.items()}
    path.write_text(json.dumps(result))
    # The index lookup table includes unrelated SURTs. Retain only these ranges.
    cluster.unlink()
    return result


def block(line):
    _, shard, start, size, *_ = line.split(b"\t")
    name = shard.decode("ascii")
    if not re.fullmatch(r"cdx-[0-9]+\.gz", name):
        raise ValueError("unexpected Common Crawl shard name")
    return name, int(start), int(size)


def merge_ranges(blocks):
    ranges = []
    for name, start, size in blocks:
        if ranges:
            previous, first, length = ranges[-1]
            if name == previous and first + length == start and length + size <= MAX_RANGE:
                ranges[-1] = name, first, length + size
                continue
        ranges.append((name, start, size))
    return ranges


def recover(crawl, patterns, ranges):
    client = build_opener(ProxyHandler({}), NoRedirect())
    for label, prefix in patterns:
        prefix = prefix.encode()
        entries = ranges.get(label, [])
        for i, (shard, start, length) in enumerate(entries):
            dest = RUN / "index" / f"{crawl}.{label}.zip.{i}.cdx"
            if dest.exists():
                continue
            url = f"{DATA}/{crawl}/indexes/{shard}"
            end = start + length - 1
            time.sleep(5)
            request = Request(url, headers={"User-Agent": UA, "Range": f"bytes={start}-{end}"})
            try:
                with client.open(request, timeout=45) as r:
                    if r.status != 206 or not r.headers.get("Content-Range", "").startswith(f"bytes {start}-{end}/"):
                        raise ValueError("CDXJ response does not match the requested range")
                    payload = r.read(length + 1)
                if len(payload) != length:
                    raise ValueError("incomplete CDXJ byte range")
                temporary = dest.with_suffix(".part")
                with gzip.GzipFile(fileobj=io.BytesIO(payload)) as decoded, temporary.open("w") as f:
                    for line in decoded:
                        if not line.startswith(prefix):
                            continue
                        capture = json.loads(line.split(b" ", 2)[2])
                        if capture.get("status") == "200" and "url" in capture:
                            f.write(json.dumps({"url": capture["url"], "status": "200"}) + "\n")
                temporary.rename(dest)
                print(crawl, label, i, 206, length, flush=True)
            except (ValueError, HTTPError, URLError, OSError) as err:
                status = getattr(err, "code", None)
                print(crawl, label, i, status, type(err).__name__, flush=True)
                if status in (403, 429, 503):
                    print("retry-after", err.headers.get("Retry-After", ""), flush=True)
                    raise SystemExit(3) from err
        print("ranges", crawl, label, len(entries), flush=True)


if __name__ == "__main__":
    check_register()
    for crawl_id in sys.argv[1:]:
        if not re.fullmatch(r"CC-MAIN-[0-9]{4}-[0-9]{2}", crawl_id):
            raise SystemExit("invalid crawl ID")
        plan = list(missing_patterns(crawl_id))
        recover(crawl_id, plan, manifest(crawl_id, plan))
