# Staff crawl progress

## Progress

Branch task/admin-crawl-progress from b040d921. Regression tests first. CI pending.

- 582102d6cad8d5408c63de3884658cfeeccad81c, web run 52645206505, web / preview job 162916616292, test step. Subtest 26 failed at admin-suite.test.ts:836 on the first expected Running · 0 of 3,000 boards after a five-board trial. API run 52645206596 started on the same SHA.
- Runs and dashboard now use currentBoardsDone only for live progress. Missing counts show Running. Failed status reads no longer imply a healthy schedule.
