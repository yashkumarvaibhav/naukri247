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
            self.assertTrue(all(value == "read" for value in workflow["permissions"].values()))
            preflight = workflow["jobs"]["preflight"]
            self.assertNotIn("environment", preflight)
            self.assertNotIn("secrets.", str(preflight))
            self.assertIn("ops/release_policy.py", str(preflight))
            job = workflow["jobs"][operation]
            self.assertEqual(job["needs"], "preflight")
            self.assertEqual(job["environment"], "naukri247-production")
            self.assertIn("ops/release_policy.py", str(job))
            self.assertNotIn("inputs.", "\n".join(step.get("run", "") for step in preflight["steps"] + job["steps"]))
            for step in job["steps"]:
                if step.get("uses", "").startswith("actions/checkout@"):
                    self.assertEqual(step["with"]["persist-credentials"], "false")
            secrets = {value for step in job["steps"] for value in step.get("env", {}).values() if "secrets." in value}
            names = {"CLOUDFLARE_API_TOKEN"} if operation == "rollback" else {"CLOUDFLARE_API_TOKEN", "PUBLIC_ORIGIN", "API_ORIGIN", "GATEWAY_KEY"}
            self.assertEqual(secrets, {"${{ secrets.NAUKRI247_RELEASE_" + key + " }}" for key in names})
            self.assertNotIn("upload-artifact", str(job))
            self.assertIn("--ignore-scripts", str(job))
        steps = workflows["release-worker"]["jobs"]["release"]["steps"]
        download = next(step for step in steps if step.get("uses", "").startswith("actions/download-artifact@"))
        self.assertEqual(download["with"]["artifact-ids"], "${{ needs.preflight.outputs.artifact_id }}")
        self.assertEqual(download["with"]["run-id"], "${{ needs.preflight.outputs.run_id }}")
        self.assertNotIn("npm run build", str(steps))
        self.assertNotIn("cf deploy", str(steps))  # Only the tested guarded entry point invokes it.


if __name__ == "__main__":
    unittest.main()
