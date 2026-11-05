# 04r — account + profile release readiness

2026-11-05. Branch `task/04r-release-readiness`, accepted base `ca4695b` on 04b `4afb3c5`.

## Progress / handoff (04r-b, latest)

**Ready for independent audit.** Audit `../audits/04r-a-rollout-blockers.md` passed the DB role, TLS and port
fixes at `300a09e` and left three findings; checklist `../audit-checklists/04r-b-owner-release-gate.md`. All three
are done on the same branch. Validated implementation SHA **`dc61ce485483e5dfa17dcd9fe7ed793cf60e54df`**; the branch head after it is this report/TRACEABILITY-only commit, whose exact-SHA CI is
recorded in the completion reply (`git rev-parse origin/task/04r-release-readiness`).

Commits after `300a09e`: `a5fb9a5` gate, `30affaf` CLI flag check + collaborator probe, `a0ba429` flag fix,
`dc61ce4` RELEASE.md, then this report commit.

### What 04r-b changed

1. **Owner-only gate that works on this private repo** (`ops/release_policy.py`, both workflows,
   `web/scripts/approved-release.ts`). No environment, required reviewers or admin-bypass setting is read or
   needed. Refuses unless: manual `workflow_dispatch`; `refs/heads/main` of `yashkumarvaibhav/naukri247`;
   `GITHUB_ACTOR` **and** `GITHUB_TRIGGERING_ACTOR` both `yashkumarvaibhav`; `GET /repos/.../collaborators?affiliation=all`
   shows the owner as the only account with push/maintain/admin (any other writer, any non-read/triage or custom
   role, malformed entries, an empty/non-list answer, 100+ entries or any API/transport/JSON error refuses; read-only
   collaborators do not block). Release keeps the exact-SHA green API/web/crawler push CI and single unexpired
   sealed artifact checks. The gate runs in the secret-free preflight job and again in the secret job before the
   only step that maps secrets; `approved-release.ts` repeats the repo/event/ref/actor checks before reading the
   token. The four secret names are unchanged and now read as **repository Actions secrets**. Workflow token
   permissions narrowed to `contents: read`, `actions: read` (`deployments: read` dropped).
   **Token access verified, not assumed:** GitHub's "permissions required for GitHub Apps" lists
   `GET /repos/{owner}/{repo}/collaborators` under *Metadata: read* (installation tokens supported), and
   GITHUB_TOKEN always gets Metadata read. A new push-only web job `release-gate-probe` (job permissions
   `contents: read` only) calls that API with `github.token`: it read **1 entry** and printed
   "Owner-only writer check: would pass" ([run 41980694698](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41980694698)).
   The probe fails CI only when the API is unreadable/malformed; it reports, not enforces, the writer verdict.
2. **Real cf CLI flags are checked** (`web/scripts/check-cf-flags.ts`, web CI step right after `npm ci`). It runs the
   locked cf 0.15.0's `--help` for `deploy` and `workers deployments create` with empty HOME/config/cwd and no
   `CLOUDFLARE_*` variables (it refuses to run if any are set), requires exit 0, non-empty, non-top-level help, and
   whole-option matches for every flag. Flags come from `web/scripts/cf-args.ts`, now the single source for both
   deploy entry points (`approved-release.ts` and the older `release-preview.ts`).
   **It found a real bug:** cf 0.15.0 `deploy` has no `--no-provision` (failed run
   [41980203041](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41980203041)). Removed in `a0ba429`;
   nothing is provisionable anyway (config declares only three secret bindings, no KV/D1/R2/queues). Deploy now
   uses `--prebuilt --mode production --secrets-file`; rollback `--worker --strategy --versions` (all present).
3. **Handoff:** `docs/RELEASE.md` §6 explains the gate in plain words, lists the four repository secrets and where
   to create them, and the Cloudflare token's minimum permissions; §8 and secret custody no longer mention an
   environment/review step. TRACEABILITY RL-1/RL-6/RL-7 current.

### Tests added/changed (all run only in Actions)

- `ops/test_release_policy.py` (16 tests): happy path release, read-only collaborator allowed, rollback happy path;
  refusals for wrong actor, wrong triggering actor, non-main ref, non-dispatch event, other repository, invalid
  inputs (each before any network call, for release and rollback); extra writer (write/maintain/admin, push flag,
  custom role, role-only), owner missing/without write/empty list, malformed or 100+ responses, API failure;
  `github_get` missing token and HTTP 403/URL/timeout/JSON errors; unchanged CI/artifact refusals.
- `ops/test_release_workflows.py` (2 tests): exact permissions, no `environment`/job `permissions`/job `if`,
  policy rerun before the single secret step, secret names; no other workflow mentions the release secrets.
- `web/src/approved-release.test.ts`: owner-gate refusals (actor, triggering actor, ref, event, repo, non-Actions)
  and happy path; exact argument builders; runner-level refusals before subprocess/network.
- `web/src/cf-flags.test.ts` (3 tests): covered commands/flags, whole-option matching, failure modes
  (missing flag, failed/empty help, top-level help fallback, spawn error).

## CI evidence

**04r-b, validated SHA `dc61ce4`** (all success):

- [API 41980694690](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41980694690): **53/53** Java tests;
  actionlint now also covers `web.yml`; dev connected browsers **28 passed / 4 deliberate mode skips**, production
  **28 passed**; outage setups 1 per mode; stopped-API 2 dev + 4 production checks.
- [Web 41980694698](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41980694698): **54/54** unit (49 + 5
  new), **18/18** release policy/workflow unittests, cf flag check ok for both commands, `release-gate-probe` ok,
  typecheck, builds, private-output guards, **6** web-only browsers, sealed release candidate.
- [Crawler 41980694623](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41980694623): unchanged suite green.
  Crawler diff `300a09e..dc61ce4` and `dec0e97..dc61ce4`: **0 lines**.

**04r-a, final SHA `300a09e`** (all success; was "pending" here before):
[API 41976860113](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41976860113) **53/53** tests,
28 dev + 28 production browser checks;
[web 41976860108](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41976860108) **49/49** unit plus
workflow/policy unittests, builds, guards;
[crawler 41976860075](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41976860075).

### Where things ran / limits

Laptop: reading files, Python string edits of source/docs, `git` (diff --check/add/commit/push), `gh run
list/view/watch`, and reading GitHub/Cloudflare docs pages. No local build, install, test, browser, DB or provider
command. No GitHub secrets, environments or settings, no Cloudflare/Azure/Google/Resend change, no deploy,
rollback, dispatch or merge. The only live API use is the CI probe's read of this repo's collaborators with the
default read-only workflow token. Not verified: a real `workflow_dispatch` of release/rollback (that needs the
owner's secrets and approval), real-token Cloudflare permissions, and cf CLI behaviour beyond `--help` (e.g.
whether 0.15.0 rejects or ignored the old unknown flag).

## 04r-a progress — audit follow-up (historical)

2026-11-05. Audit `../audits/04r-release-readiness.md` marked `dec0e97` Changes needed; checklist
`../audit-checklists/04r-a-rollout-blockers.md`. Fixes implemented on the same branch; final CI green at `300a09e` (see CI evidence above). The
environment-based approval gate described below was replaced in 04r-b by the owner-only manual-run gate.

- Provisioning now runs as database-owning `naukri247admin`, NOSUPERUSER + CREATEROLE/CREATEDB, with a separate
  crawler login owning jobs and PUBLIC CONNECT revoked. The image superuser only constructs that fixture.
  API-role provisioning never mutates jobs ACLs: it checks effective schema/relation/sequence/function rights
  and aborts atomically on unsafe grants. CI injects PUBLIC schema/table/sequence/function exposure, proves no partial role/schema,
  then provisions safely; the crawler still reads/writes afterwards. Existing API migration/isolation proof stays.
- Only temporary SET membership is added (INHERIT FALSE), used for CREATE SCHEMA AUTHORIZATION and revoked before
  commit. PostgreSQL's automatic bootstrap ADMIN-only membership cannot be revoked by a non-superuser; it remains
  SET FALSE / INHERIT FALSE, documented and tested. Optional owner-only `ops/jobs-isolation.sql` is separate.
- Checked-in manual `release-worker.yml` and `rollback-worker.yml` use `naukri247-production` with owner approval.
  Read-only preflight refuses absent/unsupported reviewer protection or admin bypass; release requires exact-SHA
  green API/web/crawler push CI and pins one unexpired sealed Worker artifact ID. Approval precedes environment
  secrets. Trusted code guards snapshot/output hashes, fixed account/Worker, SHA and live health, uploads only
  prebuilt bytes, prints the Worker UUID and scrubs a 0600 RUNNER_TEMP binding file outside the checkouts. Rollback
  takes only a UUID and targets the fixed Worker/account at 100% using the same environment.
- Environment secrets have four exact names in RELEASE §6; the token is process-only and never in the three-binding
  JSON. Refusal/policy/workflow/runner tests use fixtures and injected transports, never real credentials or dispatch.
- Production requires `sslmode=verify-full`, rejects require/custom factory/hostname verifier URL overrides, and
  uses `org.postgresql.ssl.DefaultJavaSSLFactory` with the JRE CA trust store. The unit pins `--server.port=8788`;
  SERVER_PORT is removed from the production env example. RELEASE/README/TRACEABILITY updated.

No GitHub environment/secrets/settings, provider/DNS resources, deploy, rollback or merge was created/run here.
GitHub documents private-repository required-reviewer plan restrictions; the owner must verify availability
before the later setup. No paid plan/public visibility/weaker approval fallback is authorized or selected.
The GitHub user API did not expose a plan name with the available token, so approval-feature availability is
not confirmed. Actual Azure privileged-role behavior, certificate chain, GitHub approval/API permissions and live CLI/token
permissions remain unverified; CI models/tests the contracts without touching them.

## Original 04r evidence (historical; superseded by 04r-a above)

## Progress / handoff

**Ready for independent audit.** Implementation/test SHA `39f7bc5964e3a9f274d1ed12fbc5851adf82e79e` has green
API/web/crawler CI, and all 12 distinct focused production captures were inspected. This report is an evidence-only
follow-up: the completion reply records the report-inclusive final branch head and its exact green CI. Resolve it
with `git rev-parse origin/task/04r-release-readiness`. No implementation scope remains running or blocked.

This prepares the release only. Independent orchestrator audit, resource/setup approval, merge/deploy approval,
live smoke checks and owner acceptance remain separate gates. No deployment, resource/provider/DNS changes,
real provider tests or merge occurred.

## Delivered

- Connected account/profile/private-job/origin/browser checks now run on both Vite dev and the **built production
  Worker** in Actions. The production connected stage selects all applicable suites explicitly (no mode skips).
  Separate runs obtain a real isolated session in both modes, stop the API and prove jobs/detail/profile fail
  closed while home/privacy remain available. Test-only mail/OIDC providers stay on loopback and out of the jar.
- Actions embeds the git SHA in Spring Boot build-info, verifies that SHA through actual HTTP/DB integration,
  and publishes the jar, its SHA256 and release-sha.txt. `/api/health` reveals exactly `sha` and
  `databaseReachable`: 200/true or 503/false, private/no-store, no dependency/host/error details.
- The supported Worker release entry point now requires SHA-sealed prebuilt Actions output and the original
  3,494-job snapshot guard. It checks every output-file hash and the candidate SHA, then probes the live API with
  the same API origin/gateway binding that it will upload. Wrong SHA, missing/unhealthy/unreachable API, redirect,
  malformed health, modified output or snapshot refuses before the uploader. Successful deployment output must
  include a Worker UUID, which is printed with the SHA. No upload occurred; tests use a stub uploader.
- `web/release/approved-snapshot.json.gz` is the accepted **public job metadata** source (149,265 compressed bytes),
  SHA256 `51eac8f6f64776b7fabf84f97bcb762045446860707c49a411257006c16e45c2` after decompression. Including this frozen
  input lets ordinary Actions produce the actual approved release candidate instead of rebuilding on the laptop.
  Browser fixtures stay separate. The snapshot/private-output guards run on both fixture and release builds.
- Production gateway admission runs before mutation Origin/CSRF/account/database work for all `/api` paths,
  including health, callbacks and unknown routes. Missing/wrong/duplicate keys are refused; the comparison uses
  `MessageDigest.isEqual` through the existing crypto helper. Dev/CI loopback modes continue working. The service
  pins production mode and `127.0.0.1`; production requires a nonempty strong gateway setting, full build SHA and
  explicit TLS DB mode (including duplicate/ambiguous mode rejection).
- SQL template creates `naukri247_api` owning only `app`, revokes PUBLIC schema/job/database creation privileges,
  and has no real password. CI migrates V001–V003 and runs all persistence tests as that login, then proves jobs
  SELECT/INSERT/UPDATE/DELETE/DDL, public DDL and database schema CREATE are denied. Pool maximum 4 / minimum 1;
  role connection limit 6. No crawler role/schema/code migration was run or changed.
- `ops/naukri247-api.service`: dedicated user, external root-only env, JRE 25 on arm64/x86_64, 384 MiB heap,
  metaspace/code/direct caps, memory high/max 640/720 MiB, restarts and basic systemd hardening. Tunnel template
  accepts only `api.naukri247.tech` to loopback, then returns 404 for everything else. `api/.env.example` includes
  all runtime variable names only; optional Google endpoints retain official defaults when omitted.
- Public `/privacy` notice states what is stored, Hong Kong/Cloudflare/Resend, optional Google sign-in, no ads/sale,
  retention/7-day restore points and manual `privacy@naukri247.tech` deletion requests until in-app deletion.
  Signup states acceptance and links it; the shared footer links it too. Brand fonts are self-hosted on the Worker
  from four exact Fontsource 5.3.0 packages, with their OFL license text at `/fonts/licenses.txt`. This follows
  BRAND's existing self-host option and avoids Google Fonts requests before a Google sign-in choice. CSP permits
  same-origin fonts only. Browser checks verify zero off-origin requests and real WOFF2 bytes for all five faces.
- Dirty profile drafts warn on in-page navigation and native unload. Cancel retains edits; accepting an in-page
  departure discards them. Explicit Save, section switching, conflict handling, pagehide scrub and dirty-editor
  cross-tab sign-out clearing remain covered. Completion says “% profile complete”, hides unknown-duration copy
  when both counts are zero, and load-failure actions have flex/wrap spacing.
- `docs/RELEASE.md` covers the ordered owner/orchestrator Azure/Cloudflare/Google/Resend work, free-capacity checks,
  role → API → keyed live health → Worker secrets → prebuilt Worker order, expected smoke outcomes, secret custody,
  backup limits and rollback commands. RL-1–RL-8 rows are in TRACEABILITY.

## Pre-live migration correction and rollback limits

PostgreSQL checks database CREATE even for `CREATE SCHEMA IF NOT EXISTS app` when the schema already exists.
V001 now checks `to_regnamespace('app')` before issuing CREATE, so the preprovisioned API login needs no database
CREATE. **This changes the pre-live V001 checksum**. No live app migration was applied here. A fresh app schema
is the first-release path; an environment with the earlier applied V001 needs separate reviewed history handling,
never blind Flyway repair. V002/V003 are unchanged.

There is no asserted previous production API jar for this first launch. The runbook restores the known public
Worker version `71644a0a-8c91-4663-ac65-3d1c795976fd` (recorded history, not refreshed live here), then stops the new
API if no previous jar exists. That Worker restores public snapshot browsing and has no account/profile UI.
Subsequent releases retain an exact previous jar and restart it on the additive schema. Existing personal records
are never dropped for rollback. Migration/database restore is not the ordinary rollback procedure.

## CI evidence

Validated implementation/test SHA: `39f7bc5964e3a9f274d1ed12fbc5851adf82e79e`.
All three workflows completed **success** for that exact SHA:

- [API](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41970716623): **52/52** Java tests (48 real
  DB integration + 4 production gateway/configuration MVC tests), V001–V003 under the limited role, explicit SQL
  denial/ownership proof, catalog parity, jar fake-provider exclusion and final committed-source format parity.
  Dev connected browsers **28 passed / 4 deliberate mode skips**; production connected **28 passed / 0 skips**;
  valid-session outage setups **1 per mode**; stopped API **2 dev + 4 production** checks, no skips.
- [Web](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41970716607): **46/46** unit tests, typecheck,
  fixture and approved-snapshot builds/private-output checks, **6** applicable web-only browsers. Its 26
  connected/setup cases are intentionally inapplicable without the API; those cases run in the API workflow.
- [Crawler](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41970716598): unchanged vet, staticcheck,
  gosec, govulncheck, race suite, classifier/extraction checks and linux/arm64 + linux/amd64 Go builds, all green.

Artifacts for that SHA (7-day retention; the report-inclusive final SHA gets its own fresh equivalents):

- [API jar + jar SHA256 + release SHA](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41970716623/artifacts/13388499792)
- [Prebuilt approved-snapshot Worker + sealed file hashes](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41970716607/artifacts/13389985100)
- [Focused production screenshots, 1.4 MB archive](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41970716623/artifacts/13388869712)
- [Full dev/production browser reports and screenshots](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41970716623/artifacts/13389617066)
- [API test reports](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41970716623/artifacts/13389850604)
- [CI-formatted Java sources](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41970716623/artifacts/13389178999)
- [Catalog/provenance](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41970716623/artifacts/13389592191)

Inspected **12 distinct production PNGs**: privacy, initial draft, saved student, profile load-unavailable,
sign-out-cleared profile and stopped-API signin, each at **360×900** and **1280×900** viewports. Readable notice,
actual same-origin brand fonts, contained profile controls/copy, no zero unknown-duration line, separated error
buttons and no personal/job content after revocation/outage. These are synthetic CI accounts, not a live pilot.
The focused artifact has 14 PNG entries because privacy attachments duplicate its two source captures.

Earlier CI caught missing Boot test modules/slice configuration, the limited-role schema CREATE issue, a snapshot
metadata substring false positive for short numeric IDs, and native reload-dialog automation ambiguity. All are
resolved; native tab-close cancellation now tests beforeunload without the reload automation path. Font migration
also required changing CSP to same-origin fonts. No test/release guard was disabled. Final evidence above covers
all fixes, with no failed steps hidden by source formatting or browser skips.

## Commands and where execution happened

Everything that builds, formats, tests, starts a server/database or opens a browser ran **only in GitHub Actions**.
The complete repeatable command definitions are `.github/workflows/api.yml`, `web.yml` and unchanged `crawler.yml`.
Core commands executed there:

```sh
# API: shared catalog generation/parity, formatter, real PostgreSQL + limited-role setup/proof.
mkdir -p crawler/cmd/profile-catalog
cp tools/export-profile-catalog.go crawler/cmd/profile-catalog/main.go
(cd crawler && go run ./cmd/profile-catalog "$GITHUB_WORKSPACE")
rm -rf crawler/cmd/profile-catalog
# CI's downloaded google-java-format 1.37.0 runs, then source parity is required at job end.
mvn -B -f api/pom.xml -Drelease.sha="$GITHUB_SHA" verify
psql "$CI_API_URL" -v ON_ERROR_STOP=1 -f ops/verify-api-role.sql
(cd api/target && sha256sum naukri247-api-0.1.0.jar)
# A test-classpath CiServer is launched with disposable PostgreSQL/fake providers, never a real provider.
# Web checks, after npm ci and Chromium setup:
npm run prepare:fixture
npm test
npm run typecheck
npm run build
node --experimental-strip-types scripts/check-private-output.ts
NAUKRI247_ACCOUNT_CI=1 npm run test:browser
NAUKRI247_ACCOUNT_CI=1 NAUKRI247_WORKER_BUILD=production npx playwright test browser/accounts.spec.ts browser/profile.spec.ts browser/private-jobs.spec.ts browser/origin-alias.spec.ts browser/preview.spec.ts browser/privacy.spec.ts
# Both modes then run outage-session setup; CI kills the isolated API before stopped-backend checks.
NAUKRI247_WORKER_BUILD=production NAUKRI247_OUTAGE_STORAGE="$RUNNER_TEMP/naukri247-outage-state.json" npx playwright test browser/account-unavailable.spec.ts browser/privacy.spec.ts --grep-invert 'signup states'
# Actual approved release candidate, without Cloudflare credentials/upload:
gzip -dc release/approved-snapshot.json.gz > "$RUNNER_TEMP/naukri247-approved-snapshot.json"
NAUKRI247_SNAPSHOT="$RUNNER_TEMP/naukri247-approved-snapshot.json" npm run prepare:review
npm run build
node --experimental-strip-types scripts/check-private-output.ts
node --experimental-strip-types scripts/release-candidate.ts
# Unchanged crawler workflow: vet/staticcheck/gosec/govulncheck, race suite, classifier/extraction and cross-builds.
```

Local commands were reads/searches, source/JSON edits, compression of the already accepted public input, git
status/diff/log/add/commit/push, `gh run list/view/download` / Actions metadata reads, and artifact inspection.
Downloaded CI formatter output was copied back to source; no local formatter/build/test/browser/DB was run.
Font dependency resolution ran once in a temporary Actions preparation step; the exact lockfile was recovered
from its artifact. Original unrelated lock metadata was preserved. No dependencies were installed on the laptop.
The preparation step was removed; final CI uses only `npm ci` against the committed lock.

## Limits / next owner

No Azure/Cloudflare/Google/Resend/DNS mutation, deploy, merge, real provider call or production secret was used.
No live DB, VM, tunnel, mailbox, consent-screen publishing, Google login or email-deliverability check occurred.
CI's Postgres is disposable loopback without TLS; production TLS mode/startup rejection is tested, and the
runbook requires Azure secure-transport enforcement. Gateway MVC denial tests prove zero account/DB interactions;
right-key route tests admit routing and health, while account/profile integration and browsers run with fake
providers in loopback CI mode. This is not a full production-environment end-to-end test.

The jar/unit are architecture-neutral with architecture-matched JRE 25; no real Arm host or 1 GB load/capacity
measurement was performed. Full WCAG, phone LCP, real-user scale, previous-jar live rollback and real CLI upload/
version output remain rollout checks. No claim that manual deletion processes, legal compliance or R2 backups
are complete. Resume import, in-app deletion, R2 dumps, matching and broader source expansion stay deferred.
The crawler diff against `ca4695b` is empty. Hand back to the orchestrator for independent audit.
