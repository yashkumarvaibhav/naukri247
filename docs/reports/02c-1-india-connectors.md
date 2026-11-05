# 02c-1 — India hiring-system connectors (Keka, Darwinbox, Zoho Recruit, Freshteam)

## Progress / resume point

2026-11-06. Branch `task/02c-1-india-connectors`, base `a9dc4aa` (02a head). **PAUSED by owner decision (2026-11-06):
coverage work moves to after the MVP launch steps.**

- **Done:** read the docs; probed each system's public signed-out careers feed on Mudit's server (one request per
  URL, honest UA, robots checked, polite client); found and wrote down the endpoints, fields and blockers per system
  (below). No product code, tests, fixtures, seeds, SPEC or TRACEABILITY changes yet. This report is the only commit.
- **Left (in order):** (1) implement the four connectors (`keka`, `darwinbox`, `zohorecruit`, `freshteam`), following the
  design notes below; (2) small sanitised fixtures + unit tests (parsing, paging, India filter, job type, apply URL,
  bad responses); (3) CI green; (4) on Mudit's server, verify ≥5 real boards per system with India tech jobs, record jobs /
  India tech jobs / job-type split / runtime; (5) add the verified boards to `data/seed_boards.csv` with `how_found`;
  (6) SPEC CR-1 and TRACEABILITY updates; (7) final report and exact-SHA CI.
- **Running:** nothing. No process of this task runs on Mudit's server. 02a's measurement job was not touched.
- **On Mudit's server (all inside `~/Crypto_Paper_2/naukri247/`):** `app/02c-1/` (rsync copy of `crawler/` + `data/`,
  no git credentials), `bin/naukri247-02c-1-inspect` (the existing `naukri247-inspect` built from this branch),
  `out/02c-1/` (~14 MB: probe response bodies, Wayback CDX and Common Crawl index lists). No database access, no crontab,
  nothing written outside that folder.
- **Rebase note:** the jobs schema's platform CHECK (migration 007) still lists only the seven old platforms. Store
  tests for the new platform names need 02b's open-ended platform change (rebase onto 02b first), or a test-only
  constraint change. Don't add a migration here.

## Findings per system (probes 2026-11-06, Mudit's server)

How the endpoints were found: the public careers pages' own HTML and scripts, plus archived browser captures listed by
the public Wayback CDX index. No logins, no keys, no cookies, no browser, honest UA
`naukri247-bot/<version> (+https://naukri247.tech/bot)`. Counts below are single probe responses, **not** verification results.

### Keka — public JSON, full descriptions inline (best of the four)

- robots on `{tenant}.keka.com`: `User-agent: *` · `Disallow: /` · `Allow: /careers` · `Allow: /careers/`. The careers
  page template under `/ats/documents/…` is disallowed and not needed.
- **List:** `GET https://{tenant}.keka.com/careers/api/jobs/default/active` → 200, JSON array, no paging, no ETag seen.
  Fields: `id`, `title`, `description` (full HTML), `excerpt`, `departmentName`, `jobLocations[]` (`name`, `city`, `state`,
  `countryCode`, `countryName`), `jobType`, `experience` (free text: `5+`, `5 - 7 Years`, `3- 5 yrs`, `4 to 6`, `1.5+ years`,
  `15`), `jobNumber` (requisition id, not always present), `salaryRange`, `publishedOn` (ISO), `skillNames[]`.
- `jobType`: `1 = Part Time`, `2 = Full Time` (from the public careers script `cdn.keka.com/careers/v/2026/scripts/app/app.min.js`;
  `cdn.keka.com/robots.txt` answers 400 = no rules). There is **no internship value**, so internships must come from the
  title/description. Don't let the coarse `Full Time` override an "Intern" title.
- Company info: `GET /careers/api/organization/default/careerportalinfo` (name, portal settings).
- Job page / apply URL: `https://{tenant}.keka.com/careers/jobdetails/{id}` (200 HTML with the apply form).
- Probed: coditude 14 jobs (Pune), casepoint 8 (Surat), techdome 29 (Hyderabad/Indore/Mumbai/Noida, 1 part-time),
  avizva 3 (2 India, 1 US), pennanttech 5 (Hyderabad).
- Discovery: Common Crawl `CC-MAIN-2026-43` + `-39`, `*.keka.com`: 3,268 URL rows, **305 hosts** (`out/02c-1/cc-keka.com.jsonl`).

### Darwinbox — public JSON, but many tenants are behind Cloudflare bot protection

- Careers HTML for our honest UA is a meta-only shell with no scripts (`/ms/candidate/careers`,
  `/ms/candidatev2/main/careers/allJobs`). The API paths come from archived browser captures (Wayback CDX).
- **List:** `GET https://{tenant}.darwinbox.in/ms/candidateapi/job?page=N&limit=L` →
  `{"status":"success","message":{"jobscount":34,"jobs":[…]}}`. Weak ETag offered (`W/"…"`). `limit=50` accepted.
  Fields: `id`, `title`, `department`, `emp_type` (`Full Time`…), `experience_from_num`/`experience_to_num` (years, strings),
  `officelocation_show_arr` and `tool_tip_locations[]` (`"Area - City, State, Country"`), `job_posting_on` (Unix seconds),
  `created_on`, `functional_area`.
- **Detail:** `GET /ms/candidateapi/job/{id}` → `message.job[0]`: `jd` (entity-escaped HTML: unescape first, then
  HTML → text), `experience` (`3 - 5 Years`), `experience_from_num`/`to_num` (**months** here: 36/60), `is_remote`,
  `internal_job_code` (requisition), `salary_min`/`salary_max`/`salary_currency`, `officelocations_without_area[]`,
  `emp_type`, `emp_sub_type_name`.
- Apply URL to confirm: `https://{tenant}.darwinbox.in/ms/candidatev2/main/careers/jobDetails/{id}` (the most-captured job-page form).
- Tenant outcomes, one request each: **arvind 200** (34 jobs); **1mg, gommt, capitalfloat, emeritus, cliqonnect → 403
  Cloudflare "Attention Required"** (bot protection: stop the board, no workaround); swiggy, hdfcbank-onehr,
  betterplace → 500 `Error while getting tenant info` (also with `companyId=main` and `/job/alljobs`; probably no longer
  on Darwinbox); hrmsashoka, games24x7 → robots treated as disallowed.
- **robots needs a decision:** tenant `robots.txt` redirects to `/user/login` and then to the company's SSO (Microsoft or
  Google sign-in). The shared client follows robots redirects across hosts, so the result depends on where the chain
  ends: a 200 sign-in HTML page parses as "no rules" (arvind = allowed), while longer chains end as disallow-all.
  Proposal to confirm: treat a robots fetch that ends on another host's sign-in page as "no robots.txt published" (no
  rules), or conservatively skip such tenants. Either way it must be consistent.
- Discovery: Wayback CDX gave **103 tenant hosts** (`out/02c-1/dbx-hosts.txt`, many tech companies: affle, airtel,
  atherenergy, bharatpe, cars24, codingninjas, delhivery, highradius, latentview, moglix, moneyview, pixxel, porter,
  rapido, timesinternet, unacademy, upgrad, vedantu, zeta, …); Common Crawl 27 hosts. Expect a low share to be reachable.

### Zoho Recruit — job JSON embedded in the public careers HTML

- robots: allows `/jobs`, `/jobs/*`, `/careers`, `/recruit/Portal.na`, `/recruit/ViewJob.na`, `/recruit/PortalDetail.na`,
  `/recruit/downloadrssfeed`, `/recruit/sitemapfeed`, …; `Disallow: /` for the rest, so the `/recruit/v2/…` APIs are off limits.
- **List:** `GET https://{tenant}.zohorecruit.{in|com}/jobs/Careers` → HTML, **1.7–3.6 MB** (mostly inline scripts), with
  `<input type="hidden" … id="jobs" value="[…]">` (entity-encoded JSON array), plus `pageJson` and `moduleMeta` inputs.
  Attribute order varies and values can contain a raw `>`, so use the HTML tokenizer (`golang.org/x/net/html` is already a
  dependency), not a regex.
- Job fields (tenants choose which ones are shown): `id`, `Posting_Title`, `Job_Opening_Name`, `City`, `State`, `Country`,
  `Remote_Job`, `Job_Type` (`Full time`…), `Job_Description` (rich text, appears complete), `Date_Opened` (`YYYY-MM-DD`),
  `Work_Experience` (`1-3 years`) when shown, `Industry`, `Salary`, `Currency`, `Publish`, `Keep_on_Career_Site`.
- Job page / apply: `https://{host}/jobs/Careers/{id}/{Title-Slug}?source=CareerSite` → 200. No detail call needed.
- `/recruit/downloadrssfeed` without parameters redirects to Zoho sign-in → not usable.
- Tenants: radcube.zohorecruit.in 32 jobs (all Full time, India); addmatrix.zohorecruit.in 1; 2coms.zohorecruit.in
  large (3.6 MB, jobs input present, not counted yet); indiumsoft.zohorecruit.com has the page structure with a jobs
  block but **no `jobs` input** (probably zero published jobs; unconfirmed); blazeclan.zohorecruit.in → 200 **error
  page** (portal off: must fail, not "zero jobs"); stackand.zohorecruit.com → body timeout at 30 s.
- Discovery: Common Crawl `*.zohorecruit.com` 1,215 rows / 367 hosts; `*.zohorecruit.in` one crawl answered 502, the
  other gave 43 rows (retry later).

### Freshteam — HTML list + JSON-LD job pages; many tenants are gone

- robots: `Allow: /jobs`, `Allow: /.well-known/assetlinks.json`, `Disallow: /`. The embed widget's
  `/hire/widgets/jobs.json` is **disallowed**, so only `/jobs` and `/jobs/{id}/{slug}` can be used.
- **List:** `GET https://{tenant}.freshteam.com/jobs` → server-rendered job cards:
  `<a href="/jobs/{id}/{slug}" data-portal-location="Bengaluru, India" data-portal-job-type="2" data-portal-remote-location=false>`,
  `.job-title`, a truncated `.job-desc`, and `.location-info` (`City<br/>Full Time`). The department comes from the
  enclosing `<li data-portal-role>` `h5`. Job-type filter options seen: `2 = Full Time`, `3 = Internship`. No ETag.
- **Detail:** `/jobs/{id}/{slug}` has a schema.org `JobPosting` JSON-LD (title, entity-escaped HTML description,
  `datePosted` `2025-11-22 12:09:35 UTC`, `employmentType` `FULL_TIME`, `remote` `"false"`, `jobLocation`). Detail calls are
  bounded: only for new India postings that are kept or ambiguous (CR-3).
- Tenants: live are creditsaisonin-talent (59 jobs, Indian locations), cashflo-talent (34), anblicks-talent, anaxee,
  amberstudent, avomind, cometchat. Gone: codvo-team, alphanumeric, antino, appsforbharat answer **HTTP 200 with an
  889-byte "We couldn't find …" page** (must fail, not "zero jobs"); cogoport-team and casepoint answer 500.
- Discovery: Common Crawl 186 hosts; Wayback CDX list in `out/02c-1/ft-cdx.txt`.

## Design notes for the implementation (not built yet)

- Platform names: `keka`, `darwinbox`, `zohorecruit`, `freshteam`. Add them to `platform` constants, `Board.Valid`,
  `seed.Valid`, `crawl.connector`, and the JSON-LD discovery host suffixes.
- Board identity: Keka, Darwinbox and Freshteam use the subdomain as the token. Zoho uses the full host as the token
  (`radcube.zohorecruit.in`; allow only `*.zohorecruit.{com,in,eu,com.au,jp}`) and the portal name as the site (default `Careers`).
- Structured experience: add `Posting.Experience` (text) and `extract.Input.Experience`, plus a strict
  `parse.StructuredExperience` (numbers with optional `+`/range/`to`, years/months, decimals floored, `fresher` = 0–1).
  It wins over the description, like the API's employment and workplace fields. Source is `api` in the details JSON.
- Treat a recognisable "tenant gone / portal off" page (Freshteam 889-byte page, Zoho error page, Darwinbox tenant-info
  500) as a board failure, never as zero jobs, so it can't expire stored jobs. A capped list is `Truncated`.
- Politeness: the shared client already does robots, per-host rate limits, 429/503 `Retry-After` and stop-on-403. Use
  ≤1 request/second per tenant host. Darwinbox pages with `limit=50` and stops at `jobscount` or a page cap. Use
  `If-None-Match` only where a single-response ETag exists (Darwinbox's weak ETag only when the whole list fits on one page).

## Notes

- On the laptop: one mistyped `rsync` destination briefly made a local copy of `crawler/` and `data/` in
  `~/dummy_nonexistent_check`. It was deleted at once. Small JSON/HTML probe bodies were copied to the session
  scratchpad for reading only. No builds, tests or crawls ran on the laptop.
- On Mudit's server: only `go build` of the inspect tool (`nice -n 19`, `taskset -c 0,1`, `GOMAXPROCS=2`), single-URL
  probes through it, `curl` reads of robots.txt, and a few Wayback CDX / Common Crawl index queries, run one after
  another. One empty, no-op heredoc was passed to the system `python3` by mistake. Nothing else ran.
