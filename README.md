# naukri247

Job search for India: collects tech job postings (India and India-eligible remote) from company career
sites and hiring systems, refreshes them several times a day, removes duplicates, and gives each user a
curated list. Website preview: `naukri247.tech`.

- Agents: read [`AGENTS.md`](AGENTS.md) first.
- Task reports: [`docs/reports/`](docs/reports/).
- Crawler (Go): [`crawler/`](crawler/). Settings: [`.env.example`](.env.example).
- API account core (Java/Spring Boot): [`api/`](api/README.md), CI only; deployment pending.
- Website preview: [`web/`](web/). Live at `naukri247.tech`.

## Crawler

From a machine that may run tests (GitHub Actions does this; the laptop does not):

```bash
cd crawler
export DATABASE_URL='postgres://naukri247:naukri247@localhost:5432/naukri247?sslmode=disable'
go test -race ./...
go build -o naukri247 ./cmd/naukri247
./naukri247 migrate
./naukri247 crawl --limit 2
./naukri247 stats
./naukri247 seeds verify
```

On Mudit's server, stay inside `~/Crypto_Paper_2/naukri247/`. From the laptop repo root:

```bash
scripts/mudit_run.sh build
scripts/mudit_run.sh crawl
```

That sources `env.sh`, builds with the Go toolchain in `go/`, and reads `config/crawler.env`. Live crawls use `nice -n 19`. CI (`.github/workflows/crawler.yml`) runs vet, staticcheck, gosec, govulncheck, and `go test -race` against Postgres 18.

For new-board proposals, a witness alone cannot qualify a board. Full verification uses
`seeds verify --count-tech`. Its optional `--keep` file contains candidates only. Use
`naukri247-discover promote` with the current seed roster and schedule baseline for the offline
proposal and review ledger. See [admission rules and evidence](docs/reports/board-admission-quality.md).

Coverage expansion adds Workable's public widget and bounded schema.org JobPosting career-page discovery.
`seeds verify --report results.json` preserves discovery provenance and requires an India tech witness;
`crawl --report run.json` records per-host HTTP attempts/304s plus merged-source counts.
For JSON-LD, `--career-pages N` caps pages per host across all its seeded paths (default 100, hard cap 200).
Capped or malformed observations cannot advance expiry misses. The new seed list has 138 boards;
verification is not a refreshed job-total measurement. See [the 02a report](docs/reports/02a-wider-coverage.md).

**02a live measurement:** the owner approved jobs-schema migrations 006/007 under D-058; both were
applied and confirmed with read-only counts. One full run finished with 4,757 stored canonical jobs
(3,861 backed by complete successful observations). The latest instruction cancelled the repeat;
no scheduler was installed. See the report for attribution, errors, resource receipts and freshness limits.
Remote 02a builds use the isolated `~/Crypto_Paper_2/naukri247/app/02a/` copy; tests remain CI-only.
