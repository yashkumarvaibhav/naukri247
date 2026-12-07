# Admin crawl operations summary

## Progress

- 2026-12-07. Read-only report generator on `task/admin-crawl-operations` from `9181a83`.
- Schema version 1 is printed by `ops/crawl_operations.py`. No scheduler, server, publish step, or dashboard route.
- `ops crawl operations` passed on `e2ddeef8b7b28140f3ef8705ea68b06afae646bb`. The report text was updated after that run.

## Command

From the repo root, point `--reports` at a local directory of saved crawler summaries. The default zone is Asia/Kolkata, the zone used in scheduled `report-YYYYMMDD-HHMM.json` names. `--limit` is the newest stamps to read (1–336, default 48).

```bash
python3 ops/crawl_operations.py --reports ops/tests/fixtures/crawl-operations/example --limit 24
```

Exit 0 prints the summary, including when some selected files are malformed. Exit 1 means the directory cannot be read. Exit 2 means the limit or timezone is invalid. Rerunning the same directory, limit, and timezone prints the same bytes. The clock and the process timezone are not part of the output.

## What the summary contains

Input is the JSON object from `json.MarshalIndent` of `crawler/internal/crawl.Summary` (Go field names). `Duration` is that struct's nanosecond count. Run time comes from the filename, not from a field inside the file.

| Summary field | Source |
|---|---|
| `runs[].started_at` | `report-YYYYMMDD-HHMM.json` as wall time in `--timezone`, then UTC |
| `runs[].duration` | `Duration` when it is a non-negative integer; `milliseconds` is `nanoseconds // 1000000` |
| `runs[].boards` | `BoardsOK`, `BoardsNotModified`, `BoardsFailed`, `BoardsTruncated`, `Challenged` |
| `runs[].jobs` | `New` → added, `Updated` → updated, `Expired` → expired |
| `failure_categories` | `Failures[].Reason` tokens such as `http_429`, `challenged`, `robots_429` |

A counter or duration is `{"state":"recorded","value":N}` when the key is present, including `N = 0`. It is `{"state":"unavailable"}` when the key is absent or null (except `Failures: null` together with recorded `BoardsFailed: 0`, which is an empty category list). A bool, fraction, negative, or non-integer is `{"state":"malformed"}`. Totals sum recorded values only. `complete` means every selected parsed run recorded the field. `partial` means the sum leaves out unavailable or malformed runs. `unavailable` means nothing numeric was recorded, so `sum` is null rather than 0.

`Failures` missing, or null while `BoardsFailed` is missing or greater than 0, does not invent category counts. That is the older last-checked shape. A same-slot copy named `report-YYYYMMDD-HHMM (N).json` is listed under `duplicates` and is not added again. The unsuffixed file wins when both exist. Symlinks are not followed. Only names in the top directory are read, and at most `--limit` stamps are opened.

## Example payload

The command above prints this document. The three synthetic files are under `ops/tests/fixtures/crawl-operations/example/`.

```json
{
  "duplicates": [],
  "failure_categories": {
    "categories": [
      {
        "count": 1,
        "reason": "http_429"
      }
    ],
    "malformed_runs": 0,
    "partial_runs": 0,
    "recorded_runs": 1,
    "state": "partial",
    "unavailable_runs": 2
  },
  "generator": "naukri247-crawl-operations",
  "limit": 24,
  "malformed": [],
  "runs": [
    {
      "boards": {
        "challenged": {
          "state": "unavailable"
        },
        "failed": {
          "state": "recorded",
          "value": 1
        },
        "not_modified": {
          "state": "recorded",
          "value": 0
        },
        "ok": {
          "state": "recorded",
          "value": 1
        },
        "truncated": {
          "state": "recorded",
          "value": 0
        }
      },
      "duration": {
        "milliseconds": 0,
        "nanoseconds": 0,
        "state": "recorded"
      },
      "failure_categories": {
        "state": "unavailable"
      },
      "file": "report-20261203-1330.json",
      "jobs": {
        "added": {
          "state": "recorded",
          "value": 0
        },
        "expired": {
          "state": "recorded",
          "value": 0
        },
        "updated": {
          "state": "recorded",
          "value": 0
        }
      },
      "stamp": "20261203-1330",
      "started_at": "2026-12-03T08:00:00Z",
      "started_at_local": "2026-12-03T13:30:00+05:30",
      "time_source": "filename"
    },
    {
      "boards": {
        "challenged": {
          "state": "recorded",
          "value": 0
        },
        "failed": {
          "state": "recorded",
          "value": 1
        },
        "not_modified": {
          "state": "recorded",
          "value": 1
        },
        "ok": {
          "state": "recorded",
          "value": 2
        },
        "truncated": {
          "state": "recorded",
          "value": 0
        }
      },
      "duration": {
        "milliseconds": 1500,
        "nanoseconds": 1500000000,
        "state": "recorded"
      },
      "failure_categories": {
        "categories": [
          {
            "count": 1,
            "reason": "http_429"
          }
        ],
        "listed": 1,
        "malformed_rows": 0,
        "matches_boards_failed": true,
        "state": "recorded"
      },
      "file": "report-20261202-0530.json",
      "jobs": {
        "added": {
          "state": "recorded",
          "value": 4
        },
        "expired": {
          "state": "recorded",
          "value": 1
        },
        "updated": {
          "state": "recorded",
          "value": 0
        }
      },
      "stamp": "20261202-0530",
      "started_at": "2026-12-02T00:00:00Z",
      "started_at_local": "2026-12-02T05:30:00+05:30",
      "time_source": "filename"
    },
    {
      "boards": {
        "challenged": {
          "state": "unavailable"
        },
        "failed": {
          "state": "recorded",
          "value": 0
        },
        "not_modified": {
          "state": "recorded",
          "value": 0
        },
        "ok": {
          "state": "recorded",
          "value": 3
        },
        "truncated": {
          "state": "recorded",
          "value": 0
        }
      },
      "duration": {
        "state": "unavailable"
      },
      "failure_categories": {
        "state": "unavailable"
      },
      "file": "report-20261201-2130.json",
      "jobs": {
        "added": {
          "state": "recorded",
          "value": 0
        },
        "expired": {
          "state": "recorded",
          "value": 0
        },
        "updated": {
          "state": "recorded",
          "value": 2
        }
      },
      "stamp": "20261201-2130",
      "started_at": "2026-12-01T16:00:00Z",
      "started_at_local": "2026-12-01T21:30:00+05:30",
      "time_source": "filename"
    }
  ],
  "schema_version": 1,
  "selection": {
    "duplicate_files": 0,
    "ignored_entries": 0,
    "malformed_files": 0,
    "matched_stamps": 3,
    "omitted_stamps": 0,
    "selected_stamps": 3,
    "skipped_symlinks": 0
  },
  "timezone": "Asia/Kolkata",
  "totals": {
    "boards": {
      "challenged": {
        "malformed_runs": 0,
        "recorded_runs": 1,
        "state": "partial",
        "sum": 0,
        "unavailable_runs": 2
      },
      "failed": {
        "malformed_runs": 0,
        "recorded_runs": 3,
        "state": "complete",
        "sum": 2,
        "unavailable_runs": 0
      },
      "not_modified": {
        "malformed_runs": 0,
        "recorded_runs": 3,
        "state": "complete",
        "sum": 1,
        "unavailable_runs": 0
      },
      "ok": {
        "malformed_runs": 0,
        "recorded_runs": 3,
        "state": "complete",
        "sum": 6,
        "unavailable_runs": 0
      },
      "truncated": {
        "malformed_runs": 0,
        "recorded_runs": 3,
        "state": "complete",
        "sum": 0,
        "unavailable_runs": 0
      }
    },
    "duration_ms": {
      "malformed_runs": 0,
      "recorded_runs": 2,
      "state": "partial",
      "sum": 1500,
      "unavailable_runs": 1
    },
    "jobs": {
      "added": {
        "malformed_runs": 0,
        "recorded_runs": 3,
        "state": "complete",
        "sum": 4,
        "unavailable_runs": 0
      },
      "expired": {
        "malformed_runs": 0,
        "recorded_runs": 3,
        "state": "complete",
        "sum": 1,
        "unavailable_runs": 0
      },
      "updated": {
        "malformed_runs": 0,
        "recorded_runs": 3,
        "state": "complete",
        "sum": 2,
        "unavailable_runs": 0
      }
    }
  }
}
```

`totals.boards.challenged.sum` is 0 because the one report that recorded `Challenged` recorded 0. The other two reports omit the field, so the total stays `partial` instead of pretending every run was checked. `duration_ms` is `partial` for the same reason: the 21:30 report has no `Duration`. Job totals are `complete` because every example file includes `New`, `Updated`, and `Expired`, and the recorded zeros are kept. The 13:30 report has `Failures: null` and `BoardsFailed: 1`, so its categories stay unavailable and the window total is `partial` with one `http_429`.

## Tests

`ops/tests/test_crawl_operations.py` covers:

- the example totals, zero durations, and absent `Challenged` / `Failures` / `Duration`
- a partial report where `Expired: null` stays unavailable, `New: 0` stays zero, and a blank reason is not counted
- invalid JSON, a JSON array, an impossible stamp, a symlink, and files that are not report names
- `report-YYYYMMDD-HHMM (N).json` copies, which do not increase added jobs
- the committed older fixtures in `crawler/internal/crawl/testdata/last-checked/reports/`
- `Failures: null` with `BoardsFailed: 0` as a recorded empty category list
- `--limit` keeping the newest stamps
- bools, fractions, negatives, and duration strings marked malformed
- unreadable and oversized files
- two CLI runs with different `TZ` values printing the same stdout

Workflow: `.github/workflows/ops-crawl-operations.yml` (`ops crawl operations`).

## CI evidence

Workflow `ops crawl operations` on commit `e2ddeef8b7b28140f3ef8705ea68b06afae646bb` (push to `task/admin-crawl-operations`).

- Run: https://github.com/yashkumarvaibhav/naukri247/actions/runs/47735430287
- Job `summary`: https://github.com/yashkumarvaibhav/naukri247/actions/runs/47735430287/job/146354244494
- Conclusion: **success** (created 2026-12-07T02:24:49Z, completed 2026-12-07T02:25:00Z)
- Runner step `Python`: `Python 3.12.3`
- Runner step `Crawl operations summary tests`: `python3 -m unittest discover -s ops/tests -p 'test_crawl_operations.py' -v` — `Ran 11 tests in 0.203s`, `OK`

Changing `ops/**` also starts the existing `ops` safety-net workflow. That run succeeded on the same commit: https://github.com/yashkumarvaibhav/naukri247/actions/runs/47735430253 (job `safety-net`, https://github.com/yashkumarvaibhav/naukri247/actions/runs/47735430253/job/146354244206). It checks the unchanged backup, heartbeat, and restore scripts. It is not the crawl-operations proof.
