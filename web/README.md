# naukri247 website preview

Public job browsing for the review build. The Worker reads one snapshot that `prepare:review` copies into `web/data/` at build time. That copy is gitignored. GitHub Actions uses `fixtures/preview-snapshot.json` instead of the 3,494-job file.

## Checks

From `web/`:

```sh
npm ci
npm run prepare:fixture
npm test
npm run typecheck
npm run build
```

The same steps run in `.github/workflows/web.yml`.

## Review snapshot

The allowlisted file is `../research/preview/naukri247-jobs-preview-2026-11-04.json` relative to this repo (override with `NAUKRI247_SNAPSHOT`). `npm run prepare:review` accepts it only when the SHA-256 is `51eac8f6f64776b7fabf84f97bcb762045446860707c49a411257006c16e45c2`, `schemaVersion` is 1, and there are 3,494 jobs.

Publishing waits for review. The command, when that review says to publish, is `npm run deploy:preview` (`cf deploy`). It targets worker `naukri247-preview` on the account `606d0096e033a770d2bf92ce8e4501b4` workers.dev hostname. It does not add a route for `naukri247.tech`.
