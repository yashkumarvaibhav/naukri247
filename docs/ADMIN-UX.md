# Admin UI (AU-) — owner-approved design, 2026-12-10

The owner reviewed the Release K admin pages on 2026-12-10 and rejected them. Problems included broken thin inputs,
a staff-invite form on the owner's unlock page, job-seeker links in the header, and a home page made of underlined
links. On 2026-12-10 the owner approved a redesign of every admin screen ("approved, write the spec and start the
rebuild").

This file says how `/admin` looks and reads. It wins over SPEC §11a and UX-SPEC U-20 for `/admin`.
`docs/ADMIN-SUITE.md` (AS-1 to AS-9, AS-1b) still decides behaviour, permissions, data limits, audit and approvals.

## Reading the design files

`docs/design/admin/` holds one file per screen, copied from the owner's design canvas.

- The markup and inline styles in each file are the target. They set layout, spacing, type sizes, colours and the
  exact wording.
- `{{ x }}`, `<sc-for>`, `<sc-if>` and `<dc-import>` are the design tool's template syntax. `renderVals()` holds the
  sample rows.
- `Top.dc.html` is the shared header and `Nav.dc.html` is the shared side menu. The screens import both.
- A file marked EXAMPLE DATA uses illustrative rows. The real screen shows API data instead. Figures not marked
  EXAMPLE are real production values from 2026-12-10.
- Build in the existing stack: Worker-rendered HTML, `web/src/admin-suite.ts` and `admin-script.ts`, BRAND §2
  tokens and BRAND §3 fonts. Never ship the design tool's runtime or `support.js`.

## AU-1 Shell

- **Header** (`Top.dc.html`):
  - The wordmark links to `/admin`, followed by an `ADMIN` pill.
  - Status: "Admin mode open · locks HH:MM IST, or after 15 idle minutes" with **Lock now**, or "Admin mode locked".
  - **Account settings** opens account settings and **Sign out** signs out. The design files say "Account"; the label is "Account settings", as in AS-1b.
  - For staff, the pill is followed by their role names, and a **Jobs site** link to `/jobs`.
  - The owner never sees job-seeker links (AS-1b).
- **Side menu** (`Nav.dc.html`):
  - Groups OVERVIEW, CATALOG, CRAWL, SUPPORT and OWNER, with the items and order shown.
  - A person sees only the sections their permissions allow (AS-2). Others are left out entirely, not greyed.
  - Count badges: Reports (open), Board failures (failed boards in the last run, amber), Privacy requests (open),
    Approvals (waiting). A count of zero still shows `0`.
  - The current item has `aria-current="page"` and the highlighted style.
- **Routes.** Keep `/admin` and `/admin/sections/<name>`:
  - The owner lands on the dashboard.
  - Staff land on their first permitted section; the dashboard is `dashboard.read`, owner only.
  - Names: `dashboard`, `jobs`, `boards`, `reports`, `quarantine`, `staged`, `bulk`, `runs`, `failures`,
    `changes`, `requests`, `lookup`, `pilot`, `privacy`, `approvals`, `staff`, `controls`, `settings`,
    `announcements`, `audit`, `sessions`, `backup-codes`.
  - `roles` redirects to `staff`.
  - A run's detail is `runs?run=<id>`. The apply-link form is `jobs?job=<id>&panel=apply-link`.
- **Width.**
  - From 1024 px: the menu is a 220–256 px column. Content sits in the app container `min(1680px, 100% − 48px)`
    with 32/40 px padding.
  - Below 1024 px: the menu moves behind a header button that opens a full-height sheet (`Mobile.dc.html`), and a
    one-line status strip sits under the header.
  - The page never scrolls sideways at 360 px. Wide tables scroll inside their own box.
- **Themes.** Dark by default. Light follows `Light.dc.html` and BRAND §2: orange text `#9a3412`, orange fills
  `#ff7438`.

## AU-2 Patterns

- **Page head.** A mono eyebrow (the group, plus EXAMPLE only in the design), an H1 in Bricolage 40/500, and one
  lead sentence saying what the screen is for.
- **List and panel.** Pick a row in the table or list, and the panel beside it shows details and actions. The
  selected row is highlighted. Below 1024 px the panel stacks under the list.
- **Change panel.** Every write uses it:
  - It says what will change, as a sentence or a before → after list.
  - **Reason** is 10–500 characters, with a counter, and goes to the audit trail.
  - **Authenticator code** appears only when AS-1 requires a fresh confirmation, with the hint "Asked once every
    5 minutes for changes like this."
  - The primary button names the action ("Hide job", "Approve and run", "Release board"), with **Cancel** beside it.
  - Actions that need owner approval say "Send for approval" and link to Approvals.
- **Feedback.**
  - A success notice shows for 8 seconds, with **Undo** where an inverse exists: hide/restore,
    quarantine/release, pause/resume. Undo reuses the same reason.
  - A refused or failed change shows an inline alert with the server's plain reason, keeps the input, and moves
    focus to the field to fix.
- **States** (`States.dc.html`), on every screen that loads data:
  - Empty.
  - Loading, shown only after 300 ms.
  - Database unreachable: the last figures with their IST time, writes disabled, and Try again.
  - No permission: names the role needed; the attempt is audited.
  - Locked after 15 idle minutes: keep the page and unlock in place.
  - Locked after 5 wrong codes: a countdown.
  - Saved, and refused.
  - Never a bare error page (WE-1).
- **Copy.**
  - Plain words. Times as `HH:MM IST`, dates as `9 Dec`.
  - Never use "fresh confirmation is saved until", "token", raw setting keys such as `jobs_activity.enabled`, or
    "payload".
  - A SHA-256 appears only as small text ("Exact request · SHA-256 …").
  - Masked emails follow AS-2.
- **Accessibility.**
  - Targets are at least 44 px, and every field has a visible label.
  - Focus is shown as in BRAND §2.
  - Tables use `th scope`, tabs use the tab roles, and live messages use `role="status"` or `alert`.
  - The existing contrast checks stay.

## AU-3 Screens

| Section | Design file | Who | Shows | Main actions |
|---|---|---|---|---|
| Dashboard | `Main.dc.html`, `Mobile.dc.html`, `Light.dc.html` | owner | Needs you: approvals waiting, open reports, open privacy requests, failed boards in the last run. Site: published jobs, verified accounts (owner excluded, AS-1b) with 7-day change, next or last crawl. Last crawl card. Recent admin actions (last 5 audit events) | Links into sections |
| Unlock | `Unlock.dc.html` | anyone with a role | One code box, a backup-code switch, the rules, an owner recovery note. **No staff-invite form** | Unlock |
| Accept invite | `Invite.dc.html` | invited account | Checklist: signed in as the invited address (masked), two-step on. Code box | Accept, Decline |
| Jobs | `CatalogJobs.dc.html` | catalog | Search, status filter, table with status chips | Hide/restore (panel), Apply link, tick for bulk |
| Apply link | `ApplyLink.dc.html` | catalog | Source link and its last check, new link plus evidence, pass/fail checks | Use this link |
| Boards | `Boards.dc.html` | catalog, crawl ops | Filters, table, board panel with the last 6 runs | Retry (crawl ops), Quarantine (catalog) |
| Reports | `Reports.dc.html` | catalog | Queue: reason chip, job, count, first date. Panel with the user's note | Resolve with one of 4 outcomes |
| Quarantine | `Quarantine.dc.html` | catalog | Quarantined boards: since, by, reason, jobs held back | Release |
| Staged sources | `Staged.dc.html` | catalog | Propose form, proposed boards with status | Send for approval |
| Bulk changes | `Bulk.dc.html` | catalog | Action, targets (paste or Jobs filter), preview counts and list | Send N changes for approval |
| Progress and runs | `Crawl.dc.html` | crawl ops | Live state card, recent runs table | Retry one board, Stop gracefully, Pause (owner) |
| Run detail | `RunDetail.dc.html` | crawl ops | Run figures, tabs: failed boards, new, updated, closed | Retry |
| Board failures | `Failures.dc.html` | crawl ops | Boards failing in the last 6 runs, worst first | Retry, Quarantine |
| Published changes | `Changes.dc.html` | crawl ops, catalog | Run picker, New/Updated/Closed tabs | — |
| Control requests | `Requests.dc.html` | crawl ops | Requests with status chips, new-request panel | Send, Cancel waiting |
| Account lookup | `Lookup.dc.html` | support | Exact email or id only. AS-2 facts, last 20 email deliveries | Resend verification, Sign out every device, Suspend/Restore |
| Pilot invites | `PilotInvites.dc.html` | support | Invites with status, new-invite panel, link shown once | Make, Revoke |
| Privacy requests | `Privacy.dc.html` | support, privacy | Request list, three-step progress, next step | Record, Open in Approvals, Fulfil (privacy) |
| Approvals | `Approvals.dc.html` | owner | Tabs Waiting/Approved/Rejected/Expired, list, detail with "What will change", short SHA, requester's reason | Approve and run, Reject |
| Staff and roles | `Staff.dc.html` | owner | Staff with role chips and last active, pending invites, invite panel with role descriptions | Invite, Change roles, Remove, Resend, Cancel invite |
| Pause and resume | `Controls.dc.html` | owner | Scheduled crawls and email digests, history | Pause/Resume |
| Feature settings | `Settings.dc.html` | owner | The AS-4 allowlist with human labels and descriptions | Turn on/off |
| Announcements | `Announcements.dc.html` | owner, support (draft) | Draft form with 280-character counter, live banner preview, list with status | Submit for approval, Save draft, End now |
| Audit trail | `Audit.dc.html` | owner | Filters (person, action, from, to), table, older page | Export CSV (fresh code) |
| Admin sessions | `Sessions.dc.html` | owner | Open admin sessions, this device marked | Lock now, End session, End other sessions |
| Backup codes | `BackupCodes.dc.html` | owner | Unused count, when they were made, regenerate. New codes shown once | Make 10 new codes, Copy, Download, Done |

**Data notes.** Show a field only when the API has it. Do not start collecting new personal data. The only
additions allowed:

1. `GET /api/admin/summary` returns the Needs-you counts the caller may see.
2. An optional, non-secret setting `NAUKRI247_CRAWL_SCHEDULE_IST` (for example `05:30,13:30,21:30`) gives "next
   crawl". Without it, show "last crawl ended …".
3. A coarse device label (browser family · OS family, no IP, no version) stored on admin sessions only. If this
   needs a column, use crawler migration 034 and say why in the report.
4. The `/admin/invite` route.
5. `GET /api/admin/approvals` and `GET /api/admin/approvals/{id}` include `summary`, `changes` (`{what, effect}`, first 20 plus an `N more` row), `reason`, and masked `proposedByEmail` built from existing payloads and rows (emails masked per AS-2, no new tables or columns).

If per-run job rows for New, Updated or Closed are not stored, Published changes shows the counts. It links to
Jobs filtered by the run's time window, rather than adding storage.

## AU-4 Unlock and invites

- A locked `/admin` shows only the unlock page. No page on `/admin` asks for an invite token.
- The staff invite email links to `/admin/invite#<token>`.
  - The page reads the fragment in the browser and removes it from the address bar with `history.replaceState`.
    The token is never in a URL the server or logs see.
  - The page shows the checklist, then accepts with a code.
  - Without a fragment, it shows a paste field.
  - Wrong account, or two-step off: the page says why and links to account settings.

## AU-5 Screenshot gallery (needed for the audit)

- `web/browser/admin-gallery.spec.ts` runs in the connected Worker job of the api workflow, with seeded data.
- It captures every screen in AU-3 and every state in `States.dc.html`.
- Roles: owner, catalog-only staff, and support with privacy.
- Sizes 1440×900 and 390×844, in dark and light.
- Full-page PNGs are named `<screen>-<role>-<theme>-<width>.png`. A contact sheet `index.html` links them all.
- They are uploaded as artifact `naukri247-admin-gallery-<sha>` and kept 14 days.
- The same spec asserts:
  - no sideways page scroll at 390 px;
  - no text spilling out of its card;
  - every input has a label;
  - the existing contrast checks pass.
- Seed enough rows that tables are not empty. Also capture one empty state per list.

## AU-6 Not changing

AS-1 to AS-9 behaviour, permissions, the data boundary, masking, audit and approvals all stay. The admin API keeps
its contract, apart from the AU-3 additions. Signed-out pages and the job-seeker product do not change.

## AU-7 Sidebar icons (owner, 2026-12-11)

Each section link in the sidebar and the mobile drawer starts with one line icon, in the style of the menu and crawl
icons in the design files. Group labels have no icon.

- Source: Tabler Icons (outline, MIT). The path data is inlined as SVG in the Worker bundle: no icon font, no CDN, no
  runtime fetch, no new npm dependency. The MIT notice goes in the repo's third-party notices.
- Drawing: 24×24 viewBox shown at 18 px, stroke 1.75, `currentColor`, round caps and joins, `aria-hidden="true"`,
  `focusable="false"`. The link's text stays the accessible name.
- Colour: `--muted` at rest, `--text` on hover, `--accent` on the current section. At least 3:1 against the nav
  background in both themes. Count badges stay on the right; links stay 44 px tall; labels don't wrap at 256 px.
- Map (section id → Tabler name): dashboard layout-dashboard · jobs briefcase · boards building · reports flag ·
  quarantine shield-x · staged inbox · bulk list-check · runs activity · failures alert-triangle · changes history ·
  requests refresh · lookup user-search · pilot mail-plus · privacy shield-lock · approvals circle-check ·
  profiles id · staff users · controls player-pause · settings toggle-right · announcements speakerphone ·
  audit file-text · sessions device-laptop · backup-codes key.
- A new section must come with an icon (a unit test checks every `ADMIN_SECTIONS` id).
