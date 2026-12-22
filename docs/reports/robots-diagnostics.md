# Robots failure diagnostics

## Progress

- 2026-12-23 — Verified task branch base and remote main at `25586d5`.
  Traced both wires, added bounded failure evidence and separate cache error
  reporting, with fake transport and temporary cache tests. Board reporting
  and exact-tip Actions verification follow.

## Evidence

The supplied 2026-12-20 evening observation was 26 board skips with
`robots_unavailable`, status zero and `fetch failed`. The supplied 2026-12-21
morning observation was zero such skips. Neither identifies a network fault.
A single origin failure can affect more than one board. No live checks.
