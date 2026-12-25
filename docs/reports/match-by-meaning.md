# Match by meaning

## Progress

- 2026-12-25: design, from main `77af26e`, branch `task/match-by-meaning`.
- 2026-12-25: approved with corrections. The corrections are worked into the text below.
- 2026-12-25: built. Crawler command, migration, API, tests, SPEC MA-12 and TRACEABILITY are done, switched off.
- 2026-12-25: main `d7387fd` merged (small fixes and the stable 20,000-job setup).
- 2026-12-25: a second reader found four blocking faults and eleven others. All are answered, see "After the review".
- 2026-12-25: main `e938545` merged (67 new skills, corrected titles), profile table fitted again for 2,630 skills. It is next to `./score`
  in the lab for the repeated hidden test.
- Hidden evaluation passed. task/meaning-ready is addressing the second review.
- **Open:** review fixes, GitHub Actions verification and release with the feature off.

## Results

Numbers from GitHub at `02d4ea9` (this branch with main `e938545` and the new table), 20,000 jobs in PostgreSQL, API tests under
`-Xmx384m`, api (task) 51705892900. "Other runs" are 51704520248, 51705367640 and 51705852024 with the same API
code before the merge. None of the three is green to the end: I stopped the first after the Java suites, the second had a mistake in my test helper.

| What | Limit | Measured |
|---|---|---|
| Extra time for a For you page, fastest of 6 each, alternating | 100 ms | 27 ms (1,464 without, 1,491 with). Slowest of 6: 1,508 and 1,538. Other runs: 20 to 34 ms |
| All 20,000 points of one search | | 4 to 9 ms |
| Memory held with the feature on | 25 MB | 9.7 MB: 8.3 for 20,000 job vectors, 1.3 for the profile table |
| The same after 9,500 replaced vectors | 25 MB | 13.3 MB |
| The same while a stalled search keeps that state and a full reload builds the next | 25 MB | 21.6 MB |
| Background step, 1,900 new vectors | | 48 ms, other runs 27 to 46 |
| Full load of 20,000 vectors, after a start and once a day | | 0.3 seconds |
| Reading vectors through the view, best of 3 | | 9,000: 243 ms, 20,000: 244 ms, other runs 119 to 183 ms. The time goes into checking which jobs the site shows |
| Stored-job update of 400 jobs, fastest of 3 | not slower | 239 ms without the trigger, 247 ms with it, before the merge 125 and 123. Still 0.45 database trips per job at first, then 0.30 |

A paged list with the feature on keeps 5 more bytes per job, 0.1 MB for 20,000 jobs. At most 64 lists are kept, so at most 6.4 MB more if
every one of them had 20,000 jobs. All worst cases at the same moment would be 28 MB, normal use stays near 10.

**Runs:** at `02d4ea9`, the last commit with code, api (task) 51708722114 and crawler (task) 51708722085 are green on this branch. The same commit was
green before on the branch `task/match-by-meaning-try` (51705892900 and 51705892790). Later commits only change documents. Before the merge crawler (task) 51705367484 was green at `ae52a13`, and
the crawler did not change after that. api (task) 51705852024 at `493b799` passed all Java
suites, then one browser test failed (`private-jobs.spec.ts`: a job link after an expired login did not lead to the sign-in page). This branch does not
touch logins or that page, and the same test passed in 51705892900 and 51708722114, so I take it for an unstable test.

**Profile table for the catalog of main `e938545`** (2,630 skills, 31 roles), fitted with the same training as before: on 10,000 made-up
profiles it was not fitted on, the copy has cosine 0.9812 to the model on average and at least 0.9631 for 95% of them. The limits are
0.98 and 0.96, so there is little room. By number of skills: 0.984 for 1-3, 0.985 for 4-9, 0.980 for 10-20, 0.971 for 21-45. The table for
2,563 skills had 0.9811 and 0.9624. On the lab's grades the new table gives right order 0.7770, the one before 0.7762, the lab table 0.7775.
5 of 1,116 graded pairs differ by more than 3 points from the lab table, none from the table before. The same file is next to `./score` in the lab.

**The real model step** ran on Mudit's server through the command's own input and output format: lowest cosine 0.9999 to the
lab vectors, on the CPU and on the GPU. Times are under "New jobs after each crawl".

**The flipping test** `narrowsTheFullTwentyThousandCandidatePathAfterSqlFilters`: the orchestrator found the main cause and fixed
the setup on main. PostgreSQL still had statistics from nearly empty tables, expected 20 rows and got 20,032. My first
explanation, the JIT compiler, was only part of it: in run 51676640030 it added 1.1 seconds to a 0.4-second query. It is now off in the
tests, like on the live database. My own 20,000-job test uses the new setup. For the same reason the `job-vectors` command runs
`ANALYZE` on its table at the end of each run, because the first fill turns an empty table into a full one within minutes.

## After the review

**The rule that replaces most of the old machinery:** points belong to one version of a job's text. Every job row now brings
`text_version`, one number made from its title and description hash. A vector in memory carries the number of the text it was made
from. It counts only when both are equal. So a state in memory may be old, but it can never give a changed job its old points.

The review and the task suggested a private overlay: each search asks for newer changes and keeps them for itself. I did not
build that, because with the text version no search needs to ask. Then there is nothing to overlay, nothing to wait for and no
shared state that a search could touch. The price: a new vector counts after the next background step, within about a minute.
A changed text counts at once, as before.

| # | Finding | What was done |
|---|---|---|
| 1, 2 | Reloads and parallel searches could bring back an old vector | Only the background step changes the shared state. It reads everything it needs in one repeatable-read snapshot, builds the next state on the side and publishes it complete, one step at a time and never an older state. Searches take the published state once and never write |
| 3 | An edited job kept its old points in a list | The list remembers the text version behind each job's points. If the text changed, on any page including the first, the card shows today's score and band of its current facts. The order stays. A new vector for the same text changes nothing |
| 4 | A slow vector query cost All jobs its scores and alerts their transaction | No search, page, All jobs request or alert queries the vector tables any more. With the tables locked they answer at normal speed with the same points. The background step gives up on a lock after 2 seconds, then today's scores apply until it succeeds |
| 5 | The limit of 40,000 held only for full loads | Checked for every state before it is published, for jobs and for places of replaced vectors. Above it the feature pauses for 6 hours before it loads again |
| 6 | One changed row rebuilt a tree of all jobs | Changes are merged into the sorted arrays: 0.1 to 0.2 ms and 0.8 MB of short-lived memory for one row among 20,000. All changes of a step are merged once. Places of replaced vectors are tidied up in memory at 1.5 times the jobs. More than 2,000 changes become a full load |
| 7 | A hanging model blocked the command for good | 2 minutes for the start, 5 for each batch, 1 MB for an answer, 10 seconds for releasing the lock. Then the process is ended, finished batches stay and the next run continues |
| 8 | The model process saw the database address | It gets 12 named variables for paths, caches and threads and nothing else. Tried with the real model on the server, CPU and GPU |
| 9 | The API could read vectors of hidden jobs | The view shows bytes only for jobs the site shows and only while they belong to the current text. The row of a hidden job stays, so a text that changes in the meantime is still announced |
| 10 | Commit order rests on a lock that writers must take | No lock in the trigger. The rule is in the migration comment, and a test finds all writers of title or text in our source and follows their callers up to the lock. A writer without the lock could now delay a new vector until the daily reload, but not cause a wrong score |
| 11 | `--limit` renewed the safety stop | A run cut short prints its counts and leaves the time of the last finished run alone |
| 12 | Migration 039 could wait without end | It gives up after 2 seconds, changes nothing and says "Run migrate again when no crawl is running". The gap in the migration runner (applied but not recorded) is older and not part of this |
| 13 | A damaged profile table was only half checked | Every vector, scale and number is checked when it is read. One bad value switches the feature off until the next start, with one warning. The refit refuses a quality that is not a number |
| 14 | The switched-off feature still runs an empty step each minute | No change, as decided |
| 15 | 8 cores in the scheduled line | 2 cores, measured again. The first fill and the refit are started by hand and may use 8 |
| A | The switch-off test compared the new code with itself | 20 answers for two people and the mails of three days, recorded with the code of `d7387fd` on GitHub (run 51702329388), are now fixed data |
| B, C | No test ran two searches at once | A barrier at the SQL statement lets tests stop one search or reload at a chosen point. The two races of the review run in exactly that order |
| D | No slow or broken reads were tested | Locked tables for For you, All jobs and alerts, a connection cut in the middle of a full load, a reload during an edit |
| E | Paging never met an edited text | Title and description edits on the first and on a later page |
| F | The command was cancelled before the model ran | The model takes a batch and stays silent, then the run is cancelled or hits its limit |
| G | Memory and time only in the best case | Replaced vectors, a second full state beside a held one, searches during background steps, and a check that every timed search really used the points |

**The tests fail on the old code:** run 51703740242 has the new tests on the production code of `a75d51d`. Both races, the edited job
and both blocked-table tests fail there. The blocked alert lost its whole mail to the 3-second limit. The two tests with the recorded
answers pass there too. The crawler tests on the same old code (run 51702726236) fail for credentials, `--limit` and the migration.
My test for hidden jobs failed there because of a mistake in the test itself, so no run shows finding 9 on the old code. It is plain from
the old view, which had no condition.

## What was not checked

- The command as a whole with the real model and a real database. CI uses a stand-in model, Mudit's server had no
  database for me.
- Time and plans on the live database (B1ms) and memory on the live 1 GB server.
- More than 40,000 real jobs. The limit is tested with made-up states and with a limit of 3 jobs.
- A model process that cannot even be killed, for example one stuck in a GPU driver. The outer `timeout` does not help there either.
- The scheduled crawl script. I have not read it.

## Read-only timing for the live server

On the API server with the API login. The first query works today without the new tables and shows the pure transfer.
The others need migration 039 and the first fill. `psql` receives text, so it is a little slower than the API.

```sql
\timing on
\o /dev/null
BEGIN READ ONLY;
SELECT g, g, decode(repeat(md5(g::text), 24), 'hex') FROM generate_series(1, 9000) AS g;
-- the background step when nothing is new, once a minute
SELECT job_id, text_version, vector, revision FROM jobs.published_job_vectors
WHERE revision > (SELECT max(revision) FROM jobs.published_job_vectors) ORDER BY revision LIMIT 2001;
-- the full load after a start and once a day
SELECT job_id, text_version, vector FROM jobs.published_job_vectors WHERE model = 'BAAI/bge-small-en-v1.5' AND recipe = 'r1';
-- what a search adds: the text versions
SELECT count(id) FROM jobs.published_matching_jobs;
SELECT count(text_version) FROM jobs.published_matching_jobs;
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
| Trigger on `jobs.jobs` | `AFTER UPDATE OF title, description_hash`, and only `WHEN` one of the two really differs. The same transaction then sets `vector` to null and gives the row a new `revision`, so a changed job never keeps its old vector. The stored-job update (`reextract`) writes the title since version 8, but clears a vector only where it corrects one |
| `jobs.job_vector_state` | One row: time of the last finished run, published jobs, jobs with a vector |
| `jobs.published_job_vectors`, `jobs.published_job_vector_state` | Views. The API login gets SELECT on these two only. Vector bytes only for jobs the site shows, a hidden job keeps an empty row |
| `text_version` in `jobs.published_matching_jobs` and `jobs.published_job_vectors` | One number from title and description hash, worked out while reading, never stored |

20,000 jobs need about 10 MB in the database.

**Profile table** `api/src/main/resources/meaning-table.json`: one vector per canonical skill and per role, plus model, recipe, fit date, catalog hash and the closeness check.
The catalog has 2,630 skills and the table in the repository covers all of them. The lab table had 1,690. The file is 1.4 MB, and git grows by about 1 MB with each refit.
The profile vector is added up in memory for each search. It is never stored, logged or sent. I agree that the privacy page needs no change. The terms already call match scores automated estimates.

## Where the score changes

| File | Change |
|---|---|
| `Matching.java` | `scorePrepared` gets a second form with `points`. The existing form passes 0, so its result is the same as today |
| `Meaning.java` (new) | Settings, profile table, profile vector, points for one job |
| `JobVectors.java` (new) | Job vectors in memory. One background step a minute loads all after the start and once a day, in between only rows with a higher `revision` |
| `MatchingJobs.java` | For you and All jobs pass the points. The snapshot keeps them (1 byte per job, 4 for the text version), so later pages and reasons agree with the first page |
| `MatchingJobsRead.java` | With the feature on, the existing queries also select `text_version`. No extra query. With it off they stay as they are |
| `AlertPublisher.java` | Uses the same points, from memory |
| `crawler/internal/store/job_vectors.go`, `crawler/internal/meaning/run.go`, `crawler/cmd/naukri247/job_vectors.go` (new) | Command `job-vectors`: finds published jobs without a current vector, starts the model, checks and writes the answers |
| `crawler/tools/meaning/` (new) | `recipe.py` (text rules from the lab), `embed.py` (text in, numbers out, no database access), `fit_table.py` and `refit.sh` |

Not touched: `crawler/internal/skills`, `crawler/internal/extract`, `web/`.

**Settings** (API environment file, a restart applies them): `NAUKRI247_MEANING_MATCH`, `NAUKRI247_MEANING_STEP`, `NAUKRI247_MEANING_ZERO`, `NAUKRI247_MEANING_MOST`.
There are no built-in numbers. If the switch is not `true`, or a number is missing or outside 0-400, 0-1 or 0-30, the feature is off. One start-up log line says so and why.

## New jobs after each crawl

Add this line to the scheduled script after the crawl command and after `source env.sh`. I have not read that script.

```sh
(cd "$N247_HOME/app/main/crawler" && NAUKRI247_ENV_FILE="$N247_HOME/config/crawler.env" nice -n 19 taskset -c 0-1 timeout 900 "$N247_HOME/bin/naukri247-crawler" job-vectors --python "$N247_HOME/venvs/vllm-cu128/bin/python") >> "$N247_HOME/logs/job-vectors.log" 2>&1 || echo "job-vectors failed, see logs/job-vectors.log"
```

- **Time on 2 cores** (2026-12-25, server load 16 to 20): 4 seconds to start, then 27 seconds for 200 public postings from our test data
  and 48 seconds for 200 texts of the greatest length the model reads. So 900 seconds are enough for about 3,500 jobs. On 8 cores the longest
  texts took 32 seconds, on GPU 0 a normal batch took half a second. Memory is about 2 GB. Database time comes on top.
- **First fill:** by hand, the same command with `--device cuda` on GPU 0. The lab needed about 12 seconds of model time for 8,928 jobs. On 2 cores
  13,000 jobs would take 30 to 50 minutes, so without the GPU take `taskset -c 0-7` and a `timeout` of an hour.
- **Writing:** batches of 200 under the crawler's existing job-write lock, so it cannot deadlock with a crawl. Finished batches stay. A second copy started at the same time exits. The command does not touch the crawl lock file.
- **Rule for writers:** everything that changes `title` or `description_hash` or writes a vector first takes the job-write lock (247, 13). PostgreSQL frees it only after the commit, so a lower revision never appears after a higher one. The daily full load is the safety net.
- **If it fails:** the crawl result is not affected, and the next run picks up what is missing.

## Refit when skills are added

`crawler/tools/meaning/refit.sh` on Mudit's server, one command, about 2.5 minutes on GPU 0 (measured). Without arguments it uses the files of the checkout it lies in. It reads the profile catalog, makes made-up profiles with 1 to 45 skills, fits the table and writes the file for the repository.
It writes nothing if the copy is not close enough on made-up profiles it was not fitted on: average cosine at least 0.98, lowest 5% at least 0.96.
A GitHub test fails and names the skills if more than 1% of the catalog has no vector (25 today). So a branch that adds more skills than that needs the refit too. Job vectors do not change in a refit.

## What happens when something fails

| Failure | Result |
|---|---|
| Switch off, or a setting wrong or missing | Today's score. No vector query runs and no vector is loaded |
| Profile table damaged | Today's score until the next start, one warning |
| Migration missing, view not readable, vector table locked, connection lost, load broken half way | Today's score for all jobs until a background step succeeds, tried every minute. Searches never notice the failure itself |
| API just started, vectors still loading | Today's score for all jobs until everything is loaded, never a half-loaded mix |
| One job has no vector | Today's score for that job |
| A job's text changes | Today's score for that job at once, in new searches, in lists that are already open, in All jobs and in alerts |
| A skill has no vector | It is left out. With no known skill and no role: today's score |
| Vector step dead for days | Today's score for all jobs while the last finished run is older than 3 days or fewer than 90% of published jobs have a vector |
| More than 40,000 jobs with a vector | Today's score for all jobs, the next attempt after 6 hours |
| Job deleted or hidden in the database | It never reaches the scorer, and its vector leaves the memory at the next daily reload. A job shown again after that keeps today's score until the reload after it |
| Model or recipe differs between API and database | Those vectors are ignored, so today's score |
| Wrong length, broken numbers, missing or endless answers from the model, or none at all | Nothing from that batch is written, exit code 1 |

An email alert looks at each new job once. If it runs between the crawl and the vector step, that job gets today's score.

## Tests, written first, all on GitHub

- **Switch off:** the same scores, order and JSON as recorded from the code of `d7387fd`, with vectors present, and no query touches the new views.
- **Switch on:** For you, All jobs and alerts give the same percent for the same job. Each failure in the table has a test.
- **Text change:** updating a title or description clears the vector in the same transaction, and no search, page or mail uses the old one.
- **Order of events:** a barrier stops a search or a reload at a chosen SQL statement, see "After the review".
- **Java and Python agree:** 20 made-up profiles from the refit give the same points, at most 1 apart.
- **Limits with 20,000 jobs under `-Xmx384m`:** extra memory at most 25 MB, extra time for a For you page at most 100 ms. The run also prints the time to read 9,000 and 20,000 vectors from PostgreSQL.
- **Crawler:** command and migration against PostgreSQL with a fake model, recipe tests in Python. The real model runs only on Mudit's server.
- **Lab check:** the refitted table must stay within 0.003 of the lab's right order (0.7775).

GitHub's database is faster than the live one, so the live read time stays unknown until step 4 below.

## What you do at the release

1. Release the crawler and run `migrate` while no crawl runs. If it says that the table was in use, run it again. Release the API with the switch off. The order does not matter, because the API does not touch the new objects while it is off.
2. Run the stored-job update of version 8 (corrected titles) first if it is still due, because every corrected title clears its vector. Then run
   the first fill on GPU 0, then `job-vectors --check`. It prints jobs with, without and with outdated vectors.
3. Add the crawl line.
4. On the API server, run the read-only timing above.
5. After the owner's OK, set the four settings and restart the API. Compare the For you time before and after.
6. **Back:** switch to `false` and restart. Nothing has to be deleted.

## Decided on 2026-12-25

1. The safety stop: 3 days or under 90%.
2. The limit for catalog skills without a vector: 1%. The refit for the 67 new skills is on this branch.
3. The orchestrator repeats the hidden test with the refitted table, which goes into the lab's `./score`.
4. Bands, the minimum-match filter, Show more, the order, All jobs and the alerts all use the same final percent.
