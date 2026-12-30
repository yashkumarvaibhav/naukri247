"""Company-held-out role and technical fits. See README.md for the input contract."""
import argparse
import base64
import csv
import gzip
import hashlib
import json
from pathlib import Path
import re

import numpy as np
from scipy import sparse
from scipy.linalg import solve
from scipy.optimize import minimize
from scipy.special import expit

ROOT = Path(__file__).resolve().parents[2] / "internal/roles"
RULES = sorted(re.findall(r"^\| `([^\x60]+)`", (ROOT.parents[2] / "docs/TAXONOMY.md").read_text(), re.M))
ROLES = sorted(RULES + ["none"])
NONE = ROLES.index("none")
GAP = .15
LINE = .2


def digest(word):
    return hashlib.sha256(word.encode()).hexdigest()[:16]


def title_words(title):
    words = re.findall(r"[a-z0-9+#.]+", title.replace("İ", "i").lower())
    return {digest(w) for w in words + [a + "_" + b for a, b in zip(words, words[1:])]}


def description_words(text):
    return {digest(w) for w in set(re.findall("[a-z]+", text[:6000].replace("İ", "i").lower()))}


def vocabulary(groups, train, minimum):
    counts = {}
    for i in train:
        for term in groups[i]:
            counts[term] = counts.get(term, 0) + 1
    return sorted(w for w, count in counts.items() if count >= minimum)


def matrix(groups, names, weight=1., normalize=True):
    index = {w: i for i, w in enumerate(names)}
    rows, cols, values = [], [], []
    for i, group in enumerate(groups):
        kept = sorted(index[w] for w in group if w in index)
        if kept:
            rows.extend([i] * len(kept))
            cols.extend(kept)
            value = weight / np.sqrt(len(kept)) if normalize else weight
            values.extend([value] * len(kept))
    return sparse.csr_matrix((values, (rows, cols)), shape=(len(groups), len(names)))


class Features:
    def __init__(self, jobs, vectors):
        self.unit = vectors / np.linalg.norm(vectors, axis=1, keepdims=True)
        self.title = [title_words(j["title"]) for j in jobs]
        self.skills = [set((j["required"] or []) + (j["preferred"] or []) +
                           (j["used_in_work"] or [])) for j in jobs]
        self.rules = [set(j["roles"] or []) for j in jobs]
        self.words = [description_words(j["text"]) for j in jobs]
        self.empty = np.array([not j["text"] for j in jobs])
        self.hidden = np.array([j["source"] != "shown" for j in jobs])


def role_inputs(x, table):
    return sparse.hstack([x.unit, matrix(x.title, table["title_words"]),
                          matrix(x.skills, table["skills"], .7),
                          matrix(x.rules, RULES, .5, False)], format="csr")


def fit_roles(x, train, labels, vector_weight, skill_weight, l2):
    table = dict(roles=ROLES, gap=GAP, title_words=vocabulary(x.title, train, 3),
                 skills=vocabulary(x.skills, train, 4), rule_labels=RULES)
    features = role_inputs(x, table)[train]
    # Fold changes in feature scale back into the coefficients for the existing scorer.
    scale = np.ones(features.shape[1])
    scale[:384] = vector_weight
    start = 384 + len(table["title_words"])
    scale[start:start + len(table["skills"])] = skill_weight / .7
    a = sparse.hstack([features @ sparse.diags(scale), np.ones((len(train), 1))], format="csr")
    target = np.eye(len(ROLES))[labels[train]]
    mean = target.mean(axis=0)
    coef = solve((a.T @ a).toarray() + l2 * np.eye(a.shape[1]), a.T @ (target - mean),
                 assume_a="pos")
    weights = coef[:-1] * scale[:, None]
    table["scale"] = np.max(np.abs(weights)) / 32767
    packed = np.rint(weights / table["scale"]).astype("<i2")
    table["weights"] = base64.b64encode(packed.tobytes()).decode()
    table["base"] = np.round(coef[-1] + mean, 6).tolist()
    return table


def role_scores(x, table):
    weights = np.frombuffer(base64.b64decode(table["weights"]), dtype="<i2")
    return role_inputs(x, table) @ (weights.reshape(-1, len(ROLES)) * table["scale"]) + table["base"]


def read_data(folder):
    with gzip.open(folder / "jobs.jsonl.gz", "rt", encoding="utf-8") as f:
        jobs = [json.loads(line) for line in f]
    with np.load(folder / "vectors.npz") as data:
        vectors = dict(zip(data["id"], data["vec"], strict=True))
    ids = [j["id"] for j in jobs]
    if len(set(ids)) != len(jobs) or set(ids) != set(vectors):
        raise ValueError("job and vector IDs must match one to one")
    vec = np.stack([vectors[i] for i in ids])
    if vec.shape != (len(ids), 384) or vec.dtype != np.int8 or not vec.any(axis=1).all():
        raise ValueError("expected nonzero signed 384-byte vectors")
    companies = [" ".join(j["company"].casefold().split()) for j in jobs]
    names, groups = np.unique(companies, return_inverse=True)
    folds = np.random.RandomState(3).permutation(len(names))[groups] % 5
    print(len(ids), "jobs,", len(names), "companies, fold sizes", np.bincount(folds))
    return jobs, Features(jobs, vec), np.array([ROLES.index(j["main"]) for j in jobs]), folds


def lead(scores):
    return np.delete(scores, NONE, axis=1).max(axis=1) - scores[:, NONE]


def summarize(source, labels, scores):
    returns = lead(scores) >= LINE
    tech = labels != NONE
    for name in ["shown", "hidden-b1", "hidden-b2", "hidden-new", "hidden"]:
        sub = source != "shown" if name == "hidden" else source == name
        tp = sum(sub & tech & returns)
        fp = sum(sub & ~tech & returns)
        right = sum(sub & (scores.argmax(axis=1) == labels))
        print(f"{name:10s} main {right}/{sum(sub)}  TP {tp}/{sum(sub & tech)}"
              f"  FP {fp}/{sum(sub & ~tech)}  precision {tp / max(1, tp + fp):.2%}")


def write_json(path, obj):
    path.write_text(json.dumps(obj, separators=(",", ":"), allow_nan=False), encoding="utf-8")


def body_inputs(x, names, idf):
    body = matrix(x.words, names, normalize=False) @ sparse.diags(idf)
    length = np.sqrt(body.multiply(body).sum(axis=1).A1)
    body = sparse.diags(1 / np.where(length > 0, length, 1)) @ body
    return sparse.hstack([x.unit, body, np.ones((len(x.words), 1))], format="csr")


def fit_technical(x, train, labels, low):
    minimum, multiplier, l2 = 5, 1.5, .15
    names = vocabulary(x.words, train, minimum)
    df = matrix(x.words, names, normalize=False)[train].sum(axis=0).A1
    idf = np.log((len(train) + 1) / (df + 1))
    a = body_inputs(x, names, idf)[train]
    scale = np.ones(a.shape[1])
    scale[384:-1] = multiplier
    a = (a @ sparse.diags(scale)).tocsr()
    target = (labels[train] != NONE).astype(float)
    weight = np.where(x.hidden[train], 1., .25) * np.where(low[train], .1, 1.)

    def loss(w):
        z = a @ w
        total = weight @ np.logaddexp(0, z * (1 - 2 * target)) + .5 * l2 * (w @ w)
        grad = a.T @ (weight * (expit(z) - target)) + l2 * w
        return total, grad

    result = minimize(loss, np.zeros(a.shape[1]), jac=True, method="L-BFGS-B",
                      options={"ftol": 1e-9})
    if not result.success:
        raise RuntimeError(result.message)
    coef = np.round(result.x * scale, 10)
    words = {name: [round(freq, 10), value] for name, freq, value in
             zip(names, idf, coef[384:-1], strict=True)}
    return dict(vector=coef[:384].tolist(), words=words, base=coef[-1])


def logits(x, fit):
    names = list(fit["words"])
    idf, weights = np.array(list(fit["words"].values())).T
    return body_inputs(x, names, idf) @ np.r_[fit["vector"], weights, fit["base"]]


def apply_technical(scores, x, z, cutoff):
    margin = np.where(x.empty, -1., LINE + (z - cutoff) / 10)
    best = np.delete(scores, NONE, axis=1).max(axis=1)
    scores[x.hidden, NONE] = (best - margin)[x.hidden]
    return scores


def predict(x, table):
    scores = role_scores(x, table)
    fit = table["technical"]
    return apply_technical(scores, x, logits(x, fit), fit["cutoff"])


def parity(table, hidden):
    # Made-up jobs and signed vectors only. Sample both sides of the decision.
    rng = np.random.default_rng(87 if hidden else 42)
    titles = ["Junior Platform Engineer", "Data Lab Specialist", "Hardware Tester",
              "Project Analyst", "UX Lead", "C++ Tools Developer", "Network Operations",
              "Go Go Developer", "Python Architect", "Cloud Security Engineer"]
    bodies = ["Design network infrastructure. Test applications, deploy cloud services. ",
              "Assist customers with orders and review monthly sales targets. ",
              "Monitor Linux systems and write Python scripts for database backups. ",
              "Manage payroll records and schedule interviews for the new office. ",
              "Design circuits, run hardware tests and review board layouts. ",
              "Build dashboards for product managers and advise delivery teams. "]
    jobs = []
    for i in range(600 if hidden else 60):
        body = bodies[i % len(bodies)] * 6
        if i % 7 == 0:
            body = "क" * 5990 + " validation cloud Linux SQL"
        jobs.append(dict(title=titles[i % len(titles)], text=body,
                         required=["SQL", "Go", "SQL", "Linux"][:i % 5],
                         preferred=["Java", "Python"][:i % 3], used_in_work=[],
                         roles=[RULES[i % len(RULES)]] * (i % 3),
                         source="hidden" if hidden else "shown"))
    vectors = rng.normal(size=(len(jobs), 384))
    if hidden:
        direction = np.array(table["technical"]["vector"])
        vectors += rng.uniform(-6, 6, size=(len(jobs), 1)) * direction / np.linalg.norm(direction)
    vectors = np.clip(np.rint(vectors * 22), -127, 127).astype(np.int8)
    scores = predict(Features(jobs, vectors), table)
    leads = lead(scores)
    indices = range(60)
    if hidden:
        order = np.argsort(np.abs(leads - LINE))
        indices = []
        for side in [leads >= LINE, leads < LINE]:
            pool = order[side[order]]
            indices.extend(pool[:15])
            indices.extend(pool[-15:])
        if len(set(indices)) != 60:
            raise ValueError("insufficient parity cases")
    result = []
    for i in indices:
        job, row = jobs[i], scores[i]
        a, b = np.argsort(-row, kind="stable")[:2]
        picks = [ROLES[a]]
        if row[a] - row[b] < GAP:
            picks.append(ROLES[b])
        result.append(dict(title=job["title"], text=job["text"] if hidden else "",
                           skills=job["required"] + job["preferred"], rule_labels=job["roles"],
                           vector=base64.b64encode(vectors[i].tobytes()).decode(),
                           scores=np.round(row, 10).tolist(), labels=picks,
                           lead=leads[i], lead_reaches=bool(leads[i] >= LINE)))
    return result


def choose_cutoff(source, labels, z):
    # Smallest 0.05 grid point meeting both contamination limits in every source.
    floor = -np.inf
    for group in sorted(set(source) - {"shown"}):
        negatives = np.sort(z[(source == group) & (labels == NONE)])[::-1]
        floor = max(floor, negatives[len(negatives) // 100])
    for tick in range(int(np.floor(floor * 20)) + 1, int(np.ceil(z.max() * 20)) + 1):
        cutoff = tick / 20
        picks = [labels[(source == g) & (z >= cutoff)] for g in set(source) - {"shown"}]
        if all(len(a) and np.mean(a != NONE) >= .92 for a in picks):
            return cutoff
    raise ValueError("no cutoff reached 92% precision across hidden sources")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("input", type=Path)
    parser.add_argument("out", type=Path)
    parser.add_argument("--baseline", action="store_true", help="also score the prior recipe")
    args = parser.parse_args()
    jobs, x, labels, folds = read_data(args.input)
    source = np.array([j["source"] for j in jobs])
    low = np.array([j["sure"] == "low" for j in jobs])
    scores = np.empty((len(jobs), len(ROLES)))
    baseline = np.empty_like(scores)
    z = np.empty(len(jobs))
    for k in range(5):
        train = np.flatnonzero(folds != k)
        held = folds == k
        if args.baseline:
            old = fit_roles(x, train, labels, 1., .7, 1.)
            baseline[held] = role_scores(x, old)[held]
        table = fit_roles(x, train, labels, 2., .7, 1.)
        scores[held] = role_scores(x, table)[held]
        fit = fit_technical(x, train, labels, low)
        z[held] = logits(x, fit)[held]
        print("finished fold", k, flush=True)
    if args.baseline:
        print("Previous recipe with all labels")
        summarize(source, labels, baseline)
    cutoff = choose_cutoff(source, labels, z)
    print("Selected cutoff", cutoff)
    apply_technical(scores, x, z, cutoff)
    summarize(source, labels, scores)

    train = np.arange(len(jobs))
    table = fit_roles(x, train, labels, 2., .7, 1.)
    table["technical"] = dict(fit_technical(x, train, labels, low), cutoff=cutoff)
    args.out.mkdir(parents=True, exist_ok=True)
    path = args.out / "role-table.json"
    write_json(path, table)
    if path.stat().st_size >= 1_000_000:
        raise ValueError("table too large")
    print(path.stat().st_size, "bytes", hashlib.sha256(path.read_bytes()).hexdigest())
    with (args.out / "cv.csv").open("w", newline="") as f:
        writer = csv.writer(f)
        writer.writerow(["id", "lead", "decision"])
        writer.writerows((job["id"], value, int(value >= LINE))
                         for job, value in zip(jobs, lead(scores), strict=True))
    table = json.loads(path.read_text())
    write_json(args.out / "role-parity.json", parity(table, False))
    write_json(args.out / "lead-parity.json", parity(table, True))


if __name__ == "__main__":
    main()
