# Match by meaning

## Progress

- 2026-12-25: design, from main `77af26e`, branch `task/match-by-meaning`.
- 2026-12-25: approved with corrections. The corrections are worked into the text below.
- 2026-12-25: built. Crawler command, migration, API, tests, SPEC MA-12 and TRACEABILITY are done, switched off.
- 2026-12-25: main `d7387fd` merged (small fixes and the stable 20,000-job setup).
- **Still open:** (1) merge main again when the 67 new skills are there. (2) Run `refit.sh` again after the new skills and commit the table. (3) Put that table into the
  lab's `./score` for the repeated hidden test.

## Results

Numbers from GitHub, 20,000 jobs in PostgreSQL, API tests under `-Xmx384m`: runs 51680118514 (time, all tests and browser
checks green), 51680118439 (crawler, green) and 51683231892 (memory).

| What | Limit | Measured |
|---|---|---|
| Extra time for a For you page, fastest of 6 each, alternating | 100 ms | 11 ms (2,244 without, 2,255 with, both with JIT) |
| All 20,000 points of one search | | 4 to 8 ms |
| Memory held with the feature on | 25 MB | 9.5 MB: 8.2 for 20,000 job vectors, 1.3 for the profile table |
| Reading vectors from PostgreSQL, best of 3 | | 9,000: 19 to 42 ms. 20,000: 19 to 41 ms. The 9,000 come first and include the warm-up |
| Load after a start, 20,000 vectors | | 0.2 to 0.5 seconds |
| Stored-job update of 400 jobs, fastest of 3 | not slower | 144 ms with and without the trigger. Still 0.45 database trips per job at first, then 0.30 |

**Profile table for today's catalog** (2,563 skills, 31 roles): on 10,000 made-up profiles it was not fitted on, the copy
has cosine 0.981 to the model on average and at least 0.962 for 95% of them. My limits are 0.98 and 0.96, so there is little
room. By number of skills: 0.984 for 1-3, 0.985 for 4-9, 0.980 for 10-20, 0.971 for 21-45. On the lab's grades it gives right
order 0.7762, the tested lab table 0.7775. 5 of 1,116 graded pairs differ by more than 3 points.

**The real model step** ran on Mudit's server with 200 lab jobs through the command's own input and output format: lowest
cosine 0.9999 to the lab vectors, on the CPU and on the GPU. 36 seconds on 8 CPU cores, 6 seconds on GPU 0.

**The flipping test** `narrowsTheFullTwentyThousandCandidatePathAfterSqlFilters`: the orchestrator found the main cause and fixed
the setup on main. PostgreSQL still had statistics from nearly empty tables, expected 20 rows and got 20,032. My first
explanation, the JIT compiler, was only part of it: in run 51676640030 it added 1.1 seconds to a 0.4-second query. It is now off in the
tests, like on the live database. My own 20,000-job test uses the new setup. For the same reason the `job-vectors` command runs
`ANALYZE` on its table at the end of each run, because the first fill turns an empty table into a full one within minutes.

## What was not checked

- The command as a whole with the real model and a real database. CI uses a stand-in model, Mudit's server had no
  database for me.
- Time and plans on the live database (B1ms) and memory on the live 1 GB server.
- The peak while the daily reload holds the old and the new vectors: about 16 MB for 20,000 jobs by arithmetic, not measured.
- More than 40,000 jobs: the API then logs a warning and keeps today's scores.
- The scheduled crawl script. I have not read it.

## Read-only timing for the live server

On the API server with the API login. The first query works today without the new tables and shows the pure transfer.
The others need migration 039 and the first fill. `psql` receives text, so it is a little slower than the API.

```sql
\timing on
\o /dev/null
BEGIN READ ONLY;
SELECT g, g, decode(repeat(md5(g::text), 24), 'hex') FROM generate_series(1, 9000) AS g;
-- all vectors at once
SELECT job_id, revision, vector FROM jobs.published_job_vectors ORDER BY revision LIMIT 9000;
-- what one search adds when nothing is new
SELECT job_id, revision, vector FROM jobs.published_job_vectors
WHERE revision > (SELECT max(revision) FROM jobs.published_job_vectors) ORDER BY revision LIMIT 2000;
-- the load after a start and once a day
SELECT job_id, vector FROM jobs.published_job_vectors
WHERE vector IS NOT NULL AND job_id IN (SELECT id FROM jobs.published_matching_jobs) LIMIT 40001;
ROLLBACK;
```

## What it does

New percent = today's percent + STEP x (cosine - ZERO), at most MOST points up or down, then limited to 0-100. The tested numbers are 125, 0.73 and 15.
The cosine compares a job vector (title, duties, requirements) with a profile vector (target roles and canonical skills).
Bands stay at 80 and 60. Unverified years still cap the band at 59. The feature is off by default and nothing new is shown on the site.

## Data

**Migration `039_job_vectors.sql`** (owned by the crawler login):

| Object | Content |
|---|---|
| `jobs.job_vectors` | `job_id` (primary key, deleted with the job), `model`, `recipe`, `text_hash` (SHA-256 of title and `description_hash`), `vector` (384 bytes, one per number, or null), `revision` (rising number, indexed) |
| Trigger on `jobs.jobs` | `AFTER UPDATE OF title, description_hash`, and only `WHEN` one of the two really differs. The same transaction then sets `vector` to null and gives the row a new `revision`, so a changed job never keeps its old vector. The stored-job update (`reextract`) names neither column, so the trigger never runs for it |
| `jobs.job_vector_state` | One row: time of the last finished run, published jobs, jobs with a vector |
| `jobs.published_job_vectors`, `jobs.published_job_vector_state` | Views. The API login gets SELECT on these two only |

20,000 jobs need about 10 MB in the database.

**Profile table** `api/src/main/resources/meaning-table.json`: one vector per canonical skill and per role, plus model, recipe, fit date, catalog hash and the closeness check.
The catalog has 2,563 skills, the lab table covers 1,690 of them. The table in the repository covers all. The file is 1.4 MB, and git grows by about 1 MB with each refit.
The profile vector is added up in memory for each search. It is never stored, logged or sent. I agree that the privacy page needs no change. The terms already call match scores automated estimates.

## Where the score changes

| File | Change |
|---|---|
| `Matching.java` | `scorePrepared` gets a second form with `points`. The existing form passes 0, so its result is the same as today |
| `Meaning.java` (new) | Settings, profile table, profile vector, points for one job |
| `JobVectors.java` (new) | Job vectors in memory. Loads all in the background after start and once a day, in between only rows with a higher `revision` |
| `MatchingJobs.java` | For you and All jobs pass the points. The snapshot keeps them (1 byte per job), so later pages and reasons agree with the first page |
| `MatchingJobsRead.java` | One extra small query for new revisions, in the same transaction as the jobs. The existing queries stay as they are |
| `AlertPublisher.java` | Uses the same points |
| `crawler/internal/store/job_vectors.go`, `crawler/internal/meaning/run.go`, `crawler/cmd/naukri247/job_vectors.go` (new) | Command `job-vectors`: finds published jobs without a current vector, starts the model, checks and writes the answers |
| `crawler/tools/meaning/` (new) | `recipe.py` (text rules from the lab), `embed.py` (text in, numbers out, no database access), `fit_table.py` and `refit.sh` |

Not touched: `crawler/internal/skills`, `crawler/internal/extract`, `web/`.

**Settings** (API environment file, a restart applies them): `NAUKRI247_MEANING_MATCH`, `NAUKRI247_MEANING_STEP`, `NAUKRI247_MEANING_ZERO`, `NAUKRI247_MEANING_MOST`.
There are no built-in numbers. If the switch is not `true`, or a number is missing or outside 0-400, 0-1 or 0-30, the feature is off. One start-up log line says so and why.

## New jobs after each crawl

Add this line to the scheduled script after the crawl command and after `source env.sh`. I have not read that script.

```sh
(cd "$N247_HOME/app/main/crawler" && NAUKRI247_ENV_FILE="$N247_HOME/config/crawler.env" nice -n 19 taskset -c 0-7 timeout 900 "$N247_HOME/bin/naukri247-crawler" job-vectors --python "$N247_HOME/venvs/vllm-cu128/bin/python") >> "$N247_HOME/logs/job-vectors.log" 2>&1 || echo "job-vectors failed, see logs/job-vectors.log"
```

- **Time:** the model step took 41 seconds for 200 jobs on 8 cores and 57 seconds on 4, start included, with 2 GB of memory (measured on 2026-12-25, server load 40). Database time comes on top.
- **First fill:** the same command with `--device cuda` on GPU 0. The lab needed about 12 seconds of model time for 8,928 jobs. On the CPU it would be about 30 minutes.
- **Writing:** batches of 200 under the crawler's existing job-write lock, so it cannot deadlock with a crawl. Finished batches stay. A second copy started at the same time exits. The command does not touch the crawl lock file.
- **Order of revisions:** the trigger and the command both take their revision numbers while holding that lock, which PostgreSQL frees only after the commit. So a lower number can never appear after a higher one. The daily full reload is the safety net.
- **If it fails:** the crawl result is not affected, and the next run picks up what is missing.

## Refit when skills are added

`crawler/tools/meaning/refit.sh` on Mudit's server, one command, about 2.5 minutes on GPU 0 (measured). Without arguments it uses the files of the checkout it lies in. It reads the profile catalog, makes made-up profiles with 1 to 45 skills, fits the table and writes the file for the repository.
It writes nothing if the copy is not close enough on made-up profiles it was not fitted on: average cosine at least 0.98, lowest 5% at least 0.96.
A GitHub test fails and names the skills if more than 1% of the catalog has no vector (25 today). **So the 67 new skills will turn it red until the refit is in the same branch.** Job vectors do not change in a refit.

## What happens when something fails

| Failure | Result |
|---|---|
| Switch off, or a setting wrong or missing | Today's score. No vector query runs and no vector is loaded |
| Migration missing, view not readable, vector query fails | Today's score for that request. A savepoint keeps the search itself working. The load is tried again every minute |
| API just started, vectors still loading | Today's score for all jobs until everything is loaded, never a half-loaded mix |
| One job has no vector, or its text just changed | Today's score for that job |
| A skill has no vector | It is left out. With no known skill and no role: today's score |
| Vector step dead for days | Today's score for all jobs while the last finished run is older than 3 days or fewer than 90% of published jobs have a vector. The API reads this state in the background, at most once a minute |
| Job deleted or hidden in the database | It never reaches the scorer, and its vector leaves the memory at the next daily reload. A job shown again after that keeps today's score until the reload after it |
| Model or recipe differs between API and database | Those vectors are ignored, so today's score |
| Wrong length, broken numbers or missing answers from the model | Nothing from that batch is written, exit code 1 |

An email alert looks at each new job once. If it runs between the crawl and the vector step, that job gets today's score.

## Tests, written first, all on GitHub

- **Switch off:** a fixed set of profiles and jobs gives the same scores, order and JSON as code from `77af26e`, and no query touches the new views.
- **Switch on:** For you, All jobs and alerts give the same percent for the same job. Each failure in the table has a test.
- **Text change:** updating a title or description clears the vector in the same transaction, and the next search does not use the old one.
- **Java and Python agree:** 20 made-up profiles from the refit give the same points, at most 1 apart.
- **Limits with 20,000 jobs under `-Xmx384m`:** extra memory at most 25 MB, extra time for a For you page at most 100 ms. The run also prints the time to read 9,000 and 20,000 vectors from PostgreSQL.
- **Crawler:** command and migration against PostgreSQL with a fake model, recipe tests in Python. The real model runs only on Mudit's server.
- **Lab check:** the refitted table must stay within 0.003 of the lab's right order (0.7775).

GitHub's database is faster than the live one, so the live read time stays unknown until step 4 below.

## What you do at the release

1. Release the crawler and run `migrate`. Release the API with the switch off. The order does not matter, because the API does not touch the new objects while it is off.
2. Run the first fill on GPU 0, then `job-vectors --check`. It prints jobs with, without and with outdated vectors.
3. Add the crawl line.
4. On the API server, run the read-only timing above.
5. After the owner's OK, set the four settings and restart the API. Compare the For you time before and after.
6. **Back:** switch to `false` and restart. Nothing has to be deleted.

## Decided on 2026-12-25

1. The safety stop: 3 days or under 90%.
2. The limit for catalog skills without a vector: 1%. The refit for the 67 new skills happens on this branch after main is merged.
3. The orchestrator repeats the hidden test with the refitted table, which goes into the lab's `./score`.
4. Bands, the minimum-match filter, Show more, the order, All jobs and the alerts all use the same final percent.
