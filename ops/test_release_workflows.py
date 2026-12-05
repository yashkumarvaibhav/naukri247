"""Validate manual workflow contracts without dispatching or using credentials."""
from pathlib import Path
import unittest
import yaml

ROOT = Path(__file__).resolve().parents[1]


class ReleaseWorkflowTest(unittest.TestCase):
    def test_manual_approval_secret_and_artifact_contracts(self):
        workflows = {}
        for name, operation, target in (("release-worker", "release", "sha"), ("rollback-worker", "rollback", "version_id")):
            workflow = yaml.load((ROOT / ".github/workflows" / (name + ".yml")).read_text(), Loader=yaml.BaseLoader)
            workflows[name] = workflow
            self.assertEqual(set(workflow["on"]), {"workflow_dispatch"})
            self.assertEqual(set(workflow["on"]["workflow_dispatch"]["inputs"]), {target})
            self.assertEqual(workflow["concurrency"], {"group": "naukri247-production", "cancel-in-progress": "false"})
            self.assertEqual(workflow["permissions"], {"contents": "read", "actions": "read"})
            self.assertEqual(set(workflow["jobs"]), {"preflight", operation})
            preflight = workflow["jobs"]["preflight"]
            for job_name, job_definition in workflow["jobs"].items():
                with self.subTest(workflow=name, job=job_name):
                    self.assertNotIn("environment", job_definition)  # Repository secrets; no plan-restricted environment.
                    self.assertNotIn("permissions", job_definition)
                    self.assertNotIn("if", job_definition)  # Refusals must fail loudly, never skip.
            self.assertNotIn("secrets.", str(preflight))
            self.assertIn("ops/release_policy.py", str(preflight))
            job = workflow["jobs"][operation]
            self.assertEqual(job["needs"], "preflight")
            # The owner-only gate is re-run in the secret-bearing job before the only step that maps secrets.
            policy_steps = [i for i, step in enumerate(job["steps"]) if "ops/release_policy.py" in step.get("run", "")]
            secret_steps = [i for i, step in enumerate(job["steps"]) if "secrets." in str(step)]
            self.assertEqual(len(policy_steps), 1)
            self.assertEqual(len(secret_steps), 1)
            self.assertLess(policy_steps[0], secret_steps[0])
            self.assertEqual(secret_steps[0], len(job["steps"]) - 1)
            self.assertIn("approved-release.ts", job["steps"][-1]["run"])
            self.assertNotIn("inputs.", "\n".join(step.get("run", "") for step in preflight["steps"] + job["steps"]))
            for step in job["steps"]:
                if step.get("uses", "").startswith("actions/checkout@"):
                    self.assertEqual(step["with"]["persist-credentials"], "false")
            secrets = {value for step in job["steps"] for value in step.get("env", {}).values() if "secrets." in value}
            names = {"CLOUDFLARE_API_TOKEN"} if operation == "rollback" else {"CLOUDFLARE_API_TOKEN", "PUBLIC_ORIGIN", "API_ORIGIN", "GATEWAY_KEY", "WBA_PRIVATE_KEY"}
            self.assertEqual(secrets, {"${{ secrets.NAUKRI247_RELEASE_" + key + " }}" for key in names})
            self.assertNotIn("upload-artifact", str(job))
            self.assertIn("--ignore-scripts", str(job))
        steps = workflows["release-worker"]["jobs"]["release"]["steps"]
        download = next(step for step in steps if step.get("uses", "").startswith("actions/download-artifact@"))
        self.assertEqual(download["with"]["artifact-ids"], "${{ needs.preflight.outputs.artifact_id }}")
        self.assertEqual(download["with"]["run-id"], "${{ needs.preflight.outputs.run_id }}")
        self.assertNotIn("npm run build", str(steps))
        self.assertNotIn("cf deploy", str(steps))  # Only the tested guarded entry point invokes it.

    def test_release_secrets_are_used_only_by_the_manual_workflows(self):
        for path in sorted((ROOT / ".github/workflows").glob("*.yml")):
            text = path.read_text()
            with self.subTest(workflow=path.name):
                self.assertNotIn("environment:", text)
                if path.stem not in ("release-worker", "rollback-worker"):
                    self.assertNotIn("NAUKRI247_RELEASE_CLOUDFLARE", text)
                    self.assertNotIn("secrets.NAUKRI247_RELEASE_", text)


if __name__ == "__main__":
    unittest.main()
