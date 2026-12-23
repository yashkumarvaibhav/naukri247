# Scheduled crawler database startup

## Progress

- 2026-12-23 — Traced the CLI and pgx pool path from the clean task branch at
  `c35ff39c8b146cb5e0c0292f4895261df65d0261`. Added safe store diagnostics
  and fake pool tests. Scheduled CLI handling and Actions verification follow.

## What the incident establishes

The supplied December 22 evening exit reached `runCrawl`'s `store.Open` error
branch after configuration validation and seed loading. It returned 1 before
migration, housekeeping, the scheduled pause check, coverage publication,
board processing or a success ping. The next morning reached boards. Neither
observation identifies the original fault.

`RequireDatabase` already parses the settings and checks TLS policy.
`Open` parses again, builds the pgx pool, then pings it. With zero minimum
connections, that first acquire can include resolution, connection, TLS,
authentication and the session search path setup. The previous CLI collapsed
all three open stages into the same message. The driver can join failures
from multiple addresses. No historical errors can be reconstructed.
