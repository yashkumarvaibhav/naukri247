# 02c-20 — Rolling onboarding runner

2026-12-06. Branch `task/02c-20-rolling-onboarding-runner`.

## Progress

- The enrollment driver is `crawler/tools/02c20/driver.py`. It plans one seed-only wave from 02c-17 checkpoint receipts and an explicit employer-identity file. Dry-run is the default.
- Fixture stubs in `crawler/tools/02c20/fixture_cmd.py` stand in for git, the crawler CI query, the Mudit remote, and coverage counts. `enroll_test.py` is the crawler workflow's first step.
- This round did not push a seed, install a seed, crawl, or call GitHub, Azure, or Mudit's server.
- The seed push no longer takes the VM crawl lock or the schedule buffer. Those checks run only before install and crawl. `git push --porcelain` must report one fast-forward or up-to-date update of `refs/heads/main`, and `git ls-remote` must then show that exact commit. A remote that already names the candidate is resumed.

## What this accepts

A board enters a wave only when all of these are true:

- The latest 02c-17 checkpoint line for that board is a successful first witness: status `ok`, a positive tech count, and outcome `confirmed_eligible_witness`. An intentional early stop may set `Truncated` on that positive witness, as the 02c-17 Workday receipts do, and the board stays eligible for the later production crawl. A raw `Board` / `Status` / `Tech` line is read the same way. A cut-off final line is ignored.
- A capped or truncated receipt with no positive tech witness, an ambiguous identity, and a policy stop stay in `review.csv`.
- The identity file has one `verified` row for that canonical key, with the employer's own name, domain, and https careers page. The careers host has to be that domain, not an ATS host.
- The route is one of the fixed twelve: Greenhouse, Lever, Ashby, Workable, Workday, Keka, Freshteam, Zoho Recruit, Eightfold, Phenom, Recruitee, Teamtailor. A Teamtailor key is the registry tenant label: the feed host with the literal suffix `.teamtailor.com` removed, so an existing regional label stays. A verified custom host uses that exact host. The route and the token must be the same `jobs.rss` URL. The Teamtailor API hosts stay out, as do a full host used as the key, a shorter label, or a different host.
- The board, employer name, and domain are not already on the current seed, and no other candidate shares them.

Duplicate, held, partial, failed, and ambiguous rows stay in `review.csv`. They are not enrolled. The default wave is 25 to 75 boards once that many are ready. A smaller ready cohort uses the existing `--min-boards` and `--max-boards` flags. The maximum stays 75. More than 75 waits for the next wave.

## What a wave does

Dry-run freezes `manifest.json` and writes `review.csv`. It does not commit, push, install, or crawl.

`--execute` resumes any open wave before planning another. The stages are seed push, exact crawler CI, live seed install, scoped crawl, and reconciliation:

1. `HEAD` and `refs/heads/main` must be the expected prior commit, and the seed bytes must be the expected prior seed. The commit's parent must be that prior commit. The commit adds only `data/seed_boards.csv` and is pushed only to `refs/heads/main`. This step does not take the crawl lock and does not look at the schedule. `git push --porcelain` must show one fast-forward, or an already up-to-date main. The driver then reads the exact id with `git ls-remote origin refs/heads/main`. Human push text is not the confirmation. If that remote id is already the candidate, the same command continues and does not push again.
2. The crawler workflow for that exact commit must be a completed successful push run. A missing, running, or failed run stops the wave. The seed is not installed.
3. On Mudit's server the driver holds `run/crawl.lock` and checks the schedule buffer, then checks `SOURCE_SHA`, and copies the checked seed into `app/02c-20-rolling-onboarding` before replacing `app/main/data/seed_boards.csv`. It writes `app/main/SEED_SHA` and does not replace the crawler binary. A held lock or a closed window waits here, after the push and its CI.
4. The crawl is only the new rows, with healthcheck URLs removed, `nice -n 19`, and a 20 minute cap. It takes the same lock and starts only when the next 05:30, 13:30, or 21:30 IST slot is farther away than that cap plus 15 minutes.
5. Reconciliation records board, company, and visible job counts before install and after the crawl. The wave stops if boards or companies do not rise by the admitted count, if visible jobs do not rise, or if the crawl merges or expires existing jobs.

Running the same command again continues an unfinished wave. A reconciled wave is not pushed a second time.

Copy the completed receipt file and the identity file into the wave state directory before the first plan, and pass those copies. The manifest stores their hashes. Verification can keep appending to the live checkpoint; that live file is not an input of an open wave. Replacing the copied inputs, the seed, or the manifest under an open wave is drift. Do not point `--receipts` at a checkpoint that is still being written.

Website deploy, API deploy, migrations, cron, and crawler binary updates are outside this driver.

## Safe activation

This is a dry-run. It does not publish.

```bash
python3 crawler/tools/02c20/driver.py \
  --receipts <02c-17-checkpoint.jsonl> \
  --identities <identities.csv> \
  --seed data/seed_boards.csv \
  --repo . \
  --prior-commit <40-hex commit of the installed seed> \
  --source-sha <deployed SOURCE_SHA> \
  --state <local-state-directory>
```

The identity CSV header is:

```text
canonical_key,employer,domain,careers_url,identity_status,platform,token,tenant,site,wd,route
```

After review, the live command is the same one with `--execute` and `--counts-command 'bash ../tools/coverage-count.sh'`. Resume is that same command. Do not add it to cron from this round.

## Expected errors

| Exit | When it stops | What to do |
|---|---|---|
| 0 | Dry-run finished, the queue is below 25, or the wave reconciled | Read `review.csv` and the manifest. A reconciled wave is not repeated. |
| 2 | The arguments are not usable | Fix the paths, bounds, or commit shape. |
| 3 | At install or crawl: inside the schedule buffer or the shared crawl lock is held. Also when the commit is not seed-only | A held lock or the schedule buffer is a wait after the seed push: the same command is the next action after the crawl or the slot. A commit that is not seed-only is an exception. Do not add a second file. |
| 4 | `HEAD`, `origin/main`, the seed hash, `SOURCE_SHA`, or the frozen manifest drifted | Exception. The checked seed was not installed. Do not overwrite the manifest or the copied inputs. |
| 5 | Crawler CI is missing, still running, or failed for the seed commit | In progress is a wait: resume with the same command after that push run is green. A failure is an exception. Do not create a second commit. |
| 6 | The push, worktree, or crawl report is ambiguous | Inspect `refs/heads/main` and the live seed before resuming. If `git ls-remote` already shows the candidate commit, the same command continues. |
| 7 | Boards, companies, or visible jobs moved unexpectedly, or the crawl merged or expired jobs | Leave the wave stopped. Do not start another wave. |

## Commands and results

`python3 crawler/tools/02c20/enroll_test.py` passed locally, then again as the first step of the task-branch crawler workflow.

Crawler Actions on `5b711e7830d703db3772a2d4d6dab5fb6498cbe7`: success. The enrollment fixtures passed, including the registry keys `teamtailor:73strings`, `teamtailor:bearingpointindia`, and `teamtailor:carcutter`, a kept regional label, an exact custom host, and rejection of API, decoy, and conflicting hosts. https://github.com/yashkumarvaibhav/naukri247/actions/runs/47648073110

That run is `crawler (task)`, because this commit is on a task branch. A later `--execute` push to main is gated on workflow `crawler.yml` for that seed commit. This task-branch run does not authorize an install.

## What this does not do

It does not verify boards, contact employers, change the production seed, or dispatch a crawl. A Recruitee or Teamtailor board is eligible only when its identity row is explicitly verified and its route matches the permitted shape; this round does not approve any live row.
