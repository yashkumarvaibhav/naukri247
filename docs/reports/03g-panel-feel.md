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
- [ ] Verify exact-head API, web and crawler Actions runs and inspect the captures.

### Phase 3 · Waiting states

- [ ] Add delayed branded waiting states, reduced motion, and browser coverage.
- [ ] Verify exact-head API, web and crawler Actions runs and inspect the captures.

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
