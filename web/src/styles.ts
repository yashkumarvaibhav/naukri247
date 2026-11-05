export const SITE_CSS = `
.resume-import { border:1px solid var(--line);padding:20px;border-radius:16px;margin:24px 0; }
.resume-import>input[type=file][hidden] { display:none; }
.resume-import>input[type=file] { display:block;max-width:100%;margin:12px 0; }
.resume-import>.resume-review-heading { margin-top:24px; }
.resume-review-cards { display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px;margin:16px 0; }
.resume-review-cards .resume-card { margin:0; }
@media(max-width:700px){.resume-review-cards{grid-template-columns:minmax(0,1fr)}}
.resume-card { border:1px solid var(--line);border-radius:12px;padding:16px;margin:12px 0;overflow-wrap:anywhere; }
.resume-card select { display:block;max-width:100%;background:var(--surface);color:var(--text);padding:10px;border:1px solid var(--line);border-radius:8px; }
.resume-card .chip { margin:8px 0; }
.resume-card label { display:block;margin-top:12px; }

.account-panel .privacy-consent { display:block; }
.privacy-ending { white-space:nowrap; }
.account-panel .privacy-consent a { display:inline; }
.account-menu { position:relative; }
.account-menu summary { list-style:none; }
.account-menu summary::-webkit-details-marker { display:none; }
.account-menu summary:hover,.account-menu[open] summary { border-color:var(--accent); }
.account-menu>div { position:absolute;right:0;top:calc(100% + 8px);min-width:180px;padding:16px;background:var(--surface);border:1px solid var(--line);border-radius:12px;z-index:50; }
.account-menu>div a { display:block; margin-bottom:10px; }
.header:has(.account-menu) .nav { font-size:14px;gap:10px; }
@media(max-width:500px){.header:has(.account-menu) .header-inner{gap:12px;flex-wrap:wrap;padding:12px 0}.header:has(.account-menu) .nav{width:100%;justify-content:space-between}.header:has(.account-menu) .wordmark{font-size:23px}}

@font-face{font-family:"Bricolage Grotesque";font-style:normal;font-weight:400 800;font-display:swap;src:url("/fonts/bricolage-grotesque.woff2") format("woff2")}
@font-face{font-family:"DM Sans";font-style:normal;font-weight:100 1000;font-display:swap;src:url("/fonts/dm-sans.woff2") format("woff2")}
@font-face{font-family:"DM Mono";font-style:normal;font-weight:400;font-display:swap;src:url("/fonts/dm-mono-400.woff2") format("woff2")}
@font-face{font-family:"DM Mono";font-style:normal;font-weight:500;font-display:swap;src:url("/fonts/dm-mono-500.woff2") format("woff2")}
@font-face{font-family:"Instrument Serif";font-style:italic;font-weight:400;font-display:swap;src:url("/fonts/instrument-serif-italic.woff2") format("woff2")}

.account-page { display:grid;grid-template-columns:1fr 1fr;gap:64px;padding:76px 0;align-items:start;min-height:75vh; }
.account-intro h1 { font-size:clamp(48px,5.6vw,80px); }
.account-panel { overflow-wrap:anywhere;background:var(--surface);border:1px solid var(--line);border-radius:16px;padding:32px;min-width:0; }
.account-panel h2:focus { outline:none; }
.account-panel h2 { font-size:32px;line-height:1.12; }
.account-panel label { display:block;margin:20px 0 6px;font-weight:500; }
.account-panel input { width:100%;min-width:0;background:var(--bg);color:var(--text);border:1px solid var(--line);border-radius:8px;padding:12px;font:inherit; }
.account-panel .btn { margin:10px 0;max-width:100%; }
.account-panel form>.btn,.account-panel>.google { width:100%; }
.account-panel .consent { font-size:13px;margin-top:20px; }
.account-email { overflow-wrap:anywhere; }
.account-divider { text-align:center;color:var(--muted);margin:16px 0; }
.account-panel .code-boxes { display:flex;gap:6px;margin:10px 0; }
.account-panel .code-boxes input { text-align:center;padding:12px 0;font:22px "DM Mono",monospace;width:calc((100% - 30px)/6); }
.password-field { position:relative; }
.account-panel .password-field input { padding-right:58px; }
.password-toggle { position:absolute;right:3px;top:50%;transform:translateY(-50%);width:44px;height:44px;min-width:44px;min-height:44px;padding:10px;border:0;border-radius:8px;display:flex;align-items:center;justify-content:center;background:transparent;color:var(--accent);cursor:pointer; }
.password-toggle svg { width:22px;height:22px;pointer-events:none; }
.password-toggle:hover { background:var(--surface-2); }
.password-toggle:focus-visible { outline-offset:1px; }
.account-panel .text-button { background:transparent;border:0;color:var(--accent);cursor:pointer;padding:12px;font:inherit; }
.account-panel button:disabled { opacity:.65;cursor:wait; }
.account-link { display:block;margin:16px 0; }
.account-panel canvas { max-width:100%;height:auto;display:block;margin:20px auto;background:white;image-rendering:pixelated; }
.totp-key,.recovery-codes { overflow-wrap:anywhere;white-space:pre-wrap;font-family:"DM Mono",monospace; }
.account-panel .save-recovery { display:flex;align-items:center;gap:8px; }
.account-panel .save-recovery input { width:20px;height:20px; }
.account-message { margin-top:16px; }
.account-handle { font:24px "DM Mono",monospace;color:var(--accent); }
.session-row { border-top:1px solid var(--line);padding:14px 0; }
.session-row p { font-size:13px; }
.username-suggestions { display:flex;gap:6px;flex-wrap:wrap; }
@media(max-width:700px){.account-page{grid-template-columns:1fr;gap:28px;padding:32px 0}.account-intro h1{font-size:48px}.account-panel{padding:22px}.account-intro .lede{font-size:16px}}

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
  --control: #ff9b57;
  color-scheme: dark;
}
html[data-theme="light"] {
  --bg: #f6efe8;
  --surface: #fffaf6;
  --surface-2: #f3e4d6;
  --text: #3b2112;
  --muted: #6d4b38;
  --line: #3b21122e;
  --accent: #8d4826;
  --accent-soft: #ffb77f;
  --accent-deep: #6d3418;
  --header: #f6efe8f2;
  --control: #ff9b57;
  color-scheme: light;
}
html[data-theme="light"] ::selection { background: #ffc391; color: #3b2112; }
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
h1.page-title { font-size: clamp(28px, 3vw, 40px); }
h2 { font-size: clamp(28px, 3vw, 40px); letter-spacing: -0.03em; margin: 0 0 10px; }
h3 { font-size: 22px; letter-spacing: -0.03em; margin: 0 0 8px; }
p { margin: 0 0 12px; }
.serif { font-family: "Instrument Serif", Georgia, serif; font-style: italic; font-weight: 400; color: var(--accent); letter-spacing: 0; }
.mono, .kicker, .meta, dt, .wordmark span {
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
.header-inner, .wrap, .footer { width: min(1680px, calc(100% - 48px)); margin: 0 auto; }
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
.btn.primary { background: var(--control); border-color: transparent; color: var(--peach-text); font-weight: 700; }
.btn.primary:hover { background: var(--accent-soft); }
.btn.tiny { min-height: 36px; padding: 0 12px; font-size: 14px; }
a:focus-visible, button:focus-visible, input:focus-visible, .card:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
  box-shadow: 0 0 0 4px #ff9b5728;
}
.card, .step, .panel, .empty, .detail {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 16px;
}
.grid-2 { display: grid; grid-template-columns: 1.2fr 0.8fr; gap: 28px; align-items: start; }
.steps, .deck { display: grid; gap: 12px; }
.cards {
  display: grid;
  gap: 16px;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, max(220px, calc((100% - 48px) / 4))), 1fr));
  align-items: stretch;
}
.browse { display: grid; gap: 16px; align-items: start; }
.filters-toggle {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip: rect(0 0 0 0);
  border: 0;
}
.filters-toggle-label {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  border: 1px solid var(--line);
  border-radius: 30px;
  background: var(--surface);
  color: var(--text);
  cursor: pointer;
}
.filters-toggle-label .when-open { display: none; }
.filters-toggle:checked + .filters-toggle-label .when-closed { display: none; }
.filters-toggle:checked + .filters-toggle-label .when-open { display: inline; }
.filters-toggle:focus-visible + .filters-toggle-label {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
}
.filters-rail { display: none; }
.filters-toggle:checked ~ .filters-rail { display: block; }
.filters-rail .filters { margin: 0; }
.filters-rail .hint { font-size: 13px; margin-top: 14px; }
.step, .card, .empty, .detail, .panel { padding: 18px; }
.card { color: inherit; text-decoration: none; }
.cards .card { display: flex; flex-direction: column; height: 100%; }
.cards .card .chips { margin-top: auto; }
.card:hover { background: var(--surface-2); }
.card h2, .card h3 { font-size: 22px; overflow-wrap: break-word; }
.cards .card h2 { font-size: 16px; }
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
::selection { background: var(--accent); color: var(--peach-text); }
input[type="checkbox"]:not(.filters-toggle),
input[type="radio"] {
  appearance: none;
  width: 18px;
  height: 18px;
  margin: 0;
  flex: 0 0 auto;
  border: 1.5px solid #8a7568;
  background: var(--surface-2);
  cursor: pointer;
}
input[type="checkbox"]:not(.filters-toggle) { border-radius: 5px; }
input[type="radio"] { border-radius: 50%; }
input[type="checkbox"]:not(.filters-toggle):checked {
  border-color: var(--control);
  background: var(--control) url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 12 12'%3E%3Cpath d='M2 6.2 4.6 9 10 3' fill='none' stroke='%233b2112' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E") center / 12px 12px no-repeat;
}
input[type="radio"]:checked {
  border-color: var(--control);
  background: radial-gradient(circle, var(--control) 0 42%, var(--surface-2) 46% 100%);
}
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
.footer { margin-bottom: 40px; font-size: 13px; }
.detail dl { display: grid; gap: 12px; margin: 18px 0; }
.detail dt { font-size: 12px; letter-spacing: 0.06em; text-transform: uppercase; color: var(--muted); }
.detail dd { margin: 2px 0 0; }
html.intro-on { overflow: hidden; }
.intro {
  position: fixed;
  inset: 0;
  z-index: 30;
  display: grid;
  place-items: center;
  background: #080604;
  color: #f5eee7;
  animation: intro-out 3.2s ease forwards;
}
.intro-copy { text-align: center; width: min(920px, calc(100% - 48px)); transform: translateY(-4%); }
.intro .kicker { color: #dcaa82; letter-spacing: 0.18em; }
.intro h2 { color: #f5eee7; font-size: clamp(40px, 6vw, 84px); margin: 0; text-shadow: 0 3px 30px #0009; }
.intro h2 span { display: block; color: #ffb379; }
.intro-copy > p:last-of-type { color: #dbc7b7; font-size: 15px; margin: 18px 0 0; }
.intro .bar { width: min(260px, 60vw); height: 1px; background: #ff9b5728; margin: 28px auto 0; }
.intro .bar i { display: block; height: 100%; background: #ffb379; transform-origin: left; animation: load 2.6s linear forwards; }
.intro-skip { position: absolute; right: 28px; bottom: 28px; margin: 0; }
.intro-skip .btn { color: #f4d5bb; border-color: #ff9b5745; background: #15100ab0; }
@keyframes intro-out {
  0%, 78% { opacity: 1; visibility: visible; }
  100% { opacity: 0; visibility: hidden; }
}
@keyframes load { from { transform: scaleX(0); } to { transform: scaleX(1); } }
@media (min-width: 900px) {
  .header-inner { min-height: 88px; }
  .wrap { padding-top: 56px; }
}
.pair { height: calc(var(--scene-height, 520px) + 900px); position: relative; }
.pair-stage {
  position: sticky;
  top: 88px;
  height: var(--scene-height, 520px);
  min-height: 0;
  overflow: hidden;
  --scene-progress: 0;
}
.scene-art {
  position: absolute;
  right: -70px;
  top: -30px;
  width: 540px;
  height: 480px;
  z-index: 0;
  pointer-events: none;
  perspective: 900px;
}
.scene-art span {
  position: absolute;
  right: 30px;
  top: calc(var(--i) * 46px);
}
.scene-art-rings { transform: rotate(calc(-10deg + var(--scene-progress) * 24deg)); }
.scene-art-rings span {
  width: 300px;
  height: 300px;
  border-radius: 50%;
  border: 1px solid #ff9b5738;
  border-left: 2px solid #ffb278aa;
  background: transparent;
  transform: rotateX(56deg) rotateY(18deg);
}
.scene-art-sheets { transform: rotate(-16deg); }
.scene-art-sheets span {
  width: 390px;
  height: 230px;
  border: 1px solid #8f796345;
  border-left: 2px solid #ff9b57c0;
  border-bottom: 2px solid #ff9b5788;
  background: linear-gradient(118deg, #ff9b5718, transparent 62%);
  transform: rotateX(64deg) rotateY(-14deg) translateY(calc(var(--scene-progress) * -52px));
}
.scene-art-panels { transform: rotate(9deg); }
.scene-art-panels span {
  width: 340px;
  height: 190px;
  border-radius: 18px;
  border: 1px solid #ffd0aa55;
  border-bottom: 2px solid #ff9b5770;
  background: linear-gradient(125deg, #ff9b5724, transparent 68%);
  transform: rotateX(46deg) rotateY(-18deg) translateX(calc(var(--scene-progress) * 42px));
}
.pair-grid {
  height: 100%;
  display: grid;
  grid-template-columns: minmax(0, 0.82fr) minmax(0, 1.18fr);
  gap: 48px;
  align-items: center;
  position: relative;
  z-index: 1;
}
.pair-copy h2 { font-size: clamp(36px, 4vw, 64px); margin: 0 0 12px; }
.pair-copy > p { color: var(--muted); max-width: 36ch; }
.pair-steps { display: grid; gap: 4px; margin-top: 22px; }
.pair-steps button {
  display: flex;
  gap: 12px;
  align-items: center;
  width: 100%;
  min-height: 44px;
  padding: 8px 0 8px 14px;
  border: 0;
  border-left: 2px solid transparent;
  background: none;
  color: var(--muted);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.pair-steps button span { font-family: "DM Mono", ui-monospace, monospace; font-size: 12px; }
.pair-steps button[aria-pressed="true"] { color: var(--text); border-left-color: var(--accent); }
.pair-cards { position: relative; height: 100%; min-height: 0; }
.pair-card {
  position: absolute;
  top: 50%;
  left: 0;
  width: calc((100% - 20px) / 2);
  transform: translateY(-50%);
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 22px;
  padding: 24px;
}
.pair-card:nth-child(2) { left: calc(50% + 10px); transform: translateY(-50%) translateX(180px); opacity: 0; }
.pair-card h3 { font-size: 26px; }
.pair-card .kicker { color: var(--accent); }
.pair-progress { position: absolute; left: 50%; bottom: 22px; width: 140px; height: 2px; margin-left: -70px; background: var(--line); z-index: 1; }
.pair-progress i { display: block; height: 100%; background: var(--accent); transform: scaleX(0.08); transform-origin: left; }
.pair.is-static { height: auto; }
.pair.is-static .pair-stage { position: relative; top: 0; height: auto; min-height: 0; overflow: visible; padding: 48px 0; }
.pair.is-static .pair-cards { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; min-height: 0; }
.pair.is-static .pair-card,
.pair.is-static .pair-card:nth-child(2) { position: relative; top: auto; left: auto; width: auto; opacity: 1; transform: none; }
@media (max-width: 959px) {
  .pair { height: auto; }
  .pair-stage { position: relative; top: 0; height: auto; min-height: 0; overflow: visible; padding: 36px 0; }
  .pair-grid { grid-template-columns: 1fr; }
  .pair-cards { display: grid; grid-template-columns: 1fr; gap: 16px; min-height: 0; }
  .pair-card, .pair-card:nth-child(2) { position: relative; top: auto; left: auto; width: auto; opacity: 1; transform: none; }
  .scene-art { display: none; }
}
@media (min-width: 960px) {
  .browse { grid-template-columns: 300px minmax(0, 1fr); column-gap: 28px; }
  .filters-toggle, .filters-toggle-label { display: none; }
  .filters-rail { display: block; position: sticky; top: 96px; }
  .filters-rail .choices { flex-direction: column; align-items: flex-start; gap: 0; }
}
@media (max-width: 800px) {
  .grid-2, .years { grid-template-columns: 1fr; }
  .nav { margin-left: 0; }
}
@media (min-width: 960px) and (max-height: 739px), (min-width: 960px) and (prefers-reduced-motion: reduce) {
  .pair { height: auto; }
  .pair-stage { position: relative; top: 0; height: auto; min-height: 0; overflow: visible; padding: 48px 0; }
  .pair-cards { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; min-height: 0; }
  .pair-card, .pair-card:nth-child(2) { position: relative; top: auto; left: auto; width: auto; opacity: 1; transform: none; }
  .scene-art { display: none; }
}
@media (prefers-reduced-motion: reduce) {
  html { scroll-behavior: auto; }
  *, *::before, *::after {
    animation: none !important;
    transition: none !important;
  }
  .intro { display: none !important; }
}

.profile-page{max-width:1100px;margin:40px auto 80px}.profile-page>h1{font-size:clamp(30px,5vw,48px);line-height:1.12;margin:8px 0 20px}.profile-heading h1{font-size:clamp(32px,5vw,54px);margin:8px 0 16px}.profile-heading p{max-width:65ch}.profile-layout{display:grid;grid-template-columns:210px minmax(0,1fr);gap:28px;margin-top:28px}.profile-sections{display:flex;flex-direction:column;gap:6px;align-self:start;position:sticky;top:110px}.profile-sections .btn{text-align:left;border-radius:10px;white-space:normal;justify-content:flex-start}.profile-sections [aria-pressed=true]{background:var(--accent);color:var(--bg)}.profile-form{min-width:0}.profile-section{padding:24px;border:1px solid var(--line);border-radius:16px;background:var(--surface)}.profile-section h2{font-size:28px;margin:0 0 24px}.profile-field{display:flex;flex-direction:column;gap:8px;margin:0 0 18px;min-width:0}.profile-field>label,.profile-field legend{font-weight:600}.profile-page input:not([type=checkbox]),.profile-page textarea,.profile-page select{width:100%;max-width:100%;min-width:0;background:var(--bg);color:var(--text);border:1px solid var(--line);border-radius:8px;padding:12px;font:inherit;min-height:46px;box-sizing:border-box}.profile-page textarea{resize:vertical}.profile-page fieldset{min-width:0;border:1px solid var(--line);border-radius:12px;padding:18px;margin:12px 0 20px}.profile-page legend{padding:0 6px}.profile-check{display:flex;align-items:center;gap:10px;min-height:44px;line-height:1.45}.profile-check input{width:20px;height:20px;flex-shrink:0;accent-color:var(--accent)}.profile-field.profile-check{flex-direction:row-reverse;justify-content:flex-end}.profile-row-actions{display:flex;gap:8px;flex-wrap:wrap}.profile-page .btn{min-height:44px}.profile-page .btn:disabled{opacity:.45;cursor:default}.profile-actions{display:flex;flex-wrap:wrap;gap:12px;margin-top:20px;padding:16px 0;background:var(--bg)}.profile-completion{padding:20px;border:1px solid var(--line);border-radius:12px}.profile-completion .chip{display:inline-block;margin:4px 6px 4px 0}.profile-completion p{margin:8px 0}.skill-results{display:flex;gap:6px;flex-wrap:wrap;max-height:240px;overflow:auto;margin:12px 0}.profile-skill legend{overflow-wrap:anywhere}.profile-review{max-width:min(760px,90vw);max-height:85vh;background:var(--surface);color:var(--text);border:1px solid var(--accent);border-radius:16px;padding:24px}.profile-review pre{white-space:pre-wrap;overflow-wrap:anywhere;max-height:45vh;overflow:auto}.profile-review .btn{margin:8px}.profile-page [role=status]{overflow-wrap:anywhere}.profile-page :focus-visible{outline:2px solid var(--accent);outline-offset:3px}
@media(max-width:700px){.profile-page{margin-top:24px}.profile-layout{grid-template-columns:minmax(0,1fr);gap:16px}.profile-sections{position:static;display:grid;grid-template-columns:1fr 1fr;gap:6px}.profile-sections .btn{font-size:13px;padding:8px 10px}.profile-section{padding:16px}.profile-page fieldset{padding:12px}.profile-row-actions{gap:6px}.profile-row-actions .btn{font-size:12px;padding:8px}.profile-actions .btn{flex:1}.profile-completion{padding:16px}}

`.trim();
