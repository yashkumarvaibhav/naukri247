# Admin crawl history panel

## Progress

- 2026-12-07. Standalone panel on `task/admin-crawl-history-panel` from `20c79f8`.
- It renders schema 1 output from `ops/crawl_operations.py`. No dashboard route, KPI layout, or live report feed.
- Local unit check: `node --experimental-strip-types --test web/src/crawl-history-panel.test.ts` — 8 tests, 0 failed. Playwright is not installed on this machine, so the viewport checks ran in GitHub Actions.
- Green CI is on `25d9042c72b2d99443e7952d18812c1a69380b32`. This report text was updated after that run.

## Preview

Open `web/fixtures/crawl-history/example-preview.html` in a browser. It is the synthetic example directory `ops/tests/fixtures/crawl-operations/example` at limit 24, not a live crawl.

Regenerate both fixture files from the repo root:

```bash
node --experimental-strip-types web/scripts/render-crawl-history-preview.ts
```

Desktop layout starts at 960px: three total columns and four columns inside each run. Narrower widths stack those regions in one column. Dark is the default. Pass `{ theme: "light" }` for the light palette.

## What the panel shows

`renderCrawlHistoryPanel(summary)` returns HTML and CSS. The summary is the object printed by `ops/crawl_operations.py`.

- Each run shows the local time, the exact local timestamp, the exact UTC timestamp, and the file name.
- A recorded duration shows milliseconds and nanoseconds. `0 ms` stays a recorded zero.
- Board outcomes are OK, unchanged, failed, truncated, and challenged.
- Jobs are added, updated, and expired.
- Failure reasons are the recorded reason tokens and their counts.
- `data-value` is the exact integer. Duration also sets `data-value-ns` to the nanoseconds.
- Complete, partial, recorded, unavailable, and malformed stay in the text. Colour repeats that word; it is not the only signal.
- Window totals are copied from `summary.totals` and `summary.failure_categories`. The panel does not add the runs up again.
- A missing summary, the wrong schema, or a window with no matched report uses `data-panel-state="missing"` and omits `data-value`.
- A window whose files could not be read uses `data-panel-state="unreadable"`, lists those files, and omits `data-value`.

## Integration contract

The dashboard can mount this later. This branch does not register a route, and `web/src/index.ts` does not import the panel.

| Item | Value |
|---|---|
| Module | `web/src/crawl-history-panel.ts` |
| Styles | `web/src/crawl-history-panel.css.ts` |
| Render | `renderCrawlHistoryPanel(summary, options?)` |
| Full document | `renderCrawlHistoryDocument(summary, options?)` |
| Schema | `schema_version` 1 and generator `naukri247-crawl-operations` |
| Mount | `[data-crawl-history-panel="true"]` |
| Theme | `data-theme="dark"` or `data-theme="light"` on that section |
| Exact values | `data-value` for a recorded number, including 0. `data-value-ns` for a recorded duration |
| States | `ready`, `missing`, `unreadable`. Metric states: `recorded`, `unavailable`, `malformed`, `complete`, `partial` |
| Input | One summary object supplied by the caller. The module does not open a directory or a live feed |
| Totals | Displayed from the summary. Not recomputed from the runs |

Insert `css` once. Insert `html` where the panel should appear. The section is width 100% and does not load font files. It names DM Sans, DM Mono, and Bricolage Grotesque so it can use the fonts the dashboard page already serves.

## Tests

`web/src/crawl-history-panel.test.ts` runs the audited tool and checks:

- the example stdout matches `web/fixtures/crawl-history/example-summary.json` and the preview HTML
- example totals: jobs 4 / 2 / 1, boards OK 6, failed 2, challenged partial 0, duration partial 1,500 ms, one `http_429`
- the 13:30 run's 0 ms duration and 0 jobs added stay recorded, and its failure reasons stay "Not recorded"
- the 21:30 run's duration and challenged count stay unrecorded
- a changed total is shown as given instead of being summed from the runs
- `null`, `{}`, schema 2, and an empty directory render no `data-value` and no "Jobs added"
- the older last-checked fixtures keep absent job counts off zero and show `challenged` and `robots_429`
- a partial report keeps a recorded 0, an unavailable expired count, an unreadable truncated count, and the mismatch note
- malformed files are listed apart from the one readable run
- a recorded empty failure list is `0 reasons`
- a duplicate copy is not added again
- `--limit 2` leaves the older run out of the totals
- a directory with only broken JSON is unreadable, not a zero-job run
- file text is escaped
- `index.ts`, `http.ts`, and `render.ts` do not mention the panel

`web/browser/crawl-history-panel.spec.ts` checks the same example and partial states at 360×900 and 1280×900, in dark and light, including 4.5:1 text contrast and no horizontal overflow. Screenshots are uploaded with the web preview artifacts.

## CI evidence

Both runs are `push` events on `25d9042c72b2d99443e7952d18812c1a69380b32` (`task/admin-crawl-history-panel`). No other ref was pushed.

| Workflow | Run | Result |
|---|---|---|
| web (task) | [47756669894](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47756669894) | success |
| api (task) | [47756669874](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47756669874) | success |

- **web (task).** Job `web / preview` ([146421511498](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47756669894/job/146421511498)) completed 2026-12-07T05:31:23Z. The `test` step reported `# tests 139`, `# pass 139`, `# fail 0`. `typecheck`, `build`, and the browser steps succeeded, including `crawl history is exact and legible on this viewport`, `a missing crawl report does not look like zero jobs`, and `partial tool output keeps unreadable and unrecorded fields` at mobile-360 and desktop-1280. `web / release-gate-probe` succeeded. `landing-before` was skipped because this is not `task/22c-landing-restore`. Browser screenshots are in artifact `naukri247-preview-browser-25d9042c72b2d99443e7952d18812c1a69380b32`.
- **api (task).** Job `api / accounts` ([146421621854](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47756669874/job/146421621854)) completed 2026-12-07T05:45:36Z. Triggered because `web/**` changed. Maven reported `Tests run: 176, Failures: 0, Errors: 0, Skipped: 0` and `BUILD SUCCESS`. No API source changed.

`ops/crawl_operations.py` is unchanged, so the ops crawl operations workflow did not run.
