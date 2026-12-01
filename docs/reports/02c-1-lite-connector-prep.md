# 02c-1-lite — Keka and Zoho Recruit preparation

## Progress / resume point

2026-12-01. Branch `task/02c-1-lite-connector-prep`, started at main `7ae00af`. The paused connector checkpoint is `6e7db8a` (parent migration `73e3db9`, research pause `4096e27`).

- **Done:** Keka and Zoho Recruit connectors, fixtures and tests carried onto this tree. Migration `010` sorts after `009` and only widens `boards_platform_check`. Saved Common Crawl rows normalized offline to `crawler/data/02c-1-lite/candidates.csv`. Darwinbox and Freshteam stay paused. No seed promotion.
- **Audit fixes:** the three findings in the parent `audits/02c-1-lite-connector-prep.md` are fixed in `38f0c93c6c9c610e8988358e1766ecc1038494cb`. A broken Zoho portal or an unrecognized Publish value is a board error. Saved Zoho URLs use the whole decoded path segment, so the two invented `Carri` names are gone. Crawler run `46705855145` succeeded on that SHA. The recording commit is `600ac15a2f5b96e7273059379c5eb6e38a3d2ab8`; its crawler run `46706362148` is the head the follow-up audit reviewed.
- **Connector correction:** the two findings in `audits/02c-1-lite-connector-fixes.md` are fixed in `516d6eeeefd06c521056b6ac280dfad82d614516`. An empty Zoho list is a real board only when `pageJson` has a section block with `blocktype` `jobs`, the marker in the sanitised fixture. A title is optional. An empty `detail` object is a board failure. `1 year or 6 months` falls back to the description. `1 year 6 months` and `1 year and 6 months` stay 18 months. The 709-row manifest is unchanged. Crawler run `46707528120` succeeded on that SHA.
- **Left:** the bounded verification pass below. It is not this task. The earlier docs commit records the crawler run of `bde04f727474952e7ad97075b9aeed387a8671d3`. That run is the preparation evidence. It does not cover these audit fixes.
- **Not done here:** live board requests, Mudit, database writes, deploy, merge.
- **CI:** crawler run `46694780446` on `bde04f727474952e7ad97075b9aeed387a8671d3` succeeded. See Validation.

## What changed

Carried from `73e3db9` and `6e7db8a` only the Keka and Zoho work, rebased in content onto `7ae00af` (not a git merge of the old branch):

- `crawler/internal/platform/keka` and `zohorecruit`, including the sanitised fixtures.
- Platform names, host rules, seed acceptance, crawl wiring, JSON-LD discovery suffixes (recorded, not fetched).
- `parse.StructuredExperience` and the extract path that lets a parsed source experience win over the description.
- `crawler/internal/store/migrations/010_platforms_keka_zoho.sql`.
- `crawler/data/02c-1-lite/candidates.csv`.
- `docs/SPEC.md` CR-1 note and `docs/TRACEABILITY.md`.

`009_published_jobs.sql` is unchanged. `data/seed_boards.csv` is unchanged. No Darwinbox or Freshteam package was added.

## Source rules checked against the paused research

Research date 2026-11-06, report at `6e7db8a`. No new requests were made.

| Rule | Keka | Zoho Recruit |
|---|---|---|
| Route | `GET https://{token}.keka.com/careers/api/jobs/default/active` | `GET https://{token}/jobs/{portal}` |
| Host | one lower-case label plus `.keka.com` | one lower-case label plus `.zohorecruit.com` or `.zohorecruit.in` |
| Robots | tenant file allows `/careers`; the list path is under that prefix | allows `/jobs` and `/jobs/*`; `/recruit/v2` is disallowed and is not called |
| Paging | none; over 5,000 jobs sets `Truncated` | none; same cap |
| Rate | at most one request per second per host, and never looser than Crawl-delay | same |
| 403 | shared client returns `ErrForbidden`; the board fails | same |
| 429 / 503 | shared client honours `Retry-After` and then `ErrRetriesExhausted`; a `[]` or HTML body is not an empty board | same |
| Closed tenant | HTTP 200 that is not a JSON array is an error | HTTP 200 without both `pageJson` and `jobs` is an error |
| Empty list | a real `[]` is an empty board | a real `[]` is an empty board only when `pageJson` has a `detail.section.data` block with `blocktype` `jobs`. A missing title is allowed. An empty `detail`, malformed portal JSON, or a Publish value other than true, false, null or absent, is an error |
| Expiry | fetch errors call `MarkBoardFailure` and do not apply; `Truncated` does not advance misses | same |

Other Zoho data centres (`.eu`, `.com.au`, `.jp`) stay out of this lite pass. The authenticated Keka Hire API and the Zoho Recruit records API stay unused (D-004).

Reserved Keka labels are rejected before any request: `www`, `api`, `app`, `developers`, `help` (present in the saved URLs as marketing, product, OAuth docs and the help centre), plus `cdn`, `careers` and `keka` from the paused probes (`careers.keka.com` disallows its root, `cdn.keka.com` is the script host, `keka.keka.com` answers "Invalid Tenant").

`app.zohorecruit.com` and `careers.zohorecruit.com` remain candidates because the saved URLs include `/jobs/Careers`. A later pass still has to treat a non-portal page as a failure.

The shared client refuses a body over 32 MB. The probed Zoho pages were 1.7–3.6 MB, so they fit. A larger body is a board failure, not a partial list.

## Candidate inventory

Normalized offline from:

- `research/coverage/02c-1-candidates/cc-keka.com.jsonl` (3,268 lines, 304 `*.keka.com` hosts plus the apex; the paused note said 305 hosts)
- `cc-zohorecruit.com.jsonl` (1,215 lines, 367 hosts)
- `cc-zohorecruit.in.jsonl` (43 lines). The file starts with the 502 HTML page from the failed index and then the JSON rows. 17 hosts. Those rows were kept. The HTML was ignored. The index was not retried.

Output: `crawler/data/02c-1-lite/candidates.csv` (header + 709 rows).

| Set | Count |
|---|---|
| Keka tenants | 299 (304 subdomain hosts minus `www`, `api`, `app`, `developers`, `help`) |
| Zoho hosts | 384 (367 `.com` + 17 `.in`) |
| Zoho rows with an observed `/jobs/{portal}` | 317 rows, 291 hosts |
| Zoho hosts with no observed portal | 93 |
| Duplicate `(platform, token, site)` | 0 |

`url_rows` is the number of saved URL rows that produced that identity. A portal is the entire second path segment after `/jobs/`, percent-decoded once. It is kept only when that whole segment matches `^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`. A prefix of an encoded segment is not a portal. For a portal row, `url_rows` counts URLs whose decoded segment is that portal. For a no-portal Zoho row it counts every saved URL on that host. `portal_observed` is `true` only when a portal name was in a saved path. Portal spelling is kept (`Careers` and `careers` stay distinct). 20 hosts had more than one portal name, which is why Zoho has more rows than hosts.

The first normalization stopped at `%` and invented `Carri` from `Carri%C3%A8re` and `Carri%C3%A8res-Fran%C3%A7ais`. Those decode to `Carrière` and `Carrières-Français`, which do not match the portal grammar, so they are not candidates. `alsorecrutement.zohorecruit.com` stays in the file with an empty site, `portal_observed=false` and `url_rows=3`. `flipr.zohorecruit.com` / `Carrieres` and `recruteaction.zohorecruit.com` / `Careers` stay. Regenerating both platforms changed only those identities: the two `Carri` rows left, and the unknown-portal row for `alsorecrutement` was added. Every other identity kept its `url_rows`. Keka stayed at 299.

Host total 299 + 384 = 683, in line with D-067's "~680 of the ~970 candidates". The other candidates were Darwinbox and Freshteam and are not in this file.

## Audit fixes

Parent audit `audits/02c-1-lite-connector-prep.md` against `66a4bd9f7f200f3d4b7728055e72aa31e04c42ef`. No live requests.

Zoho `Parse` now requires `pageJson` to be an object with a `detail` object. Broken JSON, a missing `detail`, or a `detail` that is not an object returns an error even when `jobs` is `[]`. `Publish` accepts only `true` and `false` (either JSON type, any case). JSON `null` and a missing field stay listed. Any other value, including one bad job beside a valid job, fails the whole board. An explicit `false` still skips that job and can leave a real empty published list.

The follow-up audit `audits/02c-1-lite-connector-fixes.md` narrowed the empty-list check. A `detail` object is not enough. The sanitised fixture's careers page carries `detail.section.data[]` with `blocktype` `jobs` (`type` `jobs1`, `sysname` `jobs`). An empty jobs list succeeds only when that `blocktype` is present. `{"detail":{}}`, a title with no jobs section, an empty section list, and a section whose block is not `jobs` are board failures. A jobs section with no `advsettings.meta.title` is still a successful empty board, with an empty board name. The fixture portal with an empty list still returns "Jobs at Acme Labs".

`StructuredExperience` treats "1 year 6 months" and "1 year and 6 months" as 18 months (`Min` 1, `Max` 2, `MonthsMin` 18) and "2 yrs 3 mos" as 27 months. A range, an open-ended phrase, or an alternative that uses both units, such as "1 year to 6 months" or "1 year or 6 months", returns false so the description rules decide. A single unit is unchanged: "6 months", "18-24 months" and "5 - 7 Years" stay on the old path. The 709-row candidate file was not regenerated.

Focused regressions: `TestMalformedPortalIsNotAnEmptyBoard` (empty `detail` fails; a jobs section without a title succeeds), `TestUnrecognizedPublishIsNotAnEmptyBoard`, the mixed-unit cases in `TestStructuredExperience` and `TestStructuredExperienceWinsOverDescription` (`1 year or 6 months` falls back; `1 year and 6 months` stays 18 months), and `TestPreparedCandidateInventory` (299 Keka, 410 Zoho, no `Carri`, `alsorecrutement` unknown portal with 3 URL rows).

## Follow-up verification (not run)

This is the next pass. It is not coverage growth, and it does not write the database or `data/seed_boards.csv`.

**Bound.** Only the 709 rows in `candidates.csv`, in file order. No extra discovery, no other data centre, no Darwinbox, no Freshteam, no Common Crawl retry.

**Resume.** Append one JSON object per finished row to a checkpoint file the operator chooses: `platform`, `token`, `site`, `status`, `india`, `tech`, `truncated`, `detail`. On resume, skip a key that is already in the checkpoint. A row is finished when its one list request has succeeded, failed, or been refused by robots. Do not retry a finished failure inside the same pass.

**Request.** Honest user agent `naukri247-bot/<version> (+https://naukri247.tech/bot)`. Robots first. At most one list request per second per host. Keka: `https://{token}.keka.com/careers/api/jobs/default/active`. Zoho: `https://{token}/jobs/{site}` when `portal_observed` is true, otherwise `https://{token}/jobs/Careers` (assumption: the default portal, because no portal was in the saved URLs). Stop the board on 403. On 429/503, honour `Retry-After` and stop after the shared client's retries. A non-list HTTP 200 is a failure. A truncated list is not an expiry.

**Record.** India and India-remote tech witnesses using the existing filters. Do not promote a board from this preparation task. Promotion, if any, is a later decision after this pass.

**Assumptions.** The saved files are the whole candidate set. Hosts are lower-case. A Keka label is the tenant. A Zoho token is the full host. An unobserved Zoho portal is `Careers`. `app.zohorecruit.com` and `careers.zohorecruit.com` are included and may fail closed. The `.in` capture is incomplete relative to a full index crawl; this pass does not repair that.

## Commands

Run from the task worktree unless noted. Builds and tests were not run on the laptop.

```text
git rev-parse HEAD
git log --oneline -20 6e7db8a
git diff-tree --no-commit-id --name-status -r 6e7db8a
git diff-tree --no-commit-id --name-status -r 73e3db9
git diff 73e3db9^ 73e3db9 -- crawler/internal/platform/types.go crawler/internal/seed/seed.go crawler/internal/store/extraction_migrate_test.go
git diff 6e7db8a^ 6e7db8a -- crawler/cmd/naukri247/main.go crawler/internal/crawl/convert.go crawler/internal/crawl/run.go crawler/internal/extract/extract.go crawler/internal/platform/jsonld/jsonld.go
```

Inventory, from `research/coverage/02c-1-candidates` (read only):

```text
wc -l -c cc-keka.com.jsonl cc-zohorecruit.com.jsonl cc-zohorecruit.in.jsonl
rg -o --no-filename 'https?://[A-Za-z0-9._-]*\.keka\.com' cc-keka.com.jsonl | sed -E 's#https?://##; s/\.$//; s/.*/\L&/' | sort | uniq | wc -l
rg -o --no-filename 'https?://[A-Za-z0-9._-]*\.zohorecruit\.com' cc-zohorecruit.com.jsonl | sed -E 's#https?://##; s/\.$//; s/.*/\L&/' | sort | uniq | wc -l
```

The first CSV was built with `rg`, `sed`, `sort`, `uniq`, `diff` and `cat`. No network.

**Blocked on that pass:** `python3` (including `--version`), `perl`, `awk`, and `rm` of the two intermediate files. Those intermediates stay untracked and unstaged: `crawler/data/02c-1-lite/candidates.header`, `crawler/data/02c-1-lite/keka.csv`. `.cursor/cli.json` was not staged.

The audit regeneration used local Python only to read the three saved JSONL files and rewrite the CSV. No tests, builds or network requests.

```text
python3 /tmp/norm-02c1-fix.py
```

The script reads `cc-keka.com.jsonl`, `cc-zohorecruit.com.jsonl` and `cc-zohorecruit.in.jsonl`, skips non-JSON lines, lower-cases the hostname, and applies the same Keka and Zoho host rules as `platform.Board.Valid`. For Zoho it splits the raw path, and when the first segment is `jobs` it percent-decodes the entire second segment once. Comparison against the previous CSV was:

```text
old 710 new 709
only_old
  zohorecruit,alsorecrutement.zohorecruit.com,Carri,1,true
  zohorecruit,recruteaction.zohorecruit.com,Carri,1,true
only_new
  zohorecruit,alsorecrutement.zohorecruit.com,,3,false
skipped_segments
  1 alsorecrutement.zohorecruit.com 'Carrière'
  1 recruteaction.zohorecruit.com 'Carrières-Français'
```

## Validation

No production database, no live boards, no seed promotion, no deploy. The laptop did not run `go test`, lint, or a browser.

Evidence commit: `bde04f727474952e7ad97075b9aeed387a8671d3` (the connector, inventory and first copy of this report).

```text
gh run view 46694780446 --json headSha,status,conclusion,url,name
gh run watch 46694780446 --exit-status
```

| Workflow | Run | SHA | Result |
|---|---|---|---|
| crawler | [46694780446](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46694780446) | `bde04f727474952e7ad97075b9aeed387a8671d3` | success |

Job `test` finished in 6m4s (job id `142811649843`). Passed: `go vet`, `staticcheck`, `gosec`, `govulncheck`, `go test -race ./...`, the classifier benchmark, the extraction sample, and `linux/amd64` plus `linux/arm64` builds. The only annotation is the existing Node.js 20 deprecation notice on `actions/checkout` and `actions/setup-go`.

The same push also started `web` run `46694780602` (success) and `api` run `46694780190`. Those are not the crawler gate. Their conclusions are noted in the handoff if they had finished.

Audit-fix evidence commit: `38f0c93c6c9c610e8988358e1766ecc1038494cb`.

```text
git push origin HEAD:task/02c-1-lite-connector-prep
gh run list --commit 38f0c93c6c9c610e8988358e1766ecc1038494cb --json databaseId,headSha,workflowName,status,conclusion,url
gh run watch 46705855145 --exit-status
gh run view 46705855145 --json headSha,status,conclusion,url,name
```

| Workflow | Run | SHA | Result |
|---|---|---|---|
| crawler | [46705855145](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46705855145) | `38f0c93c6c9c610e8988358e1766ecc1038494cb` | success |

Job `test` finished in 2m0s (job id `142851663077`). `headSha` is `38f0c93c6c9c610e8988358e1766ecc1038494cb`. Passed: `go vet`, `staticcheck`, `gosec`, `govulncheck`, `go test -race ./...`, the classifier benchmark, the extraction sample, and `linux/amd64` plus `linux/arm64` builds. The only annotation is the existing Node.js 20 deprecation notice. The laptop did not run tests. The same push also started `web` run `46705855144` and `api` run `46705854979`. Those are not the crawler gate. This paragraph is a later docs commit and does not change the connectors.

The docs commit that records that run is `600ac15a2f5b96e7273059379c5eb6e38a3d2ab8`. Its crawler run is [46706362148](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46706362148). The follow-up audit reviewed that SHA.

Connector-correction evidence commit: `516d6eeeefd06c521056b6ac280dfad82d614516`.

```text
git push origin HEAD:task/02c-1-lite-connector-prep
gh run list --commit 516d6eeeefd06c521056b6ac280dfad82d614516 --json databaseId,headSha,workflowName,status,conclusion,url
gh run watch 46707528120 --exit-status
gh run view 46707528120 --json headSha,status,conclusion,url,name
```

| Workflow | Run | SHA | Result |
|---|---|---|---|
| crawler | [46707528120](https://github.com/yashkumarvaibhav/naukri247/actions/runs/46707528120) | `516d6eeeefd06c521056b6ac280dfad82d614516` | success |

Job `test` finished in 1m56s (job id `142857684214`). `headSha` is `516d6eeeefd06c521056b6ac280dfad82d614516`. Passed: `go vet`, `staticcheck`, `gosec`, `govulncheck`, `go test -race ./...`, the classifier benchmark, the extraction sample, and `linux/amd64` plus `linux/arm64` builds. The only annotation is the existing Node.js 20 deprecation notice. The laptop did not run tests. The same push also started `web` run `46707528055` and `api` run `46707528028`. Those are not the crawler gate. This paragraph is a later docs commit and does not change the connectors.

## Remaining gaps

- Live verification of the 709 candidates, then any seed promotion, is a later pass. This preparation does not add companies or jobs.
- The Zoho `.in` index capture is the failed 502 page plus the rows that followed. It was not re-fetched.
- `.eu`, `.com.au` and `.jp` Zoho hosts are outside D-067's lite scope.
- Darwinbox and Freshteam stay paused, including the Darwinbox robots-redirect question in the `6e7db8a` report.
- `010` is not applied to Azure. The orchestrator owns that.
- The docs commit that records the connector-correction run is a later SHA. Its crawler run repeats the same checks and is not new connector evidence.
