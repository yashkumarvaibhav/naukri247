# D-180 publication and location

## Progress

Branch `task/unsure-hide-location`, base `6610795`. Implemented both gates and source audit storage. The final response records exact-tip GitHub Actions results. No production queries, backfill, deploy, live reclassification, extraction, or university server work.

## Towns and safe codes

CR-5 adds 29 town names including Hubli → Hubballi, Belgaum → Belagavi and Trichy → Tiruchirappalli. Salem remains ambiguous. For unlisted towns, only KA, DL, WB, GJ, JH, OD, HP and MH after a comma at a segment end can supply India evidence when no foreign country is named. A bare Indian code requires an India-based employer. Structured country takes precedence.

`TestIndustrialTowns` and `TestTownStateContext` cover the additions and foreign counterexamples. The original 722 audit expectations remain 458 kept and 264 rejected. Verification runs in GitHub Actions only.

## Publication

035 repeats the 029 outer view with one added predicate, `AND NOT j.tech_unsure`. CREATE OR REPLACE preserves its grants. Columns, security barrier, freshness window, active holds and the 032 facts view stay intact. Increment the publication revision once to invalidate older outage snapshots. Migration 033's staff views still read the base catalog. The only API resource change is the taxonomy provenance digest. No runtime API change is required.

The matching view reads the outer view. Alert scans lose the candidate and detail and preview return the same 404 as a hold. Tracker snapshots remain readable because exclusion does not delete the job or create a closure. The resolver is separate.

## Location audit

The fixture projects all 722 rows of `../logs/fresher-misfit-2026-12-14/rawloc.tsv` in order, retaining duplicates. Its fields are country, listing text and expected label. Lever and Ashby append structured country after the pipe. Greenhouse pipes are literal. The audit lacks company flags and secondary offices. Assume an India employer for the one plain Remote control only. The historical work mode is a derived value, so the replay uses the public listing fields.

| Evidence | Live IN rows rejected on replay | Inferred keep-to-drop changes from 6610795 on these fields |
|---|---:|---:|
| TN | 121 | 119 |
| UT | 83 | 81 |
| CT | 32 | 29 |
| TS in clearance text | 14 | 14 |
| BR in Brazil | 2 | 2 |
| Other foreign controls | 12 | 0 |
| Total | 264 | 245 |

The 250 US-code rows include two long multi-site lists with both Indianapolis, IN and Midway, TN. Counting those separately yields the plan's 119 TN and 248 US examples. Neither IN in that pair nor the substring in Indianapolis names India. Seven non-remote strings already specify USA or United States (2 TN, 2 UT, 3 CT). The old filter suppressed those code matches, but calculated remote scope before suppression. The last column is a source-based comparison, not a live recrawl. All 457 Indian or mixed India rows and the plain Remote control stay eligible.

The five Workday paths in `noloc.tsv` contain `BU3-Budapest-GTC-White-House-Vaci-ut-47`. Hungarian út means road. A space-separated rendering of Vaci ut yields a standalone lowercased ut, formerly enough to infer Uttarakhand. Workday also used the filter for facet descriptors. The URL slug itself is not the filter input. The historical locationsText and additional locations were not stored, so this explains a reproducible mechanism, not proof of each job's original inputs. No city blacklist.

## Listing lifecycle

036 adds nullable `jobs.job_sources.raw_location varchar(2048)`. Before filtering, capture only public location text, city, region and country, joining locations with a pipe. Store the first 2,048 characters in the board transaction, stripping NUL and skipping identical writes. This includes unchanged and rejected existing sources. A never-stored rejected row gets no source. NULL means no observation yet. A 304 has no new listing.

The list decision precedes detail caching. Previously only explicit overseas onsite rejects produced a geographic scope update. All listing location rejects now use source reconciliation. A rejected source stays present without accruing misses. A sole rejection clears India eligibility and advances the publication revision. Another eligible source can keep a shared job public. A later eligible listing bypasses the rejected geography and stale hash so it can restore publication.

## Verification

Local work used file inspection, fixture projection, sha256sum, gofmt, git diff --check and git push. Tests and builds run only through the crawler and API task workflows. The initial API parity check caught the changed taxonomy digest, now updated. Key regressions are TestAuditLocations, TestStateContext, TestStoredLocationRecheckedOnListing and unsureJobKeepsSavedSnapshotButLeavesAlertsAndDetail. The crawl test uses synthetic HTTP and CI PostgreSQL to exercise the length cap, admin visibility, Nashville rejection and Chennai recovery.
