# Branded emails (D-208)

## Progress

Latest state (2026-12-25) — Pushed `task/branded-emails` with `git push origin HEAD`. All GitHub Actions runs passed on the last code commit `84efa7a0461e04e4255a1f299a2a7b1f7e358006` — [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51756684770) (27m34s), [web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51756684829) (2m38s) and [crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51756684780) (6m39s). Verified the uploaded [naukri247-branded-emails-84efa7a0461e04e4255a1f299a2a7b1f7e358006](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51756684770/artifacts/17837663710) screenshot artifact via the Actions API. Branded mail remains off by default. No local tests, real mail, PR or release.

- 2026-12-25 — Merged origin/main `418fe7a` in `130898f`. Kept both additions in TRACEABILITY. `AlertPublisher.java:319–328,412–423` passes the job signal and carries `score.score()` into the mail. `Matching.java:165–179` returns the displayed percentage first and the ranking percentage separately.
- `00cd313` isolates expiry in `web/browser/private-jobs.spec.ts:44–55`. Save signed-in state, close the jobs page, advance the server clock and open the job from that snapshot in a fresh loopback-only context. The first visit still has to redirect with the exact return path and show no job content. No product change, retry or longer timeout.
- `84efa7a` changes the line below the heading in both job-alert templates. `BrandedMails.java:117–118` selects “It fits” for one match and “They fit” for several. `BrandedMailsTest.java:187–196` checks the full sentence in HTML and plain text for one and three matches.

### Expiry evidence

API jobs [51749151510](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51749151510) and [51705852024](https://github.com/yashkumarvaibhav/naukri247/actions/runs/51705852024) both recorded the browser still at `/jobs/9001` at the old line 46. The logs establish the URL only. They do not identify the request order or prove which page body appeared.

The open jobs page can recheck the session on focus or visibility changes (`web/src/for-you.ts:541–555,357–362`). A 401 can navigate to sign-in (`web/src/panel.ts:1073`). The cookie deletion happens during sign-in bootstrap (`web/src/accounts.ts:513`, `AccountController.java:75–84`), not in `/auth/me` itself. The Worker forwards Set-Cookie (`web/src/accounts.ts:197`). With a stale cookie the job route redirects, while without a cookie it can serve the shared preview (`web/src/http.ts:670–686,800–811`). The snapshot prevents even an in-flight response from changing the cookies used for the assertion.

### Original implementation

- 2026-12-25: design, from main `f7a7a62`, branch `task/branded-emails`.
- 2026-12-25: today's requests recorded from the untouched code (`2f4e9a7`, run 51741363151, red on purpose: nothing to compare with yet).
- 2026-12-25: built, switched off. Templates, sender, mail link, page, tests and specs are in place.

## Design

**Mails.** The site sends mail from four places: `EmailCodes` (sign-up, recovery and the Account settings checks),
`AdminSuite` (staff invite, support confirmation) and `AlertPublisher` (daily digest). All of them end in
`ResendEmailSender`. Their classes, order of steps, codes, limits and delivery log stay as they are.

**Switch.** `NAUKRI247_BRANDED_MAILS`, off unless it is exactly `on`. Off takes today's code path. Before any change, a test
records each request to the provider (address, headers, subject, text) from the untouched code. The same test then
compares every later build with that recording.

**Templates.** `api/src/main/resources/mail/`: one frame and one file per mail, each as HTML and as plain text, made from the approved mock.
Three kinds of placeholder: `text` (always escaped), `link` (http or https only) and `part` (output of another template). A missing,
unused or wrongly typed value stops the mail with an error, so it can't leave with a hole in it. No library.
A test fills in the mock's own sample values and expects the approved mock back, character for character.

**Purpose.** The code mail is chosen from the stored purpose of the code. An unknown purpose is an error, not a general text.
The API also accepts step-up requests for `two_step_off` and `recovery` while two-step is off. The site never asks for these, but the
mail would go out, so both get their own text.

**Job alert.** Place, years and percent come from the row and the score the publisher already has. No new query, no other match.
If the texts of the jobs would push the mail over the limit, long titles, companies and places get cut, never a job.

**Turning alerts off.** The link holds the account number and an expiry time, encrypted and authenticated with AES-256-GCM. The key is derived
from the auth pepper for this purpose only. Nothing about the person can be read from it, and no database change is needed (V013 stays free).
- `GET /alerts/off?key=…` on the Worker draws the page without asking the API. Opening it can't change anything.
- The page's script then sends the change. Without script there is a button.
- The same address takes the mail provider's one-click `POST` (RFC 8058).
- The Worker passes the change on to `POST /api/alerts/link` with the key in the body, behind the gateway key.

**Why the key is in the query and not after a `#` as in the mock.** Without script a page can't read the part after `#`, so the button
could not work, and RFC 8058 needs an address the provider can send to. The Worker's Cloudflare logs keep the path but have
`redactQueryString` on, so the key belongs in the query, not in the path
([Cloudflare docs](https://github.com/cloudflare/cloudflare-docs/blob/production/src/content/docs/workers/observability/logs/workers-logs.mdx)).

**Privacy notice mail.** Only a template and a test. No class in `src/main` names it.

## What changed

Java files are in `api/src/main/java/tech/naukri247/accounts/`, tests in the same package.

| Point | Where | Evidence |
|---|---|---|
| 1 Every mail | `ResendEmailSender.java:38` (codes), `AdminSuite.java:664` and `:1019`, `AlertPublisher.java:201`, texts in `api/src/main/resources/mail/` | `BrandedMailsTest.theApprovedMockComesBackWithItsOwnValues` compares nine mails with the approved mock |
| 1 Real purpose | `EmailCodes.java:114` passes the stored purpose, `BrandedMails.java:61` picks the mail | `MailRequestsIntegrationTest.switchedOnEveryMail…` starts at the sign-up, recovery, step-up, admin and alert code |
| 2 Switch | `Settings.java:78` | `MailRequestsIntegrationTest.switchedOffEveryRequestIsTheRecordedOne`, ten requests, recorded from the code of `f7a7a62` |
| 3 Templates | `MailTemplate.java:101` to `:131`, links `:38`, last subject check in `Mail.java` | `BrandedMailsTest`: missing, empty, wrong and left-over values, ten refused addresses |
| 4 Job alert | `AlertPublisher.java:409`, `BrandedMails.java:79` | 20 jobs with the worst names stay below 95,000 bytes (HTML and text together) and keep every job link |
| 5 Link | `AlertLinks.java:37` and `:53`, `EmailAlerts.java:60`, `AlertLinkController.java:23`, `Security.java:78` | `AlertLinksTest`, `AlertLinkIntegrationTest` |
| 5 Page, one click | `web/src/alerts-off.ts`, `web/src/http.ts:328`, `web/src/accounts.ts:106`, headers `ResendEmailSender.java:108` | `alerts-off.test.ts`, `browser/alerts-off.spec.ts` |
| 6 Privacy mail | `mail/privacy-change.html` and `.txt` | A test makes it, another checks that no file in `src/main/java` names it |
| 7 Nothing logged or loaded | No new log line. The Worker logs the path without the query | Both integration tests search the captured output for codes, addresses, the invite and the key. The browser suite counts zero requests per mail |
| 8 Screenshots | `browser/branded-emails.spec.ts`, `.github/workflows/api.yml:398` | Artifact `naukri247-branded-emails-<sha>` |
| 9 Docs | SPEC §3, §9 AU-6, §11 AL-1, AL-4, AL-5, AL-6 · UX-SPEC U-22 · BRAND §8 · TRACEABILITY | |

The prompt calls accounts "part 3" of SPEC. Accounts are §9, so the code mails are described there and the public page in §3.

**Found by the browser suite.** Chromium named the full address of the page, key included, in its two font requests, in spite of the page's
referrer policy. A control without the fix showed it in the headers as sent (run 51745277412). The page now preloads both fonts without a
referrer (`web/src/render.ts`, `renderAlertsOff`), and the test reads the real headers of every request.

## Differences from the mock

- The off link has its key in the query (see Design), and "Account settings" links carry `?next=%2Faccounts`, as today's alert does.
  Without it a signed-out person lands on Jobs after signing in.
- Long words in job names break, otherwise a 200-letter title pushes the mail off a phone screen.
- More than three places read "Pune, Mumbai, Delhi and 2 more".
- Two code mails are new, with my wording: "Confirm turning off two-step verification" and "Confirm new recovery codes". The site
  doesn't trigger them, a direct API request can.
- Branded mails show "naukri24x7" as the sender name, unless `NAUKRI247_EMAIL_FROM` already has one.
- The page has a few texts the mock doesn't show: without script, wrong link, no connection, and "Job alerts are still off".

## How to switch on

Nothing changes until step 3. Each step needs the owner's OK.

1. Release the Worker. The mails link to its `/alerts/off` page, so it has to be there first. On its own it changes nothing.
2. Release the API with `NAUKRI247_BRANDED_MAILS` empty. No migration, V013 is unused.
3. Set `NAUKRI247_BRANDED_MAILS=on` in the API's env file and restart the API.
4. Send test mails to your own accounts first: a recovery code to Gmail, Outlook and an iPhone, light and dark.
5. For alerts, check in Gmail that "Unsubscribe" appears beside the sender and that one click turns alerts off in Account settings.

`NAUKRI247_EMAIL_ALERT_DELIVERY` still decides alone whether alerts are sent at all.

## How to go back

Empty `NAUKRI247_BRANDED_MAILS` and restart the API. The old texts are back at once. Links in mails that are already out keep working,
because neither the page nor its API address looks at the switch. An older API or Worker build can come back the same way, there is no data to undo.
After going back to an older Worker, those links open the general "not found" page until the new one returns. Changing the auth pepper makes all open links old.

## Open questions

1. Are the texts of the two extra code mails fine (see above)? Or should the API refuse those two requests while two-step is off?
2. The alert lists the best match first, as in the mock. Today's plain alert lists the oldest first. Fine?
3. `privacy-change` links to `/privacy#what-changed` and `/signin?next=%2Faccept`. The first anchor doesn't exist yet. It comes with the new notice.
4. The alert budget is still ten mails a day for the whole site (`AlertPublisher.DAILY_ATTEMPTS`). Too few if alerts become on by default.

## What could not be tested

- Real mail apps. Gmail makes its own dark colours, Outlook on Windows ignores rounded corners and web fonts. CI looks at the mails in Chromium only.
- A real one-click request from Gmail or Yahoo, and whether Resend signs the two unsubscribe headers (RFC 8058 asks for that).
- Whether Cloudflare lets a provider's one-click `POST` through without a challenge.
- A mail scanner that runs the page's script. It would turn alerts off, because the page sends the change by itself, as approved.
- Safari, Firefox, a real phone and a screen reader.
