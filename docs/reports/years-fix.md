# Applicant experience

## Progress

Final code cca78947a002002dea566a23a567ed7cc3428f20 passed [Actions 53057712611](https://github.com/yashkumarvaibhav/naukri247/actions/runs/53057712611). All seven jobs passed, including lint, race tests (other, crawl, store-1 and store-2), samples and linux/amd64 and linux/arm64 builds. No deployment or re-extraction.

## Regression evidence

Tests-first bf7f9f02821df9077046fb024b74b5ade79a1f0e, Actions 53054610467, crawler / other 164284863732, Remaining tests. TestYearsReading at years_test.go:68 returned empty for 7+ YOE, labelled 4+ years and a wrapped 4–5 year range. Other six jobs passed.
The same failure log at years_test.go:79 showed a period dropped before a new Experience label. Preserve that clause boundary.
9faf4f9309f04cf0684ff15105fdce54320e5bf6, run 53056259133, crawler / build 164290274492. codeRange redeclared against parse.go:100. Renamed the experience-only pattern.

00a64fc46bcc66dea6521c7ae82c858f2a1f843f, run 53056541179, crawler / other 164291091271. years_test.go:89 lost 8:15 after a local tool preference. The heading matcher had consumed the intervening space. The superseding push cancelled store-2.

## Scope and comparison

Base e13c2491, version 9 → 10. Only the experience reader, evidence and experience cue changed in production. No connector changes. RippleHire already omits the zero pair. For the offline command, supply the actual post-connector field as a string in `structured_experience`, never a display value. Omission or null means missing. Optional `job_type` goes through normal job type reading.

Run from crawler on an authorized Actions runner with the public file mounted. The same helper can run against the base by copying just cmd/years-compare into its crawler directory.

```sh
go run ./cmd/years-compare < "$EXAMPLES" > "$OUTPUT"
```

Join outputs by id. Check stored_equal, compare non_years_sha256, review coupled_sha256 separately (seniority, fresher status and reasons, suggestions). Corrected employer bounds can change those derived facts and the 24-month veto. No changes to their rules, CR-6, cards, eligibility or ranking. Compare score to bounds, field_check to text_only only when missing, and hold to the base. The command drops annotations and never prints quotes.

Read the single public JSONL with Python for counts and context only. 62 score, 75 field_check with no original fields, 18 hold. No execution against that file on the laptop or upload to CI. No measured corpus delta or verified source differences. Multiple cards, uncertain punctuation and nested lists remain for separate review. In particular, a preferred degree band cannot by itself establish a conflict between required bands. No source recovery, database, live calls or release.

Local checks used gofmt and git diff --check. Builds and tests run only through crawler (task). Watched with `gh run watch RUN_ID --interval 60 --exit-status` and read failing job logs with gh api. Intermediate d7cec851 run 53056211745 was cancelled.
