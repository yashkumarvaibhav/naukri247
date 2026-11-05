import copy
import unittest
from release_policy import ENVIRONMENT, OWNER, Refused, preflight

SHA = "a" * 40
VERSION = "71644a0a-8c91-4663-ac65-3d1c795976fd"
CONTEXT = {"GITHUB_REPOSITORY": "yashkumarvaibhav/naukri247", "GITHUB_REF": "refs/heads/main", "GITHUB_EVENT_NAME": "workflow_dispatch"}
ENV = {"name": ENVIRONMENT, "can_admins_bypass": False, "protection_rules": [{"type": "required_reviewers", "reviewers": [{"type": "User", "reviewer": {"login": OWNER}}]}]}


class ReleasePolicyTest(unittest.TestCase):
    def fixture(self, mutate=None):
        responses = {"environment": copy.deepcopy(ENV), "runs": {name: {"workflow_runs": [{"id": i, "run_number": 3, "head_sha": SHA, "event": "push", "status": "completed", "conclusion": "success"}]} for i, name in enumerate(("api", "web", "crawler"), 1)}, "artifacts": {"artifacts": [{"id": 42, "name": "naukri247-worker-release-" + SHA, "expired": False}]}}
        if mutate:
            mutate(responses)

        def get(path):
            if "/environments/" in path:
                return responses["environment"]
            if "/artifacts?" in path:
                self.assertIn("/runs/2/", path)
                return responses["artifacts"]
            for name in ("api", "web", "crawler"):
                if f"/{name}.yml/runs?" in path:
                    self.assertIn("head_sha=" + SHA, path)
                    return responses["runs"][name]
            self.fail("Unexpected network request: " + path)
        return get

    def test_exact_green_candidate_pins_artifact_id(self):
        self.assertEqual(preflight("release", SHA, CONTEXT, self.fixture()), {"sha": SHA, "run_id": "2", "artifact_id": "42"})

    def test_rollbacks_require_environment_but_no_ci_or_artifact(self):
        self.assertEqual(preflight("rollback", VERSION, CONTEXT, lambda path: copy.deepcopy(ENV)), {"version_id": VERSION})

    def test_invalid_inputs_and_untrusted_workflow_context_do_not_request_anything(self):
        def forbidden(_):
            self.fail("No network before input validation")
        for value in ("main", "abc", SHA + "\n", SHA + ";echo injected"):
            with self.subTest(value=value), self.assertRaises(Refused):
                preflight("release", value, CONTEXT, forbidden)
        for key, value in (("GITHUB_REF", "refs/heads/other"), ("GITHUB_EVENT_NAME", "push"), ("GITHUB_REPOSITORY", "other/repo")):
            with self.subTest(key=key), self.assertRaises(Refused):
                preflight("release", SHA, {**CONTEXT, key: value}, forbidden)
        with self.assertRaises(Refused):
            preflight("rollback", "not-a-version", CONTEXT, forbidden)

    def test_missing_approval_other_reviewer_and_admin_bypass_refuse(self):
        mutations = [lambda x: x["environment"].update(protection_rules=[]), lambda x: x["environment"].update(can_admins_bypass=True), lambda x: x["environment"]["protection_rules"][0]["reviewers"][0]["reviewer"].update(login="someone-else"), lambda x: x["environment"]["protection_rules"][0]["reviewers"].append({"type": "User", "reviewer": {"login": "other"}})]
        for mutation in mutations:
            with self.subTest(mutation=mutation), self.assertRaises(Refused):
                preflight("release", SHA, CONTEXT, self.fixture(mutation))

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


if __name__ == "__main__":
    unittest.main()
