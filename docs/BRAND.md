# naukri24x7 — brand and design guide

_Written 2026-11-02 from the user's own site **yashkumarvaibhav.me** (the user's chosen inspiration for colours,
fonts, homepage scroll behaviour and the overall brand). Values below were read from that site's CSS/JS on
2026-11-02. Use this for every website task. Don't copy the site's content or code; reuse the design language. Mockups: `docs/design/screens.html`. The homepage-only motion rule in §5 is **agreed** (user, 2026-11-02)._

## 1. Feel

Warm, dark and calm. Near-black warm brown background, off-white text, one warm orange accent, large tight
headlines, small monospaced labels, and a few rich "scroll scenes" on the homepage. It should feel crafted and
personal, not like a generic job board.

## 2. Colours (design tokens)

| Token | Value | Use |
|---|---|---|
| `--bg` | `#15110f` | Page background (also `theme-color`) |
| `--surface` | `#211813` | Cards, panels |
| `--surface-2` | `#2a1d16` / `#241a14` | Raised elements, nodes, hover |
| `--text` | `#f5eee7` | Main text |
| `--muted` | `#b4a79e` | Secondary text, metadata |
| `--line` | `#ffffff1c` | Borders, dividers (also `#ffffff12` for faint ones) |
| `--accent` | `#ff9b57` | Brand orange: links, highlights, key buttons, active states |
| `--accent-soft` | `#ffb77f` / `#ffb379` | Hover/lighter accent |
| `--accent-deep` | `#8d4826` | Pressed states, accent borders |
| `--accent-glow` | `#ff9b57` at 4–50% alpha (`…09`, `…1a`, `…28`, `…50`) | Glows, focus rings, subtle fills |
| `--tan` | `#d3a27b`, `#b99a83` | Illustrations, charts |
| `--header-bg` | `#15110fe8` + `backdrop-filter: blur(20px)` | Sticky header |
| `--intro-bg` | `#080604` | Intro screen |

**Light "peach" sections** (used for one standout band per page, inverted colours):
background `#ffc391`, text `#3b2112`, muted `#785035`, line `#3b211233`, accent `#4a2814`, accent text on accent
`#fff0e2`.

Status colours for the job app (new, not on the source site; keep them warm and readable on `--bg`):
success `#7fcf9a`, warning `#ffd166`, error `#ff7a6b`, info `#9cc3ff`. Check WCAG AA contrast before use.

## 3. Fonts (Google Fonts, `display=swap`)

| Role | Font | Notes |
|---|---|---|
| Headings, wordmark | **Bricolage Grotesque** (opsz 12–96, weights 400–800) | Big and tight: h1 `clamp(62px, 6.15vw, 97px)`, weight 500, line-height 0.99, letter-spacing −0.045em; h2 ~52px |
| Body, UI | **DM Sans** (400–700) | Body ~15–16px; descriptions ~15px in `--muted` |
| Labels, metadata, numbers | **DM Mono** (400–500) | Small uppercase labels ("PROJECT 01 OF 05"), job IDs, dates, salary figures, counters |
| Emphasis | **Instrument Serif** italic (400) | One or two words inside a heading, often in `--accent` (e.g. "jobs that *fit you*") |

Load only the weights used. Self-host or preconnect for speed. For the open pilot (RL-5), serve the same
fonts through the Worker from pinned Fontsource packages; no visitor requests go to Google Fonts. Licenses
are available at `/fonts/licenses.txt`. Google sign-in remains an explicit choice.

## 4. Shapes and layout

- Radii: 8px (inputs, small cards), 12–16px (cards, panels), 30px (pill buttons, chips), 50% (avatars, dots).
- Sticky header 88px (shorter on mobile), translucent with blur, 1px bottom border in `--line`.
- Generous spacing (sections ~90px vertical padding on desktop); content max width ~1200px.
- Thin 1px lines instead of heavy shadows; glows use the accent at low alpha.
- App pages (jobs, profile) use the full app container `min(1680px, 100% − 48px)`. The profile page is a sticky
  left rail · editor · sticky live preview from 1024 px and stacks with an Edit/Preview toggle below (UX-SPEC §3a).
- Every footer carries the D-060 disclaimer in small muted text under the privacy links.

## 5. Motion and homepage scrolling

The source site's homepage uses:
1. **Intro screen** — full-screen `#080604` with a canvas starfield, a thin progress bar and text fading in, then
   fades out (~0.5s).
2. **3D hero** (Three.js canvas) that pauses when off-screen (IntersectionObserver).
3. **Pinned "scroll scenes"** — a section sticks (`position: sticky`) while scrolling drives a 0→1 progress value;
   cards slide in from the right (~180px) and fade in; small buttons jump to each phase with smooth scrolling.
4. **Stacked deck** — cards pile up like a deck as you scroll, with "01 / title · PROJECT 01 OF 05" mono labels.
5. Smooth scrolling for in-page links; a **pause-motion** switch; all motion turned off for
   `prefers-reduced-motion`, and on small screens (width ≤ 1050px or height < 740–800px) scenes become static.

**For the current naukri24x7 public preview (user choices, 2026-11-04 / D-041):**
- **Homepage only** gets scroll storytelling: e.g. a pinned scene "We crawl every career page → remove duplicates →
  match to you" with progress-driven cards, and a stacked deck of sample matched jobs.
- Intro screen: **first visit only, ≤ 1.2s, skippable, never blocks content**; skip it entirely for returning users.
- 3D/canvas: optional, lazy-loaded after the page is usable, paused off-screen; a CSS gradient fallback.
- **App pages (job list, job page, tracker, settings) stay calm and fast:** no scroll hijacking, only small fades and
  hover states.
- Keep the source site's rules: `requestAnimationFrame` with passive scroll listeners, static fallback on small
  screens and honour `prefers-reduced-motion`. The user removed the visible pause-motion toggle from this preview.
- Keep desktop job cards, a collapsible mobile filter bar and orange form controls. The detailed export/crawl/hash
  panel is omitted at the user's request. Both timestamps remain in the packaged snapshot; its export time must
  never be described as a fresh source crawl. Personal matching is a later milestone.
- Performance budget: homepage Largest Contentful Paint under 2.5s on mid-range phones; animation code loaded after
  the first render. The site must never show an error page (see `docs/SPEC.md` WE-1).

## 6. Display name and wordmark (D-051, agreed 2026-11-05)

The user-facing name is **naukri24x7** (lowercase ASCII `x`). The header uses `naukri` in
Bricolage Grotesque 600 and the theme's text colour, followed by `24x7` in DM Mono and
`--accent` orange. Keep it readable and within the header at 360px in both themes.
The favicon is orange `24x7` on the warm dark background, sized for 16–32px tabs.

Use naukri24x7 in page titles, visible copy, privacy copy, email subject/body and TOTP
issuer/label. Domain `naukri247.tech`, email addresses and all internal identifiers
remain naukri247. Keep both `naukri247` and `naukri24x7` reserved as usernames.

## 7. Theme

Dark by default (matches the source site). The current preview also has a remembered light theme, switched from
the header and built from the peach palette (user request, 2026-11-04).
