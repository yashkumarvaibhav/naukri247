# 22b — Public landing page

## Progress

- 2026-12-06. Started on `task/22b-landing-page` at spec commit `e641a97` on Release G `a049415`.
- Implemented the public home and added browser, aggregate fallback, and session-boundary checks. GitHub Actions evidence is pending.

## Implementation

- The first screen explains the India tech jobs catalog, direct employer applications, and profile-based matching. Sign up and Sign in link to the existing separate account routes. Coverage is in the header.
- Three server-rendered steps illustrate how listings are collected, merged, and ranked. Desktop artwork gets a brief accent pulse after page load. Small screens, reduced motion, and JavaScript-disabled browsers show the same content in place. The previous full-screen intro and pinned scenes were retired.
- Home uses the current live, cached, dated saved aggregate, and unavailable states. If the packaged fallback is unreadable, the generic home can still use live stats or its calm unavailable message. Session validation and signed-in redirect precede rendering.
- The copy follows what is live in Release G. The site's Coverage directory and For you ranking are available. Digest delivery is paused.

## Verification

GitHub Actions on the task branch is the test environment. Run details, screenshots, build byte counts and mobile LCP samples will be added after the runs finish.
