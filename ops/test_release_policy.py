import copy
import unittest
from release_policy import OWNER, Refused, preflight

SHA = "a" * 40
VERSION = "71644a0a-8c91-4663-ac65-3d1c795976fd"
CONTEXT = {"GITHUB_REPOSITORY": "yashkumarvaibhav/naukri247", "GITHUB_REF": "refs/heads/main", "GITHUB_EVENT_NAME": "workflow_dispatch", "GITHUB_ACTOR": OWNER, "GITHUB_TRIGGERING_ACTOR": OWNER}
OWNER_ENTRY = {"login": OWNER, "type": "User", "role_name": "admin", "permissions": {"pull": True, "triage": True, "push": True, "maintain": True, "admin": True}}
READER = {"login": "reader", "type": "User", "role_name": "read", "permissions": {"pull": True, "triage": False, "push": False, "maintain": False, "admin": False}}


def writer(login, role, **flags):
    permissions = {"pull": True, "triage": True, "push": False, "maintain": False, "admin": False}
    permissions.update(flags)
    return {"login": login, "type": "User", "role_name": role, "permissions": permissions}


class ReleasePolicyTest(unittest.TestCase):
    def fixture(self, mutate=None):
        responses = {"collaborators": [copy.deepcopy(OWNER_ENTRY)], "runs": {name: {"workflow_runs": [{"id": i, "run_number": 3, "head_sha": SHA, "event": "push", "status": "completed", "conclusion": "success"}]} for i, name in enumerate(("api", "web", "crawler"), 1)}, "artifacts": {"artifacts": [{"id": 42, "name": "naukri247-worker-release-" + SHA, "expired": False}]}}
        if mutate:
            mutate(responses)

        def get(path):
            if path.startswith("/repos/yashkumarvaibhav/naukri247/collaborators?"):
                self.assertIn("affiliation=all", path)
                if isinstance(responses["collaborators"], Exception):
                    raise responses["collaborators"]
                return responses["collaborators"]
            if "/artifacts?" in path:
                self.assertIn("/runs/2/", path)
                return responses["artifacts"]
            for name in ("api", "web", "crawler"):
                if f"/{name}.yml/runs?" in path:
                    self.assertIn("head_sha=" + SHA, path)
                    return responses["runs"][name]
            self.fail("Unexpected network request: " + path)
        return get

    # Happy paths
    def test_owner_manual_main_run_with_exact_green_candidate_pins_artifact_id(self):
        self.assertEqual(preflight("release", SHA, CONTEXT, self.fixture()), {"sha": SHA, "run_id": "2", "artifact_id": "42"})

    def test_read_only_collaborators_do_not_block(self):
        self.assertEqual(preflight("release", SHA, CONTEXT, self.fixture(lambda x: x["collaborators"].append(copy.deepcopy(READER)))), {"sha": SHA, "run_id": "2", "artifact_id": "42"})

    def test_rollback_requires_owner_gate_but_no_ci_or_artifact(self):
        self.assertEqual(preflight("rollback", VERSION, CONTEXT, lambda path: [copy.deepcopy(OWNER_ENTRY)]), {"version_id": VERSION})

    # Context refusals, all before any network request
    def assert_context_refused(self, key, value, message):
        def forbidden(_):
            self.fail("No network before the run context is verified")
        for operation, target in (("release", SHA), ("rollback", VERSION)):
            with self.subTest(operation=operation, key=key, value=value), self.assertRaisesRegex(Refused, message):
                preflight(operation, target, {**CONTEXT, key: value}, forbidden)

    def test_wrong_actor_refuses(self):
        for value in ("someone-else", "", None, "YashKumarVaibhav", "github-actions[bot]"):
            self.assert_context_refused("GITHUB_ACTOR", value, "Only the owner may start")

    def test_wrong_triggering_actor_refuses(self):
        for value in ("someone-else", "", None, "dependabot[bot]"):
            self.assert_context_refused("GITHUB_TRIGGERING_ACTOR", value, "start or re-run")

    def test_non_main_ref_refuses(self):
        for value in ("refs/heads/task/04r-release-readiness", "refs/tags/main", "refs/heads/main2", "main", "", None):
            self.assert_context_refused("GITHUB_REF", value, "refs/heads/main")

    def test_non_dispatch_event_refuses(self):
        for value in ("push", "pull_request", "workflow_run", "schedule", "repository_dispatch", "", None):
            self.assert_context_refused("GITHUB_EVENT_NAME", value, "workflow_dispatch")

    def test_other_repository_refuses(self):
        for value in ("other/naukri247", "yashkumarvaibhav/naukri247-fork", "", None):
            self.assert_context_refused("GITHUB_REPOSITORY", value, "run only in")

    def test_invalid_inputs_do_not_request_anything(self):
        def forbidden(_):
            self.fail("No network before input validation")
        for value in ("main", "abc", SHA + "\n", SHA + ";echo injected", None):
            with self.subTest(value=value), self.assertRaises(Refused):
                preflight("release", value, CONTEXT, forbidden)
        for operation, value in (("rollback", "not-a-version"), ("rollback", SHA), ("deploy", SHA)):
            with self.subTest(operation=operation), self.assertRaises(Refused):
                preflight(operation, value, CONTEXT, forbidden)

    # Collaborator refusals
    def assert_collaborators_refused(self, mutation, message="only account"):
        for operation, target in (("release", SHA), ("rollback", VERSION)):
            with self.subTest(operation=operation), self.assertRaisesRegex(Refused, message):
                preflight(operation, target, CONTEXT, self.fixture(mutation))

    def test_extra_writer_refuses(self):
        for extra in (writer("other", "write", push=True), writer("other", "maintain", push=True, maintain=True), writer("other", "admin", push=True, maintain=True, admin=True), writer("other", "read", push=True), writer("other", "custom-deployer"), writer("other", "write")):
            self.assert_collaborators_refused(lambda x, extra=extra: x["collaborators"].append(copy.deepcopy(extra)))

    def test_owner_missing_or_without_write_refuses(self):
        self.assert_collaborators_refused(lambda x: x.update(collaborators=[copy.deepcopy(READER)]))
        self.assert_collaborators_refused(lambda x: x.update(collaborators=[writer("other", "admin", push=True, admin=True)]))
        self.assert_collaborators_refused(lambda x: x.update(collaborators=[]), "no list")

    def test_malformed_or_unbounded_collaborator_responses_refuse(self):
        bad = [
            {"message": "Resource not accessible by integration"},
            None,
            [copy.deepcopy(OWNER_ENTRY), "not-an-entry"],
            [copy.deepcopy(OWNER_ENTRY), {"role_name": "write", "permissions": {"push": True, "admin": False}}],
            [copy.deepcopy(OWNER_ENTRY), {"login": "x", "role_name": "read"}],
            [copy.deepcopy(OWNER_ENTRY), {"login": "x", "permissions": {"push": False, "admin": False}}],
            [copy.deepcopy(OWNER_ENTRY), {"login": "x", "role_name": "read", "permissions": {"pull": True}}],
            [copy.deepcopy(OWNER_ENTRY), {"login": "x", "role_name": "read", "permissions": {"push": "yes", "admin": False}}],
            [copy.deepcopy(OWNER_ENTRY)] + [copy.deepcopy(READER) for _ in range(99)],
        ]
        for response in bad:
            with self.subTest(response=str(response)[:60]):
                self.assert_collaborators_refused(lambda x, response=response: x.update(collaborators=response), ".")

    def test_api_failure_refuses(self):
        self.assert_collaborators_refused(lambda x: x.update(collaborators=Refused("Cannot verify GitHub collaborator/CI/artifact policy; no release")), "Cannot verify")

    # Exact-SHA CI and sealed artifact refusals (unchanged from 04r-a)
    def test_each_ci_failure_missing_run_wrong_sha_or_newer_failure_refuses(self):
        for name in ("api", "web", "crawler"):
            for field, value in (("conclusion", "failure"), ("status", "in_progress"), ("head_sha", "b" * 40), ("event", "pull_request")):
                with self.subTest(name=name, field=field), self.assertRaises(Refused):
                    preflight("release", SHA, CONTEXT, self.fixture(lambda x: x["runs"][name]["workflow_runs"][0].update({field: value})))
        with self.assertRaises(Refused):
            preflight("release", SHA, CONTEXT, self.fixture(lambda x: x["runs"]["web"]["workflow_runs"].append({"id": 4, "run_number": 4, "head_sha": SHA, "event": "push", "status": "completed", "conclusion": "failure"})))

    def test_missing_expired_misnamed_or_ambiguous_artifacts_refuse(self):
        mutations = [lambda x: x.update(artifacts={"artifacts": []}), lambda x: x["artifacts"]["artifacts"][0].update(expired=True), lambda x: x["artifacts"]["artifacts"][0].update(name="other"), lambda x: x["artifacts"]["artifacts"].append(copy.deepcopy(x["artifacts"]["artifacts"][0]))]
        for mutation in mutations:
            with self.subTest(mutation=mutation), self.assertRaises(Refused):
                preflight("release", SHA, CONTEXT, self.fixture(mutation))


class GithubGetTest(unittest.TestCase):
    def test_missing_token_and_transport_errors_refuse(self):
        import os
        import urllib.error
        from unittest import mock
        import release_policy
        with mock.patch.dict(os.environ, {"GH_TOKEN": ""}), self.assertRaisesRegex(Refused, "token missing"):
            release_policy.github_get("/repos/x/y/collaborators")
        for error in (urllib.error.HTTPError("u", 403, "Forbidden", None, None), urllib.error.URLError("down"), TimeoutError("slow"), ValueError("bad json")):
            with self.subTest(error=type(error).__name__), mock.patch.dict(os.environ, {"GH_TOKEN": "synthetic"}), mock.patch("urllib.request.urlopen", side_effect=error), self.assertRaisesRegex(Refused, "Cannot verify"):
                release_policy.github_get("/repos/x/y/collaborators")


if __name__ == "__main__":
    unittest.main()
