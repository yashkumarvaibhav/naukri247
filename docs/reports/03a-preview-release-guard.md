# 03a — preview release guard

## Progress

2026-11-04. Branch `task/03a-preview-release-guard` from clean main `69f977bbaa5c2cb0bae68f44cc8635a476a0016f` in `naukri247-03`. Implementation and screenshot inspection are complete. The implementation checkpoint is `214972f746ca61c31be608b82ebd7c0f43ac1195`; [web CI](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41804333514) passed 24 unit tests, typecheck, build and four Chromium browser checks. This report is a separate documentation checkpoint; the final pushed SHA and its CI result are provided at handoff.

No build, test suite or browser ran on the laptop. No deploy, merge, DNS/email change, account work, Azure operation or crawl was performed. Runtime page/render/style/filter code is unchanged from clean main.

## Release behavior

- `prepare-snapshot.ts --out-dir <path>` lets tests write only to a newly created temporary directory. The preparation regression preserves existing normal `web/data/` files byte-for-byte, and preserves previous temporary output when a review source is rejected. Cleanup only removes the test-owned directory.
- `npm run deploy:preview` now runs `scripts/release-preview.ts`. It reads the actual `web/data/preview-snapshot.json`, recomputes SHA-256, parses schemaVersion and counts jobs. Only schemaVersion **1**, **3,494 jobs** and SHA-256 **`51eac8f6f64776b7fabf84f97bcb762045446860707c49a411257006c16e45c2`** qualify. It then checks the metadata sidecar against those bytes before invoking `cf deploy` in this same web directory.
- There are no policy override arguments. Missing, fixture, whitespace-tampered and wrong-schema inputs are tested with a stub uploader, which must receive zero calls. Forging the sidecar's digest/count does not allow fixture bytes through.
- A fixture-only CI build remains supported. CI also hashes the prepared build input before and after `npm test`; both files passed the independent `sha256sum --check` step. A raw `cf deploy` remains a lower-level CLI and is not the supported release procedure.

After audit and a separate publishing authorization, the review packaging and guarded release commands in an authorized release environment are:

```sh
npm run prepare:review
npm run deploy:preview
```

The configured Worker is `naukri247-preview`, already associated with `https://naukri247.tech` and `https://www.naukri247.tech`. These commands were **not executed** in this task. The recovered public-only deployment remains unchanged.

## Exact validation commands

GitHub Actions ran in `web/`:

```sh
npm ci
npm run prepare:fixture
sha256sum data/preview-snapshot.json data/snapshot-meta.json > "$RUNNER_TEMP/naukri247-snapshot-before-tests.sha256"
npm test
sha256sum --check "$RUNNER_TEMP/naukri247-snapshot-before-tests.sha256"
npm run typecheck
npm run build
npx playwright install --with-deps chromium
npm run test:browser
```

Results: **24/24 unit tests**, both data hashes preserved, typecheck/build successful, **4/4 browser checks**. No Cloudflare credentials are supplied to CI and no upload happens. CI uses the 14-job fixture; it does not load or commit the full review dataset. Locally, only source edits, Git/GitHub operations, read-only CLI/registry metadata and `npm install --package-lock-only --ignore-scripts --save-dev --save-exact @playwright/test@1.64.1 @types/node@22` were used. The last command updated manifests/lockfile without installing browser binaries or running build/test scripts.

## Rendered evidence

[Screenshot artifact and Playwright report](https://github.com/yashkumarvaibhav/naukri247/actions/runs/41804333514/artifacts/13309048285), retained seven days. Artifact name: `naukri247-preview-browser-214972f746ca61c31be608b82ebd7c0f43ac1195`.

Inspected all six PNGs: home, browse and light-theme job detail at **360×900** and **1280×900** viewports. Home captures the first viewport; browse/detail capture their full page. Text/cards remain contained and readable; desktop browse shows three columns at 1280px, mobile shows a single column and the open filter disclosure. Detail apply text wraps within the mobile card. These are fixture-built Worker pages, not screenshots of the 3,494-job public deployment.

Browser assertions check horizontal overflow, reaching filters/search/apply through Tab, opening the mobile disclosure with Space, keyword submission by keyboard, the employer apply URL without visiting it, remembered light theme, hidden reduced-motion intro and six static homepage cards. The detailed timestamp/hash panel and pause button stay removed, and docs/TRACEABILITY now reflect the user's 2026-11-04 choices.

## Limits

The positive real-review upload path was not exercised: this step has no deployment authorization and CI intentionally uses only small fixtures. The guard's negative upload boundary and test-output preservation are covered. Screenshots and bounded Chromium assertions do not establish a full WCAG audit, phone LCP, live-data capacity, every browser or every homepage scroll position. Accounts and personalized matching remain later scope.
