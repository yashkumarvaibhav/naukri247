# Good matches in daily job alerts

**Progress:** Complete on `task/alert-good` (code SHA `dfe4167d0bf05effac6f84d2ecc825b26203b854`, `web/` unchanged since `4278452e5deb34afd45a1354ec14460a040d8603`). All CI checks passed; no local tests, migrations, crawler changes, new dependencies or new settings.

## What changed

- **Selection (`AlertPublisher.scan`).** Collects Strong (`80%`+) and Good (`60%–79%`) matches after the existing hard filters, minimum percent, date, hidden/not-interested and LJ-15 group rules. Strong takes priority; Good fills only the remaining slots up to `DIGEST_LIMIT` (20), highest percent first, and unplaced Good matches are dropped because Good never stops the scan or holds back `covered`. Only 20 unique Strong matches stop early and set `covered`. A judge-moved Strong match stays out, and only formula-Strong matches add judge requests or defer a mail. If a group holds both Strong and Good, the Strong opening wins; Good-only mails are sent and zero matches send nothing. Daily per-person/site limits, retries, checkpoint and budget are unchanged.
- **Copy and templates.**
  - `BrandedMails.java`, `resources/mail/job-alert.{html,txt}`, `resources/mail/job.{html,txt}`: subject and heading read e.g. `"3 new Strong matches"`, `"1 new Good match"`, or `"3 new Strong and 4 new Good matches"`; intro explains only the band(s) present (`"A Strong match is 80% or more."`, `"A Good match is 60% to 79%."`, or both joined with `, `); each job shows percent and band (stacked in HTML with `width="96"` and `white-space:nowrap`, `"84% · Strong match"` / `"71% · Good match"` in plain text), best match first. No new colour or image.
  - `AlertPublisher.text`, `ResendEmailSender.sendDigest`, `job-alert.{html,txt}` footer, `web/src/account-settings.ts` and `web/src/alerts-off.ts`: `"new Strong matches"` → `"new Strong or Good matches"`.
- **Tests and docs.** Updated `BrandedMailsTest`, `MailRequestsIntegrationTest`, `AlertPublisherIntegrationTest`, `mail-approved/job-alert.{html,txt}`, `mail-requests-before-branding.json`, `digests-before-meaning.json`, `web/src/alerts-off.test.ts`, `web/browser/branded-emails.spec.ts` (16 → 18 mails), `docs/SPEC.md` (AL-2, AL-4) and `docs/TRACEABILITY.md`. Added integration tests for 5 Strong + 30 Good (Good first) plus next day after dropped Good, Good-only without judge delay + moved Strong beside Good, no matches, mixed LJ-15 groups (both orders), and 300 new jobs (> `SCAN_LIMIT`).

## Privacy and copy notes

- `web/src/legal.ts` was left unchanged as requested. Neither `web/src/legal.ts:82` (`"Your email and the job digest"`) nor `web/src/render.ts:782` (`"the digest of public job listings"`) says alert mails hold only Strong matches; mentions of Strong matches in `legal.ts` refer to the AI match judge, which remains Strong-only.
- Out of scope (not edited): `web/src/landing.ts:402-406` and `docs/UX-SPEC.md:643,658` still say `"new Strong matches"`.

## How to run and verification

No local test suites were run; local checks were `git diff --check` and line-length checks only. Run via GitHub Actions on `task/alert-good`:

- **`api (task)` run `53239547730`** on `dfe4167d0bf05effac6f84d2ecc825b26203b854`: **success** — all 6 jobs green (`core`: 424 tests, 0 failures, 0 errors, 0 skipped; `browser-dev-mobile`, `browser-dev-desktop`, `browser-prod-mobile`, `browser-prod-desktop`, `browser-ordered`).
- **`web (task)` run `53236554083`** on `4278452e5deb34afd45a1354ec14460a040d8603` (identical `web/`): **success** (`preview`, `release-gate-probe`).
- **Screenshots:** artifact `naukri247-branded-emails-dfe4167d0bf05effac6f84d2ecc825b26203b854` (ID `18442349153`, 8,425,750 bytes) contains `branded-mail-job-alert-{360,640}-{light,dark}.png`, `branded-mail-job-alert-good-{360,640}-{light,dark}.png` and `branded-mail-job-alert-mixed-{360,640}-{light,dark}.png`. Spot-checked all three variants visually across 360/640 and light/dark: clean single-line band labels, no overflow, unchanged palette.
- Earlier failed runs fixed on branch: `53236553632` (`4278452e`, new `BrandedMailsTest` absent-band assertion matched shared footer), `53236746379` (`7f5e68f5`, missing `vectors.refresh()` in new moved-Strong test), `53238194575` (`80656fbf`, first fixture account's midnight-IST check preempted the deferred account; unrelated `JobVectors` scheduler race in `MatchingJobsIntegrationTest:4093`, green in `53236746379` and `53239547730`).
