# Second-source publication dates

## Progress

Synthetic migration and crawl fixtures only. No live reads, backfill, migration or version bump.

## Cause and rule

A rules change suppresses the board ETag. In `crawl/run.go`, a matching list signature can still set `wantText=false` and reuse the stored description. When only the detail carries the day, `resolveSource` retains the old source timestamp with no fact. `chooseDate` correctly requires proof to replace the Workday exclusion. With fresh proof the unchanged hash path already writes both dates.

On a rules change, `KnownSources` withholds the matching signature for JSON-LD, Phenom and careerpage siblings with a raw stamp, no live fact and a Workday link. A proved day saves a source fact. A late day fails the discovery check and leaves the fact null. A completed detail without usable proof saves `@date-v<rules version>` on the signature so even a permanently partial board can reuse it. Readers compare the original signature, so changed listings still refresh. Only the existing date checks can change the job. A complete board write records the version. The normal reader must still return proof. A 304, missing page or bare timestamp cannot promote a job.

## Cases

- A prior day, the same India day and a day matching discovery after UTC 18:30 qualify when the existing legacy comparison permits them. Both later-day examples stay first seen.
- Radancy and Paradox JSON-LD lists can skip detail. Generic JSON-LD pages have no such signature gate. Phenom can supply proof on the list or detail. Careerpage JSON can reuse a matching row, though its decision signature already includes the rules version. Greenhouse reads publication fields from the full list.
- Tests cover two consecutive partial reads at board version 4 for accepted and late days, matching body hashes, fresh proof, removing the proving source and India-day boundaries. The date chooser, age, creation and repost rules are unchanged.

## Actions evidence

[Run 53013995943, crawler / store-2, job 164150514998](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53013995943/job/164150514998) on `5155d245cdfb6328781638232b2938b23b7d18d3` failed `TestWorkdaySecondSource` at `second_source_test.go:60` with “skipped detail” for jsonld, phenom and careerpage. The full proof controls passed. Reproduce through crawler task CI with `go test -race -run 'Test(WorkdaySecondSource|SecondSource)' ./internal/store ./internal/crawl` from crawler.

[Run 53015774257, crawler / store-2, job 164156472331](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53015774257/job/164156472331) on `de53fe9d9f21f83845001abec635cba4102f26b4` passed the new tests but failed `TestSharedPreviewEqualEdits` and `TestSharedPreviewCutover` with “047 conversion boards_ok=0 boards_304=0 boards_failed=1”. Selecting by link keeps the reader compatible with 047.
