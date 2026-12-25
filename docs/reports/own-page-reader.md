# Own career pages

## Progress

- Read CR-1 through CR-8, the three reference connectors and permitted saved material. No live crawl.
- Pushed contract tests before implementing the reader.
- Seed validation, banned host guards and additive migration 041 added.
- HTML, JSON and bounded link readers implemented. Test-first run 51809461003 failed at vet on missing CareerPage and Read, as expected.
- Registered the connector in crawl and verification, reused proof by signature and added the offline inspector. Added CI-only mock HTTP refresh, admission, redirect, robots and file tests.
- Added field and pagination checks, signed request coverage and cached worksite reuse. Final CI pending.
- Run 51810159204 exposed an existing JSON-LD discovery seed that failed the broader address check. Scoped the expanded exclusion list to careerpage seeds, pagination, details and application links. Kept the shared transport, existing readers, CSVs and tests unchanged.

## Use

The CSV schema is unchanged. Illustrative rows only, with no new production boards enrolled.

```csv
company,domain,platform,token,tenant,site,wd,india_based,how_found,inactive_reason
Lilac,lilac.example,careerpage,https://lilac.example/jobs?lang=en,,links,,true,example,
Lilac,lilac.example,careerpage,https://lilac.example/careers,,page,,true,example,
Lilac,lilac.example,careerpage,https://lilac.example/open.json,https://lilac.example/careers,json,,true,example,
```

Use the existing seed verification flow with `--count-tech`. Verification has no stored history.
For a saved list, use the following command with the appropriate mode. With JSON, use the public page
as the base for relative application links. Each job is one JSON line with up to 200 Unicode characters
of description. The last line contains `complete`. An invalid portal also exits unsuccessfully.

```sh
naukri247-inspect careerpage --mode links --file list.html --details saved --base https://lilac.example/jobs
naukri247-inspect careerpage --mode page --file list.html --base https://lilac.example/careers
naukri247-inspect careerpage --mode json --file list.json --base https://lilac.example/careers
```

For links, put files and `index.json` inside the same directory. For example,
`{"https://lilac.example/jobs/42":"42.html","https://lilac.example/jobs?page=2":"page2.html"}`.
Only file names are accepted. There is no network fallback.

## Reading the 72 examples

These are expectations from inspecting saved text, markup, field names and the supplied labels.
No reader, benchmark or reference script was run against the corpus. The examples are not ground truth.
The counts below describe the input categories, not successes. IDs only are shown to keep the material private.

| Input group | IDs | Likely behavior or concern |
|---|---|---|
| Links (21) | 003, 012, 014, 027, 031, 033, 035, 037 | JobPosting is present in sampled details. A matching source title and usable proof are still needed. Slug-derived labels in 003 and 014 can disagree with displayed titles. |
| | 005, 007, 010, 016, 018, 020, 022, 024, 029, 039, 041, 043 | Sampled details have duty and application cues. Results depend on whether the anchor or a nearby heading identifies one role. Some list entries include cities or numbering. |
| | 001 | The first sample does not show clear English duty and application cues. Expect omissions. |
| Inline (20) | 051, 053, 057, 061, 065, 067, 069, 071, 073, 081, 083 | Plausible sections. Some examples separate summary cards from full descriptions. Only a single section with both signals qualifies. 051 includes an apparent editor placeholder in a label. |
| | 045, 047, 055, 059 | Short cards or missing signals. An application link, experience or location alone is insufficient. |
| | 049, 063, 075, 077, 079 | Suspect labels. 049 includes a reporting manager, 063 and 075 include employee stories, 077 includes a product name and 079 describes course attendees. Other sections on the same pages may be genuine. |
| JSON (16) | 097, 087, 116, 121 | 097 has position, content and a URL. 087 and 116 contain job descriptions but may lack an application route in individual rows. 121 has structured fields and some free-form duties that may miss the English cues. |
| | 089, 100, 105, 110 | Job-like summaries without sufficient row-local duties. The reader never requests another API or borrows the public page as proof. |
| | 094, 103, 108, 114, 123 | Likely wrong positives. Respectively a menu, templates, role options, a contact form and toys. |
| | 085, 092, 119 | The first two contain HTML. The last looks like a jobs feed but the saved copy contains invalid JSON numeric syntax. Reject all three as saved. |
| No list (15) | 129 | Explicit no-open-positions text may qualify as empty. |
| | 137, 139, 143, 149 | Recheck negative labels. There are role cards, an application table or non-English openings. They may still lack sufficient proof in the saved pages. |
| | 125, 127, 131, 133, 135, 141, 145, 147, 151, 153 | No clear proof seen in the inspected excerpts. 127 shows a loading failure. Treat an unrecognized shell as invalid. |

For many links examples only one to three details were saved. Missing files cannot certify a complete list.
An inferred title from the URL, a service description and an employee story are not reliable hiring evidence.
