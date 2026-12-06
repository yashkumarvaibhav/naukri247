# 02c-12 — Teamtailor RSS reader

2026-12-06 · `task/02c-12-teamtailor-rss` from `948fe42` · offline fixtures only

Registration, migration 027, and the complete-feed rejection of trailing content, a second root, and an ambiguous or untitled empty channel are in [02c-14](02c-14-connector-integration.md). This note is the reader as audited at `330ef0d`.

## Progress

- Added `crawler/internal/platform/teamtailor` and synthetic RSS fixtures for `/jobs.rss` and `/{locale}/jobs.rss`.
- Package tests go through the shared HTTP client. They are not wired into crawl dispatch, seed validation, or a schema migration.
- No employer credential, live feed request, board enrollment, production change, merge, or deployment.
- GitHub Actions crawler run on `a7f24bc` passed. Vet, staticcheck, gosec, govulncheck, `go test -race`, the sample checks, and linux/amd64 and linux/arm64 builds completed in 3m 9s.

## Board identity

The platform name for the later registration step is `teamtailor` (`teamtailor.Platform`). This round does not add that name to `platform.Board.Valid`.

The board token is the public careers feed URL, with nothing in tenant, site, or wd. The locale stays in the path so pagination cannot move from `/en/jobs.rss` to `/jobs.rss`.

| Shape | Token |
|---|---|
| Root jobs path | `https://{host}/jobs.rss` |
| Locale path | `https://{host}/{locale}/jobs.rss` |

`{locale}` is a lowercase language tag of two letters, or two letters, a hyphen, and two letters (`en`, `sv`, `en-gb`). The URL is HTTPS, has no user, port, query, or fragment, and is a public host. `api.teamtailor.com`, `api.na.teamtailor.com`, and `api.au.teamtailor.com` are rejected, as are LinkedIn, Indeed, and Naukri hosts.

Each page is `GET {token}?offset={n}&per_page=100` on that same scheme, host, and path. `offset` starts at 0 and advances by the number of items. The documented default page is 100. A page shorter than 100, including an empty first page, is the end of that feed. A full page is not the end. The reader does not follow a next link from the document. The RSS item already includes the description, so `Detail` does not fetch.

Mapped fields:

| Feed field | Posting |
|---|---|
| `guid` | `SourceJobID`, lowercase UUID |
| numeric id in the career path | `RequisitionID` |
| `title` | `Title` |
| `description` | `DescriptionHTML` and plain text |
| `pubDate` | `PostedAt` (`RFC1123Z` or `RFC1123`) |
| `link` | `ApplyURL`, HTTPS on the feed host, path contains `/jobs/` |
| `department` and `division` | `Department` |
| `role` | `Team` |
| `locations/location` (`name`, `address`, `zip`, `city`, `region` or `state`, `country` or `countrycode`) | `Locations` |
| `remoteStatus` | `Workplace` and `Location.Remote` |

`remoteStatus` values are `none`, `onsite`, `hybrid`, `fully` (also `full` or `remote`), and `temporary`. `none` leaves the remote flag unset. The others set the flag. An unknown value fails the page. A flag with no place is stored as one location that has the flag and no country. `filter.Decide` is not given `companyIndia`. Tests show a fully remote item and a temporary item with no place are not India-eligible, a Sweden remote item is not India-eligible, and a worldwide place still is, because the place says worldwide.

A repeated page, a page longer than `per_page`, malformed XML, an incomplete item, a non-200 status, a redirect, a robots denial, HTTP 403, HTTP 429, or a challenge returns an error and no postings. A page cap or `ShouldStop` on a full page returns `Truncated` so the list is not complete. A well-formed channel with no items is a complete empty feed.

Requests use the shared client, career mode with redirects off, the honest user agent, and a one-second minimum gap on the host. The client still checks robots before the feed.

## Registration left for the combined step

Recruitee is in progress on another branch. This round does not touch shared registration. The later step needs all of these before a seed row can be crawled:

- `crawler/internal/platform/types.go`: a `Teamtailor` constant and a `Board.Valid` case. The token is the feed URL above. Tenant, site, and wd stay empty. The default token pattern would reject the URL.
- `crawler/internal/crawl/run.go`: the connector switch. Do not add `teamtailor` to the empty-portal failure list. A valid empty RSS channel is a complete board. Errors and `Truncated` already stop expiry.
- `crawler/internal/crawl/run.go` `boardOf`, if a CLI page cap should apply.
- `crawler/cmd/naukri247/main.go`: the `--platform` list.
- `crawler/internal/seed/seed.go`: the platform allow-list.
- The next migration after `crawler/internal/store/migrations/021_platform_freshteam.sql`, adding `teamtailor` to the `jobs.boards.platform` check.
- `crawler/internal/store/extraction_migrate_test.go`: the platform name list.

No seed row is added here. Standing ingestion permission is still not granted. The 02c-9 sample is field evidence, not an enrollment list.

## Fixture cases

Synthetic documents, not copies of the Tinubu or Fabric Group responses. The shapes follow the 02c-9 field list: `guid`, `title`, `description`, `link`, `pubDate`, `locations`, `department`, `role`, and `remoteStatus`, plus the documented `division`.

| Case | What it checks |
|---|---|
| `testdata/root-jobs.rss` | `/jobs.rss`. Global id, requisition, publication date, HTML description, same-host career link, department, role, division, Sydney and Bengaluru on one hybrid job, Melbourne with `remoteStatus` none. An off-source next link is not requested. India eligibility comes from Bengaluru, not from the hybrid flag. |
| `testdata/locale-jobs.rss` | `/en/jobs.rss`. Bengaluru with `none`, Stockholm with `fully`, no place with `fully`, a worldwide place with `fully`, and no place with `temporary`. Only the India place and the worldwide place are India-eligible when company-India is false. |
| Generated full pages | Root and locale paths. Page two is `offset=100&per_page=100` on the same path. A short second page completes the list. |
| Repeated full page | The same 100 ids on the next offset is an error, not a complete board. |
| Page cap and `ShouldStop` | One full page is `Truncated` and does not request the next offset. |
| Longer than `per_page` | 101 items is an error. |
| Malformed and incomplete | Empty body, JSON, HTML, truncated XML, missing guid, non-UUID guid, missing description, script-only description, bad date, off-host link, unknown remote status, and a broken second page. |
| Empty channel | A channel with a title and no items is a complete empty list. |
| Country code and onsite | `countrycode` `IN` with no country name, and `remoteStatus` `onsite`. |
| Access and rate | HTTP 403 stops the host, HTTP 429, a challenge header even when the body is RSS, robots `Disallow`, robots HTTP 403, HTML instead of robots, HTTP 404, and a redirect off the feed. |
| Identity | API hosts, http, user info, query, fragment, a non-feed path, uppercase or long locale, LinkedIn, Indeed, Naukri, and tenant, site, or wd. `/sv/jobs.rss` and `/en-gb/jobs.rss` are accepted. |
| `Detail` | Does not fetch. |

## What this round did not do

No change under `crawler/internal/crawl`, `crawler/internal/seed`, `crawler/internal/store`, `crawler/cmd`, or `data/seed_boards.csv`. No live request to a Teamtailor host, no API key, no `api.teamtailor.com` call, and no production database or schedule change.

## How to run

GitHub Actions runs the crawler workflow on this branch. Locally, from `crawler/`:

```bash
go test -race ./internal/platform/teamtailor/
```

## Checks

Crawler workflow on `a7f24bc1f21aa94365977096663c697f906cc3ce` succeeded. The job `crawler / test` finished in 3m 9s. [Run 47624786936](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47624786936)

Passed steps: vet, staticcheck, gosec, govulncheck, `go test -race`, the classifier benchmark, the extraction sample, company calibration timings, and linux/amd64 and linux/arm64 builds. The run also reported the existing Node.js 20 deprecation notice for `actions/checkout` and `actions/setup-go`. That notice is not a test failure.
