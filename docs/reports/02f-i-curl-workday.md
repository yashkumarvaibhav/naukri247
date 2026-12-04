# 02f-i Workday challenge stop and capacity review

2026-12-05 · `task/02f-i-curl-workday` · base `5ecc768`

## Progress

- The Go crawler now stops the entire Workday family when any tenant returns a recognized challenge.
- The curl transport and live probe were declined because their purpose was to get past the active
  Cloudflare challenge. This task sent **zero live requests** to Workday and made no connection to
  Mudit's server or Azure. The 52 Workday rows retain `paused_bot_challenge_2026-12-04`.
- The offline model uses the existing 02a, 02f-c and 02f-h receipts. A combined live run time is
  still unmeasured.

## Challenge behavior

The previous policy stopped the family only when the first request was challenged. The updated
Go transport closes the Workday family on a challenge to robots, a list, or a detail. It also
recognizes HTML challenge pages served with HTTP 200. A challenge following a robots redirect
closes the original robots host as well. The response that tripped the stop retains its HTTP
status in the challenge and wire metrics. Later tenants report `workday_challenge_stop` without
making a request. Other platforms can continue. Ordinary jobs 429 responses still follow
the existing `Retry-After` policy. [Crawler specification](../SPEC.md#4-crawler-milestone-m1)

## Seed and deduplication checks

The base seed file has 604 rows, 549 active boards and 52 paused Workday boards. It has 15 active
own-site boards across 15 paused Workday company domains, including the 12 additions in 02f-h.
Adobe's Phenom board and Citi's Radancy board share `adobe.com` and `citi.com`, respectively, with
their paused Workday boards. The 02f-h receipts record 33 India-tech postings from Adobe and 322 from
Citi. The existing Phenom and Radancy Postgres fixtures each prove that a matching requisition and
a matching normalized apply URL attach to existing Workday jobs as separate sources. The Adobe and
Citi receipts are aggregate counts. A current cross-source join for actual Adobe or Citi postings
remains unverified. [Seed roster](../../data/seed_boards.csv) · [02f-h receipts](../../data/research/02f-h/live.csv)

## Capacity against the 17,100 s deadline

The upper additive estimate uses the slower 1,135 s observed scheduled baseline, 2,117.303 s
for the original 02f-h cold runs, 3,049.835 s for the follow-up cold runs, and 390 s for the slowest
modeled Eightfold cohort. That subtotal is **6,692.138 s**. The observed scheduled baseline covered
281 boards and predates the 549-board roster. The offline calculation joined all 52 Workday hosts
to their 02a attempt counts and used the existing company-domain cohort hash. The Workday allowance
charges two seconds per historical attempt. The serial model starts at **21,968 s** and adds
`ceil(1.10 × 2 × (attempts + 1))` for each cohort, rounding once per cohort and allowing one extra
paced request and 10% reserve. Both calculations add Workday in series even though the crawler runs
separate queues. [02f-h budget](02f-h-terms-exception-boards.md#updated-scheduled-run-budget) · [02a host receipts](../../data/research/02a/live-host-results.csv)

- **05:30 IST** has 20 boards and 3,677 historical attempts. The additive estimate is **14,046.138 s**
  with **3,053.862 s** of headroom. The serial model is **30,060 s**, or **12,960 s** over.
- **13:30 IST** has 15 boards and 1,253 historical attempts. The additive estimate is **9,198.138 s**
  with **7,901.862 s** of headroom. The serial model is **24,727 s**, or **7,627 s** over.
- **21:30 IST** has 17 boards and 1,982 historical attempts. The additive estimate is **10,656.138 s**
  with **6,443.862 s** of headroom. The serial model is **26,331 s**, or **9,231 s** over.

The estimates use historical requests and partial-roster timings. Current Workday responses, warm detail
request counts, cooldowns and full-roster wall times are unmeasured. The project records Web Bot Auth
and Cloudflare verified-bot recognition in D-095 as the planned path to resume Workday coverage.

## Verification

- Local checks used `gofmt -d`, `git diff --check`, source inspection and a Python standard-library
  CSV reconciliation of the seed pause markers, company domains and cohort request receipts. The
  seed CSV is byte-for-byte identical to `5ecc768`.
- `TestWorkdayChallengeStopsFamilyOnly` exercises four cases without live requests. GitHub Actions
  passed vet, staticcheck, gosec, govulncheck, `go test -race ./...` with its Postgres service,
  the classifier and extraction checks, company calibration timings and both Linux builds on
  `984b7ff8d3d79d6a872ec8ccac5c0bcbaa9c0a5d`, the newest commit touching `crawler/` or `data/`.
  [Crawler task CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47413358715)
