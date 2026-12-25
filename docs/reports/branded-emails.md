# Branded emails (D-208)

## Progress

- 2026-12-25: design, from main `f7a7a62`, branch `task/branded-emails`.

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
`redactQueryString` on, so the key belongs in the query, not in the path.

**Privacy notice mail.** Only a template and a test. No class in `src/main` names it.
