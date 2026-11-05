"""Read-only release preflight. No provider credentials, mutations or dependencies.

Owner-only gate (04r-b): this private repository has a single collaborator, so the owner starting a manual run
from main *is* the approval. The gate refuses unless the run is a manual workflow_dispatch on refs/heads/main of
this repository, both the actor and the triggering actor are the owner, and the collaborators API shows the owner
as the only account with push, maintain or admin access. Any API error refuses.
"""
import json
import os
import re
import sys
import urllib.error
import urllib.request

REPOSITORY = "yashkumarvaibhav/naukri247"
OWNER = "yashkumarvaibhav"
# Collaborator role names that cannot push. Anything else (write, maintain, admin, custom roles) counts as a writer.
READ_ONLY_ROLES = ("read", "triage")
PAGE_SIZE = 100


class Refused(Exception):
    pass


def validate_input(operation, value):
    pattern = r"[a-f0-9]{40}" if operation == "release" else r"[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}"
    if operation not in ("release", "rollback") or not isinstance(value, str) or not re.fullmatch(pattern, value):
        raise Refused("A full audited SHA or rollback version UUID is required")


def require_manual_owner_run(context):
    if context.get("GITHUB_REPOSITORY") != REPOSITORY:
        raise Refused("Production workflows run only in " + REPOSITORY)
    if context.get("GITHUB_EVENT_NAME") != "workflow_dispatch":
        raise Refused("Production workflows run only from a manual workflow_dispatch")
    if context.get("GITHUB_REF") != "refs/heads/main":
        raise Refused("Production workflows run only from refs/heads/main")
    if context.get("GITHUB_ACTOR") != OWNER:
        raise Refused("Only the owner may start a production run")
    if context.get("GITHUB_TRIGGERING_ACTOR") != OWNER:
        raise Refused("Only the owner may start or re-run a production run")


def has_write_access(collaborator):
    permissions = collaborator.get("permissions")
    role = collaborator.get("role_name")
    if not isinstance(permissions, dict) or not isinstance(role, str):
        raise Refused("Collaborator entry is malformed; cannot verify write access")
    flags = [permissions.get(key) for key in ("push", "maintain", "admin")]
    if any(flag not in (True, False, None) for flag in flags) or permissions.get("push") is None or permissions.get("admin") is None:
        raise Refused("Collaborator permissions are malformed; cannot verify write access")
    return any(flag is True for flag in flags) or role not in READ_ONLY_ROLES


def require_owner_only_writer(collaborators):
    if not isinstance(collaborators, list) or not collaborators:
        raise Refused("Collaborators API returned no list; cannot verify write access")
    if len(collaborators) >= PAGE_SIZE:
        raise Refused("Too many collaborators to verify on one page; refusing")
    writers = set()
    for collaborator in collaborators:
        if not isinstance(collaborator, dict) or not isinstance(collaborator.get("login"), str):
            raise Refused("Collaborator entry is malformed; cannot verify write access")
        if has_write_access(collaborator):
            writers.add(collaborator["login"].lower())
    if writers != {OWNER}:
        raise Refused("The owner must be the only account with push, maintain or admin access")


def preflight(operation, value, context, get):
    validate_input(operation, value)
    require_manual_owner_run(context)
    require_owner_only_writer(get(f"/repos/{REPOSITORY}/collaborators?affiliation=all&per_page={PAGE_SIZE}"))
    if operation == "rollback":
        return {"version_id": value}
    selected = {}
    for workflow in ("api", "web", "crawler"):
        result = get(f"/repos/{REPOSITORY}/actions/workflows/{workflow}.yml/runs?head_sha={value}&event=push&per_page=100")
        runs = [r for r in result.get("workflow_runs", []) if r.get("head_sha") == value and r.get("event") == "push"]
        if not runs:
            raise Refused(f"No exact-SHA {workflow} push CI run")
        latest = max(runs, key=lambda r: (r["run_number"], r.get("run_attempt", 1)))
        if latest.get("status") != "completed" or latest.get("conclusion") != "success":
            raise Refused(f"Latest exact-SHA {workflow} CI must be green")
        selected[workflow] = latest["id"]
    artifacts = get(f"/repos/{REPOSITORY}/actions/runs/{selected['web']}/artifacts?per_page=100").get("artifacts", [])
    artifacts = [a for a in artifacts if a.get("name") == f"naukri247-worker-release-{value}" and a.get("expired") is False]
    if len(artifacts) != 1 or not isinstance(artifacts[0].get("id"), int):
        raise Refused("Exactly one unexpired SHA-matched Worker artifact is required")
    return {"sha": value, "run_id": str(selected["web"]), "artifact_id": str(artifacts[0]["id"])}


def github_get(path):
    token = os.environ.get("GH_TOKEN", "")
    if not token:
        raise Refused("GitHub read token missing")
    request = urllib.request.Request("https://api.github.com" + path, headers={"Authorization": "Bearer " + token, "Accept": "application/vnd.github+json", "X-GitHub-Api-Version": "2022-11-28"})
    try:
        with urllib.request.urlopen(request, timeout=20) as response:
            return json.load(response)
    except (urllib.error.URLError, ValueError, OSError):
        raise Refused("Cannot verify GitHub collaborator/CI/artifact policy; no release") from None


def main():
    result = preflight(os.environ.get("NAUKRI247_OPERATION", ""), os.environ.get("NAUKRI247_TARGET", ""), os.environ, github_get)
    with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf8") as output:
        for key, value in result.items():
            output.write(f"{key}={value}\n")
    print("Production preflight passed: " + json.dumps(result, sort_keys=True))


if __name__ == "__main__":
    try:
        main()
    except Refused as error:
        print("Release refused: " + str(error), file=sys.stderr)
        sys.exit(1)
