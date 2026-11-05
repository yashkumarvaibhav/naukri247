"""Read-only release preflight. No provider credentials, mutations or dependencies."""
import json
import os
import re
import sys
import urllib.error
import urllib.request

REPOSITORY = "yashkumarvaibhav/naukri247"
OWNER = "yashkumarvaibhav"
ENVIRONMENT = "naukri247-production"


class Refused(Exception):
    pass


def validate_input(operation, value):
    pattern = r"[a-f0-9]{40}" if operation == "release" else r"[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}"
    if operation not in ("release", "rollback") or not re.fullmatch(pattern, value):
        raise Refused("A full audited SHA or rollback version UUID is required")


def require_environment(environment):
    rules = [r for r in environment.get("protection_rules", []) if r.get("type") == "required_reviewers"]
    if environment.get("name") != ENVIRONMENT or len(rules) != 1:
        raise Refused("Owner-required-reviewer environment is missing or unsupported by this GitHub plan")
    reviewers = rules[0].get("reviewers", [])
    if len(reviewers) != 1 or reviewers[0].get("type") != "User" or reviewers[0].get("reviewer", {}).get("login", "").lower() != OWNER:
        raise Refused("Only the owner may approve production")
    if environment.get("can_admins_bypass") is not False:
        raise Refused("Environment administrator bypass must be disabled")


def preflight(operation, value, context, get):
    validate_input(operation, value)
    if context.get("GITHUB_REPOSITORY") != REPOSITORY or context.get("GITHUB_REF") != "refs/heads/main" or context.get("GITHUB_EVENT_NAME") != "workflow_dispatch":
        raise Refused("Production workflows run manually from this repository's main only")
    require_environment(get(f"/repos/{REPOSITORY}/environments/{ENVIRONMENT}"))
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
    except (urllib.error.URLError, ValueError):
        raise Refused("Cannot verify GitHub environment/CI/artifact policy; no release") from None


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
