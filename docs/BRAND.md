# naukri24x7 — brand and design guide

_Written 2026-11-02 from the user's own site **yashkumarvaibhav.me** (the user's chosen inspiration for colours,
fonts, homepage scroll behaviour and the overall brand). Values below were read from that site's CSS/JS on
2026-11-02. Use this for every website task. Don't copy the site's content or code; reuse the design language. Mockups: `docs/design/screens.html`. See §5 for the current motion rules._

## 1. Feel

Dark, calm and neutral. Near-black background, off-white text, one orange accent, large tight headlines,
restrained secondary text, and a few rich "scroll scenes" on the homepage. It should feel crafted and personal,
not like a generic job board. D-072 defines the neutral palettes. D-082 defines the polish to type, shape and feedback below.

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

## 3. Typography

| Role | Font | Notes |
|---|---|---|
| Headings and wordmark | **Bricolage Grotesque** | Homepage hero at 44–72 px (40 px floor on phones), weight 600, tracking −0.045em. Orange emphasis uses the same face. |
| Body and UI | **DM Sans** | App body 16 px. Homepage prose 18 px. Companies, card metadata and provenance use this face. |
| Counters and loader | **DM Mono** | Small numbers and the branded waiting label. |

**Landing and account screens (D-173, owner checklist 2026-12-12).** Two families only there: Bricolage Grotesque
and DM Sans (DM Mono stays for app counters and the loader; no Instrument Serif or other italic serif). Hero title at
most 72 px and centred; section titles at most 52 px; homepage body 18 px (17 px on phones). The bigger the type, the
tighter the tracking: −0.045em at 72 px, −0.035em at 52 px, −0.02em at 24 px. No eyebrows (small uppercase or mono
labels above headings), no 01/02 numbering, no captions or "scroll to explore" hints.

Serve fonts through the Worker from pinned Fontsource packages. Licenses are available at
`/fonts/licenses.txt`. The homepage sections lead with their headings.

## 4. Shapes and layout

- Cards, panels, dialogs, chips and buttons use `corner-shape: squircle` where supported, with slightly
  larger radii to soften the corners. The fallback is a rounded border. Full-screen sheets sit flush
  with the viewport. Avatars and dots remain circular.
- The open Jobs filter column is 216 px at ≥1280 CSS px. Use 8 px inner padding and 12 px between groups.
  The filter toggle and the folded rail follow the slot model in UX-SPEC §5a.
- Sticky header 88px (shorter on mobile), translucent with blur, 1px bottom border in `--line`.
- Generous spacing (sections ~90px vertical padding on desktop); content max width ~1200px.
- Landing v2 (D-173): one spacing scale, 8 · 16 · 24 · 32 · 48 · 64 · 96 · 144 px, with equal gaps between like
  elements (sections 144 px on desktop, 96 px on phones). Content max width 1240 px. Showcase visuals (the ring, the
  product window, the carousel) may run off the screen edges.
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

**Landing v2 (D-173, 2026-12-12) replaces items 3–4 above and the 22d scenes on the homepage.** Reference:
`docs/design/landing-v2/` (owner-approved mock). Its motion, all optional and all off under reduced motion:
- Buttons: the label rolls up to a copy of itself, the arrow slides out and back in, a soft light follows the
  pointer on orange fills, and primary buttons drift a few pixels toward a fine pointer. Press scales to 0.96.
- Hero: a canvas field of 3D points with pointer parallax; a CSS 3D ring of example cards you can drag or swipe.
- The product window tilts from 3D into place as it scrolls in. How it works pins and follows scroll on wide
  screens and plays on its own on phones.
- Feature cards: pointer glare, small 3D tilt on non-interactive cards, live demos (switch, range).
- The orange band's CSS 3D chip rotates and follows the pointer. A marquee of hiring systems. A draggable, snapping
  role carousel. Count-up numbers. Reveals rise 28 px and fade. The footer's giant wordmark is lit by the pointer.
- Use `requestAnimationFrame`, passive listeners and IntersectionObserver; pause everything off-screen and in
  hidden tabs. No animation library.

**For the current naukri24x7 public preview (user choices, 2026-11-04 / D-041):**
- **Homepage only** gets scroll storytelling: e.g. a pinned scene "We crawl every career page → remove duplicates →
  match to you" with progress-driven cards, and a stacked deck of sample matched jobs.
- Intro screen: **first visit only, ≤ 1.2s, skippable, never blocks content**; skip it entirely for returning users.
- 3D/canvas: optional, lazy-loaded after the page is usable, paused off-screen; a CSS gradient fallback.
- App buttons, cards, chips and links use brief feedback at 170 ms. Feedback uses colour, border,
  shadow and a one-pixel lift or press where appropriate. Keyboard focus keeps the accent outline.
  Reduced-motion mode disables transitions and lift/press movement.
- Keep the source site's rules: `requestAnimationFrame` with passive scroll listeners, static fallback on small
  screens and honour `prefers-reduced-motion`. The user removed the visible pause-motion toggle from this preview.
- Keep desktop job cards, a collapsible mobile filter bar and orange form controls. The detailed export/crawl/hash
  panel is omitted at the user's request. Both timestamps remain in the packaged snapshot; its export time must
  never be described as a fresh source crawl. Personal matching is a later milestone.
- Performance budget: homepage Largest Contentful Paint under 2.5s on mid-range phones; animation code loaded after
  the first render. The site must never show an error page (see `docs/SPEC.md` WE-1).

## 6. Display name and wordmark (D-051, agreed 2026-11-05)

The user-facing name is **naukri24x7** (lowercase ASCII `x`). The header uses `naukri` in
Bricolage Grotesque 600 and the theme's text colour, followed by `24x7` in Bricolage Grotesque 500
and `--accent` orange. Keep it readable and within the header at 360px in both themes.
The favicon is `#ff7438` text reading `24x7` on `#101012`, drawn as our own SVG, sized for 16–32px tabs.

Use naukri24x7 in page titles, visible copy, privacy copy, email subject/body and TOTP
issuer/label. Domain `naukri247.tech`, email addresses and all internal identifiers
remain naukri247. Keep both `naukri247` and `naukri24x7` reserved as usernames.

## 7. Theme

Dark by default. The header theme control still stores `naukri247_theme` as `light` or `dark` and applies it
on the next page. Light surfaces are the neutral grays in §2, with `#9a3412` for orange text and `#ff7438`
for orange fills (user request, 2026-11-04, colours updated by D-072).

## 8. Mails (D-208, 2026-12-25)

- One column, at most 560 px: the wordmark as text, one white card, small print below it. Works from 360 px.
- The orange block means "here is a code" and nothing else uses it. The six digits stay one word, so a double click or a
  long press copies all of them.
- One heading per mail that says what to do. The first line of small print says why the person got the mail.
- No pictures, no web fonts, nothing loaded from outside. Bricolage Grotesque, DM Sans and DM Mono come first in the
  font lists, system fonts follow.
- Light colours sit inline: page `#f4f4f5`, card `#ffffff`, text `#18181b`, muted `#5c5c66`, links `#9a3412`. Dark ones replace them
  by class: `#101012`, `#18181b`, `#f4f4f5`, `#b4b4bc`, `#ff7438`. The orange block and button stay `#ff7438` with `#101012` text.
- Subjects are short, name the purpose and never hold a code or anything personal.
- The plain-text version says the same, with typewriter quotes and full addresses.
- The files are in `api/src/main/resources/mail/`. `BrandedMailsTest` compares them with the approved mock, so change
  the approved copy in `api/src/test/resources/mail-approved/` only after the owner has approved a new design.
