#!/usr/bin/env python3
"""LSA subcategory tags, then one mixture with saved p3 tags.

The space is fit on crawl text whose titles are not in the benchmark or either
hand-labelled development file. Prototypes come from one development file.
The other file is scored once. Thresholds below are fixed. They are not
searched on the scored file.

LSA tags: every prototype with cosine >= 0.40. If none, the best prototype
when its cosine is >= 0.25. Otherwise no tag (a miss if the row is a keep).

Mixture: keep a p3 tag when it has no prototype or its cosine is >= 0.20.
Add a missing prototype when its cosine is >= 0.55. If that removes every
tag, put the p3 tags back. Keep/drop stays on p3, including clear rule drops.
"""

import csv
import json
import re
import sys
from collections import Counter, defaultdict
from pathlib import Path

import numpy as np

K = 40
MIN_DF = 5
MAX_DF_FRAC = 0.50
VOCAB = 2500
ADD_COS = 0.55
KEEP_COS = 0.20
LSA_COS = 0.40
LSA_FALLBACK = 0.25
SEED = 20261104

STOP = set(
    """
    a an the and or of to in for on with at by from as is are was were be been being
    this that these those it its we our you your they their i he she not no nor
    will can may should would could into over under than then also such per via
    about across after before between within without during into onto
    job role work team company candidate position opportunity
    """.split()
)

TOKEN = re.compile(r"[a-z0-9]+(?:[.+#][a-z0-9]+)*")
TAG = re.compile(r"<[^>]+>")


def norm_title(title):
    return re.sub(r"\s+", " ", (title or "").strip().lower())


def plain(text):
    text = TAG.sub(" ", text or "")
    text = text.replace("&amp;", " ").replace("&nbsp;", " ")
    text = text.lower().replace("c++", "cpp").replace("c#", "csharp").replace(".net", "dotnet")
    return TOKEN.findall(text)


def doc_tokens(title, department, requirements):
    title_toks = plain(title)
    return title_toks + title_toks + title_toks + plain(department) + plain(requirements)


def load_titles(path):
    out = set()
    with open(path, newline="") as f:
        for row in csv.DictReader(f):
            out.add(norm_title(row.get("title", "")))
    return out


def load_jsonl(path):
    rows = []
    with open(path) as f:
        for line in f:
            line = line.strip()
            if line:
                rows.append(json.loads(line))
    return rows


def build_vocab(docs):
    df = Counter()
    for toks in docs:
        df.update(set(toks))
    n = len(docs)
    kept = [w for w, c in df.items() if w not in STOP and MIN_DF <= c <= MAX_DF_FRAC * n and len(w) > 1]
    kept.sort(key=lambda w: (-df[w], w))
    kept = kept[:VOCAB]
    index = {w: i for i, w in enumerate(kept)}
    idf = np.zeros(len(kept), dtype=np.float64)
    for w, i in index.items():
        idf[i] = np.log((n + 1) / (df[w] + 1)) + 1.0
    return index, idf


def tfidf(docs, index, idf):
    mat = np.zeros((len(docs), len(index)), dtype=np.float64)
    for r, toks in enumerate(docs):
        tf = Counter(t for t in toks if t in index)
        if not tf:
            continue
        for w, c in tf.items():
            mat[r, index[w]] = (1.0 + np.log(c)) * idf[index[w]]
        nrm = np.linalg.norm(mat[r])
        if nrm:
            mat[r] /= nrm
    return mat


def randomized_svd(mat, k):
    rng = np.random.default_rng(SEED)
    m = mat.shape[1]
    p = min(m, k + 8)
    omega = rng.standard_normal((m, p))
    y = mat @ omega
    for _ in range(2):
        y = mat @ (mat.T @ y)
    q, _ = np.linalg.qr(y, mode="reduced")
    b = q.T @ mat
    _ub, _s, vt = np.linalg.svd(b, full_matrices=False)
    return vt[:k]


def embed(mat, vt):
    z = mat @ vt.T
    nrm = np.linalg.norm(z, axis=1, keepdims=True)
    nrm[nrm == 0] = 1.0
    return z / nrm


def prototypes(vectors, rows):
    bags = defaultdict(list)
    for vec, row in zip(vectors, rows):
        if not row["gold_keep"]:
            continue
        for tag in row["gold_subs"] or []:
            bags[tag].append(vec)
    out = {}
    for tag, vecs in bags.items():
        cen = np.mean(np.vstack(vecs), axis=0)
        nrm = np.linalg.norm(cen)
        if nrm:
            cen = cen / nrm
        out[tag] = cen
    return out


def cosines(vec, protos):
    scores = {}
    for tag, cen in protos.items():
        scores[tag] = float(np.dot(vec, cen))
    return scores


def lsa_tags(scores):
    picked = [tag for tag, s in scores.items() if s >= LSA_COS]
    if picked:
        return sorted(picked)
    if not scores:
        return []
    best = max(scores, key=scores.get)
    if scores[best] >= LSA_FALLBACK:
        return [best]
    return []


def mix_tags(p3_subs, scores):
    kept = []
    for tag in p3_subs or []:
        if tag not in scores or scores[tag] >= KEEP_COS:
            kept.append(tag)
    have = set(kept)
    for tag, s in scores.items():
        if s >= ADD_COS and tag not in have:
            kept.append(tag)
            have.add(tag)
    if not kept:
        return list(p3_subs or [])
    return sorted(kept)


def main():
    if len(sys.argv) != 7:
        sys.exit("usage: lsa.py decisions.csv bench.csv q.csv s.csv export_dir out_dir")
    decisions, bench, qcsv, scsv, export_dir, out_dir = sys.argv[1:]
    banned = load_titles(bench) | load_titles(qcsv) | load_titles(scsv)
    corpus = []
    with open(decisions, newline="") as f:
        for row in csv.DictReader(f):
            if norm_title(row.get("title", "")) in banned:
                continue
            corpus.append(doc_tokens(row.get("title", ""), row.get("department", ""), row.get("requirements", "")))
    index, idf = build_vocab(corpus)
    vt = randomized_svd(tfidf(corpus, index, idf), K)
    print(f"corpus={len(corpus)} vocab={len(index)} k={K}")

    def project(rows):
        docs = [doc_tokens(r["title"], r["department"], r["requirements"]) for r in rows]
        return embed(tfidf(docs, index, idf), vt)

    q = load_jsonl(str(Path(export_dir) / "q.jsonl"))
    s = load_jsonl(str(Path(export_dir) / "s.jsonl"))
    qv, sv = project(q), project(s)
    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)

    def emit(name, test_rows, test_vecs, train_rows, train_vecs):
        protos = prototypes(train_vecs, train_rows)
        lsa_path = out / f"{name}_lsa.jsonl"
        mix_path = out / f"{name}_mix.jsonl"
        with lsa_path.open("w") as fl, mix_path.open("w") as fm:
            for row, vec in zip(test_rows, test_vecs):
                scores = cosines(vec, protos) if row["p3_keep"] else {}
                fl.write(json.dumps({"id": row["id"], "subdomains": lsa_tags(scores) if row["p3_keep"] else []}) + "\n")
                fm.write(json.dumps({"id": row["id"], "subdomains": mix_tags(row["p3_subs"], scores) if row["p3_keep"] else []}) + "\n")
        print(f"{name} prototypes={len(protos)} wrote {lsa_path.name} {mix_path.name}")

    emit("s", s, sv, q, qv)
    emit("q", q, qv, s, sv)


if __name__ == "__main__":
    main()
