# naukri247

Job search for India: collects tech job postings (India and India-eligible remote) from company career
sites and hiring systems, refreshes them several times a day, removes duplicates, and gives each user a
curated list. Website: `naukri247.tech` (not live yet).

- Agents: read [`AGENTS.md`](AGENTS.md) first.
- Task reports: [`docs/reports/`](docs/reports/).
- Crawler (Go): [`crawler/`](crawler/). Settings: [`.env.example`](.env.example).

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

Classification (CR-15) is still partial. The cache identity is in `crawler/internal/filter/model_identity.json`: model id, Hugging Face snapshot commit, prompt version (`p3` after the 01f-q candidate; not a selected model), taxonomy `2026-11-03`. `naukri247 classify version` prints it. `classify prompts`, `export`, `apply`, `record`, and `score` all use that string. `classify score` recomputes each required inference key from the current CSV and accepts a prompt file only when that file is exactly those rows for this model, one run id, and the CSV's sha256. A custom run id stays. It does not replace the dataset hash. A rules-only score is printed as `fallback` and is not a model pass. `gpu/burst.py` starts a fresh output unless `--resume` matches the run manifest, and it will not load a model without `revision` and `tokenizer_revision`. Job, source, and classify-queue writers share one transaction advisory lock; readers do not. Expiry cancels a stored job's pending queue row and clears its payload. Done, fallback, and cancelled queue rows are kept for 14 days (`naukri247 classify prune`). Pending rows and expiry fingerprints stay. Do not run `prune` or migration 005 against Azure until a later task says so.

Rolling migration 005 back is a schema change, not a binary swap. Old binaries expect `description_hash` and a status of pending, done, or fallback. Inference-key bytes are not description hashes, so do not copy them back. Cancelled rows have no old status. This was not run:

```sql
BEGIN;
TRUNCATE jobs.classify_cache;
TRUNCATE jobs.classify_queue;
ALTER TABLE jobs.classify_queue DROP CONSTRAINT classify_queue_status_check;
ALTER TABLE jobs.classify_queue ADD CONSTRAINT classify_queue_status_check
  CHECK (status IN ('pending', 'done', 'fallback'));
ALTER TABLE jobs.classify_queue DROP COLUMN absent_runs;
ALTER TABLE jobs.classify_queue RENAME COLUMN inference_key TO description_hash;
ALTER TABLE jobs.classify_cache RENAME COLUMN inference_key TO description_hash;
COMMIT;
```

`jobs`, `job_sources`, and `expired_jobs` stay as they are. `jobs.description_hash` is not part of migration 005.
