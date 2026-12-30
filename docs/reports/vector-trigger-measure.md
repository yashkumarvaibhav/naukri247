# MA-12 stored-job update cost

## Progress

Joined d70b4aa4 and c06c0619 at f69401b3. Only TRACEABILITY conflicted. Both sections retained.
Confirmed c06c061920dcc21b0469aba0a145f73facd3a7ea run 52796642576 job 163423570220 via the Actions job logs endpoint.
TestCompanyLadderCost/ReextractWithVectors failed at 300 ms off and 731 ms on (best of three each, 6.99 s subtest). Measurement complete. Diagnostic removed.

## Join inventory

`git diff --name-only d70b4aa4 f69401b3` equals `git diff --name-only d70b4aa4...c06c0619`. All 15 paths follow. Only SPEC and TRACEABILITY differ from the incoming versions among these paths. SPEC merged automatically. The model blob is `913d2c39206f4b78c0dd04b8da07b56bd08e8006` on both sides of the import, SHA-256 `b6cd00665b6c571804104b4e37cd0f770a4d580e44bf32f12a23c353ac18cbc2`.

```
api/README.md
crawler/internal/roles/role-table.json
crawler/internal/roles/table.go
crawler/internal/roles/table_test.go
crawler/internal/roles/technical.go
crawler/internal/roles/testdata/lead-parity.json
crawler/internal/roles/testdata/role-parity.json
crawler/internal/store/job_roles.go
crawler/internal/store/job_roles_test.go
crawler/tools/roles/README.md
crawler/tools/roles/fit.py
docs/SPEC.md
docs/TRACEABILITY.md
docs/reports/role-table.md
web/browser/admin-dashboard.spec.ts
```

## Method

[Samples job](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52804244926/job/163449288903) on `54b2d15f3656b179b751b6a1b7e73c7ef05e3b5f`. One non-race Go process, one disposable Actions PostgreSQL 18 database and the same 400 synthetic jobs. Re-extract in batches of 100 after resetting extraction_version outside every timer. ALTER TABLE before each reset, even for consecutive identical modes. One enabled warm-up, then alternating off/on and on/off pairs. Eight pairs each with natural statistics, after explicit ANALYZE, then after VACUUM ANALYZE. These phases are sequential so time and accumulated writes also change. Four final pairs substitute a trigger sleeping 3 ms per title update, including equal titles. Restore the original before checking the vectors, revision sequence and firing conditions.

The timer includes the full Reextract call. The write subtotal includes SendBatch through Close, including network and all queued SQL. A second connection samples active backends approximately every 5 ms including reset. Counters are cumulative and can lag. EXPLAIN probes use representative constant keys, not captured prepared plans. The original job logged only minima. Its container log shows a shutdown checkpoint at 16:56:04 UTC before the test at 16:56:35–43 and no logged checkpoint during it.

Migration 039 watches title and description_hash. queueCoverage assigns title even on unchanged rows. The WHEN condition excludes equal values before clear_job_vector can run. This benchmark measures that path, not the cost of invalidating vectors for real text changes.

## Decision

**Cause unresolved.** The failed ratio was 2.437×. The owner reported 0.96–1.11× in 17 other runs. We reproduced neither a doubling nor a false failure from the original order or minimum selection. Leave the test byte-identical to the join, including its warm-up, three pairs, minima and 1.5× limit. Zero permanent test lines replaced. No production or migration change. A rare slowdown remains possible. These measurements cannot attribute the historical outlier or bound live latency.

| Phase | Off median ms | On median ms | On/off within pairs |
|---|---:|---:|---:|
| Natural | 527.036 | 523.207 | 0.917–1.019 |
| ANALYZE | 535.495 | 538.365 | 0.991–1.027 |
| VACUUM ANALYZE | 522.516 | 521.029 | 0.977–1.048 |
| Delayed control | 530.756 | 2230.964 | 4.167–4.256 |

- Across 24 ordinary pairs the medians from logged microseconds were 529.010 ms off and 527.506 ms on. The first pair was slowest for both. Off took 632.802 ms with 441.422 ms in writes, against median writes of 340.965 ms. On took 580.126 ms with 390.748 ms in writes against 340.428 ms. The write subtotal explains about 100 of 104 ms and 50 of 53 ms excess respectively. Neither showed a sampled wait. GC pauses were 0.189 and 0.124 ms. This leaves the source of extra batch time unresolved.
- The vector lookup used job_vectors_pkey throughout. After ANALYZE the jobs probe used a bitmap index scan and the skills delete switched from bitmap to plain index scan. No corresponding doubling. No sampled lock wait or checkpoint counter change. The first enabled run after vacuum overlapped VacuumDelay samples and database-wide automatic vacuum and analyze counts rising from zero to four each. It took 550.493 ms versus 525.529 ms off, 1.048×. Sampling cannot exclude brief waits or isolate individual SQL statements.
- The delayed control tripped the diagnostic 1.5× median comparison as expected. Even comparing minima gives 2219.024 / 522.786 = 4.245×. The diagnostic treated detection as success. No change to the permanent comparison follows from this control.

## Verification

Read the original and diagnostic logs with `gh api repos/{owner}/{repo}/actions/jobs/163423570220/logs` and the same command for 163449288903. Actions ran `go test -timeout=25m -count=1 -v -run '^(TestCompanyLadderCost|TestReclassifyPreviewAndPlan|TestRemoteRelabelBatchPreservesPublicationAndMetadata)$' ./internal/store` from crawler. Removed all instrumentation and the temporary web note whose deletion selects both path-filtered workflows. Check `git diff --check d70b4aa4`, `git diff --name-only f69401b3` (only this report and TRACEABILITY) and `gh run list --commit "$(git rev-parse HEAD)"` on the final branch. Final run IDs are in the handoff. No live data, deployment or reruns.

## Raw diagnostic log

In execution order. VRAW gives mode, elapsed µs, write µs, GC count and cumulative pause delta µs. VWAIT reports sample counts, with simultaneous backends separated by commas. VSTAT gives automatic vacuums / automatic analyzes / timed checkpoints / requested checkpoints / estimated dead jobs. VPHASE gives zero-based phase and medians computed before truncation to µs. Plans precede warm-up and each phase.

```text
VPLAN Update on job_vectors  (cost=0.15..8.17 rows=0 width=0)
VPLAN   ->  Index Scan using job_vectors_pkey on job_vectors  (cost=0.15..8.17 rows=1 width=38)
VPLAN         Index Cond: (job_id = 1)
VPLAN         Filter: (vector IS NOT NULL)
VPLAN Update on jobs  (cost=0.14..8.16 rows=0 width=0)
VPLAN   ->  Index Scan using jobs_pkey on jobs  (cost=0.14..8.16 rows=1 width=38)
VPLAN         Index Cond: (id = 1)
VPLAN Update on job_search  (cost=0.14..8.16 rows=0 width=0)
VPLAN   ->  Index Scan using job_search_pkey on job_search  (cost=0.14..8.16 rows=1 width=38)
VPLAN         Index Cond: (job_id = 1)
VPLAN Delete on job_skills  (cost=4.23..14.79 rows=0 width=0)
VPLAN   ->  Bitmap Heap Scan on job_skills  (cost=4.23..14.79 rows=10 width=6)
VPLAN         Recheck Cond: (job_id = 1)
VPLAN         ->  Bitmap Index Scan on job_skills_pkey  (cost=0.00..4.23 rows=10 width=0)
VPLAN               Index Cond: (job_id = 1)
VSTAT 0/0/0/1/42
VRAW ENABLE 623392 437894 2 127
VWAIT map[idle:22 running:92]
VSTAT 0/0/0/1/42
VPLAN Update on job_vectors  (cost=0.15..8.17 rows=0 width=0)
VPLAN   ->  Index Scan using job_vectors_pkey on job_vectors  (cost=0.15..8.17 rows=1 width=38)
VPLAN         Index Cond: (job_id = 1)
VPLAN         Filter: (vector IS NOT NULL)
VPLAN Update on jobs  (cost=0.28..8.29 rows=0 width=0)
VPLAN   ->  Index Scan using jobs_pkey on jobs  (cost=0.28..8.29 rows=1 width=38)
VPLAN         Index Cond: (id = 1)
VPLAN Update on job_search  (cost=0.27..8.29 rows=0 width=0)
VPLAN   ->  Index Scan using job_search_pkey on job_search  (cost=0.27..8.29 rows=1 width=38)
VPLAN         Index Cond: (job_id = 1)
VPLAN Delete on job_skills  (cost=4.36..14.91 rows=0 width=0)
VPLAN   ->  Bitmap Heap Scan on job_skills  (cost=4.36..14.91 rows=10 width=6)
VPLAN         Recheck Cond: (job_id = 1)
VPLAN         ->  Bitmap Index Scan on job_skills_pkey  (cost=0.00..4.35 rows=10 width=0)
VPLAN               Index Cond: (job_id = 1)
VRAW DISABLE 632802 441422 3 189
VWAIT map[idle:22 running:92]
VSTAT 0/0/0/1/1438
VRAW ENABLE 580126 390748 2 124
VWAIT map[idle:23 running:81]
VSTAT 0/0/0/1/1438
VRAW ENABLE 515893 331612 2 141
VWAIT map[idle:18 running:69]
VSTAT 0/0/0/1/2905
VRAW DISABLE 556563 371606 2 118
VWAIT map[idle:20 running:80]
VSTAT 0/0/0/1/2905
VRAW DISABLE 520631 335445 2 163
VWAIT map[idle:21 running:67]
VSTAT 0/0/0/1/4361
VRAW ENABLE 523321 336620 2 281
VWAIT map[IO/DataFileExtend:1 idle:21 running:71]
VSTAT 0/0/0/1/5484
VRAW ENABLE 523093 336754 2 132
VWAIT map[idle:19 running:70]
VSTAT 0/0/0/1/5484
VRAW DISABLE 524992 338362 2 126
VWAIT map[idle:19 running:72]
VSTAT 0/0/0/1/6983
VRAW DISABLE 522821 339081 2 141
VWAIT map[idle:19 running:69]
VSTAT 0/0/0/1/6983
VRAW ENABLE 532893 341193 2 119
VWAIT map[idle:24 running:70]
VSTAT 0/0/0/1/8366
VRAW ENABLE 518096 335394 1 40
VWAIT map[idle:23 running:66]
VSTAT 0/0/0/1/8366
VRAW DISABLE 531749 341747 2 128
VWAIT map[idle:24 running:71]
VSTAT 0/0/0/1/9835
VRAW DISABLE 524775 337790 2 121
VWAIT map[IO/DataFileExtend:1 idle:24 running:68]
VSTAT 0/0/0/1/9835
VRAW ENABLE 531716 348424 2 136
VWAIT map[IO/DataFileExtend:1 idle:25 running:70]
VSTAT 0/0/0/1/11287
VRAW ENABLE 522285 336461 2 110
VWAIT map[idle:24 running:70]
VSTAT 0/0/0/1/11287
VRAW DISABLE 529080 340869 2 133
VWAIT map[idle:22 running:72]
VSTAT 0/0/0/1/12732
VPHASE 0 527.036342ms 523.207432ms failed=false
VPLAN Update on job_vectors  (cost=0.15..8.17 rows=0 width=0)
VPLAN   ->  Index Scan using job_vectors_pkey on job_vectors  (cost=0.15..8.17 rows=1 width=38)
VPLAN         Index Cond: (job_id = 1)
VPLAN         Filter: (vector IS NOT NULL)
VPLAN Update on jobs  (cost=4.28..8.29 rows=0 width=0)
VPLAN   ->  Bitmap Heap Scan on jobs  (cost=4.28..8.29 rows=1 width=24)
VPLAN         Recheck Cond: (id = 1)
VPLAN         ->  Bitmap Index Scan on jobs_pkey  (cost=0.00..4.28 rows=1 width=0)
VPLAN               Index Cond: (id = 1)
VPLAN Update on job_search  (cost=0.27..8.29 rows=0 width=0)
VPLAN   ->  Index Scan using job_search_pkey on job_search  (cost=0.27..8.29 rows=1 width=10)
VPLAN         Index Cond: (job_id = 1)
VPLAN Delete on job_skills  (cost=0.28..10.06 rows=0 width=0)
VPLAN   ->  Index Scan using job_skills_pkey on job_skills  (cost=0.28..10.06 rows=2 width=6)
VPLAN         Index Cond: (job_id = 1)
VRAW DISABLE 547425 358854 2 132
VWAIT map[IO/DataFileExtend:2 idle:24 running:73]
VSTAT 0/0/0/1/12690
VRAW ENABLE 542533 357484 2 139
VWAIT map[idle:20 running:75]
VSTAT 0/0/0/1/14051
VRAW ENABLE 542933 352715 2 100
VWAIT map[IO/DataFileExtend:1 idle:25 running:69]
VSTAT 0/0/0/1/14051
VRAW DISABLE 538624 350471 2 139
VWAIT map[idle:21 running:73]
VSTAT 0/0/0/1/15386
VRAW DISABLE 536902 351116 2 134
VWAIT map[idle:20 running:72]
VSTAT 0/0/0/1/15386
VRAW ENABLE 538001 351203 2 157
VWAIT map[idle:20 running:78]
VSTAT 0/0/0/1/16766
VRAW ENABLE 533136 346676 2 124
VWAIT map[idle:21 running:71]
VSTAT 0/0/0/1/17819
VRAW DISABLE 537966 347808 2 125
VWAIT map[IO/DataFileExtend:2 idle:21 running:73]
VSTAT 0/0/0/1/17819
VRAW DISABLE 534086 348402 2 105
VWAIT map[idle:22 running:71]
VSTAT 0/0/0/1/19162
VRAW ENABLE 538729 351882 2 143
VWAIT map[idle:24 running:71]
VSTAT 0/0/0/1/19162
VRAW ENABLE 547635 354416 2 127
VWAIT map[idle:22 running:73]
VSTAT 0/0/0/1/20506
VRAW DISABLE 533380 346040 2 132
VWAIT map[idle:22 running:73]
VSTAT 0/0/0/1/20506
VRAW DISABLE 530640 344867 2 178
VWAIT map[idle:23 running:71]
VSTAT 0/0/0/1/21855
VRAW ENABLE 530018 345735 2 129
VWAIT map[idle:20 running:76]
VSTAT 0/0/0/1/21855
VRAW ENABLE 529095 345719 2 132
VWAIT map[idle:22 running:71]
VSTAT 0/0/0/1/23226
VRAW DISABLE 529683 342898 2 120
VWAIT map[IO/DataFileExtend:1 idle:19 running:73]
VSTAT 0/0/0/1/24282
VPHASE 1 535.494579ms 538.365333ms failed=false
VPLAN Update on job_vectors  (cost=0.15..8.17 rows=0 width=0)
VPLAN   ->  Index Scan using job_vectors_pkey on job_vectors  (cost=0.15..8.17 rows=1 width=38)
VPLAN         Index Cond: (job_id = 1)
VPLAN         Filter: (vector IS NOT NULL)
VPLAN Update on jobs  (cost=4.28..8.29 rows=0 width=0)
VPLAN   ->  Bitmap Heap Scan on jobs  (cost=4.28..8.29 rows=1 width=24)
VPLAN         Recheck Cond: (id = 1)
VPLAN         ->  Bitmap Index Scan on jobs_pkey  (cost=0.00..4.28 rows=1 width=0)
VPLAN               Index Cond: (id = 1)
VPLAN Update on job_search  (cost=0.27..8.29 rows=0 width=0)
VPLAN   ->  Index Scan using job_search_pkey on job_search  (cost=0.27..8.29 rows=1 width=10)
VPLAN         Index Cond: (job_id = 1)
VPLAN Delete on job_skills  (cost=0.28..10.06 rows=0 width=0)
VPLAN   ->  Index Scan using job_skills_pkey on job_skills  (cost=0.28..10.06 rows=2 width=6)
VPLAN         Index Cond: (job_id = 1)
VRAW DISABLE 525529 335126 2 124
VWAIT map[idle:20 running:68]
VSTAT 0/0/0/1/0
VRAW ENABLE 550493 358065 2 116
VWAIT map[Timeout/VacuumDelay:5 idle:14 running:49 running,Timeout/VacuumDelay:18 running,running:9]
VSTAT 4/4/0/1/1439
VRAW ENABLE 514135 329848 2 125
VWAIT map[idle:24 running:66]
VSTAT 4/4/0/1/1439
VRAW DISABLE 526496 337941 2 113
VWAIT map[idle:24 running:70]
VSTAT 4/4/0/1/2788
VRAW DISABLE 523505 335649 2 128
VWAIT map[idle:22 running:69]
VSTAT 4/4/0/1/2788
VRAW ENABLE 522744 338832 2 105
VWAIT map[idle:21 running:71]
VSTAT 4/4/0/1/4229
VRAW ENABLE 518891 334879 2 137
VWAIT map[idle:23 running:69]
VSTAT 4/4/0/1/4229
VRAW DISABLE 519644 335170 2 121
VWAIT map[idle:24 running:70]
VSTAT 4/4/0/1/5548
VRAW DISABLE 519713 336191 2 134
VWAIT map[idle:23 running:69]
VSTAT 4/4/0/1/5548
VRAW ENABLE 525917 339662 2 121
VWAIT map[idle:22 running:71]
VSTAT 4/4/0/1/6863
VRAW ENABLE 519314 334536 2 134
VWAIT map[idle:19 running:71]
VSTAT 4/4/0/1/6863
VRAW DISABLE 521526 336862 2 116
VWAIT map[idle:18 running:73]
VSTAT 4/4/0/1/8258
VRAW DISABLE 528939 341061 2 130
VWAIT map[idle:20 running:72]
VSTAT 4/4/0/1/8258
VRAW ENABLE 525128 338243 2 123
VWAIT map[idle:20 running:72]
VSTAT 4/4/0/1/9572
VRAW ENABLE 518087 333785 2 140
VWAIT map[idle:18 running:71]
VSTAT 4/4/0/1/9572
VRAW DISABLE 515893 333233 2 119
VWAIT map[idle:19 running:71]
VSTAT 4/4/0/1/10855
VPHASE 2 522.516342ms 521.029324ms failed=false
VPLAN Update on job_vectors  (cost=0.15..8.17 rows=0 width=0)
VPLAN   ->  Index Scan using job_vectors_pkey on job_vectors  (cost=0.15..8.17 rows=1 width=38)
VPLAN         Index Cond: (job_id = 1)
VPLAN         Filter: (vector IS NOT NULL)
VPLAN Update on jobs  (cost=4.28..8.29 rows=0 width=0)
VPLAN   ->  Bitmap Heap Scan on jobs  (cost=4.28..8.29 rows=1 width=24)
VPLAN         Recheck Cond: (id = 1)
VPLAN         ->  Bitmap Index Scan on jobs_pkey  (cost=0.00..4.28 rows=1 width=0)
VPLAN               Index Cond: (id = 1)
VPLAN Update on job_search  (cost=0.27..8.29 rows=0 width=0)
VPLAN   ->  Index Scan using job_search_pkey on job_search  (cost=0.27..8.29 rows=1 width=10)
VPLAN         Index Cond: (job_id = 1)
VPLAN Delete on job_skills  (cost=0.28..10.06 rows=0 width=0)
VPLAN   ->  Index Scan using job_skills_pkey on job_skills  (cost=0.28..10.06 rows=2 width=6)
VPLAN         Index Cond: (job_id = 1)
VRAW DISABLE 529604 345050 2 715
VWAIT map[idle:19 running:72]
VSTAT 4/4/0/1/10855
VRAW ENABLE 2236842 2032260 2 180
VWAIT map[Timeout/PgSleep:282 idle:23 running:103]
VSTAT 4/4/0/1/12257
VRAW ENABLE 2219024 2033079 2 132
VWAIT map[Timeout/PgSleep:285 idle:22 running:97]
VSTAT 4/4/0/1/12858
VRAW DISABLE 531906 347390 2 136
VWAIT map[idle:19 running:74]
VSTAT 4/4/0/1/13637
VRAW DISABLE 522786 339644 2 149
VWAIT map[idle:20 running:71]
VSTAT 4/4/0/1/13637
VRAW ENABLE 2225086 2043041 2 124
VWAIT map[Timeout/PgSleep:283 idle:20 running:102]
VSTAT 4/4/0/1/14858
VRAW ENABLE 2237066 2048968 2 169
VWAIT map[Timeout/PgSleep:275 idle:21 running:111]
VSTAT 4/4/0/1/15559
VRAW DISABLE 536915 349389 2 125
VWAIT map[idle:17 running:74]
VSTAT 4/4/0/1/16366
VPHASE 3 530.755721ms 2.23096445s failed=true
stored-job update of 400 jobs: 527ms without the trigger, 523ms with it
```
