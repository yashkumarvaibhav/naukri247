"""Fits the profile table: one vector per canonical skill and per role whose weighted sum copies the
model's vector of a profile text. Started by refit.sh on the GPU. Uses made-up profiles only.

Nothing is written unless the copy is close enough on made-up profiles it was not fitted on.
"""

import argparse
import base64
import datetime
import hashlib
import json
import os
import random
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import embed
import recipe

PROFILES, HELD_OUT, ROUNDS, BATCH = 300_000, 10_000, 40, 4096
MEAN_AT_LEAST, LOWEST_5_PERCENT_AT_LEAST = 0.98, 0.96
SKILL_COUNTS = (1, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 10, 12, 15, 20, 25, 30, 45)
# Roles without their own skill family in the catalog borrow from their neighbours.
NEIGHBOURS = {
    "full_stack": ("frontend", "backend"),
    "product_management": ("technical_program", "data_analytics"),
    "solutions_architecture": ("devops_cloud", "backend"),
    "engineering_management": ("technical_program", "backend"),
    "devrel_techwriting": ("software_general",),
    "post_silicon_validation": ("design_verification", "hardware_general"),
}
RULE = (125, 0.73, 15)  # only for the numbers in the parity file


def made_up_profiles(catalog, count, seed):
    """[(roles, skills)] with 1 to 45 skills, mostly from the role's own family."""
    rng = random.Random(seed)
    names = [skill["Name"] for skill in catalog["skills"]]
    roles = [role["id"] for role in catalog["roles"]]
    family = {role: [s["Name"] for s in catalog["skills"] if role in s["Families"]] for role in roles}
    pools = {role: [name for part in (role, *NEIGHBOURS.get(role, ())) for name in family[part]] for role in roles}
    profiles = []
    for number in range(count):
        wanted = rng.sample(roles, rng.choice((1, 1, 1, 2, 2, 3, 4)))
        size = rng.choice(SKILL_COUNTS)
        skills = []
        while len(skills) < size:
            pool = names if rng.random() < 0.3 else pools[rng.choice(wanted)] or names
            name = rng.choice(pool)
            if name not in skills:
                skills.append(name)
            elif rng.random() < 0.2:
                skills.append(rng.choice([n for n in rng.sample(names, 60) if n not in skills]))
        if number % 40 == 0:
            wanted = []
        elif number % 40 == 1:
            skills = []
        profiles.append((wanted, skills))
    return profiles


def fit(torch, targets, profiles, skills, roles):
    """Adam on 1 - cosine. Returns the table as float tensors on the CPU."""
    skill_at = {name: i for i, name in enumerate(skills)}
    role_at = {name: i for i, name in enumerate(roles)}
    longest = max(len(s) for _, s in profiles)
    no_skill, no_role = len(skills), len(roles)
    s = torch.tensor([[skill_at[x] for x in p[1]] + [no_skill] * (longest - len(p[1])) for p in profiles]).cuda()
    r = torch.tensor([[role_at[x] for x in p[0]] + [no_role] * (4 - len(p[0])) for p in profiles]).cuda()
    targets = targets.cuda()
    table = {
        "bias": torch.zeros(recipe.SIZE),
        "skill": torch.randn(no_skill + 1, recipe.SIZE) * 0.02,
        "role": torch.randn(no_role + 1, recipe.SIZE) * 0.02,
        "first": torch.randn(no_role + 1, recipe.SIZE) * 0.02,
        # Skills and roles are divided by a power of their number.
        "powers": torch.tensor([0.5, 0.5]),
    }
    table = {key: value.cuda().requires_grad_() for key, value in table.items()}

    def total(rows, weights, unused):
        return torch.nn.functional.embedding_bag(rows, weights, mode="sum", padding_idx=unused)

    def predict(rows):
        a, b = s[rows], r[rows]
        skill_count = (a < no_skill).sum(1, keepdim=True).clamp(min=1)
        role_count = (b < no_role).sum(1, keepdim=True).clamp(min=1)
        vector = (
            table["bias"]
            + total(a, table["skill"], no_skill) / skill_count ** table["powers"][0]
            + total(b, table["role"], no_role) / role_count ** table["powers"][1]
            + total(b[:, :1], table["first"], no_role)
        )
        return torch.nn.functional.normalize(vector, dim=1)

    steps = ROUNDS * (len(profiles) // BATCH + 1)
    adam = torch.optim.Adam(table.values(), lr=3e-3)
    rate = torch.optim.lr_scheduler.OneCycleLR(adam, 3e-3, total_steps=steps)
    for number in range(ROUNDS):
        if number % 10 == 0:
            print("round", number, "of", ROUNDS, flush=True)
        for rows in torch.randperm(len(profiles)).cuda().split(BATCH):
            loss = (1 - (predict(rows) * targets[rows]).sum(1)).mean()
            adam.zero_grad()
            loss.backward()
            adam.step()
            rate.step()
    done = {key: value.detach().float().cpu() for key, value in table.items()}
    return {"bias": done["bias"][None], "skill": done["skill"][:-1], "role": done["role"][:-1],
            "first": done["first"][:-1], "powers": done["powers"]}


def shrink(table):
    """One signed byte per number and one scale per part. This is what the API reads."""
    small = {"powers": [round(float(p), 6) for p in table["powers"]], "scales": {}}
    for part in ("bias", "skill", "role", "first"):
        scale = float(table[part].abs().max()) / 127
        small[part] = (table[part] / scale).round().to(dtype=table[part].dtype)
        small["scales"][part] = scale
    return small


def profile_vectors(torch, small, profiles, skills, roles):
    """The same sum as Meaning.java."""
    skill_at = {name: i for i, name in enumerate(skills)}
    role_at = {name: i for i, name in enumerate(roles)}
    out = torch.zeros(len(profiles), recipe.SIZE, dtype=torch.float64)
    scales, powers = small["scales"], small["powers"]
    for i, (wanted, have) in enumerate(profiles):
        out[i] = small["bias"][0].double() * scales["bias"]
        if have:
            out[i] += small["skill"][[skill_at[x] for x in have]].double().sum(0) * scales["skill"] / len(have) ** powers[0]
        if wanted:
            rows = [role_at[x] for x in wanted]
            out[i] += small["role"][rows].double().sum(0) * scales["role"] / len(rows) ** powers[1]
            out[i] += small["first"][rows[0]].double() * scales["first"]
    return torch.nn.functional.normalize(out, dim=1)


def closeness(torch, cosines, profiles):
    ordered = cosines.sort().values
    by_count = {}
    for low, high in ((0, 0), (1, 3), (4, 9), (10, 20), (21, 45)):
        part = cosines[[i for i, p in enumerate(profiles) if low <= len(p[1]) <= high]]
        by_count[f"{low}-{high}"] = round(float(part.mean()), 4)
    return {"profiles": len(profiles), "mean": round(float(cosines.mean()), 4),
            "lowest_5_percent": round(float(ordered[len(ordered) // 20]), 4),
            "lowest": round(float(ordered[0]), 4), "mean_by_skill_count": by_count}


def close_enough(check):
    """Asked this way round, so a result that is not a number is never good enough."""
    return check["mean"] >= MEAN_AT_LEAST and check["lowest_5_percent"] >= LOWEST_5_PERCENT_AT_LEAST


def text64(torch, row):
    return base64.b64encode(row.to(torch.int8).numpy().tobytes()).decode()


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--catalog", required=True)
    parser.add_argument("--table", required=True)
    parser.add_argument("--parity", required=True)
    args = parser.parse_args()
    with open(args.catalog, "rb") as file:
        raw = file.read()
    catalog = json.loads(raw)
    skills = sorted(skill["Name"] for skill in catalog["skills"])
    roles = sorted(role["id"] for role in catalog["roles"])

    model = embed.Embedder("cuda")
    torch = model.torch
    torch.manual_seed(39)
    known, unseen = made_up_profiles(catalog, PROFILES, 1), made_up_profiles(catalog, HELD_OUT, 2)
    print(f"{len(skills)} skills, {len(roles)} roles, {len(known)} made-up profiles", flush=True)
    targets = model([recipe.profile_text(*p) for p in known], batch=512)
    print("profiles embedded", flush=True)
    table = shrink(fit(torch, targets, known, skills, roles))

    copies = profile_vectors(torch, table, unseen, skills, roles)
    truth = model([recipe.profile_text(*p) for p in unseen], batch=512).double()
    check = closeness(torch, (copies * truth).sum(1), unseen)
    print(json.dumps(check), flush=True)
    if not close_enough(check):
        raise SystemExit("the copy is not close enough, nothing written")

    document = {
        "model": recipe.MODEL, "recipe": recipe.RECIPE, "size": recipe.SIZE,
        "fitted": datetime.date.today().isoformat(), "catalog_sha256": hashlib.sha256(raw).hexdigest(),
        "closeness": check, "powers": {"skill": table["powers"][0], "role": table["powers"][1]},
        "scales": table["scales"], "bias": text64(torch, table["bias"][0]),
        "roles": {name: [text64(torch, table["role"][i]), text64(torch, table["first"][i])] for i, name in enumerate(roles)},
        "skills": {name: text64(torch, table["skill"][i]) for i, name in enumerate(skills)},
    }
    # Profiles and jobs with the expected result, so a Java test can compare its own sum.
    chosen = unseen[:20]
    titles = ("Backend Engineer", "Webflow Developer", "RTL Design Engineer", "Security Analyst", "Data Scientist")
    packed = [recipe.pack(row) for row in model([recipe.job_text(t, "Responsibilities\nWorks as " + t + ".") for t in titles]).tolist()]
    jobs = torch.tensor([[b - 256 if b > 127 else b for b in job] for job in packed], dtype=torch.float64)
    cosines = (copies[:20] @ torch.nn.functional.normalize(jobs, dim=1).T).tolist()
    step, zero, most = RULE
    parity = {
        "rule": {"step": step, "zero": zero, "most": most},
        "jobs": [base64.b64encode(job).decode() for job in packed],
        "profiles": [{"roles": p[0], "skills": p[1], "cosines": [round(c, 6) for c in row],
                      "points": [round(max(-most, min(most, step * (c - zero)))) for c in row]} for p, row in zip(chosen, cosines)],
    }
    for path, content in ((args.table, document), (args.parity, parity)):
        with open(path + ".new", "w", encoding="utf-8") as file:
            json.dump(content, file, ensure_ascii=False, indent=1)
            file.write("\n")
        os.replace(path + ".new", path)
    print("wrote", args.table, "and", args.parity)


if __name__ == "__main__":
    main()
