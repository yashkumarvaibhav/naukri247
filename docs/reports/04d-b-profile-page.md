# 04d-b — profile page v2

## Progress

2026-11-06: done. Implementation `f05be2f` passed web, API and crawler CI. All browser checks passed, including
the production-build ones, and the captures are reviewed. This report is a docs-only commit on top of it.
Branch `task/04d-b-profile-page` from main `6f6d43f`. No merge or deployment authorized or performed.

## Changes

Website only (`web/`) plus docs. No API, crawler, workflow, release-gate, Worker binding or body-cap change.

- **Focus bug.** `revalidate()` no longer sets `root.hidden`. Window focus / tab visible triggers a silent
  `/api/auth/me` at most once per 60 s (and never two at once). The page is never hidden or re-drawn by the
  check, so the first click on Upload resume after the file picker always lands. It is scrubbed only on
  401/403 or a different `sessionId` (onboarding too); BroadcastChannel sign-out is still instant. If the API
  can't be reached, a quiet notice "We can't reach our servers right now. Your draft is still here." with
  Check again; the draft stays visible.
- **First load.** The server now sends the page frame (title, rail with completion, section nav and resume
  box, preview panel with placeholders, "Loading your profile…") so it paints at once. The client fetches
  `/api/auth/me`, `/api/profile`, `/api/profile/catalog` and `/api/profile/resume` in one `Promise.all` wave
  (catalog kept in memory for Try again; nothing in browser storage). The profile client script is now only
  sent with `/profile` (smaller HTML on every other page); a function replacer keeps `$` sequences literal.
- **Layout.** Full app container like the jobs page. ≥1024 px: sticky left rail (completion % + bar +
  checklist, section nav with counts/✓, Upload resume / Start from scratch / copies), editor in the middle,
  sticky right preview that scrolls on its own. <1024 px: stacked, compact rail with a horizontally scrolling
  section bar, an Edit / Preview toggle. Completion is computed live from the draft with the API's rule.
- **Structured rendering** shared by the live preview and the resume review: education (institute bold,
  degree · branch, "Aug 2023 – Jun 2027 (expected)", grade, coursework), experience (company bold,
  role · type, dates · location · mode, tech chips, bullets), projects (title, one-liner, role · team ·
  dates, links, stack chips, bullets), skills as grouped chips, achievements / certifications / publications,
  availability and preferences as facts; empty sections are a quiet "+ Add …" button that opens the section.
  The review keeps status chips, Keep mine / Use resume / Add resume items, Edit buttons, the private-copy
  opt-in and explicit save; empty cards say "Nothing found.".
- **Links.** Default LinkedIn / GitHub / Portfolio rows (rows without a URL are never saved), "+ Add link"
  with a label picker (LinkedIn … Dribbble, Other → custom label), host-based label suggestion, bare hosts
  become `https://…` on blur, http(s) only (mirrors the API's `java.net.URI` rule), max 10, Remove per row.
  Preview links open in a new tab with `rel="noopener noreferrer"`.
- **Copy.** "resume" everywhere users read it (profile page, messages, privacy page). Removed filler: the
  completion advisory line, "Save a little at a time…", "No AI is used", "Personalized matching is coming
  separately", "Your story, in your words", "Add what matters to you". Review summary computed from the
  section states (`resumeReviewSummary`; all Empty → the UX §6 "couldn't find clear sections" line); the
  API message is no longer read (04c-a finding 1).
- **Footer (D-060).** Every page: "naukri24x7 is not affiliated with the companies listed. Company names
  belong to their owners. All applications happen on the employers' own sites." under the privacy links.
- **Privacy (D-061, coordinator follow-up).** "The database will move to an India region before broad launch."
  → "If our hosting region changes, we will update this notice first." Hong Kong / East Asia statement
  unchanged. SPEC (database row, RL-5), QUESTIONS Q-01 and RELEASE note D-061.
- **Docs.** UX-SPEC §3a (layout, preview, review, links, loading, session re-check rules) and §6 summary
  copy; BRAND §4 layout/footer note; TRACEABILITY 04d-b section.

## Validation

Tests, builds and browsers ran only in GitHub Actions (D-018). Nothing ran on the laptop except git, `gh`, and
reading and editing files.

Implementation SHA `f05be2fbf4f101441aff637ec5ddcb288835776a`:
- [web CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42109926466): PASS. 65/65 unit tests,
  typecheck, build, release-policy and private-output checks, and 8 public browser checks. The 46 connected
  cases are skipped by design here; API CI runs them.
- [API CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42109926513): PASS. 79 Java tests.
  Connected development browsers: 50 passed. The 4 outage-only cases are skipped until the stopped-API stage.
  **Production-build browsers: 50 passed, none skipped** (resume, accounts, profile, private-jobs,
  origin-alias, preview, privacy). Saved-session setup passed (1 dev + 1 production), and the stopped-API
  checks passed (2 dev + 4 production).
- [crawler CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/42109926642): PASS.
- ops CI: not triggered. Its workflow runs only on `ops/**` and `docs/BACKUP.md`, and neither changed.

Earlier runs on the branch:
- `b70445d`: typecheck failed (Workers' `Element.prepend` type), and one test bug (the layout test waited
  for "Full name" while on Publications).
- `c97d713`: all green.
- `84d1a49`: superseded and cancelled.

New browser tests run at 360 and 1280, on both the dev and production builds:
- **Parallel wave** (`profile.spec.ts`): adds 800 ms of latency to each of the four calls. The test asserts
  the frame and "Loading your profile…" before any data, that all four calls are in flight together
  (last start < first end), and that the whole wave takes < 2.4 s (four calls one after another would
  take ≥ 3.2 s).
- **Focus/visibility:** uses Playwright's clock.
  - 5× blur, visibilitychange and focus: the editor stays shown and no session check is sent.
  - Upload resume opens the file chooser on the first click, twice.
  - After 61 s: exactly one check, held in flight while upload still opens the chooser.
  - 503: a quiet notice; the draft is kept and nothing is hidden.
  - Check again clears the notice.
  - A different `sessionId` scrubs the page.
- **Layout + live preview:** structured lines, links (`_blank`, `noopener noreferrer`), bullets, chips and
  empty-section prompts. Live updates of the name and a new certification, and a prompt that opens its
  section.
  - At 1280 and 1024 (desktop project) and 360 (mobile project), in dark and light: column order, sticky
    rail and preview, container width, no horizontal scroll, and the Edit/Preview toggle.
  - The footer disclaimer on `/jobs` and `/profile` while signed in.
- **Links:**
  - The default rows; the picker with host suggestion (LeetCode, Codeforces); the Other → Blog label.
  - `javascript:` is blocked with a hint and a save message; `codeforces.com/…` becomes `https://…`.
  - Preview anchors. The saved payload has exactly 4 links and no empty rows; defaults come back after
    reload; Remove works; the cap is 10 rows.
- **Structured review** (`resume.spec.ts`): Contact, Education, Experience, Projects, Skills, Achievements and
  Work preferences cards render structured entries. All the existing merge, error, storage and theme
  checks still pass.
- **Privacy** (`privacy.spec.ts`, which also runs with the API stopped): no "résumé"; the D-061 line;
  Hong Kong kept; the footer disclaimer on `/privacy` (both themes) and `/`.

## Captures reviewed

I downloaded the `naukri247-accounts-browser-<sha>` artifacts with `gh run download` and opened the PNGs.

**Before** (main `6f6d43f`, run 42082702781, `naukri247-release-review` artifact): `resume-review-desktop-1280`.
It shows the old centred 1100 px column, the filler lines, "résumé", "·"-joined review text and no preview.

**After:**
- **Final production-build captures (`f05be2f`):**
  - `profile-24-layout-1024-dark` and `-light`: three columns. The rail fits at 900 px height; link rows
    stack inside the narrower editor.
  - `profile-21-links-editor-desktop-1280`: inline rows, Other → Blog and the blocked-link message.
  - `privacy-dark-mobile-360`: "Resume imports…", the D-061 sentence and the footer disclaimer.
- **Earlier runs, same layout:**
  - `c97d713`: `profile-24-layout-1280-dark` (rail fits at 900 px); `profile-24-layout-360-light-preview`.
  - `b70445d`: the connected dev captures `profile-23-preview-structured` (1280 and 360),
    `profile-00-loading-frame-desktop-1280`, `profile-18-session-check-unreachable-desktop-1280`,
    `profile-21-links-editor-mobile-360`, `resume-review-desktop-1280` (structured cards) and
    `resume-review-light-mobile-360`.

These captures led to fixes before the final SHA:
- The sticky rail was clipped at a 900 px viewport, so I made it more compact.
- On phones the custom link label sat under its URL; it now comes right after the picker.
- At 1024 the URL field was squeezed, so link rows now stack by editor width (container query).
- Rail button text wrapped at 1024.

## How to run

Push to the branch; GitHub Actions runs everything. To read the evidence:
- `gh run list -R yashkumarvaibhav/naukri247 -b task/04d-b-profile-page`
- `gh run download <api run id> -n naukri247-accounts-browser-<sha>`

The captures are under `test-results/{connected,production-connected}/`.

## Open issues / notes

- The parser (04d-a) runs in parallel. The review summary now relies only on section states. If 04d-a
  changes what the synthetic `unknown.pdf` produces (for example, it finds a summary), `resume.spec.ts`
  will expect "We filled 1 of 8 …" instead of the no-sections line. Re-check this after both branches merge.
  The structured review assertions use the current fixture (Example Institute, BTech · Computing,
  Jan 2020 – Dec 2023, …).
- Live completion mirrors the API rule in the browser. The API's `computed` is still authoritative after
  a save, and both use the same four checks.
- The "Check your profile links …" message stays until the next save after the link is fixed. It is cosmetic.
- The session check is throttled to once per 60 s. A sign-out on another device is noticed on the next
  check or the next save (401). A sign-out in the same browser is instant (BroadcastChannel).
- Imported links labelled with a bare host get a suggested label (for example "github.com" → GitHub). Saved
  labels are never changed silently.

## Follow-up 04d-c — combined-main test fix (2026-11-06)

Branch `task/04d-c-combined-fix` from main `5d25d87` (04d-a + 04d-b merged). Combined API run 42121855387
failed only in `resume.spec.ts` "no sections …": the 04d-a parser puts heading-less text into Summary
("Check this — unclassified text"), so `unknown.pdf` now returns Summary = Check this and 7 × Empty. The page
correctly shows "We filled 1 of 8 sections. 7 sections are marked Empty and need your help." Test-only fix:
- the no-sections line is checked deterministically with a routed import whose 8 states are all Empty (the
  API's message text is also asserted to be absent);
- the real `unknown.pdf` and `partial.pdf` are checked against `resumeReviewSummary()` of the states the API
  actually returned (plus the allowed wording forms), with no hard-coded counts;
- kept on purpose: the full `synthetic.pdf` "We filled all 8 sections" and its structured-card contents
  (fixture facts that any correct parser must keep), which pass on the combined main.
No product code change. UX-SPEC §3a notes the parser behaviour. Whether the API should expose a structured
"no headings" flag so the page can show the no-sections advice again is a product question for the
orchestrator (API change, out of scope here).
