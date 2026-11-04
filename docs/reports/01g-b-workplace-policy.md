# 01g-b — work-policy correctness

Date: 2026-11-04. Branch `task/01g-extraction`, starting at `c91a61b`. Same worktree `naukri247-01g`. This does not migrate Azure, backfill rows, or crawl.

## What changed

Work mode from the description now ignores a cancelled policy and a company-wide remote-first sentence.

- "Remote work is not allowed" does not set remote. "No hybrid work" does not set hybrid. The same phrases said affirmatively still do: "Remote work is allowed" is remote, and "hybrid work model" is hybrid. "Not a remote role" stays unknown.
- A structured workplace or location mode still wins, including when the text contains those negations. Office days are unchanged.
- "remote-first approach" and "100% remote-first approach" do not label a role. "This role is remote-first" and "remote-first role" still do. "100% remote company", "work remotely", and "working remotely or on-site" are unchanged.

Migration 006, job/search parity, and the classifier dictionary are not in this diff.

## Curated regressions

`TestFieldSnippets` in `extract_test.go`. These sentences were written for the rules. They are not the public sample.

| Sentence | Result |
|---|---|
| Remote work is not allowed. | unknown |
| Remote work is allowed. | remote, source `rules` |
| No hybrid work. | unknown |
| This role follows a hybrid work model. | hybrid, source `rules` |
| Workplace `hybrid`, location mode `onsite`, text is both negations | hybrid, source `api` |
| Location mode `remote`, text is both negations | remote, source `api` |
| Company sentence "a remote-first approach" | unknown |
| This role is remote-first. | remote, source `rules` |
| We follow a 100% remote-first approach. | unknown |

The older snippet cases stay: city unknown, hybrid cloud, remote support, "not a remote role", onsite, API workplace over "work from home", office days, the 18-month fresher case, and structured employment over the title.

## Public excerpt regression

`TestPublicSample` is the same 30 excerpts as 01g-a. It is a curated regression, not a score on unseen postings. One label was corrected. The other labels were not relabelled.

`browserstack-datacenter-boilerplate` was `browserstack-remote-first` with gold `remote`. The excerpt is only:

> With over 1,200 employees and a remote-first approach, BrowserStack operates at the intersection of scale.

Read-only on 2026-11-04 from `~/Crypto_Paper_2/naukri247/out/browserstack.jsonl` (two identical rows):

```text
Title            Engineer- Datacenter Operations
RequisitionID    JR103748
ApplyURL         https://browserstack.wd3.myworkdayjobs.com/External/job/Newport-WFO/Engineer--Datacenter-Operations_JR103748
WorkMode         unknown
Locations        null
CountryCodes     []
LocationUnknown  true
RemoteScope      empty
Plain length     2143
```

That sentence is the company boilerplate at plain offset 474. The archived structured mode is unknown, and there is no structured location. The gold label is now `unknown`. Company, title, and excerpt text are unchanged, so the snippet hash changes only because the name in the log line changed.

CI printed:

```text
public sample jobs=30 emitted=46 correct=46 precision=1.000 misses=0 false_pos=0
```

01g-a printed `emitted=47 correct=47`. The difference is this one work mode. Unknown on both sides is not an emission, a miss, or a false positive. The 46/46 figure is agreement with this corrected set.

Role-specific rows kept their labels: Grafana "100% remote company", Avoca "work remotely", Elastic "working remotely or on-site", and the hybrid policy rows (MongoDB, PubMatic, Okta, CVS, HPE, BlackRock).

## Fields the excerpts still cover

Counted on the same 30 excerpts. This is coverage of the regression set, not a new sample.

| Field | In this set | Notes |
|---|---|---|
| Work mode | 18 excerpts mention a workplace phrase | 9 emit a role mode (7 hybrid, 2 remote). 9 do not: 4 hybrid-cloud, 4 remote-support, and the BrowserStack boilerplate. |
| Experience years | 5 | 0–2, 2–4, 4–7+, 14+, 8–12 |
| Shift | 6 | US, night, day, rotational (`TestPublicShiftSnippets`) |
| Education level | 5 | Bachelor's, and Bachelor's or Master's (`TestPublicEducationSnippets`) |

## Coverage limits

These are gaps. They are not results.

| Limit | What was checked |
|---|---|
| Not an unseen sample | Labels were written with the excerpts, then one label was corrected from the archived row above. |
| Salary | The public check still scores India-salary presence only. No LPA or CTC line is in the excerpts. |
| Full BrowserStack description | Plain is 2,143 characters. The fixture uses the offset-474 sentence only. Later benefits text says "Remote-First work environment that allows our people to work from home" and "an amazing remote work experience". Those sentences are not in `TestPublicSample`, and this run does not score them. |
| Office days | 3 excerpts (PubMatic, CVS, HPE), short of five. |
| Still absent from the saved excerpts | Stipend as pay, a foreign pay range, notice period, employment bond, UK shift, internal-only, and an agency sentence. CGPA is 1. Batch year is 2. Apply-by with a four-digit year is still absent. |

The 01g-a gap list is otherwise unchanged. No new public postings were labelled.

## Commands

`gofmt -w` on the three edited Go files. No `go test` on the laptop. Tests ran in GitHub Actions.

Read-only field print over SSH, after confirming the file path. It printed the workplace fields and the offsets of "remote-first", "work from home", and "remote work". It did not write on Mudit's server.

## CI

`79efd70` is green: [41750056550](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41750056550). That run printed the sample and classifier lines above. It is vet, staticcheck, gosec, govulncheck, `go test -race` with CI Postgres, the frozen classifier benchmark, the extraction sample including `TestPublicSample`, and both Linux builds. The commit that adds this report does not change those tests.

Frozen classifier line, unchanged:

```text
benchmark precision=1.000 recall=0.993 domain=0.993 subdomain_f1=0.953 keep_tp=133 keep_fp=0 keep_fn=1 sub_tp=163 sub_fp=5 sub_fn=11
```

## Open

Azure migration 006, backfill, and a live crawl stay in the rollout. This branch does not apply 006.
