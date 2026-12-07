import json
import os
import stat
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ops"))

import crawl_operations

EXAMPLE = ROOT / "ops" / "tests" / "fixtures" / "crawl-operations" / "example"
CRAWLER_FIXTURES = ROOT / "crawler" / "internal" / "crawl" / "testdata" / "last-checked" / "reports"
TOOL = ROOT / "ops" / "crawl_operations.py"


def write(directory, name, body):
    path = Path(directory) / name
    path.write_text(body, encoding="utf-8")
    return path


class CrawlOperationsTest(unittest.TestCase):
    def summary(self, directory, limit=48, zone="Asia/Kolkata"):
        return crawl_operations.summarise(directory, limit, zone)

    def test_example_preserves_zeros_and_absent_fields(self):
        got = self.summary(EXAMPLE, limit=10)
        self.assertEqual(got["schema_version"], 1)
        self.assertEqual(got["generator"], "naukri247-crawl-operations")
        self.assertEqual(got["timezone"], "Asia/Kolkata")
        self.assertEqual([run["file"] for run in got["runs"]], [
            "report-20261203-1330.json",
            "report-20261202-0530.json",
            "report-20261201-2130.json",
        ])
        newest = got["runs"][0]
        self.assertEqual(newest["started_at"], "2026-12-03T08:00:00Z")
        self.assertEqual(newest["started_at_local"], "2026-12-03T13:30:00+05:30")
        self.assertEqual(newest["time_source"], "filename")
        self.assertEqual(newest["duration"], {"milliseconds": 0, "nanoseconds": 0, "state": "recorded"})
        self.assertEqual(newest["jobs"]["added"], {"state": "recorded", "value": 0})
        self.assertEqual(newest["jobs"]["expired"], {"state": "recorded", "value": 0})
        self.assertEqual(newest["failure_categories"]["state"], "unavailable")
        self.assertNotIn("categories", newest["failure_categories"])

        middle = got["runs"][1]
        self.assertEqual(middle["started_at"], "2026-12-02T00:00:00Z")
        self.assertEqual(middle["duration"]["milliseconds"], 1500)
        self.assertEqual(middle["duration"]["nanoseconds"], 1500000000)
        self.assertEqual(middle["boards"]["not_modified"], {"state": "recorded", "value": 1})
        self.assertEqual(middle["boards"]["truncated"], {"state": "recorded", "value": 0})
        self.assertEqual(middle["jobs"]["updated"], {"state": "recorded", "value": 0})
        self.assertEqual(middle["failure_categories"]["categories"], [{"count": 1, "reason": "http_429"}])
        self.assertTrue(middle["failure_categories"]["matches_boards_failed"])

        oldest = got["runs"][2]
        self.assertEqual(oldest["boards"]["failed"], {"state": "recorded", "value": 0})
        self.assertEqual(oldest["failure_categories"], {"state": "unavailable"})
        self.assertNotIn("Challenged", oldest)
        self.assertEqual(oldest["boards"]["challenged"], {"state": "unavailable"})

        self.assertEqual(got["totals"]["jobs"]["added"], {
            "malformed_runs": 0, "recorded_runs": 3, "state": "complete", "sum": 4, "unavailable_runs": 0,
        })
        self.assertEqual(got["totals"]["jobs"]["updated"]["sum"], 2)
        self.assertEqual(got["totals"]["jobs"]["expired"]["sum"], 1)
        self.assertEqual(got["totals"]["boards"]["ok"]["sum"], 6)
        self.assertEqual(got["totals"]["boards"]["failed"]["sum"], 2)
        self.assertEqual(got["totals"]["duration_ms"], {
            "malformed_runs": 0, "recorded_runs": 2, "state": "partial", "sum": 1500, "unavailable_runs": 1,
        })
        self.assertEqual(got["failure_categories"]["state"], "partial")
        self.assertEqual(got["failure_categories"]["categories"], [{"count": 1, "reason": "http_429"}])
        self.assertEqual(got["failure_categories"]["recorded_runs"], 1)
        self.assertEqual(got["failure_categories"]["unavailable_runs"], 2)
        self.assertEqual(got["selection"]["omitted_stamps"], 0)
        self.assertEqual(got["malformed"], [])
        self.assertEqual(got["duplicates"], [])

    def test_partial_report_does_not_turn_null_into_zero(self):
        with tempfile.TemporaryDirectory() as tmp:
            write(tmp, "report-20261205-2130.json", json.dumps({
                "BoardsOK": 0,
                "BoardsNotModified": 0,
                "BoardsFailed": 2,
                "BoardsTruncated": "1",
                "New": 0,
                "Updated": 3,
                "Expired": None,
                "Duration": 0,
                "Failures": [
                    {"Platform": "lever", "Board": "acme", "Reason": "http_429"},
                    {"Reason": "timeout"},
                    {"Reason": ""},
                    "nope",
                ],
            }))
            got = self.summary(tmp)
        run = got["runs"][0]
        self.assertEqual(run["boards"]["ok"], {"state": "recorded", "value": 0})
        self.assertEqual(run["boards"]["truncated"], {"state": "malformed"})
        self.assertEqual(run["jobs"]["added"], {"state": "recorded", "value": 0})
        self.assertEqual(run["jobs"]["updated"], {"state": "recorded", "value": 3})
        self.assertEqual(run["jobs"]["expired"], {"state": "unavailable"})
        self.assertEqual(run["duration"]["nanoseconds"], 0)
        categories = run["failure_categories"]
        self.assertEqual(categories["state"], "partial")
        self.assertEqual(categories["categories"], [
            {"count": 1, "reason": "http_429"},
            {"count": 1, "reason": "timeout"},
        ])
        self.assertEqual(categories["malformed_rows"], 2)
        self.assertFalse(categories["matches_boards_failed"])
        self.assertEqual(got["totals"]["jobs"]["added"]["sum"], 0)
        self.assertEqual(got["totals"]["jobs"]["added"]["state"], "complete")
        self.assertIsNone(got["totals"]["jobs"]["expired"]["sum"])
        self.assertEqual(got["totals"]["jobs"]["expired"]["state"], "unavailable")
        self.assertEqual(got["totals"]["boards"]["truncated"]["state"], "malformed")
        self.assertIsNone(got["totals"]["boards"]["truncated"]["sum"])

    def test_malformed_files_are_listed_and_omitted_from_totals(self):
        with tempfile.TemporaryDirectory() as tmp:
            write(tmp, "report-20261207-0530.json", "{")
            write(tmp, "report-20261207-1330.json", "[]")
            write(tmp, "report-20261207-2130.json", json.dumps({
                "BoardsOK": 1, "BoardsNotModified": 0, "BoardsFailed": 0, "New": 2, "Updated": 0, "Expired": 0,
                "Duration": 1000000, "Failures": [],
            }))
            write(tmp, "report-20260231-0530.json", "{}")
            write(tmp, "notes.txt", "ignore")
            nested = Path(tmp) / "nested"
            nested.mkdir()
            write(nested, "report-20261208-0530.json", "{}")
            link = Path(tmp) / "report-20261209-0530.json"
            link.symlink_to(Path(tmp) / "report-20261207-2130.json")
            got = self.summary(tmp)
        self.assertEqual([item["file"] for item in got["runs"]], ["report-20261207-2130.json"])
        self.assertEqual(got["totals"]["jobs"]["added"], {
            "malformed_runs": 0, "recorded_runs": 1, "state": "complete", "sum": 2, "unavailable_runs": 0,
        })
        self.assertEqual(got["malformed"], [
            {"file": "report-20260231-0530.json", "reason": "invalid_stamp"},
            {"file": "report-20261207-0530.json", "reason": "invalid_json", "stamp": "20261207-0530"},
            {"file": "report-20261207-1330.json", "reason": "not_object", "stamp": "20261207-1330"},
        ])
        self.assertEqual(got["selection"]["skipped_symlinks"], 1)
        self.assertGreaterEqual(got["selection"]["ignored_entries"], 2)
        self.assertEqual(got["failure_categories"]["state"], "complete")
        self.assertEqual(got["failure_categories"]["categories"], [])

    def test_duplicate_copy_is_not_added_twice(self):
        body = json.dumps({
            "BoardsOK": 1, "BoardsNotModified": 0, "BoardsFailed": 0,
            "New": 5, "Updated": 0, "Expired": 0, "Duration": 2000000, "Failures": [],
        })
        with tempfile.TemporaryDirectory() as tmp:
            write(tmp, "report-20261204-0530.json", body)
            write(tmp, "report-20261204-0530 (1).json", json.dumps({
                "BoardsOK": 9, "BoardsNotModified": 0, "BoardsFailed": 0,
                "New": 100, "Updated": 0, "Expired": 0, "Failures": [],
            }))
            write(tmp, "report-20261204-1330 (2).json", body)
            write(tmp, "report-20261204-1330 (1).json", body)
            first = self.summary(tmp)
            second = self.summary(tmp)
        self.assertEqual(crawl_operations.dumps(first), crawl_operations.dumps(second))
        self.assertEqual([run["file"] for run in first["runs"]], [
            "report-20261204-1330 (1).json",
            "report-20261204-0530.json",
        ])
        self.assertEqual(first["totals"]["jobs"]["added"]["sum"], 10)
        self.assertEqual(first["totals"]["boards"]["ok"]["sum"], 2)
        self.assertEqual(first["duplicates"], [
            {"file": "report-20261204-0530 (1).json", "kept": "report-20261204-0530.json", "stamp": "20261204-0530"},
            {"file": "report-20261204-1330 (2).json", "kept": "report-20261204-1330 (1).json", "stamp": "20261204-1330"},
        ])

    def test_older_crawler_fixtures_keep_missing_job_and_failure_detail(self):
        got = self.summary(CRAWLER_FIXTURES, limit=10)
        self.assertEqual([run["file"] for run in got["runs"]], [
            "report-20261203-1330.json",
            "report-20261202-0530.json",
            "report-20261201-2130.json",
            "report-20261201-1330.json",
        ])
        by_file = {run["file"]: run for run in got["runs"]}
        incomplete = by_file["report-20261203-1330.json"]
        self.assertEqual(incomplete["started_at"], "2026-12-03T08:00:00Z")
        self.assertEqual(incomplete["boards"]["ok"], {"state": "recorded", "value": 1})
        self.assertEqual(incomplete["boards"]["failed"], {"state": "recorded", "value": 1})
        self.assertEqual(incomplete["jobs"]["added"]["state"], "unavailable")
        self.assertEqual(incomplete["jobs"]["updated"]["state"], "unavailable")
        self.assertEqual(incomplete["jobs"]["expired"]["state"], "unavailable")
        self.assertEqual(incomplete["duration"]["state"], "unavailable")
        self.assertEqual(incomplete["failure_categories"]["state"], "unavailable")

        legacy = by_file["report-20261201-1330.json"]
        self.assertEqual(legacy["started_at"], "2026-12-01T08:00:00Z")
        self.assertEqual(legacy["failure_categories"]["state"], "unavailable")
        self.assertEqual(legacy["boards"]["not_modified"], {"state": "recorded", "value": 0})

        with_reason = by_file["report-20261202-0530.json"]
        self.assertEqual(with_reason["failure_categories"]["categories"], [{"count": 1, "reason": "challenged"}])
        self.assertEqual(with_reason["boards"]["truncated"], {"state": "recorded", "value": 1})
        self.assertEqual(got["totals"]["jobs"]["added"]["state"], "unavailable")
        self.assertIsNone(got["totals"]["jobs"]["added"]["sum"])
        self.assertEqual(got["totals"]["jobs"]["added"]["recorded_runs"], 0)
        self.assertEqual(got["failure_categories"]["categories"], [
            {"count": 1, "reason": "challenged"},
            {"count": 1, "reason": "robots_429"},
        ])
        self.assertEqual(got["failure_categories"]["recorded_runs"], 2)
        self.assertEqual(got["failure_categories"]["unavailable_runs"], 2)

    def test_null_failures_with_zero_boards_failed_is_an_empty_category_list(self):
        with tempfile.TemporaryDirectory() as tmp:
            write(tmp, "report-20261206-0530.json", json.dumps({
                "BoardsOK": 1, "BoardsNotModified": 0, "BoardsFailed": 0, "Failures": None,
                "New": 0, "Updated": 0, "Expired": 0,
            }))
            got = self.summary(tmp)
        categories = got["runs"][0]["failure_categories"]
        self.assertEqual(categories["state"], "recorded")
        self.assertEqual(categories["categories"], [])
        self.assertEqual(categories["listed"], 0)
        self.assertTrue(categories["matches_boards_failed"])
        self.assertEqual(got["failure_categories"]["state"], "complete")
        self.assertEqual(got["failure_categories"]["categories"], [])

    def test_limit_keeps_the_newest_stamps_only(self):
        with tempfile.TemporaryDirectory() as tmp:
            for stamp, added in (("20261201-0530", 1), ("20261202-0530", 10), ("20261203-0530", 100)):
                write(tmp, "report-%s.json" % stamp, json.dumps({
                    "BoardsOK": 1, "BoardsNotModified": 0, "BoardsFailed": 0,
                    "New": added, "Updated": 0, "Expired": 0, "Failures": [],
                }))
            got = self.summary(tmp, limit=2)
        self.assertEqual([run["stamp"] for run in got["runs"]], ["20261203-0530", "20261202-0530"])
        self.assertEqual(got["totals"]["jobs"]["added"]["sum"], 110)
        self.assertEqual(got["selection"]["matched_stamps"], 3)
        self.assertEqual(got["selection"]["omitted_stamps"], 1)
        self.assertEqual(got["selection"]["selected_stamps"], 2)

    def test_duration_and_counts_reject_bools_floats_and_negatives(self):
        with tempfile.TemporaryDirectory() as tmp:
            write(tmp, "report-20261208-0530.json", json.dumps({
                "BoardsOK": True, "New": 1.5, "Updated": -1, "Expired": 0, "Duration": "1s", "Failures": {},
            }))
            got = self.summary(tmp)
        run = got["runs"][0]
        self.assertEqual(run["boards"]["ok"]["state"], "malformed")
        self.assertEqual(run["jobs"]["added"]["state"], "malformed")
        self.assertEqual(run["jobs"]["updated"]["state"], "malformed")
        self.assertEqual(run["jobs"]["expired"], {"state": "recorded", "value": 0})
        self.assertEqual(run["duration"]["state"], "malformed")
        self.assertEqual(run["failure_categories"]["state"], "malformed")
        self.assertEqual(got["totals"]["jobs"]["expired"]["sum"], 0)
        self.assertEqual(got["totals"]["duration_ms"]["state"], "malformed")
        self.assertIsNone(got["totals"]["duration_ms"]["sum"])

    def test_unreadable_and_oversized_reports(self):
        with tempfile.TemporaryDirectory() as tmp:
            big = write(tmp, "report-20261210-0530.json", "12345")
            hidden = write(tmp, "report-20261210-1330.json", "{}")
            original = crawl_operations.MAX_REPORT_BYTES
            crawl_operations.MAX_REPORT_BYTES = 4
            hidden.chmod(0)
            try:
                got = self.summary(tmp)
            finally:
                crawl_operations.MAX_REPORT_BYTES = original
                hidden.chmod(stat.S_IRUSR | stat.S_IWUSR)
        reasons = {item["file"]: item["reason"] for item in got["malformed"]}
        self.assertEqual(reasons[big.name], "too_large")
        self.assertEqual(reasons[hidden.name], "unreadable")
        self.assertEqual(got["runs"], [])
        self.assertEqual(got["totals"]["boards"]["ok"]["state"], "unavailable")

    def test_reruns_and_cli_are_deterministic(self):
        with tempfile.TemporaryDirectory() as tmp:
            write(tmp, "report-20261202-2130.json", "{\"BoardsOK\": 0, \"New\": 0, \"Failures\": []}")
            write(tmp, "report-20261202-0530.json", "{\"BoardsFailed\": 0, \"Expired\": 0}")
            env = os.environ.copy()
            env["TZ"] = "Pacific/Kiritimati"
            command = [sys.executable, str(TOOL), "--reports", tmp, "--limit", "5", "--timezone", "Asia/Kolkata"]
            first = subprocess.run(command, check=False, capture_output=True, env=env)
            second = subprocess.run(command, check=False, capture_output=True, env=dict(env, TZ="UTC"))
        self.assertEqual(first.returncode, 0)
        self.assertEqual(first.stderr, b"")
        self.assertEqual(first.stdout, second.stdout)
        payload = json.loads(first.stdout.decode("utf-8"))
        self.assertEqual(payload["runs"][0]["started_at"], "2026-12-02T16:00:00Z")
        self.assertEqual(payload["runs"][1]["started_at"], "2026-12-02T00:00:00Z")
        self.assertEqual(payload["runs"][0]["jobs"]["added"], {"state": "recorded", "value": 0})
        self.assertEqual(payload["runs"][1]["jobs"]["expired"], {"state": "recorded", "value": 0})
        self.assertEqual(payload["runs"][1]["jobs"]["added"]["state"], "unavailable")

    def test_cli_rejects_a_missing_directory_and_a_bad_limit(self):
        missing = subprocess.run([sys.executable, str(TOOL), "--reports", "/tmp/naukri247-crawl-ops-missing"], check=False, capture_output=True)
        self.assertEqual(missing.returncode, 1)
        self.assertEqual(missing.stdout, b"")
        bad = subprocess.run([sys.executable, str(TOOL), "--reports", str(EXAMPLE), "--limit", "0"], check=False, capture_output=True)
        self.assertEqual(bad.returncode, 2)
        self.assertEqual(bad.stdout, b"")
        zone = subprocess.run(
            [sys.executable, str(TOOL), "--reports", str(EXAMPLE), "--timezone", "Not/AZone"],
            check=False, capture_output=True,
        )
        self.assertEqual(zone.returncode, 2)


if __name__ == "__main__":
    unittest.main()
