# naukri24x7 — brand and design guide

_Written 2026-11-02 from the user's own site **yashkumarvaibhav.me** (the user's chosen inspiration for colours,
fonts, homepage scroll behaviour and the overall brand). Values below were read from that site's CSS/JS on
2026-11-02. Use this for every website task. Don't copy the site's content or code; reuse the design language. Mockups: `docs/design/screens.html`. The homepage-only motion rule in §5 is **agreed** (user, 2026-11-02)._

## 1. Feel

Dark, calm and neutral. Near-black background, off-white text, one orange accent, large tight headlines,
small monospaced labels, and a few rich "scroll scenes" on the homepage. It should feel crafted and personal,
not like a generic job board. D-072 replaces the earlier warm-brown colours; the type, shape and motion below
stay as they were.

## 2. Colours (design tokens)

D-072 (2026-12-02). The owner chose the live USS 360 neutrals and brand orange: page `#101012`, panels
`#18181b`, raised surfaces `#202024`, orange `#ff7438`. Supporting grays and status colours are set here so
text and controls stay readable. Dark is the default. The remembered light theme uses neutral gray and white
surfaces. `#ff7438` is too light for small text on those surfaces, so light text, links and focus use
`#9a3412`. Orange fills stay `#ff7438` in both themes, with `#101012` labels.

| Token | Dark | Light | Use |
|---|---|---|---|
| `--bg` | `#101012` | `#f4f4f5` | Page background and browser `theme-color` |
| `--surface` | `#18181b` | `#ffffff` | Cards and panels |
| `--surface-2` | `#202024` | `#e4e4e7` | Raised inputs and hover |
| `--text` | `#f4f4f5` | `#18181b` | Main text |
| `--muted` | `#b4b4bc` | `#5c5c66` | Secondary text and metadata |
| `--line` | `#303035` | `#d4d4d8` | Quiet structure lines on cards, panels and dividers. Dark matches the USS 360 border |
| `--edge` | `#8a8a96` | `#6a6a74` | Strong borders on fields, buttons, checks and other controls |
| `--accent` | `#ff7438` | `#9a3412` | Links, focus ring, selected checks. Brand orange where the contrast holds |
| `--control` | `#ff7438` | `#ff7438` | Primary button and other orange fills |
| `--peach-text` | `#101012` | `#101012` | Label on an orange fill |
| `--accent-soft` | `#ff8f5a` | `#ff8f5a` | Primary button hover fill |
| `--accent-deep` | `#de5820` | `#7c2d12` | Darker orange. Dark remains a fill; light is a deeper text orange |
| `--accent-glow` | `#ff743838` | `#9a341238` | Focus halo |
| `--header` | `#101012e8` | `#f4f4f5f2` | Sticky header, plus `backdrop-filter: blur(20px)` |
| `--peach` | `#ff7438` | `#ff7438` | The one homepage standout band |
| `--peach-muted` | `#1a1a1e` | `#1a1a1e` | Secondary text on that band |
| `--ok` | `#3dd68c` | `#064e3b` | Success |
| `--warn` | `#f5c451` | `#78350f` | Warning |
| `--err` | `#ff8b9a` | `#881337` | Error, kept distinct from the brand orange |
| `--info` | `#9dc2ff` | `#1e3a8a` | Info |

Focus is a 2px `--accent` outline with a 3px offset (2px on the job panel and the resize divider) and the `--accent-glow` halo.
A checked box keeps the orange fill and paints a geometric check from `/check.svg` (dark ink `#101012`) or `/check-light.svg` (white ink). Those are same-origin images, so the existing `img-src 'self'` policy can show them.
Share rows stay in this palette. Copy, Email and the device share sheet use original utility icons in `currentColor`. WhatsApp, LinkedIn, X, Facebook and Telegram use the Simple Icons glyphs (CC0-1.0, https://github.com/simple-icons/simple-icons), inlined in the page. Those names and logos belong to their owners. The page does not request an external image for them.
The intro screen stays on the dark tokens even when the page theme is light: `#101012`, `#f4f4f5`, `#ff7438`.
The authenticator QR stays black on white so it can be scanned. CI checks rendered text at 4.5:1 and
control boundaries and focus at 3:1.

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
- App pages (jobs, profile) use the full app container `min(1680px, 100% − 48px)`. The saved `/profile`
  view sits in a column about 920 px wide: a compact identity header, populated sections, and on a wide
  screen a narrative column beside a supporting column (UX-SPEC §3b). Editing keeps the sticky left rail ·
  editor · sticky live preview from 1024 px and stacks with an Edit/Preview toggle below (UX-SPEC §3a).
  From Jobs, Profile uses the context slot in UX-SPEC §5a. The compact identity, details and bio lead into
  saved sections. Their editing dialogs use the same controls as the full-page editor.
- Every footer carries the D-060 disclaimer in small muted text under the privacy links.

## 5. Motion and homepage scrolling

The source site's homepage uses:
1. **Intro screen** — full-screen `#101012` with a canvas starfield, a thin progress bar and text fading in, then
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
The favicon is `#ff7438` text reading `24x7` on `#101012`, drawn as our own SVG, sized for 16–32px tabs.

Use naukri24x7 in page titles, visible copy, privacy copy, email subject/body and TOTP
issuer/label. Domain `naukri247.tech`, email addresses and all internal identifiers
remain naukri247. Keep both `naukri247` and `naukri24x7` reserved as usernames.

## 7. Theme

Dark by default. The header theme control still stores `naukri247_theme` as `light` or `dark` and applies it
on the next page. Light surfaces are the neutral grays in §2, with `#9a3412` for orange text and `#ff7438`
for orange fills (user request, 2026-11-04, colours updated by D-072).
