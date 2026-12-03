# 03g — Panel feel

Branch `task/03g-panel-feel` started at audited `309e46b` on 2026-12-02.

## Progress

### Phase 1 · Behaviour and speed

- [x] Close replaces the current URL and the job pager follows the current results page.
- [x] The card supplies an immediate shell. Neighbours and intentional hover/focus use bounded, tab-local prefetch.
- [x] Filters and pagination update the list through signed-in HTML fragments. The GET form and links still work without JavaScript.
- [x] Exact-head API, web and crawler passed on `f56cba48b91d7e9f278a728cc4c0383b0da5502d`. The production pager captures were inspected at 360 and 1280 in dark and light.

### Phase 2 · Layout and editing

- [x] Implement responsive slots, panel controls, profile dialogs and the visual changes.
- [x] Exact-head API, web and crawler passed on `90ec2327e725e14cac68ac57f57d9a41815947f1`. Production captures were inspected at the requested widths.

### Phase 3 · Waiting states

- [x] Add delayed branded waiting states, reduced motion, and browser coverage.
- [x] Connected and production browser checks passed on `4fd58e63af8f248409c114e4fe04f352e5ccf700`, and produced the waiting-state captures. The report commit includes the CI-formatted source. Exact-head runs are linked from the branch Actions view below.

## Verification

Builds and tests run only in GitHub Actions. The connected browser tests run against both the development
and built Worker and use the seeded API. The release-review artifact includes the phase's job pager
captures in dark and light at 360 and 1280 CSS px. The browser asserts request counts and heading
geometry without using runner latency as a product benchmark.


## Phase 1 Actions

- [API and production browser suite](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46909023378)
- [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46909023542)
- [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46909023420)
- [Production pager and pending-state captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46909023378/artifacts/15622516481)

Two earlier pushes caught a unit assertion tied to the heading markup and a browser race caused by speculative
responses refreshing session cookies. Speculative reads now leave the cookie alone, and rejected reads let their
own response finish while cancelling other speculative work. The green API run covered production, saved-list
fallback and stopped-API behavior.


## Phase 2 implementation

The Jobs workspace uses separate list, detail and Profile slots. The same job remains mounted when
Profile takes the side slot or opens full-screen. Expand preserves the underlying layout, and profile
section dialogs share the existing editor forms and API. The job facts strip shows available facts.
Migration 012 exposes work mode only when the canonical value agrees with its recorded provenance.
The migration is committed for CI. A later release must apply it before installing the matching API jar.


### Phase 2 Actions

- [API and production browser suite](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46919162661)
- [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46919162773)
- [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46919162927)
- [Production layout, long job and profile dialog captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46919162661/artifacts/15629645062)

The capture set includes both themes at 360, 1280, 1440 and 1920. At 1920 both panes and the list sit
beside the folded filter rail. At 1440 and 1280 Profile offers Back to job. The 360 layouts occupy the
viewport. The long job and employer wrap inside the detail, with omitted pay and work mode facts.

## Phase 3 implementation

The site draws the original 24x7 outline after 300 ms of waiting. It uses the current theme and a static
outline for reduced motion. The Jobs Worker can stream the waiting frame after session validation and
finish the same document with the result of its one list read. Fast initial reads render the full page.
In-place filter and paging changes use the local skeleton. Profile and resume operations keep their
forms and loading messages while the fixed waiting layer is visible. The Google callback passes its
query to the existing endpoint and clears the query from the browser address. Its cookie and same-origin
return come from the existing auth flow. The streamed Jobs frame has already sent its response headers
when a late failure happens, so it shows the usual fallback or sign-in continuation in that document.


### Phase 3 Actions

- [API, connected and production browser results](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46924554913)
- [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46924554714)
- [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46924554997)
- [Production waiting-state captures](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46924554913/artifacts/15632025965)

The browser obstruction on the initial Phase 3 push came from holding an entire navigation while
inspecting the outgoing document. The replacement test holds only the list read in the CI API fixture.
It checks the mark in the streamed document before releasing that read, then checks the rendered
results in the same document. CI's production-JAR test excludes the fake provider and its read control.
The other browser cases check the delayed sign-in and Google callback, the resume read, Profile's
short-request path, the static reduced-motion mark and unchanged heading geometry.

The API workflow on `4fd58e6` passed its Java suites, both browser builds, saved-list fallback, and
stopped-API checks. Its final repository format assertion found one line wrap in `CiServer.java`.
The file in this report commit is the CI formatter's output. The final regression also checks that
Escape in the Account menu leaves the active Jobs panel open.

## Recheck the branch

All builds, lint, API and database tests, and browser runs used GitHub Actions. The connected API
workflow runs Maven verification and Playwright against the dev and production Workers. The web
workflow runs `npm test`, typecheck, the Worker build and its browser cases. The crawler runs
`go test -race ./...` with both linux/amd64 and linux/arm64 build checks.

```bash
git status --short --branch
gh run list --branch task/03g-panel-feel --commit "$(git rev-parse HEAD)"   --json headSha,name,status,conclusion,databaseId,url
gh run view RUN_ID --log-failed
```

The production captures are in `naukri247-release-review-<sha>` under `production-connected`.
[Actions for the task branch](https://github.com/yashkumarvaibhav/naukri247/actions?query=branch%3Atask%2F03g-panel-feel)

All changes were pushed to `task/03g-panel-feel` and production was left untouched.
