# Match by meaning: design

## Progress

- 2026-12-25: design only, from main `77af26e`, branch `task/match-by-meaning`. No code yet. Waiting for the orchestrator's OK.

## What it does

New percent = today's percent + STEP x (cosine - ZERO), at most MOST points up or down, then limited to 0-100. The tested numbers are 125, 0.73 and 15.
The cosine compares a job vector (title, duties, requirements) with a profile vector (target roles and canonical skills).
Bands stay at 80 and 60. Unverified years still cap the band at 59. The feature is off by default and nothing new is shown on the site.

## Data

**Migration `039_job_vectors.sql`** (owned by the crawler login):

| Object | Content |
|---|---|
| `jobs.job_vectors` | `job_id` (primary key, deleted with the job), `model`, `recipe`, `text_hash` (SHA-256 of title and `description_hash`), `vector` (384 bytes, one per number, or null), `revision` (rising number, indexed) |
| Trigger on `jobs.jobs` | When `title` or `description_hash` changes, the same transaction sets `vector` to null and gives the row a new `revision`. A changed job can therefore never keep its old vector |
| `jobs.job_vector_state` | One row: time of the last finished run, published jobs, jobs with a vector |
| `jobs.published_job_vectors`, `jobs.published_job_vector_state` | Views. The API login gets SELECT on these two only |

20,000 jobs need about 10 MB in the database.

**Profile table** `api/src/main/resources/meaning-table.json`: one vector per canonical skill and per role, plus model, recipe, fit date, catalog hash and the closeness check.
The catalog has 2,563 skills, the lab table covers 1,690 of them. The first refit covers all. The file is about 1.4 MB, and git grows by about that much with each refit.
The profile vector is added up in memory for each search. It is never stored, logged or sent. I agree that the privacy page needs no change. The terms already call match scores automated estimates.

## Where the score changes

| File | Change |
|---|---|
| `Matching.java` | `scorePrepared` gets a second form with `points`. The existing form passes 0, so its result is the same as today |
| `Meaning.java` (new) | Settings, profile table, profile vector, points for one job |
| `JobVectors.java` (new) | Job vectors in memory. Loads all once in the background after start, then only rows with a higher `revision` |
| `MatchingJobs.java` | For you and All jobs pass the points. The snapshot keeps them (1 byte per job), so later pages and reasons agree with the first page |
| `MatchingJobsRead.java` | One extra small query for new revisions, in the same transaction as the jobs. The existing queries stay as they are |
| `AlertPublisher.java` | Uses the same points |
| `crawler/internal/store/job_vectors.go`, `crawler/cmd/naukri247/job_vectors.go` (new) | Command `job-vectors`: finds published jobs without a current vector, starts the model, checks and writes the answers |
| `crawler/tools/meaning/` (new) | `recipe.py` (text rules from the lab), `embed.py` (text in, numbers out, no database access), `refit.sh` |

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
- **Writing:** batches of 200 under the crawler's existing job-write lock, so it cannot deadlock with a crawl. Finished batches stay. A second copy started at the same time exits.
- **If it fails:** the crawl result is not affected, and the next run picks up what is missing.

## Refit when skills are added

`crawler/tools/meaning/refit.sh` on Mudit's server, one command, estimated under 5 minutes on GPU 0. It reads the profile catalog, makes made-up profiles with 1 to 45 skills, fits the table and writes the file for the repository.
It writes nothing if the copy is not close enough on made-up profiles it was not fitted on: average cosine at least 0.98, lowest 5% at least 0.96.
A GitHub test fails and names the skills if more than 1% of the catalog has no vector (26 today). **So the 67 new skills will turn it red until the refit is in the same branch.** Job vectors do not change in a refit.

## What happens when something fails

| Failure | Result |
|---|---|
| Switch off, or a setting wrong or missing | Today's score. No vector query runs and no vector is loaded |
| Migration missing, view not readable, vector query fails | Today's score for that request. A savepoint keeps the search itself working. The load is tried again every minute |
| API just started, vectors still loading | Today's score for all jobs until everything is loaded, never a half-loaded mix |
| One job has no vector, or its text just changed | Today's score for that job |
| A skill has no vector | It is left out. With no known skill and no role: today's score |
| Vector step dead for days | Today's score for all jobs, see the first decision below |
| Model or recipe differs between API and database | Those vectors are ignored, so today's score |
| Wrong length, broken numbers or missing answers from the model | Nothing from that batch is written, exit code 1 |

An email alert looks at each new job once. If it runs between the crawl and the vector step, that job gets today's score.

## Tests, written first, all on GitHub

- **Switch off:** a fixed set of profiles and jobs gives the same scores, order and JSON as code from `77af26e`, and no query touches the new views.
- **Switch on:** For you, All jobs and alerts give the same percent for the same job. Each failure in the table has a test.
- **Text change:** updating a title or description clears the vector in the same transaction, and the next search does not use the old one.
- **Java and Python agree:** 20 made-up profiles from the refit give the same points, at most 1 apart.
- **Limits with 20,000 jobs under `-Xmx384m`:** extra memory at most 25 MB (I expect about 11), extra time for a For you page at most 100 ms. The run also prints the time to read 9,000 and 20,000 vectors from PostgreSQL.
- **Crawler:** command and migration against PostgreSQL with a fake model, recipe tests in Python. The real model runs only on Mudit's server.
- **Lab check:** the refitted table must stay within 0.003 of the lab's right order (0.7775).

GitHub's database is faster than the live one, so the live read time stays unknown until step 4 below.

## What you do at the release

1. Release the crawler and run `migrate`. Release the API with the switch off. The order does not matter, because the API does not touch the new objects while it is off.
2. Run the first fill on GPU 0, then `job-vectors --check`. It prints jobs with, without and with outdated vectors.
3. Add the crawl line.
4. On the API server, time the read-only query for 9,000 vectors that I put in the final report.
5. After the owner's OK, set the four settings and restart the API. Compare the For you time before and after.
6. **Back:** switch to `false` and restart. Nothing has to be deleted.

## Three decisions for your OK

1. **Safety stop.** A job without a vector keeps today's percent, while most others lose a few points. If the vector step died, new jobs would slowly get an unfair lead. I propose: the feature pauses for everyone when the last finished run is older than 3 days or fewer than 90% of published jobs have a vector.
2. **Limit for missing skills:** 1% as above, or higher if the 67 skills should pass without a refit.
3. **Your hidden test again.** The refitted table is not the one you tested: it covers more skills and longer skill lists. I will put it into the lab's `./score`, so you can repeat the test before the release.
