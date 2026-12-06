# 02c-14 Recruitee and Teamtailor integration

## Progress

- Branch `task/02c-14-connector-integration` starts at audited Recruitee `d4e8c89`.
- The Teamtailor package, fixture tests and `docs/reports/02c-12-teamtailor-rss.md` come from audited `330ef0d`.
- This change fixes complete-feed validation in both readers and registers Teamtailor in dispatch, the CLI, board validation, seed validation and migration 027.
- Implementation commit `9852878693502621debfd65cb66c4bb05168c4f1`.
- Crawler Actions passed on that commit. Job `crawler / test` finished in 3m43s. [Run 47634557082](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47634557082).
- API Actions passed on the same commit, including the jobs migrations. Job `api / accounts` finished in 15m49s. [Run 47634557262](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47634557262).
- No live feed, board enrollment, production write, merge or deployment.

## What changed

Recruitee still reads one employer document at `GET https://{company}.recruitee.com/api/offers.xml` through the shared HTTP client. The decoder now reads the whole body. Trailing non-whitespace text, a second root, or malformed bytes after a valid `<offers>` element fail the board. A comment or whitespace after the root does not.

`published` remains the only open status. `closed` and `draft` stay out of the open set because the offer element names that status, including when the word is capitalized. Any other status, including `archived`, `internal`, `pending` and `open`, fails the whole document. An `<offers>` element with no offer children is still a failure, so an empty shell does not clear stored jobs. A document whose offers are all `closed` or `draft` is a complete observation with an empty open set.

Teamtailor reads `https://{host}/jobs.rss` or `https://{host}/{locale}/jobs.rss` with `offset` and `per_page=100` on that same path. It uses the shared client, the honest user agent, robots, a one-second host gap and no redirects. It does not call `api.teamtailor.com`. The decoder rejects trailing text and a second root instead of keeping the last root. Exactly one `channel` is required. An empty channel counts as a complete list only when it has a title. A second channel, a blank title on an empty channel, or a channel that has a description and no title fails the page.

The crawler switch, `naukri247 crawl --platform`, and `seeds verify` accept `teamtailor`. `--career-pages` is passed through and the reader still caps a board at 50 pages. Seed and `Board.Valid` accept only the public feed URL, with tenant, site and Workday fields empty. Teamtailor is not on the empty-portal failure list: a titled empty channel is complete, and the reader rejects the untitled shell before the crawler can treat it as a vacancy list.

Migration `027_platform_teamtailor.sql` adds `teamtailor` to `boards_platform_check` and repeats every platform from migration 026, including `recruitee`. Migration 026 is not edited. There is still no migration 025. `data/seed_boards.csv` is unchanged.

`TestRecruiteeCrawlClosesOnlyACompleteDocument` stores the fixture, records one absence when the first open offer becomes `closed`, then checks that HTTP 401, HTTP 429, a challenge, truncated XML, an empty shell, an `archived` status, trailing text, a second root and an off-host link do not change `missed_runs`, do not expire a row, and do not move `last_ok_at`. A later complete document that marks that same offer `draft` expires it. `TestTeamtailorCrawlClosesOnlyACompleteFeed` does the same for a removed RSS item, then for a titled empty channel, with trailing text, a second root, two channels and an untitled channel left in between.

## How to run

GitHub Actions is the check. A push to `task/**` that changes `crawler/**` runs `.github/workflows/crawler-task.yml`. A push that changes `crawler/internal/store/migrations/**` also runs `.github/workflows/api-task.yml`, which applies the crawler migrations.

This round does not call a live Recruitee or Teamtailor host.

## Commands and results

`gofmt -w` on the edited Go files. The proving runs are the two Actions workflows on `9852878693502621debfd65cb66c4bb05168c4f1`.

Crawler Actions: success. Vet, staticcheck, gosec, govulncheck, `go test -race`, the classifier benchmark, the extraction sample, company calibration timings, and linux/amd64 and linux/arm64 builds passed. https://github.com/yashkumarvaibhav/naukri247/actions/runs/47634557082

API Actions: success. The schema steps `Crawler login applies jobs migrations and published views`, `API suites and fresh schema migrations`, and `Prove app migrations and jobs isolation as API login` passed, and the rest of the workflow passed with them. https://github.com/yashkumarvaibhav/naukri247/actions/runs/47634557262

## Remaining validation

- No employer feed was requested. No row was added to `data/seed_boards.csv`. Production was not migrated. The branch is not merged.
- An `<offers>` document with zero offer elements still fails the board. That cannot tell a genuinely empty employer board from an empty shell.
- A Recruitee status other than `published`, `closed` and `draft` fails the board. A live feed that uses another real inactive status would need that status added before those rows can close jobs.
- A Teamtailor channel with items and no title is still accepted. Only an empty list requires the title.
- Standing permission to enroll either platform is still not granted. The 02c-9 sample and the 02c-13 directory are not an enrollment list.
