# Branded emails (D-208)

## Progress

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
`redactQueryString` on, so the key belongs in the query, not in the path.

**Privacy notice mail.** Only a template and a test. No class in `src/main` names it.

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

## What could not be tested

- Real mail apps. Gmail makes its own dark colours, Outlook on Windows ignores rounded corners and web fonts. CI looks at the mails in Chromium only.
- A real one-click request from Gmail or Yahoo, and whether Resend signs the two unsubscribe headers (RFC 8058 asks for that).
- Whether Cloudflare lets a provider's one-click `POST` through without a challenge.
- A mail scanner that runs the page's script. It would turn alerts off, because the page sends the change by itself, as approved.
- Safari, Firefox, a real phone and a screen reader.
