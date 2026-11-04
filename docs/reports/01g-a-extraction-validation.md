# 01g-a — extraction evidence and correctness

Date: 2026-11-04. Branch `task/01g-extraction`, starting at `7dcf57b`. Same worktree `naukri247-01g`. This does not migrate Azure, backfill rows, or crawl.

## What changed

The three misses from the 01g audit are regressions in CI.

- Work mode needs a policy cue: hybrid work/model/schedule, work mode: hybrid, remote-first, work from home, 100% remote, work remotely. "Hybrid cloud" and "remote support" do not set a workplace. "Not a remote role" does not either. A city still does not. Office days still come from "N days in office" and "N days per week from an office".
- A bare lakh, including "10 lakh customers" and a loan of "₹5 Lakh", is not India salary. LPA and "lakhs per annum" still are. "USD 100k–120" becomes `USD 100000-120000` once. "$200 million" of funding is not a foreign pay range.
- Structured employment wins over the title. Full-time "Internship Program Manager" stays full-time, manager, and not fresher. A minimum of 18 months stays 18 months and is not fresher-friendly.

Migration 006, search parity, unchanged writes, and the frozen classifier line are unchanged.

## Saved public evidence

Read-only on Mudit's server, after `source ~/Crypto_Paper_2/naukri247/env.sh`:

```text
7391 out/decisions.csv
  27 out/browserstack.jsonl
  31 out/meesho.jsonl
```

`decisions.csv` is the public decisions export: company, platform, title, apply URL, and an 800-character requirements excerpt (7,390 rows). The two JSONL files are stored postings with a `Plain` description. Labels for the 30-posting sample were written from those excerpts before the parser was run on them. The test `TestPublicSample` hashes company, title, and text.

The authored fixtures in `extract_test.go` and `parse_test.go` stay as regressions. They are not counted in the public precision.

## Fixed 30-posting sample

`TestPublicSample` scores emitted work mode, office days, experience, fresher, shift, education, job type, seniority, CGPA, batch years, India salary, and foreign pay against those labels.

```text
public sample jobs=30 emitted=47 correct=47 precision=1.000 misses=0 false_pos=0
```

Precision is correct emitted values divided by emitted values. A labelled value that is missing counts as a miss. On this sample both are zero after the rule fixes. Coverage of the labelled values is 47/47. That is not a claim about fields the excerpts never state.

The 30 rows are the hybrid-cloud and remote-support negatives, the hybrid and remote policy positives, the CRED loan amount, five experience lines, the Meesho 2025/2026 fresher batch, the Meraki CGPA 9 intern, and four shifts. Snippet ids and URLs are logged by the test (`snippet <name> <sha12> <url>`).

## Fields with at least five real snippets

| Field | Real snippets in CI | Notes |
|---|---|---|
| Work mode | 18 in the sample, plus authored negation | Policy cues and the incidental phrases |
| Experience years | 5 | 0–2, 2–4, 4–7+, 14+, 8–12 |
| Shift | 6 | US, night, day, rotational (`TestPublicShiftSnippets`) |
| Education level | 5 | Bachelor's, and Bachelor's or Master's (`TestPublicEducationSnippets`) |

## Fields the saved text does not cover

Counted on 2026-11-04 across the excerpt file and both JSONL files. These stay on the authored fixtures only, or are absent.

| Field | What the saved text contains |
|---|---|
| India salary number | No LPA or CTC pay line. The ₹ lakh hits are loan amounts. |
| Stipend | One "cell phone stipend", not an internship stipend. |
| Foreign pay range | No `USD 100k–120` style range. Funding amounts such as `$200 million` are present and are not pay. |
| Negated remote | No "not remote" sentence. Covered by an authored regression. |
| Office days | 3 postings (PubMatic, CVS, HPE), short of five. |
| Notice period, immediate joiner | None. |
| Employment bond | None. "Wire bond" and "service agreement administration" are not a joining bond. |
| CGPA | 1 (Meraki, CGPA of 9+). |
| Batch year | 2 (Meesho 2025/2026, Micron 2026). |
| Academic percent, academic backlogs | The word hits are travel percentages and product backlogs. |
| Internal-only | None. |
| UK shift | None. |
| Apply-by | 1, "Last Date to Apply : 16th June 26". The parser expects a four-digit year, so this date is not extracted. |
| Agency | No "our client" / staffing-agency sentence in the excerpts that were opened. |

## Commands

Read-only scan on Mudit's server:

```bash
ssh collegeVM-Mudit 'source ~/Crypto_Paper_2/naukri247/env.sh; wc -l ~/Crypto_Paper_2/naukri247/out/decisions.csv ~/Crypto_Paper_2/naukri247/out/browserstack.jsonl ~/Crypto_Paper_2/naukri247/out/meesho.jsonl'
```

The cue scan was a Python read of those three files over SSH. It did not write on that machine.

Changed packages were formatted and run once on the laptop so the new labels match the parser. The required run is GitHub Actions, including CI Postgres:

```bash
gofmt -w internal/parse/*.go internal/extract/*.go internal/filter/location.go internal/filter/location_test.go
go test -count=1 ./internal/parse ./internal/extract ./internal/filter ./internal/crawl
go test -count=1 -v -run '^(TestPublicSample|TestLabeledBenchmark|TestExtractionVocabulary)$' ./internal/extract ./internal/filter ./internal/skills
```

Frozen classifier line, unchanged:

```text
benchmark precision=1.000 recall=0.993 domain=0.993 subdomain_f1=0.953 keep_tp=133 keep_fp=0 keep_fn=1 sub_tp=163 sub_fp=5 sub_fn=11
```

## CI

`36f5f7c` is green: [41747030469](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41747030469). That run is vet, staticcheck, gosec, govulncheck, `go test -race` with CI Postgres, the frozen classifier benchmark, the extraction sample, and both Linux builds.

## Open

Azure migration 006, backfill, and a live crawl stay in the rollout after this audit. The public sample is excerpts, not a re-parse of every stored description.
