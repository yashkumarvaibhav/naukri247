# First-party analytics collection proposal

This is a proposal for a later round. This round does not record events, set cookies, read production data, or change the live privacy notice. A later collector would accept only the allowlisted events below.

The notice at `/privacy` says: "This site uses no advertising or analytics trackers." That sentence stays until a later round updates the notice, and that update has to happen before any analytics event is stored.

## Allowlisted event schema

A future collector accepts only these kinds:

| Kind | What the count means |
|---|---|
| `page_view` | A signed-in page was shown. No path, query, or title. |
| `search_submit` | A search was submitted. The search text is not a field. |
| `job_open` | A job was opened. No job title, company, or description. |
| `apply_click` | Apply was clicked. This is a click, not a submitted application. |
| `save` | A job was saved or unsaved. No job details. |
| `tracker_action` | A tracker control was used. No notes, referrals, or status text. |

Each event has only `event_id`, `account_id`, `occurred_at`, and `kind`. A repeated `event_id` is the same event. No other property is accepted. There is no device id, cookie id, or IP address in the schema. Anonymous visitors are out of scope.

`search_submit` records that a search happened. It does not record the words, filters, or company names. Credentials are not fields: no password, password hash, session cookie, token, authenticator code, or recovery code. Profile data is not a field: no name, email, phone, education, work, projects, skills, resume, or tracker note.

## Consent, withdrawal, and the cookieless default

The default is off, and it is cookieless. No analytics cookie is added. The existing sign-in cookie and theme preference are not analytics storage, and no third-party script is added.

The choice is a separate account preference, like email alerts, stored with the account in a later round. Creating an account does not turn it on. Turning it on is the consent. Turning it off is withdrawal: collection stops, and that account's raw analytics events are deleted. Deleting the account deletes them as well.

## Retention and where it may run

Raw events would be kept for 45 days, then deleted. That covers the 30-day active window, a 7-day return, and a short wait for a duplicate delivery. Aggregates would be counts only, with no account ids, and could be kept for 24 months. This round stores neither.

A later collector would run only on the API and Cloudflare, never on the shared crawl server. Raw events should stay out of the account backup dumps. Until the privacy notice is changed, nothing in this proposal is collected.
