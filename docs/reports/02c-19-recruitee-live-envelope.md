# 02c-19 Recruitee live envelope

## Progress

- Branch `task/02c-19-recruitee-live-envelope` starts at `aa2c9e4e0147c47ad53b29e6e748bd265c9e0754`.
- The reader is unchanged. Tether and Framestore still fail closed.
- No GitHub Actions run. This commit does not change `crawler/`, `api/` or `web/`.
- No fresh request. At the time of the check the shared crawl lock was held by the active 02c-17 verifier, so this task did not wait for it.
- No seed edit, production write, migration, schedule change, merge or release.

## Cause

The failure string is produced only by `platform/recruitee` `Parse`. On `aa2c9e4` it is returned in three situations: the body is empty or does not start with `<`; `encoding/xml` returns an error; or the root element's local name is not `offers`. A decode error is replaced by that sentence, so the crawl report does not keep the decoder's own reason.

What the saved 02c-9 pass actually established, from `data/research/02c-9/pass3-requests.json` and `pass3-summary.json` in the 02c-9 tree, and from the sample program still on Mudit's server:

- Both official routes were `GET https://framestore.recruitee.com/api/offers.xml` and `GET https://tether.recruitee.com/api/offers.xml`.
- Robots and both feeds were HTTP 200. Robots allowed the path. Crawl-delay was 0. There was no 401, 403, 429 or challenge.
- Uncompressed sizes were 769,606 bytes (Framestore, 25 offers) and 7,320,536 bytes (Tether, 188 offers). The sample's strict `encoding/xml` token walk, with `CharsetReader` set, consumed each document and found `offer` elements whose direct children include `id`, `status`, `published-at`, `company-name`, `careers-url`, `description` and `locations`. Every status value was `published`.
- The sample did not record the XML declaration, the root local name, the namespace, or `Content-Type` / `Content-Encoding`. The response bodies were not kept.

The later crawl of the same two boards, still on `aa2c9e4`, is in `logs/rolling-onboarding-2026-12-06/fourth-cohort-status.txt` and the onboarding report on Mudit's server. Each host had two HTTP 200 responses and `challenged=0`. The stored reason is exactly `invalid careers portal: recruitee response is not an offers document`. The same sentence is the only Recruitee outcome in the 02c-16 pilot batches and in the 02c-17 verifier log read during this task. Teamtailor feeds in the same fourth-cohort crawl parsed.

A UTF-8 document whose root is `offers` and whose offer fields match that 02c-9 field list already passes `Parse`, including the checked-in fixture. The same function returns this exact error for a declaration other than UTF-8 (`utf8`, `US-ASCII`, `ISO-8859-1`), because `CharsetReader` is nil, and for a root whose local name is not `offers` (`hash`, `jobs`) even when `offer` children are present. The 02c-9 walker accepts both of those shapes. It also returns this error for a body that does not start with `<`, which is what an undecoded gzip payload looks like, and for malformed XML such as a bare `&nbsp;`. The 12:45 token walk rules out that last class for these two documents: a strict decoder with `CharsetReader` set finished both files.

The afternoon client is not the sample client. The crawler sets `Accept: application/xml, text/xml;q=0.9`, sends `Accept-Encoding: gzip` and decompresses only when `Content-Encoding` is exactly `gzip`, can attach a Web Bot Auth signature (`web_bot_auth_signing=true` on that crawl), and does not follow redirects. The sample used the default Go client, `Accept` including `*/*`, and no signature. Those differences can change the bytes that reach `Parse` without changing the HTTP status.

That is not enough to pick one envelope. A non-UTF-8 declaration, a wrapper root, and a non-XML 200 body all produce the stored sentence. The first two are valid documents the reader misses. The third is not, and would include a protection or negotiation page that still returns 200. The saved files do not distinguish them, and the lock was not free for a new look at the two routes.

## What did not change

Fail-closed behaviour stays. An empty shell, a bad status, an off-host link, trailing content, a second root, and an incomplete observation still do not close stored jobs. `data/seed_boards.csv`, migrations, the schedule and production were not touched.

## Remaining live check

When the shared lock is free, and without waiting in front of the active verifier, read only the two already verified routes and their robots. Save the status, `Content-Type`, `Content-Encoding`, the XML declaration, and the root start tag (local name, namespace, structural attributes). Do not save offer bodies. Stop on 401, 403, 429 or a challenge. If that prefix is a UTF-8 `offers` root, the miss is in the client path above. If the declaration is not UTF-8, or the root local name is not `offers` while `offer` children follow, that is the parser gap.
