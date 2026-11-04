# 03 — website preview

Date: 2026-11-04. Branch `task/03-web-preview`, from `origin/main` at `7e33044`. Worktree `naukri247-03`. This does not publish the Worker, change DNS, touch accounts, roll out Azure, crawl, or widen sources.

## What changed

A TypeScript Cloudflare Worker in `web/` serves a branded public preview of one snapshot. The review file is read only while packaging the Worker. It is not committed. GitHub Actions packages `web/fixtures/preview-snapshot.json` (14 jobs) instead.

Allowlisted review file: `../research/preview/naukri247-jobs-preview-2026-11-04.json` (override with `NAUKRI247_SNAPSHOT`).

| Check | Value |
|---|---|
| schemaVersion | 1 |
| jobs | 3,494 |
| SHA-256 | `51eac8f6f64776b7fabf84f97bcb762045446860707c49a411257006c16e45c2` |
| Snapshot exported | 2026-11-04 06:31 IST (`exportedAt` `2026-11-04T01:01:53.92181+00:00`) |
| Last full crawl finished | 2026-11-03 08:26 IST (`finishedAt` `2026-11-03T02:56:21.941665+00:00`) |
| Crawl counts | 44 boards completed, 67 unchanged, 0 failed |

The page labels those two times separately. The export is when the preview file was saved. The crawl is the last recorded full crawl. The preview does not call that a refresh of the employers.

`npm run prepare:review` writes the file only when the hash, schema, and job count all match. A salary field, a work-mode field, or any other extra field is rejected. Generated copies live in gitignored `web/data/`.

## Routes

| Route | What it does |
|---|---|
| `GET /` | Homepage. First visit shows a 1.2s intro that can be skipped and does not block the page. Returning visits and reduced motion skip it. |
| `GET /jobs` | Browse. Keyword, field, and experience filters, then pages of 20. |
| `GET /jobs/:id` | Title, company, location, experience, field, posted date, and the employer apply link when the URL is valid https. |
| `GET /accounts` | Calm note that accounts are not in this preview. |
| `POST /motion` | Sets the pause-motion cookie and returns to the homepage. |
| `POST /skip-intro` | Skips the intro. |
| `GET /favicon.svg` | Orange `247` mark. |
| anything else | Branded “that page isn’t part of this preview”. A missing job is the same kind of page. A snapshot that fails to load says the packaged list is missing. |

## Filters

The whole snapshot is filtered, then sliced into pages of 20. A match that sits past the first 20 unfiltered rows still appears on page 1 when it is the only match.

- **Field:** All jobs, Software & IT (CSE/IT), Chips & Electronics (ECE). These are role groups, not degree rules. `cse`, `cse-it`, and `ece` are accepted aliases. A job with both domains is in both groups, once in each.
- **Keywords:** every word must appear in the title, company, or location. The apply URL is not searched.
- **Experience:** minimum and maximum years, whole numbers from 0 to 60. `0` is a real bound. A stated range matches when the two ranges overlap, including the shared endpoint.
- **Open-ended:** `7+ years` is from 7 upward. `Up to 2 years` is open at the bottom. A closed `4–7 years` does not match a search for 0–2, and `7+` does not match 0–2. `7+` does match 8–12 and a search for exactly 7.
- **Not stated:** both bounds null. The card says **Experience not stated**. Those jobs stay in the list unless “Include jobs that don’t state experience” is unticked. Unticking hides them even when no years are entered.
- **Unclear:** minimum greater than maximum. The card says **Experience range unclear**. It stays visible when no years are entered and drops out when a numeric range is set. It is not treated as unstated.
- **Bad input:** a non-integer or a value over 60 asks for whole years from 0 to 60. A minimum above the maximum asks for that to be fixed. Neither case uses the empty-results sentence.
- **No matches:** “No jobs match all of these filters right now. Try widening the experience range or adding remote jobs.” Buttons: Show all jobs, and Clear experience.

There is no match score, salary, or work mode. Location with an empty list says **Location not stated**.

An apply link is shown only for `https` URLs with a public host and no username or password. `javascript:`, `http:`, and embedded credentials get “This preview doesn't have a verified employer link for this job.”

## Commands

CI (`.github/workflows/web.yml`), from `web/`:

```sh
npm ci
npm run prepare:fixture
npm test
npm run typecheck
npm run build
```

The preview code at `9e1e9e8bba7c7cab38db96120c4756e27bbfb8eb` succeeded:

https://github.com/yashkumarvaibhav/naukri247/actions/runs/41755370239

The same workflow on the report commit `ebb4fa0ca0437d41bb69c62810dde57e850b9fd9` also succeeded:

https://github.com/yashkumarvaibhav/naukri247/actions/runs/41755531449

CI does not produce screenshots. The browser was not opened on this machine.

Review packaging, still from `web/`, with the snapshot beside the repo or `NAUKRI247_SNAPSHOT` set:

```sh
npm ci
npm run prepare:review
```

`prepare:review` on the allowlisted file wrote 3,494 jobs and the hash above. A local `cf build` of that package was about 1,417 kB of script, gzip about 172 kB. CI builds the fixture instead (about 47 kB, gzip about 14 kB), so the Actions log is not the review bundle.

## Publish later

Not run. When review says to publish:

```sh
cd web
npm ci
npm run prepare:review
npm run deploy:preview
```

`deploy:preview` is `cf deploy`. Worker name `naukri247-preview`. Account `606d0096e033a770d2bf92ce8e4501b4`. `workers.dev` is on and there is no route for `naukri247.tech`.

Expected hostname: `https://naukri247-preview.<workers-subdomain>.workers.dev`

The workers.dev subdomain is the one already chosen on that Cloudflare account. This task does not look it up, does not log in, and does not change DNS. `cf` on this machine was not authenticated.
