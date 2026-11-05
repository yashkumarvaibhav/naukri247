# 04b — manual profile editor

2026-11-05. Branch `task/04b-profile-editor`, based on accepted main
`1756cc3f442beffa621f5ea68736cddcf54d534a`. No merge or deployment.

## Progress / handoff

**Ready for independent audit.** The exact pushed implementation/test SHA is
`a4e06de0617f62d25d5f2623aa58efb15e2ae9f1`; API, web and crawler workflows are all green for that SHA,
and all 44 final profile captures are accounted for below. This report is an evidence-only follow-up; the
completion response supplies the final branch-head SHA/CI after committing it. `git rev-parse
origin/task/04b-profile-editor` resolves that report-inclusive head. No implementation scope remains running
or blocked. The next orchestrator owns the independent audit; CI is not its verdict.

## Delivered

- Real Spring Boot `app.profiles` persistence, migration V003, a session-owned GET/PUT API and protected shared
  catalog. One atomic document replacement/version advance; no caller-supplied owner or computed fields.
- A connected TypeScript manual editor at `/profile`, reached by Build profile on the first-signin nudge,
  the signed-in navigation and Account & sessions. Skip still leads to jobs. Partial profiles remain saveable
  and never block authenticated browsing. No inert upload control or fabricated parsed profile.
- Basics/contact links/summary, education, typed experience, projects with stacks/links/bullets/team size,
  grouped skills with level/years, achievements, certifications, publications, availability and work preferences.
  Native labelled controls support add/edit/remove/reorder; skill reordering moves visibly inside a group.
- Initial name/contact draft comes from the verified account, without a profile INSERT. Intentional saved blanks
  survive later reloads. Profile contact fields cannot change the immutable account email or username.
- Server-calculated union-month full-time experience, separate internship duration, ongoing periods, explicit
  unknown-period counts and optional override. Advisory completion has four meaningful checks and labels its
  values as last-saved state. `docs/PROFILE.md` defines the exact date, rounding, completion and validation rules.
- Explicit Save only. Reload reads the database. Stale versions retain the draft and offer a readable saved-version
  review/replacement. Validation, too-large and backend failures retain drafts without false Saved messages.
  There is no browser-storage draft persistence. Pagehide scrubs personal state/DOM; restored pages reload.
  Session checks hide personal content during validation, retain an unavailable draft only in page memory,
  and destroy it on ended/changed sessions. Signout/current-session revocation broadcasts ephemeral invalidation.
- The profile PUT proxy and API have a 256 KiB wire limit; auth retains its 8 KiB proxy limit. Normalized JSON and
  exact JSONB text size are checked before writing, so PostgreSQL formatting cannot cause a near-limit constraint
  failure. Nested shapes, arrays, enums, numbers, dates and http(s) links are bounded; duplicate JSON keys,
  trailing input, privileged/unknown keys and unsafe URLs are rejected. Existing CSRF/Origin/private-cache policy
  is retained. Missing/stopped API fails closed, including profile HTML.

## Catalog provenance / coverage

`tools/export-profile-catalog.go` calls the existing `skills.LoadExtraction().Skills()` directly from a
CI-only temporary command below `crawler/`; no crawler runtime files are changed. The committed
`api/src/main/resources/profile-catalog.json` is regenerated in Actions, requires an exact clean diff and
records SHA256 for all six non-test skill source files and `docs/TAXONOMY.md`. The API packages that resource.
The CI output and HTTP test assert **2,005 canonical skills and all 31 stable role IDs**, including Chips &
Electronics and the both-domain embedded/firmware role. Classifier-first source categories/aliases remain
reviewable. Canonical names are string keys; no serial IDs from `jobs.skills` are invented or queried.
Explicit unknown skills remain Custom; known aliases deduplicate to canonical names.

Actual source categories: language 30; framework 24; concept 17; database 16; data 292; cloud 372; ML 13;
tool 14; hardware 12; security 6; software 309; certification 228; tools 329; chips/electronics 343.
This is the existing 2,005-entry extraction vocabulary, not a claim that any larger future dictionary is finished.
The separate classifier's 161-entry vocabulary and all crawler/classifier behavior remain unchanged.

## CI validation

Validated implementation runs (exact SHA above), all **success**:

- API: https://github.com/yashkumarvaibhav/naukri247/actions/runs/41961194299
- Web: https://github.com/yashkumarvaibhav/naukri247/actions/runs/41961194303
- Crawler: https://github.com/yashkumarvaibhav/naukri247/actions/runs/41961194385

Results: **47/47** API tests, fresh V001–V003 migrations, production-JAR fake-provider exclusion,
catalog parity, final Java source parity; **37/37** web unit tests, typecheck, build and private-output guard;
**22** connected browser checks (4 intentional mode skips), **1** valid-session outage setup and **2** stopped-API
checks; separate web-only browser run **4** passed (22 intentional connected-mode skips). Crawler vet,
staticcheck, gosec, govulncheck, race suite, classifier benchmark, extraction sample and both Go cross-builds pass.
The existing account/private-job/outage/origin/switch/eye/filter/release checks remain in those suites.
The expected private-snapshot Vite rejection in connected logs comes from the retained negative browser probe.

Artifacts for that exact implementation SHA (7-day Actions retention):

- [Connected browser screenshots and HTML report](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41961194299/artifacts/13385971144)
- [API test reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41961194299/artifacts/13385631865)
- [Catalog provenance resource](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41961194299/artifacts/13384859044)
- [Exact CI-formatted Java source](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41961194299/artifacts/13385622383)

Earlier CI caught formatting, a fresh-migration count expectation and a response-helper variable shadowing error;
they are fixed. Final validation uses the exact pushed source, not those earlier runs. Formatter output was
applied from CI artifacts, with no local format/build/test execution. The final API workflow still requires a
clean committed-source diff after formatting; no formatting or regression check was suppressed.

All execution below runs **only in GitHub Actions**:

```sh
# Shared catalog parity, inside the checkout's isolated Actions workspace:
mkdir -p crawler/cmd/profile-catalog
cp tools/export-profile-catalog.go crawler/cmd/profile-catalog/main.go
(cd crawler && go run ./cmd/profile-catalog "$GITHUB_WORKSPACE")
rm -rf crawler/cmd/profile-catalog
git diff --exit-code -- api/src/main/resources/profile-catalog.json
# Java formatting in CI; its artifact was downloaded to apply formatting locally:
java -jar "$RUNNER_TEMP/naukri247-java-format.jar" --replace $(find api/src -name '*.java')
mvn -B -f api/pom.xml verify
# Production jar exclusion check retained; fresh Flyway app migrations use isolated Postgres 18.
# Connected web setup and tests use test-classes CiServer/FakeProviders/generated keys on loopback.
npm ci
npm run prepare:fixture
npm run test:browser -- --output=test-results/connected
# Existing isolated-session outage setup, stop API and account-unavailable checks are retained.
# Web workflow (web/):
npm test
npm run typecheck
npm run build
node --experimental-strip-types scripts/check-private-output.ts
npm run test:browser
# Crawler workflow is unchanged:
go vet ./...
staticcheck ./...
gosec ./...
govulncheck ./...
go test -race ./...
go test -count=1 -v -run '^TestLabeledBenchmark$' ./internal/filter
go test -count=1 -v -run '^(TestFixedSample|TestPublicSample|TestClassifierCatalogFrozen|TestExtractionVocabulary)$' ./internal/extract ./internal/skills
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/naukri247-amd64 ./cmd/naukri247
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o /tmp/naukri247-arm64 ./cmd/naukri247
# Final Java source parity is a required final API step:
git diff --exit-code -- api/src
```

API regressions cover every section's actual round trip, canonical aliases/custom skills/all roles, repeated
edits/order/remove/clear/intentional blanks, meaningful versus empty completion, fixed-clock overlap/ongoing/
unknown/internship/override totals, valid >8 KiB profiles, wire and stored-JSONB overflow, malformed/duplicate/
invalid/privileged input, failed-save rollback (including session renewal), stale/concurrent first saves,
separate users, CSRF/Origin and restricted/expired/revoked/locked/deleting sessions. Existing auth tests remain.
Connected browsers run student and experienced profiles at 360px and 1280px: nudge→editor→all sections→save→reload,
reorder/remove/clear, alias/custom picker, 100% student and incomplete experienced state, large real persistence,
validation, conflict/review, failed save/load, session-outage privacy/recovery and cross-tab revocation.

Local commands were limited to source/docs edits, lightweight file/catalog inspection, git, `gh run list/view/download`,
`gh api` artifact metadata, `git diff --check` and an empty `git diff <base> -- crawler` check. Downloaded CI images
were inspected using `view_image` and optional local crop preparation. No local builds, suites, browser, database,
Docker, crawls, installs, providers, credentials or infrastructure actions were run.

## Rendered evidence

I inspected all **42 profile captures** from `ac08f63` (21 states × both widths), downloaded at
`/tmp/naukri247-04b-evidence-ac08/test-results/connected/`. These cover every section, draft/prefill, empty
experience, internship/project/skills/custom entries, availability/all 31 roles, saved/reloaded student,
experienced/override, validation, conflict/review, failed save/load, session outage and revoked-data clearing.
That inspection caught the long review dialog opening at its final button; it now focuses its heading and
resets its internal scroll, with a browser viewport assertion. Direct error headings also use the calm app scale.
An empty-body 413 response is preserved and explained correctly by the client.

The final artifact is downloaded at `/tmp/naukri247-04b-evidence-final/`; profile originals are under
`test-results/connected/profile-first-nudge-*/` and `profile-experienced-*/`. There are **44 profile PNGs**:
22 states × both widths, including the new body-limit state. SHA256 reconciliation against the fully inspected
42-image predecessor found **34 identical** images; I directly inspected **all 10 changed/new** final images
(review at the heading, load-unavailable/revoked typography, two incidental rerenders and the new 413 states).
The reconciliation manifest is `/tmp/naukri247-04b-qa/reconciliation.json`; optional native-size inspection crops
are beside it. No final capture is unaccounted for. Draft/empty/saved/error controls fit at 360px; every capture
also asserts no horizontal document overflow. All connected profile tests assert their real persisted values,
not mock saved pages. Save/load outage response injection is distinguished from the real stopped-API stage and
actual database-constraint rollback/real oversized-payload tests. Images use synthetic identities only.

Sample final local originals:

- Mobile saved student: `/tmp/naukri247-04b-evidence-final/test-results/connected/profile-first-nudge-to-rea-9a5aa-e-reload-and-repeated-edits-mobile-360/profile-09-saved-student-mobile-360.png`
- Desktop project: `/tmp/naukri247-04b-evidence-final/test-results/connected/profile-first-nudge-to-rea-9a5aa-e-reload-and-repeated-edits-desktop-1280/profile-05-project-desktop-1280.png`
- Mobile conflict review: `/tmp/naukri247-04b-evidence-final/test-results/connected/profile-experienced-profil-9d391-and-account-switching-scrub-mobile-360/profile-13-review-saved-mobile-360.png`
- Mobile session outage: `/tmp/naukri247-04b-evidence-final/test-results/connected/profile-experienced-profil-9d391-and-account-switching-scrub-mobile-360/profile-18-session-outage-private-mobile-360.png`

## Deferred / limitations

PR-1 and PR-2 manual scope and the completion part of PR-5 are implemented; PR-5 remains **partial** because
SF-2/U-10/default-search creation and matching are deferred. DM-2 remains partial for later resume/search/tracker
records. U-7/U-9 traceability distinguishes manual editing from future resume start/review. No resume parsing,
private file storage, AI, matching/search/tracker/alerts, later sensitive account settings or deletion was added.

No production migrations, DB roles/regions, provider calls, mail, Google credentials, Azure, Mudit, Cloudflare,
R2, DNS, resource deletion, merge or deployment occurred. No production rollout, real-provider capability,
full WCAG audit, real phone performance or API arm64/1 GB memory capacity is claimed. CI blocks external font
and provider network calls, so screenshots use local fallback fonts. The historical GitGuardian RFC test-vector
incident is the separately documented baseline disposition; it was not obfuscated, suppressed or resolved here.
The branch and report require the next orchestrator's independent audit before any later task or release.
