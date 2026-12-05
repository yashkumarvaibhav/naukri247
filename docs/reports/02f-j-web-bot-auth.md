# 02f-j — Web Bot Auth

## Progress

- Branch `task/02f-j-web-bot-auth` started at `33d441f`. Crawler and Worker signing are implemented.
- 2026-12-05 17:55:46 IST, Mudit’s server. The Go and curl transports each returned HTTP **401**
  from Cloudflare’s diagnostic, as expected for a well-formed request with an unregistered key.
  The only test key was mode 0600 and was deleted.
- Crawler CI passed on `a8d29ddaf92d238e006e80aa94d3a2ea464f64a1`.
  [Crawler Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47520136999)
- Web CI passed on `530f6cbdf9a728bda42b3ec87af16d0ae899ccb9` in an isolated check with the
  baseline workflow YAML. All 110 unit tests, type checking, builds, Playwright checks and the
  workerd GET/HEAD signature check passed.
  [Isolated Web Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47520972037)
- With the binding restored, Web CI on `c0bfdf7b944506075674c52eebe4628af2fd0450` stopped at the
  exact release-secret allowlist in `ops/test_release_workflows.py`.
  [Previous integrated Web Actions run](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47521116749)
- The owner approved adding `NAUKRI247_RELEASE_WBA_PRIVATE_KEY` to the release-secret allowlist.
  The rollback allowlist and all other policy assertions have the same source as before.
  [Task branch Actions](https://github.com/yashkumarvaibhav/naukri247/actions?query=branch%3Atask%2F02f-j-web-bot-auth)

## Implementation

- Crawler requests are signed immediately before each send, after politeness waits. Go and Workday
  curl share the signer, including robots.txt, application retries, and redirects allowed by the
  existing policy. The crawler uses a fresh Go connection per signed request to prevent net/http from
  automatically replaying a signature on a stale pooled connection. Workday retains the standard curl
  binary. Its three signature fields go in a temporary 0600 headers file, and its POST body stays on stdin.
- The key file loads once at startup, before crawler network or database work. The key must be an
  owner-only PKCS#8 Ed25519 PEM. There is one startup notice if signing is off and the crawl summary
  reports the mode. Configured invalid keys stop startup with a generic error. The public-key subcommand
  prints a JSON object with `jwk` and `keyid`.
- The Worker signs the directory using the same private key passed to its optional secret binding.
  It publishes exactly one public JWK. GET returns the directory JSON and HEAD returns headers with
  the digest of empty content. Both proofs expire after 60 seconds. Responses disable caching and
  transformations to preserve their method-specific digest and keep expired signatures out of caches.
  A missing or unusable binding leaves an empty 404. The public `/bot` page describes the configured
  signing behavior and displays the quoted agent value and the directory link.
- The owner-only release step maps the GitHub secret `NAUKRI247_RELEASE_WBA_PRIVATE_KEY` to the
  optional Worker binding `NAUKRI247_WBA_PRIVATE_KEY`. The uploader gets the multiline PEM through
  the existing temporary 0600 JSON file. The release runner removes that file after use.

## Protocol decisions

Crawler wire format follows Cloudflare’s implementation of the quoted `Signature-Agent` structured
string from directory draft 03 and covers that header along with `@authority`. Later IETF drafts use
a dictionary for the request header. The deployed Cloudflare format is the one exercised by the live
diagnostic. Cloudflare’s general limits disallow the `req` component parameter on crawler requests.
Its directory instructions require `"@authority";req` on the directory **response**, which signs an
authority taken from the fetching request. [Cloudflare Web Bot Auth](https://developers.cloudflare.com/bots/reference/bot-verification/web-bot-auth/),
[IETF directory draft 03](https://datatracker.ietf.org/doc/html/draft-meunier-http-message-signatures-directory-03),
[IETF architecture draft 02](https://datatracker.ietf.org/doc/html/draft-meunier-web-bot-auth-architecture-02),
[RFC 9421](https://www.rfc-editor.org/rfc/rfc9421.html)

The Cloudflare documentation’s directory example shows authority coverage alone. The current
IETF working-group draft and Cloudflare’s current validator source also verify a signed SHA-256
`Content-Digest` against the JWKS body, so the response includes it. HEAD digests the empty HTTP
content per RFC 9530. The docs’ sample cache lifetime exceeds its sample signature lifetime. The
implementation sets `max-age=0` and `no-store`. [IETF working-group draft 01](https://datatracker.ietf.org/doc/html/draft-ietf-webbotauth-httpsig-protocol-01),
[Cloudflare validator source](https://github.com/cloudflare/web-bot-auth/blob/main/crates/http-signature-directory/src/main.rs),
[RFC 9530](https://www.rfc-editor.org/rfc/rfc9530.html)

## Verification

### GitHub Actions

Crawler CI runs vet, staticcheck, gosec, govulncheck, race tests, benchmark and extraction checks, and
Linux amd64/arm64 builds. Web CI runs the release workflow contract tests, `npm test`,
`npm run typecheck`, the Worker build, and the browser suite. No test suites ran on the laptop.

The directory tests reconstruct the signature base from headers and verify it independently with
Node’s Ed25519 verifier. A workerd test via Miniflare exercises the real directory handler with the same independent check. Cloudflare’s standalone HTTPS validator is an owner check against the public Worker after
release, since the branch has no public HTTPS preview.

### Live probe on Mudit’s server

Used SSH alias `collegeVM-Mudit`. Copied sources into `~/Crypto_Paper_2/naukri247/app/02f-j/crawler`,
sourced `~/Crypto_Paper_2/naukri247/env.sh`, and pointed the writable Go build cache and temporary files
inside `app/02f-j`. Built with the installed toolchain and module cache using
`GOPROXY=off GOTOOLCHAIN=local nice -n 19 go build -mod=readonly -p 2 -o ../naukri247-probe ./cmd/naukri247`.
Checked for `pgrep -f "naukri247-crawler crawl"` using the self-excluding pattern
`[n]aukri247-crawler crawl` before key creation and again immediately before running. No matching
process was present. Probe time was outside the 05:30, 13:30, and 21:30 IST scheduled starts.

With `umask 077`, generated a temporary Ed25519 key using `openssl genpkey -algorithm ED25519`,
checked its file mode, and executed `nice -n 19 ./naukri247-probe web-bot-auth probe --key-file "$key"`.
The command made exactly one request through each wire to `https://crawltest.com/cdn-cgi/web-bot-auth`.
There were no robots lookups, retries, or followed redirects for this fixed diagnostic. The EXIT trap
deleted the throwaway key. A later check found no files in the probe temp directory and removed
the task-local Go build cache with `go clean -cache`. The isolated probe binary remains available
for the owner’s public-key and release checks. The probe printed the following:

```text
Probe time 2026-12-05 17:55:46 IST, throwaway key mode 600
crawltest go=401 curl=401
throwaway key removed
```

No production key was generated. No production credentials, database, scheduled crawler paths, company
endpoints, or deployed services were used for the probe.

## Owner release steps

1. On Mudit’s server, generate the production key into `config/` without shell tracing. The subshell
   uses noclobber so it cannot replace an existing key.

   ```bash
   ssh collegeVM-Mudit
   cd ~/Crypto_Paper_2/naukri247
   source ./env.sh
   (umask 077; set -o noclobber; openssl genpkey -algorithm ED25519 > config/naukri247-wba-ed25519.pem)
   stat -c '%a %n' config/naukri247-wba-ed25519.pem
   nice -n 19 app/02f-j/naukri247-probe web-bot-auth public-key --key-file "$PWD/config/naukri247-wba-ed25519.pem"
   ```

   The last command displays only the public JWK and thumbprint. The released crawler binary exposes
   the same subcommand. Keep the private file at mode 0600. Use a new filename for rotation.

2. From the owner’s authenticated GitHub CLI session, with shell tracing off, stream the same PEM
   into the repository secret over SSH. The PEM stays out of the local terminal, files, and argv.

   ```bash
   set -o pipefail
   ssh -T -o BatchMode=yes collegeVM-Mudit 'cat ~/Crypto_Paper_2/naukri247/config/naukri247-wba-ed25519.pem' |
     gh secret set NAUKRI247_RELEASE_WBA_PRIVATE_KEY --repo yashkumarvaibhav/naukri247
   ```

3. Follow the orchestration runbook for owner-approved release. The final **main** SHA must have
   exact-SHA API, crawler, and web CI. Record the current Worker version and follow the runbook’s
   matching API release steps before dispatching the Worker. The audited Worker workflow refuses a
   release against an API serving a different SHA.

   ```bash
   gh workflow run release-worker.yml --repo yashkumarvaibhav/naukri247 --ref main -f sha="$sha"
   ```

4. Check the public directory before submitting BotBase. GET must be 200 with exactly the operator’s
   public JWK and HEAD must be 200 with signature headers. Run Cloudflare’s `http-signature-directory`
   CLI from an environment where it is installed. Use a build that checks the signed content digest,
   as in the linked current validator source. Expect one validated Ed25519 key with a verified signature.
   Compare its thumbprint with the crawler public-key command.

   ```bash
   directory=https://naukri247.tech/.well-known/http-message-signatures-directory
   curl --fail --silent --show-error "$directory"
   curl --fail --silent --show-error --head "$directory"
   http-signature-directory "$directory"
   ```

5. Submit the draft below in BotBase and monitor **Submission history**. Before Cloudflare
   registers the production key, the same diagnostic with that key should return 401. After acceptance
   and registration, it should return 200 on both wires. Cloudflare also uses 401 for signature
   verification failures, so investigate the reported reason if 401 persists. Run the diagnostic
   from Mudit’s server between scheduled crawls, using the chosen production key on the probe command.

6. After the production-key probe returns 200, install the owner-approved crawler SHA using the
   orchestrator’s update procedure between scheduled runs. Set `NAUKRI247_WBA_KEY_FILE` in
   `~/Crypto_Paper_2/naukri247/config/crawler.env` to the absolute path printed by the following
   command on Mudit’s server. Confirm the next scheduled summary says `web_bot_auth_signing=true`.

   ```bash
   printf 'NAUKRI247_WBA_KEY_FILE=%s\n' "$HOME/Crypto_Paper_2/naukri247/config/naukri247-wba-ed25519.pem"
   ```

### BotBase form draft

- **Bot name** — `naukri247-bot`
- **Documentation URL** — `https://naukri247.tech/bot`
- **Operator** — naukri24x7 (Yash Kumar Vaibhav), `https://naukri247.tech`
- **Short description** — naukri24x7 indexes public job listings from employer career sites and
  hiring systems for job seekers in India. It links applicants to the employer’s original posting,
  follows robots.txt and per-host rate limits, and stops requests to a site when challenged.
- **Access type** — Direct
- **Categories** — Search. If the form also offers legacy categories, Aggregator describes the jobs
  directory. [Cloudflare verified bot classifications](https://developers.cloudflare.com/bots/concepts/bot/verified-bots/)
- **Content use** — Full. We keep and reuse public listing content for the job search index and link
  back to the employer’s posting. [Cloudflare BotBase content-use definitions](https://developers.cloudflare.com/changelog/post/2026-11-09-radar-bots-directory-botbase/)
- **Identity attestation** — Web Bot Auth (called **Request Signature** in the public instructions).
  Validation URL `https://naukri247.tech/.well-known/http-message-signatures-directory`. Optional UA
  value `naukri247-bot/0.1 (+https://naukri247.tech/bot)`.

Cloudflare verification gives sites a verified crawler identity to use in their access decisions.
Each site still controls access. [Cloudflare verified bots](https://developers.cloudflare.com/bots/concepts/bot/verified-bots/)

### Rotation and rollback

For a planned rotation, make a new key at a new 0600 path and contact Cloudflare through the existing
BotBase submission to coordinate registration of its new thumbprint. This implementation publishes
one key at a time. Publish and validate the new key, confirm it returns 200 on the diagnostic,
then switch the crawler setting between runs. If uninterrupted verification is required, coordinate
the cutover with Cloudflare before replacing the published key. Keep the old approved key and Worker
version available for reversal until the change is verified. Revoke and remove old access once the
cutover is complete. If the old key is compromised, remove it from the Worker and crawler at once
and ask Cloudflare to revoke it.

For rollback, remove `NAUKRI247_WBA_KEY_FILE` from the crawler env file and any exported environment
so the next crawler process runs unsigned. To unpublish the directory, use the owner-only
`rollback-worker.yml` workflow with the recorded pre-Web Bot Auth version.

```bash
gh workflow run rollback-worker.yml --repo yashkumarvaibhav/naukri247 --ref main -f version_id="$previous_worker_version"
```

Follow the orchestrator’s runbook for a matching API rollback if restoring a previous release.
Confirm the public directory returns 404 and `/bot` still loads. Retiring signing also requires
removing the GitHub secret and updating or withdrawing the BotBase entry. Check the active Worker
version independently, because deleting the repository secret does not remove a deployed binding.
