# ci-a-trim — GitHub Actions input filtering

## Progress

- Verified docs-only and web-only task pushes and automatic cancellation on `task/ci-a-trim`.
- This report's commit removes the test probe and changes all three suite workflow files to trigger a full exact-head pass. The checks for that commit are linked by workflow below.

## Workflow behavior

Each task-branch push can start three independent entry points. GitHub applies these path filters before creating a run:

- API watches `api/**`, `web/**`, `crawler/internal/store/migrations/**`, and the API suite and entry-point workflow files.
- Web watches `web/**` and the web suite and entry-point workflow files.
- Crawler watches `crawler/**`, `data/**`, and the crawler suite and entry-point workflow files.

Each task entry point calls the existing suite and uses a concurrency group keyed by workflow and ref. A newer matching push cancels an older run in that group. A push that does not match the paths never enters the group. Native GitHub path filters compare the previous and new tips on normal pushes and inherit GitHub's diff limits, including the 300-file limit used for path filtering. [GitHub push path-filter and diff semantics](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#git-diff-comparisons)

The original workflow files still handle every push to `main`, with no path filtering or concurrency group there. This lets every main run complete independently, including when multiple SHAs arrive while an earlier run is active. Existing pull-request checks, the job and step bodies, both production browser passes, the API production spec list, and artifact names are carried forward unchanged. An open pull request can still trigger the existing pull-request checks independently of the task push filters.

## GitHub Actions evidence

- **Docs only**. The report-only push at `cd19260` had zero GitHub check runs and zero task-branch push workflow runs. [Commit checks](https://github.com/yashkumarvaibhav/naukri247/commit/cd19260/checks)
- **Web only**. The push at `0aa6e15` added a temporary file under `web/`. API accounts and web preview both started, and the SHA had no crawler run. [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47025703366), [web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47025703329), [commit checks](https://github.com/yashkumarvaibhav/naukri247/commit/0aa6e15/checks)
- **Superseded runs**. The first qualifying push at `9718761` started API accounts and web preview. The second qualifying push at `0aa6e15` arrived 60 seconds later, with the docs-only proof push between them. Both earlier jobs concluded `cancelled` seven seconds after the second push, without manual cancellation. Crawler from the first push finished successfully because the second push did not match its paths. [Cancelled API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47025569540), [cancelled web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47025569422), [successful crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47025569406)
- **Exact-head pass**. The workflow lists show the pushes on this branch. To select only the report commit, use the command below in a checkout that contains this report. [API](https://github.com/yashkumarvaibhav/naukri247/actions/workflows/api-task.yml?query=branch%3Atask%2Fci-a-trim), [web](https://github.com/yashkumarvaibhav/naukri247/actions/workflows/web-task.yml?query=branch%3Atask%2Fci-a-trim), [crawler](https://github.com/yashkumarvaibhav/naukri247/actions/workflows/crawler-task.yml?query=branch%3Atask%2Fci-a-trim)

```sh
gh run list --branch task/ci-a-trim --event push \
  --commit "$(git log -1 --format=%H -- docs/reports/ci-a-trim.md)" \
  --json workflowName,headSha,status,conclusion,url
```

## Exact-SHA release lookup

`release-worker.yml` still invokes `ops/release_policy.py`. It looks up the latest push run at the exact candidate SHA for each of `api.yml`, `web.yml`, and `crawler.yml`. It requires three completed successes and exactly one unexpired `naukri247-worker-release-<SHA>` artifact on the selected web run. The task entry points have distinct workflow file identities. A branch-only or skipped suite therefore cannot satisfy the main release lookup through those entry points.

Read-only verification used `gh run list`, `gh run view`, and `gh api` for Actions runs, check runs and artifacts. The existing main base SHA `f44ebf92474ff6fac459fb7eae1bf5a50822e441` has three green main push runs under the expected workflow files, and the web run contained unexpired artifact `15676074147` at verification time. The revised main triggers were reviewed in source. The scope permits pushes only to the task branch, so the revised main triggers were not exercised. [Main API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47014712575), [main web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47014712693), [main crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47014712553)

## Expected impact

Previously, an ordinary task-branch push ran all three suites. The supplied baseline was about 300 runs and 1,460 runner minutes since 2026-12-02, with API accounting for 77% at about 12 minutes per run. A task docs-only push now costs zero suite runner time. A web-only push still pays for API's connected browser checks and web CI, with crawler omitted. A newer relevant push can stop obsolete work. Every main push still runs all three suites for its exact SHA. These are expectations from the routing and cancellation evidence, not measured aggregate savings.

No local builds or tests, merge, release dispatch, or deployment.
