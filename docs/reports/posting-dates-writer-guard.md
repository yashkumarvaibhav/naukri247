# Posting date guard for 047 writes after 048

## Progress

2026-12-30 · Started from `d9f1e073e14d1514dc008d21de4d32448e62c078` on
`task/posting-dates-writer-guard`. [Original store failure](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52593740727/job/162741612861)
showed six false postings on insert or update and again on repeat.
Added store regressions before changing SQL. They cover omitted versus supplied
facts, changing source evidence, corroboration, recovery, undo and writes
between file commit and marker retry. Verification uses Actions only.

[Regression push 4d67a4ee](https://github.com/yashkumarvaibhav/naukri247/actions/runs/52598259790/job/162757151623)
failed the original writer test plus inherited evidence, source changes,
recovery preview and the file/marker gap. Five other jobs passed.
Added identity, live support and atomic refusal cases before committing the
guard. The implementation also checks plans on 4,100 synthetic jobs.
