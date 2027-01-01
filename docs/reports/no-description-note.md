# Job pages without descriptions

## Progress

2027-01-01 · All 15 applicable jobs passed on `b1e65a6249ae3c3186f3e2bf4f278c0d6f7b4083`.
[Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53041559533),
[crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53041559410) and
[API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53041559440).
I ran `gh run watch 53041559440 --interval 30 --exit-status` and verified all three
with `gh run list --commit b1e65a6249ae3c3186f3e2bf4f278c0d6f7b4083 --json headSha,conclusion,databaseId`.
I inspected all four production-build [screenshots](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53041559440/artifacts/18361124140).
Mumbai, suggested experience, posting date and the linked note are visible together.

Tests first on 176ce2e40a75d540862e7e2a21dfa910e311abc8. [Web run 53041437278](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53041437278/job/164241611408)
failed in web / preview, step 8 (test). Check annotations recorded ERR_ASSERTION at
facts.test.ts line 461 and http.test.ts line 397. The old panel rendered the old
empty message and a truncation notice, and passed placeholders through.

## Decision

The crawler owns the ordered phrases in `crawler/internal/filter/description_headings.json`.
Go embeds them and the Worker imports them at build time. Both consume whole phrases
before title words and stop on the first substantive word. The same 25 empty and
27 real examples guard both implementations, including a real heading followed by
duties. No length threshold, API change, migration or list change. The Worker can
judge only the text delivered by the API (up to 20,000 characters).

The panel uses Apply's checked URL. General careers links retain the existing
lookup hint. Those panels and jobs without a safe URL show just the first sentence.
Facts and real text retain their existing formatting. The full page does not put
body text into metadata and the public share description remains the company name.

## Verification

Push the task branch to run Actions. Web runs `npm test`, typecheck, build and
browser checks. Crawler runs `TestEmptyDescription` in the filter suite. Connected
Playwright uses synthetic job 9004. In the accounts-browser artifact look for
`no-description-{dark,light}-{mobile-360,desktop-1280}.png`.
No local builds or tests, live data access or deployment.
