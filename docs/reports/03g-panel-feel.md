# 03g — Panel feel

Branch `task/03g-panel-feel` started at audited `309e46b` on 2026-12-02.

## Progress

### Phase 1 · Behaviour and speed

- [x] Close replaces the current URL and the job pager follows the current results page.
- [x] The card supplies an immediate shell. Neighbours and intentional hover/focus use bounded, tab-local prefetch.
- [x] Filters and pagination update the list through signed-in HTML fragments. The GET form and links still work without JavaScript.
- [ ] Verify exact-head API, web and crawler Actions runs and inspect the captures.

### Phase 2 · Layout and editing

- [ ] Implement responsive slots, panel controls, profile dialogs and the visual changes.
- [ ] Verify exact-head API, web and crawler Actions runs and inspect the captures.

### Phase 3 · Waiting states

- [ ] Add delayed branded waiting states, reduced motion, and browser coverage.
- [ ] Verify exact-head API, web and crawler Actions runs and inspect the captures.

## Verification

Builds and tests run only in GitHub Actions. The connected browser tests run against both the development
and built Worker and use the seeded API. The release-review artifact includes the phase's job pager
captures in dark and light at 360 and 1280 CSS px. The browser asserts request counts and heading
geometry without using runner latency as a product benchmark.
