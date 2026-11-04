export const SITE_CSS = `
:root {
  --bg: #15110f;
  --surface: #211813;
  --surface-2: #2a1d16;
  --text: #f5eee7;
  --muted: #b4a79e;
  --line: #ffffff1c;
  --accent: #ff9b57;
  --accent-soft: #ffb77f;
  --accent-deep: #8d4826;
  --peach: #ffc391;
  --peach-text: #3b2112;
  --peach-muted: #643820;
  --header: #15110fe8;
  color-scheme: dark;
}
* { box-sizing: border-box; }
html { scroll-behavior: smooth; }
body {
  margin: 0;
  background: var(--bg);
  color: var(--text);
  font-family: "DM Sans", "Segoe UI", sans-serif;
  font-size: 16px;
  line-height: 1.5;
}
img, svg { max-width: 100%; }
a { color: var(--accent); }
h1, h2, h3, .wordmark {
  font-family: "Bricolage Grotesque", "Segoe UI", sans-serif;
  font-weight: 500;
  letter-spacing: -0.045em;
  line-height: 0.99;
  overflow-wrap: anywhere;
}
.detail h1 { font-size: clamp(32px, 4vw, 56px); }
h1 { font-size: clamp(44px, 6vw, 92px); margin: 0 0 16px; }
h2 { font-size: clamp(28px, 3vw, 40px); letter-spacing: -0.03em; margin: 0 0 10px; }
h3 { font-size: 22px; letter-spacing: -0.03em; margin: 0 0 8px; }
p { margin: 0 0 12px; }
.serif { font-family: "Instrument Serif", Georgia, serif; font-style: italic; font-weight: 400; color: var(--accent); letter-spacing: 0; }
.mono, .kicker, .meta, dt, .freshness b, .wordmark span {
  font-family: "DM Mono", ui-monospace, monospace;
}
.kicker {
  text-transform: uppercase;
  letter-spacing: 0.08em;
  font-size: 12px;
  color: var(--muted);
  margin-bottom: 14px;
}
.skip {
  position: absolute;
  left: 12px;
  top: -48px;
  background: var(--accent);
  color: var(--peach-text);
  padding: 8px 12px;
  border-radius: 8px;
  z-index: 30;
}
.skip:focus { top: 12px; }
.header {
  position: sticky;
  top: 0;
  z-index: 5;
  background: var(--header);
  backdrop-filter: blur(20px);
  border-bottom: 1px solid var(--line);
}
.header-inner, .wrap { width: min(1120px, calc(100% - 32px)); margin: 0 auto; }
.header-inner {
  min-height: 64px;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px 18px;
  padding: 10px 0;
}
.wordmark { color: var(--text); text-decoration: none; font-size: 22px; font-weight: 600; letter-spacing: -0.03em; }
.wordmark span { color: var(--accent); font-weight: 500; font-size: 18px; margin-left: 1px; }
.nav { display: flex; flex-wrap: wrap; gap: 8px 16px; margin-left: auto; align-items: center; }
.nav a { color: var(--muted); text-decoration: none; }
.nav a[aria-current="page"] { color: var(--accent); }
.wrap { padding: 32px 0 64px; }
.lede { font-size: 18px; color: var(--muted); max-width: 62ch; }
.actions, .pager, .choices, .stats { display: flex; flex-wrap: wrap; gap: 10px; align-items: center; }
.stats { gap: 22px; margin-top: 22px; }
.stats div { color: var(--muted); font-size: 13px; }
.stats strong { display: block; color: var(--text); font-size: 20px; font-family: "DM Mono", ui-monospace, monospace; font-weight: 500; }
.btn, button.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 0 18px;
  border-radius: 30px;
  border: 1px solid var(--line);
  background: transparent;
  color: var(--text);
  font: inherit;
  text-decoration: none;
  cursor: pointer;
}
.btn.primary { background: var(--accent); border-color: transparent; color: var(--peach-text); font-weight: 700; }
.btn.primary:hover { background: var(--accent-soft); }
.btn.tiny { min-height: 36px; padding: 0 12px; font-size: 14px; }
a:focus-visible, button:focus-visible, input:focus-visible, .card:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
  box-shadow: 0 0 0 4px #ff9b5728;
}
.freshness, .card, .step, .panel, .empty, .detail {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 16px;
}
.freshness { padding: 14px 16px; margin: 22px 0; background: #241a14; }
.freshness p { margin: 0; }
.freshness p + p { margin-top: 8px; }
.freshness b { color: var(--accent); font-weight: 500; font-size: 12px; letter-spacing: 0.06em; text-transform: uppercase; margin-right: 8px; }
.grid-2 { display: grid; grid-template-columns: 1.2fr 0.8fr; gap: 28px; align-items: start; }
.steps, .cards, .deck { display: grid; gap: 12px; }
.step, .card, .empty, .detail, .panel { padding: 18px; }
.card { color: inherit; text-decoration: none; }
.card:hover { background: var(--surface-2); }
.card h2, .card h3 { font-size: 22px; }
.meta { color: var(--muted); font-size: 13px; }
.chips { display: flex; flex-wrap: wrap; gap: 6px; margin-top: 10px; }
.chip {
  border: 1px solid var(--line);
  border-radius: 30px;
  padding: 4px 10px;
  color: var(--muted);
  font-size: 12px;
}
.peach { background: var(--peach); color: var(--peach-text); border-radius: 16px; padding: 28px; margin-top: 28px; }
.peach p, .peach .meta { color: var(--peach-muted); }
.peach a { color: #4a2814; }
.peach .btn { color: var(--peach-text); border-color: #3b211255; background: transparent; }
.filters { display: grid; gap: 16px; margin: 8px 0 18px; }
fieldset { border: 1px solid var(--line); border-radius: 12px; margin: 0; padding: 12px; }
legend, label { display: block; margin-bottom: 6px; }
.choices label, .check { display: flex; align-items: center; gap: 8px; min-height: 44px; margin: 0; }
input[type="search"], input[type="text"], input[type="number"] {
  width: 100%;
  min-height: 44px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--surface-2);
  color: var(--text);
  font: inherit;
  padding: 8px 12px;
}
.years { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.hint, .footer, .meta { color: var(--muted); }
.footer { width: min(1120px, calc(100% - 32px)); margin: 0 auto 40px; font-size: 13px; }
.detail dl { display: grid; gap: 12px; margin: 18px 0; }
.detail dt { font-size: 12px; letter-spacing: 0.06em; text-transform: uppercase; color: var(--muted); }
.detail dd { margin: 2px 0 0; }
.intro {
  position: fixed;
  inset: 0;
  z-index: 20;
  display: grid;
  place-items: center;
  background: #080604;
  pointer-events: none;
  animation: intro-out 1.2s ease forwards;
}
.intro .panel { pointer-events: auto; text-align: center; width: min(420px, calc(100% - 32px)); }
.bar { height: 2px; background: #ffffff1c; margin: 16px 0; }
.bar i { display: block; height: 100%; background: var(--accent); transform-origin: left; animation: load 1.2s linear forwards; }
@keyframes intro-out {
  0%, 72% { opacity: 1; visibility: visible; }
  100% { opacity: 0; visibility: hidden; }
}
@keyframes load { from { transform: scaleX(0); } to { transform: scaleX(1); } }
@keyframes slide-in {
  from { opacity: 0; transform: translateX(180px); }
  to { opacity: 1; transform: none; }
}
@media (min-width: 900px) {
  .header-inner { min-height: 88px; }
  .wrap { padding-top: 56px; }
}
@media (max-width: 800px) {
  .grid-2, .years { grid-template-columns: 1fr; }
  .nav { margin-left: 0; }
}
@media (min-width: 1051px) and (min-height: 800px) and (prefers-reduced-motion: no-preference) {
  html[data-motion="on"] .scene { height: 170vh; }
  html[data-motion="on"] .scene-pin { position: sticky; top: 104px; }
}
@supports (animation-timeline: view()) {
  @media (min-width: 1051px) and (min-height: 800px) and (prefers-reduced-motion: no-preference) {
    html[data-motion="on"] .step {
      animation: slide-in linear both;
      animation-timeline: view();
      animation-range: entry 5% cover 40%;
    }
  }
}
@media (prefers-reduced-motion: reduce) {
  html { scroll-behavior: auto; }
  *, *::before, *::after {
    animation: none !important;
    transition: none !important;
  }
  .intro { display: none !important; }
}
html[data-motion="paused"] { scroll-behavior: auto; }
html[data-motion="paused"] *, html[data-motion="paused"] *::before, html[data-motion="paused"] *::after {
  animation: none !important;
  transition: none !important;
}
html[data-motion="paused"] .intro { display: none !important; }
`.trim();
