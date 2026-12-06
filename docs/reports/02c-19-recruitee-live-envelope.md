# 02c-19 Recruitee live envelope

## Progress

- Branch `task/02c-19-recruitee-live-envelope` starts at `aa2c9e4e0147c47ad53b29e6e748bd265c9e0754`.
- `4828cee` records the first look. The saved 02c-9 summary did not include the root tag, and the shared lock was held, so the reader stayed fail-closed.
- Envelope metadata for the two permitted routes names a UTF-8 document whose first elements are `hash`, `offers`, `offer`, `id`.
- `34177392d275b843dfa2ffa0c646e156fd2bc612` accepts that `hash` wrapper and the original `offers` root.
- Crawler Actions passed on that commit. Job `crawler / test` started 2026-12-06 11:47:01Z and finished 11:50:50Z (3m49s). [Run 47645633907](https://github.com/yashkumarvaibhav/naukri247/actions/runs/47645633907).
- No API or web workflow. This change does not touch migrations. No new live request in this implementation step. No seed edit, production write, schedule change, merge or release.

## Cause

Both official feeds are valid UTF-8 XML. `logs/rolling-onboarding-2026-12-06/recruitee-envelope-metadata.jsonl` records HTTP 200, `Content-Type: text/xml; charset=utf-8`, no content encoding, no challenge, and the declaration `version="1.0" encoding="UTF-8"`. The element path is `hash` → `offers` → `offer` → `id`. Framestore is 769,606 bytes and Tether is 7,320,536 bytes, the same sizes as the 02c-9 pass.

`Parse` on `aa2c9e4` required the root local name to be `offers`. A `hash` root took the "not an offers document" path, so the board failed closed and stored jobs were left in place.

## What changed

The reader still requests `GET https://{company}.recruitee.com/api/offers.xml` and still reads the whole document. The root may be `offers`, or `hash` with exactly one direct `offers` child. Comments and whitespace may sit around that child. A second `offers` container, any other element child of `hash`, text inside `hash`, an `offers` element nested under another wrapper, or any other root fails the document. After the root, trailing text, a second root, or malformed bytes still fail it.

Offer handling is unchanged. Only `published` is returned. `closed` and `draft` stay out of the open set. Any other status, a duplicate id, an off-host careers link, or an empty `offers` container fails the board, so an incomplete observation does not close stored jobs. A document longer than 5,000 offers is still truncated.

`TestHashWrapperUsesOneOffersContainer` parses a UTF-8 `hash` document with one published offer and one closed offer. `TestCommentAfterTheRootStillParses` allows a comment after either root. `TestIdentityAndIncompleteDocumentsFail` rejects an empty hash, an empty offers container, duplicate containers, an extra sibling, text in the hash, a nested wrapper, a bare offer under hash, a `jobs` root, trailing text, a second root, an off-host link, and an unknown status. The existing closure fixtures still run in the crawler job above.

## Remaining live check

No live request in this step. When the shared lock is free, and without waiting ahead of the active verifier, re-read only these two routes and their robots:

- `https://framestore.recruitee.com/robots.txt` and `https://framestore.recruitee.com/api/offers.xml`
- `https://tether.recruitee.com/robots.txt` and `https://tether.recruitee.com/api/offers.xml`

Stop on 401, 403, 429 or a challenge. Save status, content type, content encoding, the declaration, and the root shape only: one `hash`, one direct `offers`, then `offer`. Do not save offer bodies. Confirm the parser accepts that envelope and that an incomplete or non-200 observation still does not close stored jobs. Leave enrollment, migration, schedule and release to the orchestrator.
