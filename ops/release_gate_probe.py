"""CI-only read-only probe: can a GITHUB_TOKEN limited to `contents: read` (Metadata read is always granted) read
the collaborators API that the release gate depends on? Fails only when the API is unreadable or malformed, so a
broken gate shows up in ordinary CI instead of during a release. Prints the gate verdict without secrets."""
import sys
from release_policy import PAGE_SIZE, REPOSITORY, Refused, github_get, require_owner_only_writer


def main():
    try:
        collaborators = github_get(f"/repos/{REPOSITORY}/collaborators?affiliation=all&per_page={PAGE_SIZE}")
    except Refused as error:
        print("Release gate probe failed: " + str(error), file=sys.stderr)
        return 1
    if not isinstance(collaborators, list):
        print("Release gate probe failed: collaborators API did not return a list", file=sys.stderr)
        return 1
    print(f"Collaborators API readable with the minimal workflow token: {len(collaborators)} entr{'y' if len(collaborators) == 1 else 'ies'}")
    try:
        require_owner_only_writer(collaborators)
        print("Owner-only writer check: would pass")
    except Refused as error:
        print("Owner-only writer check: would refuse a release (" + str(error) + ")")
    return 0


if __name__ == "__main__":
    sys.exit(main())
