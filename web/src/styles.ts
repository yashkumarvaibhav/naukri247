export const SITE_CSS = `
.announcement-banner { margin: 0 0 16px; padding: 12px 14px; border: 1px solid var(--line); border-radius: 12px; background: var(--surface); }
.announcement-banner p { margin: 0; }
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

.account-page { display:grid;grid-template-columns:1fr 1fr;gap:64px;padding:76px 0;align-items:start;min-height:75vh; }
.account-intro h1 { font-size:clamp(48px,5.6vw,80px); }
.account-panel { overflow-wrap:anywhere;background:var(--surface);border:1px solid var(--line);border-radius:16px;padding:32px;min-width:0; }
.account-panel h2:focus { outline:none; }
.account-panel h2 { font-size:32px;line-height:1.12; }
.account-panel label { display:block;margin:20px 0 6px;font-weight:500; }
.account-panel input { width:100%;min-width:0;background:var(--bg);color:var(--text);border:1px solid var(--edge);border-radius:8px;padding:12px;font:inherit; }
.account-panel .btn { margin:10px 0;max-width:100%; }
.account-panel form>.btn,.account-panel>.google { width:100%; }
.account-panel .consent { font-size:13px;margin-top:20px; }
.account-email { overflow-wrap:anywhere; }
.account-divider { text-align:center;color:var(--muted);margin:16px 0; }
.account-panel .code-boxes { display:flex;gap:6px;margin:10px 0; }
.account-panel .code-boxes input { text-align:center;padding:12px 0;font:inherit;font-size:22px;font-variant-numeric:tabular-nums;width:calc((100% - 30px)/6); }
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
.totp-key,.recovery-codes { overflow-wrap:anywhere;white-space:pre-wrap;font-family:inherit; }
.account-panel .save-recovery { display:flex;align-items:center;gap:8px; }
.account-panel .save-recovery input { width:20px;height:20px; }
.account-message { margin-top:16px; }
.account-handle { font-size:24px;color:var(--accent); }
.session-row { border-top:1px solid var(--line);padding:14px 0; }
.session-row p { font-size:13px; }
.username-suggestions { display:flex;gap:6px;flex-wrap:wrap; }
@media(max-width:700px){.account-page{grid-template-columns:1fr;gap:28px;padding:32px 0}.account-intro h1{font-size:48px}.account-panel{padding:22px}.account-intro .lede{font-size:16px}}

.settings-page {
  display:block; max-width:1000px; margin-inline:auto; padding:40px 0 64px;
}
.settings-page .account-intro { display:none; }
.settings-page [hidden] { display:none !important; }
.settings-page .account-panel { border:0; background:none; padding:0; }
.settings-page h1 {
  font-size:clamp(30px,4vw,46px); line-height:1.1; margin-bottom:20px;
  scroll-margin-top:120px;
}
.settings-page h1:focus { outline:none; }
.settings-grid { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:16px; }
.settings-card, .settings-page .settings-step {
  background:var(--surface); border:1px solid var(--line); border-radius:16px;
  padding:clamp(18px,3vw,28px);
}
.settings-wide { grid-column:1 / -1; }
.settings-card h2 { font-size:23px; margin:0 0 14px; }
.settings-card h3 { font-size:17px; margin:0 0 6px; }
.settings-card p { margin:0 0 8px; }
.settings-identity { margin:0; }
.settings-identity div + div, .settings-action + .settings-action {
  margin-top:16px; padding-top:16px; border-top:1px solid var(--line);
}
.settings-identity dt { color:var(--muted); font-size:14px; }
.settings-identity dd { margin:3px 0 0; font-weight:600; }
.settings-identity small { display:block; font-weight:400; }
.settings-page .btn {
  min-height:44px; height:auto; padding-block:8px; line-height:1.25;
  white-space:normal; text-align:center;
}
.settings-page .btn + .btn { margin-inline-start:8px; }
.settings-page .btn.danger { border-color:var(--err); color:var(--err); font-weight:650; }
.settings-page .btn.danger:hover { background:var(--surface-2); }
.settings-danger { border-color:var(--err); }
.settings-session {
  display:flex; justify-content:space-between; align-items:center; gap:8px 16px; flex-wrap:wrap;
}
.settings-session p { margin:2px 0 0; }
.settings-page .account-message { color:var(--text); margin:12px 0; }
.settings-page .account-message:empty { margin:0; }
.settings-page .settings-step { width:min(100%,560px); margin-inline:auto; }
.settings-page .settings-step h1 { font-size:clamp(28px,4vw,38px); }
.settings-step .recovery-codes, .settings-step .totp-key {
  background:var(--surface-2); border-radius:8px; padding:12px; font-family:"DM Mono",monospace;
}
.settings-step .totp-key { text-align:center; }
.settings-step .save-recovery input { flex:none; }
@media(max-width:690px) {
  .settings-page { padding:26px 0 44px; }
  .settings-grid { grid-template-columns:minmax(0,1fr); }
  .settings-page .btn + .btn { margin-inline-start:0; }
  .settings-page .settings-action .btn, .settings-page .settings-step > .btn { display:flex; width:100%; }
}

:root {
  --bg: #101012;
  --surface: #18181b;
  --surface-2: #202024;
  --text: #f4f4f5;
  --muted: #b4b4bc;
  --line: #303035;
  --edge: #8a8a96;
  --accent: #ff7438;
  --accent-soft: #ff8f5a;
  --accent-deep: #de5820;
  --accent-glow: #ff743838;
  --peach: #ff7438;
  --peach-text: #101012;
  --peach-muted: #1a1a1e;
  --header: #101012e8;
  --control: #ff7438;
  --ok: #3dd68c;
  --warn: #f5c451;
  --err: #ff8b9a;
  --info: #9dc2ff;
  color-scheme: dark;
}
html[data-theme="light"] {
  --bg: #f4f4f5;
  --surface: #ffffff;
  --surface-2: #e4e4e7;
  --text: #18181b;
  --muted: #5c5c66;
  --line: #d4d4d8;
  --edge: #6a6a74;
  --accent: #9a3412;
  --accent-soft: #ff8f5a;
  --accent-deep: #7c2d12;
  --accent-glow: #9a341238;
  --peach: #ff7438;
  --peach-text: #101012;
  --peach-muted: #1a1a1e;
  --header: #f4f4f5f2;
  --control: #ff7438;
  --ok: #064e3b;
  --warn: #78350f;
  --err: #881337;
  --info: #1e3a8a;
  color-scheme: light;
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
button { font-family: inherit; }
img, svg { max-width: 100%; }
a { color: var(--accent); }
h1, h2, h3, h4, .wordmark {
  font-family: "Bricolage Grotesque", "Segoe UI", sans-serif;
  font-weight: 500;
  letter-spacing: -0.045em;
  line-height: 0.99;
  overflow-wrap: anywhere;
}
.detail h1, .shared-preview h1 { font-size: clamp(32px, 4vw, 56px); }
h1 { font-size: clamp(44px, 6vw, 92px); margin: 0 0 16px; }
h1.page-title, p.page-title { font-family: "Bricolage Grotesque", "Segoe UI", sans-serif; font-weight: 500; letter-spacing: -0.045em; line-height: 0.99; font-size: clamp(28px, 3vw, 40px); margin: 0 0 16px; }
h2 { font-size: clamp(28px, 3vw, 40px); letter-spacing: -0.03em; margin: 0 0 10px; }
h3 { font-size: 22px; letter-spacing: -0.03em; margin: 0 0 8px; }
p { margin: 0 0 12px; }
.job-step-count, .section-count {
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
  background: var(--control);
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
form[action="/theme"] { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; margin: 0; }
.theme-status { flex: 1 0 100%; margin: 0; color: var(--muted); font-size: 13px; line-height: 1.4; }
.theme-status:empty { display: none; }
.nav a { color: var(--muted); text-decoration: none; }
.nav a[aria-current="page"] { color: var(--accent); }
.wrap { padding: 32px 0 64px; }
.lede { font-size: 18px; color: var(--muted); max-width: 62ch; }
.actions, .pager, .choices, .stats { display: flex; flex-wrap: wrap; gap: 10px; align-items: center; }
.stats { gap: 22px; margin-top: 22px; }
.stats div { color: var(--muted); font-size: 13px; }
.stats strong { display: block; color: var(--text); font-size: 20px; font-weight: 500; }
.btn, button.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 0 18px;
  border-radius: 30px;
  border: 1px solid var(--edge);
  background: transparent;
  color: var(--text);
  font: inherit;
  text-decoration: none;
  cursor: pointer;
}
.btn.primary { background: var(--control); border-color: transparent; color: var(--peach-text); font-weight: 700; }
.btn.primary:hover { background: var(--accent-soft); }
.btn.tiny { min-height: 36px; padding: 0 12px; font-size: 14px; }
a:focus-visible, button:focus-visible, summary:focus-visible, input:focus-visible, select:focus-visible, textarea:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 3px;
  box-shadow: 0 0 0 4px var(--accent-glow);
}
.card, .step, .panel, .empty, .detail, .shared-preview {
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 16px;
}
.cards {
  display: grid;
  gap: 16px;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, max(220px, calc((100% - 48px) / 4))), 1fr));
  align-items: stretch;
}
.browse { display: grid; gap: 16px; align-items: start; }
.jobs-intro { grid-column: 1 / -1; min-width: 0; }
.jobs-intro .lede:last-child { margin-bottom: 0; }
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
  border: 1px solid var(--edge);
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
  box-shadow: 0 0 0 4px var(--accent-glow);
}
.filters-rail { display: none; }
.filters-toggle:checked ~ .filters-rail { display: block; }
.filters-rail .filters { margin: 0; }
.filters-rail .hint { font-size: 13px; margin: 8px 8px 0; }
.step, .card, .empty, .detail, .panel, .shared-preview { padding: 18px; }
.card { color: inherit; text-decoration: none; }
.cards .card { display: flex; flex-direction: column; height: 100%; }
.cards .card .chips { margin-top: auto; }
a.card:hover { background: var(--surface-2); }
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
.filters { display: grid; gap: 16px; margin: 8px 0 18px; }
fieldset { border: 1px solid var(--line); border-radius: 12px; margin: 0; padding: 12px; }
legend, label { display: block; margin-bottom: 6px; }
.choices label, .check { display: flex; align-items: center; gap: 8px; min-height: 44px; margin: 0; }
::selection { background: var(--control); color: var(--peach-text); }
::placeholder { color: var(--muted); opacity: 1; }
input[type="checkbox"]:not(.filters-toggle),
input[type="radio"] {
  appearance: none;
  width: 18px;
  height: 18px;
  margin: 0;
  flex: 0 0 auto;
  border: 1.5px solid var(--edge);
  background: var(--surface-2);
  cursor: pointer;
}
input[type="checkbox"]:not(.filters-toggle) { border-radius: 5px; }
input[type="radio"] { border-radius: 50%; }
input[type="checkbox"]:not(.filters-toggle):checked {
  border-color: var(--accent);
  background-color: var(--accent);
  background-image: url("/check.svg");
  background-position: center;
  background-size: 12px 12px;
  background-repeat: no-repeat;
}
html[data-theme="light"] input[type="checkbox"]:not(.filters-toggle):checked {
  background-image: url("/check-light.svg");
}
input[type="radio"]:checked {
  border-color: var(--accent);
  background: radial-gradient(circle, var(--accent) 0 42%, var(--surface-2) 46% 100%);
}
input[type="search"], input[type="text"], input[type="number"] {
  width: 100%;
  min-height: 44px;
  border-radius: 8px;
  border: 1px solid var(--edge);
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
.detail dd { margin: 2px 0 0; overflow-wrap: anywhere; }
.suggested-years { display: block; }
.fact-note {
  display: block;
  margin-top: 4px;
  padding-left: 8px;
  border-left: 3px solid var(--edge);
  color: var(--muted);
  font-size: 12px;
}
.chip.type { border-color: var(--accent); color: var(--text); }
.chip.fresher-badge { border-color: var(--line); background: var(--surface-2); color: var(--text); }
.notice { border: 1px solid var(--line); border-left: 3px solid var(--accent); border-radius: 10px; padding: 10px 14px; margin: 14px 0; color: var(--text); max-width: 72ch; }
.description { margin-top: 26px; border-top: 1px solid var(--line); padding-top: 18px; max-width: 72ch; }
.description h2 { font-size: 20px; margin: 0 0 10px; }
.description p { margin: 0 0 12px; overflow-wrap: anywhere; line-height: 1.6; }
.jobs-shell { min-width: 0; --job-panel-width: 400px; }
.jobs-shell > .browse, .job-panel { min-width: 0; }
.job-split {
  position: relative; flex: 0 0 20px; width: 20px; min-height: calc(100vh - 104px); align-self: stretch;
  margin: 0; padding: 0; border: 0; background: transparent; cursor: col-resize; touch-action: none; user-select: none;
}
.job-split::before {
  content: ""; position: absolute; top: 12px; bottom: 12px; left: 8px; width: 4px; border-radius: 4px; background: var(--accent);
}
.job-split:hover::before, .job-split:focus-visible::before { left: 7px; width: 6px; background: var(--accent-soft); }
.job-split:focus { outline: none; }
.job-split:focus-visible { outline: 2px solid var(--accent); outline-offset: -2px; box-shadow: 0 0 0 4px var(--accent-glow); }
.job-panel { display: flex; flex-direction: column; min-height: 0; }
.job-panel-head { position: relative; z-index: 3; flex: none; padding-bottom: 12px; border-bottom: 1px solid var(--line); }
.job-panel-bar { position: relative; display: flex; flex-wrap: wrap; align-items: center; gap: 6px; margin: 0 0 12px; }
.job-panel-bar [data-panel-close] { margin-left: auto; }
.job-panel-bar .btn.icon, .share-menu summary.btn.icon { width: 36px; min-width: 36px; padding: 0; }
.job-stepper:not([hidden]) { display: flex; align-items: center; gap: 4px; }
.job-stepper .btn { min-width: 28px; padding: 0 6px; }
.job-step-count { padding-inline: 4px; color: var(--muted); font-variant-numeric: tabular-nums; font-size: 12px; white-space: nowrap; }
.job-stepper button:disabled { opacity: .45; cursor: default; }
.job-pending-toggle { height: 36px; }
[data-job-actions] { width: 78px; }
.job-apply-placeholder { flex: 0 0 66px; height: 36px; }
.job-outside p { margin: 0 0 8px; }
.job-outside .btn { margin-right: 6px; }
.results[aria-busy="true"] > :not(.jobs-list-status) { display: none; }
.list-skeleton { display: grid; gap: 10px; margin-top: 12px; }
.list-skeleton i { height: 82px; border: 1px solid var(--line); border-radius: 12px; background: var(--surface); }
.job-panel .btn.icon svg, .share-menu summary svg { width: 18px; height: 18px; display: block; }
.job-heading { display: flex; flex-wrap: wrap; align-items: flex-start; justify-content: space-between; gap: 8px 16px; }
.job-heading-copy { flex: 1 1 16rem; min-width: min(100%, 16rem); }
.job-heading h1 { margin: 0; font-size: 22px; line-height: 1.25; overflow-wrap: anywhere; }
.job-heading .company { margin: 4px 0 0; color: var(--text); font-weight: 600; font-size: 16px; line-height: 1.35; overflow-wrap: anywhere; }
.job-heading .btn.primary { flex: 0 0 auto; width: auto; min-height: 36px; margin: 0; padding: 0 14px; white-space: nowrap; }
.job-heading .apply-missing { flex: 1 1 100%; margin: 0; color: var(--muted); }
.job-panel-scroll { flex: 1 1 auto; min-width: 0; min-height: 0; padding-top: 8px; overflow: auto; overscroll-behavior: contain; }
.job-pending { margin: 8px 0 0; color: var(--muted); }
.job-panel .detail { display: block; border: 0; background: transparent; padding: 0; }
.job-panel .detail h2 { font-size: 16px; line-height: 1.35; letter-spacing: -0.02em; margin: 18px 0 8px; }
.job-panel .detail dd, .job-panel .description { overflow-wrap: anywhere; }
.job-skeleton { display: grid; gap: 10px; margin-top: 16px; max-width: 420px; }
.job-skeleton i { display: block; height: 12px; border-radius: 6px; background: var(--surface-2); }
.job-skeleton i:nth-child(1) { width: 72%; height: 18px; }
.job-skeleton i:nth-child(2) { width: 40%; }
.job-skeleton i:nth-child(3) { width: 90%; }
.job-skeleton i:nth-child(4) { width: 58%; }
.share-menu { margin: 0; min-width: 0; }
.share-menu[open] > div {
  position: absolute; z-index: 6; top: calc(100% + 6px);
  left: min(var(--share-indent, 0px), max(0px, calc(100% - 232px))); width: min(232px, 100%);
  max-height: calc(100vh - 120px); overflow: auto; margin: 0; padding: 6px;
  background: var(--surface); border: 1px solid var(--line); border-radius: 12px;
}
.share-menu summary { display: inline-flex; list-style: none; }
.share-menu summary::-webkit-details-marker { display: none; }
.share-menu > div { display: grid; gap: 2px; margin: 0; min-width: 0; }
.share-menu > div a, .share-menu > div button:not([hidden]) {
  display: flex; align-items: center; justify-content: flex-start; gap: 10px; width: 100%; min-width: 0; min-height: 36px; padding: 4px 8px;
  border: 0; border-radius: 8px; background: transparent; color: var(--text);
  font: inherit; font-size: 14px; text-align: left; text-decoration: none; cursor: pointer;
}
.share-menu > div a:hover, .share-menu > div button:not([hidden]):hover,
.share-menu > div a:focus-visible, .share-menu > div button:not([hidden]):focus-visible { background: var(--surface-2); }
.share-menu .share-mark { width: 18px; height: 18px; max-width: 18px; flex: 0 0 18px; display: block; }
.share-menu .share-url:not([hidden]) {
  display: block; width: 100%; min-height: 36px; margin-top: 4px; padding: 6px 8px;
  border-radius: 8px; border: 1px solid var(--line); background: transparent; color: var(--text); font: inherit;
}
.share-menu .share-url { cursor: text; }
.share-menu [role="status"]:empty { display: none; }
.job-panel:focus { outline: none; }
.job-panel:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; box-shadow: 0 0 0 4px var(--accent-glow); }
.jobs-shell[data-panel-standalone] [data-results-toggle] { display: none; }
[hidden].job-panel, [hidden].profile-panel, .job-panel-bar [hidden], .profile-panel-bar [hidden] { display: none; }
.jobs-shell { --panel-gutter: max(24px, calc((100% - 1680px) / 2)); --pane-gap: 14px; }
.jobs-shell [data-jobs-profile] { display: none; }
.jobs-shell > [data-active-pane] { border-top-color: var(--accent); }
.jobs-shell[data-results-collapsed] > .browse :is(.results, .filters-toggle, .filters-toggle-label, .filters-rail, .lede) { display: none; }
.jobs-shell[data-results-collapsed]:is([data-visible-context],[data-visible-detail]) > .browse,
.jobs-shell[data-expanded]:not([data-expanded=""]) > .browse { display: none; }
@media (width >= 900px) {
  .wrap:has(> .jobs-shell:not([data-panel-standalone])) { padding-top: 24px; }
  .job-heading { flex-wrap: nowrap; }
  .job-heading-copy { min-width: 0; flex-basis: auto; }
  .job-panel { max-height: calc(100dvh - var(--site-header, 89px) - 40px); overflow: hidden; padding: 16px; background: var(--surface); border: 1px solid var(--line); border-radius: 16px; }
  .jobs-shell:not([data-panel-standalone]) {
    --panel-top: calc(var(--site-header, 89px) + 24px);
    --job-panel-width: clamp(480px, 38vw, 540px);
    --profile-panel-width: 440px;
    --detail-extent: 0px;
    --context-extent: 0px;
    --share-indent: 42px;
    padding-right: calc(var(--detail-extent) + var(--context-extent));
  }
  .jobs-shell:not([data-panel-standalone]):has(> .job-panel:not([hidden])) {
    --detail-extent: calc(var(--job-panel-width) + var(--pane-gap));
  }
  .jobs-shell[data-visible-context] { --context-extent: calc(var(--profile-panel-width) + var(--pane-gap)); }
  .jobs-shell:not([data-panel-standalone]) > :is(.job-panel, .job-split, .profile-panel) {
    position: fixed; top: var(--panel-top); bottom: 16px; z-index: 4; min-height: 0;
  }
  .jobs-shell:not([data-panel-standalone]) > .job-panel { right: calc(var(--panel-gutter) + var(--context-extent)); width: var(--job-panel-width); }
  .jobs-shell:not([data-panel-standalone]) > .job-split { right: calc(var(--panel-gutter) + var(--job-panel-width) + var(--context-extent)); }
  .jobs-shell > .profile-panel { right: var(--panel-gutter); width: var(--profile-panel-width); }
  .jobs-shell[data-results-collapsed]:is([data-visible-detail],[data-visible-context]),
  .jobs-shell[data-expanded]:not([data-expanded=""]) { min-height: calc(100dvh - var(--panel-top) - 16px); padding-right: 0; }
  .jobs-shell[data-results-collapsed] > .job-panel,
  .jobs-shell[data-results-collapsed]:not([data-visible-detail]) > .profile-panel,
  .jobs-shell[data-expanded="detail"] > .job-panel,
  .jobs-shell[data-expanded="profile"] > .profile-panel { left: var(--panel-gutter); width: auto; }
  .jobs-shell[data-results-collapsed] > .job-split { display: none; }
  .jobs-shell[data-panel-standalone] > .job-panel { width: min(760px, 100%); }
  .wrap:has(> .jobs-shell[data-job-page]) { width: 100%; padding-top: 0; }
  .jobs-shell[data-job-page] > .job-panel {
    width: 100%; max-height: none; overflow: visible; padding: 0 clamp(24px, 4vw, 64px) 32px;
    border: 0; border-bottom: 1px solid var(--line); border-radius: 0;
  }
  .jobs-shell[data-job-page] :is(.job-panel-head, .job-panel-scroll) { width: min(100%, 72ch); margin-inline: auto; }
  .jobs-shell[data-job-page] .job-panel-head { position: sticky; top: var(--site-header, 89px); padding-top: 24px; background: var(--surface); }
  .jobs-shell[data-job-page] .job-panel-scroll { overflow: visible; }
}
@media (width < 900px) {
  .job-split, button[data-results-toggle]:not(.jobs-intro button), .job-panel-bar .job-pending-toggle { display: none; }
  .job-heading-copy { flex-basis: 100%; }
  .jobs-shell:not([data-panel-standalone]) [data-jobs-profile] { display: inline-flex; }
}
@media (width < 900px) {
  .job-panel, .jobs-shell > .profile-panel { position: fixed; inset: 0; z-index: 20; width: auto; min-width: 0; max-width: none; max-height: none; border-radius: 0; overflow: hidden; background: var(--bg); touch-action: pan-y; }
  .job-panel { padding: 16px 16px 36px; }
  html:has(.job-panel:not([hidden])), html:has(.job-panel:not([hidden])) body,
  html:has(.profile-panel:not([hidden])), html:has(.profile-panel:not([hidden])) body { overflow: hidden; }
}
.jobs-shell[data-slots="0"][data-workspace-overlay] > :is(.job-panel,.profile-panel) {
  position: fixed; inset: 0; z-index: 20; width: auto; max-height: none;
}
.jobs-shell > .job-split, .profile-panel > .profile-split { width: 14px; }
.job-split::before { left: 6px; width: 2px; background: var(--line); }
.job-split:hover::before, .job-split:focus-visible::before { left: 5px; width: 4px; background: var(--accent); }
.job-panel-scroll, .profile-panel > .profile-app { overflow-x: clip; overflow-y: auto; }

@media (min-width: 900px) {
  .header-inner { min-height: 88px; }
  .wrap { padding-top: 56px; }
}
@media (width >= 900px) {
  .browse { grid-template-rows:auto min-content 1fr; }
  .jobs-shell:not([data-slots]) .browse { grid-template-columns:minmax(160px,28%) minmax(0,1fr); }
  .jobs-shell:not([data-slots]) .filters-rail { display:block; }
  .browse:not(:has(.filters-toggle:checked)) { grid-template-columns: auto minmax(0, 1fr); }
  .browse:has(.filters-toggle:checked) { grid-template-columns: minmax(144px, 28%) minmax(0, 1fr); }
  .browse .filters-toggle-label { grid-column: 1; grid-row: 2; align-self: start; }
  .browse .filters-rail { grid-column: 1; grid-row: 3; position: sticky; top: calc(var(--site-header, 89px) + 14px); }
  .browse .results { grid-column: 2; grid-row: 2 / span 2; min-width: 0; }
  .filters-rail .choices { flex-direction: column; align-items: stretch; gap: 0; }
  .jobs-shell[data-folded-filters] .browse:has(.filters-toggle:checked) { grid-template-columns: minmax(0, 1fr); }
  .jobs-shell[data-folded-filters] .browse:has(.filters-toggle:checked) :is(.filters-rail, .results) { grid-column: 1; grid-row: auto; position: static; }
}

@media (width >= 1280px) {
  .jobs-shell:not([data-slots]) .browse,
  .browse:has(.filters-toggle:checked):not([data-folded-filters] .browse) { grid-template-columns: 216px minmax(0, 1fr); }
}
@media (max-width: 800px) {
  .years { grid-template-columns: 1fr; }
  .nav { margin-left: 0; }
}
@media (prefers-reduced-motion: reduce) {
  html { scroll-behavior: auto; }
  *, *::before, *::after {
    animation: none !important;
    transition: none !important;
  }
}

.profile-page{max-width:1100px;margin:40px auto 80px}.profile-page>h1{font-size:clamp(30px,5vw,48px);line-height:1.12;margin:8px 0 20px}
.crawler-policy { max-width: 68ch; }
.crawler-policy h2 { margin: 28px 0 8px; }
.crawler-policy p { margin: 0 0 12px; line-height: 1.55; }
.crawler-policy code { font: .9em/1.55 "DM Mono", monospace; overflow-wrap: anywhere; }
.crawler-policy pre { padding: 12px 16px; border: 1px solid var(--line); border-radius: 10px; background: var(--surface); white-space: pre-wrap; }
.job-heading .last-checked { margin: 6px 0 0; }
.sr-only{position:absolute;width:1px;height:1px;margin:-1px;padding:0;overflow:hidden;clip:rect(0 0 0 0);white-space:nowrap;border:0}
.footer-note{color:var(--muted);font-size:12px;max-width:80ch;margin:6px 0 0}
.profile-app{min-width:0}
.profile-app>h1{font-size:clamp(30px,5vw,48px);line-height:1.12;margin:8px 0 20px}
.profile-app>p{max-width:65ch}
.profile-app>.profile-actions{position:static;border:0;padding:0}
.profile-top{display:flex;flex-wrap:wrap;align-items:baseline;justify-content:space-between;gap:6px 24px;margin:0 0 20px}
.profile-top h1{margin:0}
#profile-save-state{margin:0;color:var(--muted);font-size:13px}
.profile-shell{display:grid;grid-template-columns:minmax(0,1fr);gap:16px;align-items:start}
.profile-rail,.profile-main,.profile-preview{min-width:0}
.profile-rail{display:grid;grid-template-columns:minmax(0,1fr);gap:12px;align-content:start}
.profile-rail>*{min-width:0}
.profile-completion,.profile-resume{padding:14px;border:1px solid var(--line);border-radius:12px;background:var(--surface)}
.profile-completion strong{display:block;font:500 14px "DM Mono",ui-monospace,monospace}
.profile-meter{height:6px;margin:10px 0 0;border-radius:6px;background:var(--surface-2);overflow:hidden}
.profile-meter i{display:block;height:100%;width:0;background:var(--accent);border-radius:6px;transition:width .2s ease}
.profile-checklist{list-style:none;margin:12px 0 0;padding:0;display:grid;gap:6px;font-size:13px;line-height:1.35;color:var(--muted)}
.profile-checklist li{display:flex;gap:8px}
.profile-checklist li.done{color:var(--text)}
.profile-checklist li.done>span:first-child{color:var(--accent)}
.profile-sections{display:flex;flex-direction:column;gap:2px}
.profile-app .profile-sections .btn{justify-content:space-between;gap:10px;text-align:left;border-radius:10px;min-height:34px;padding:0 12px;font-size:14px;white-space:nowrap}
.profile-sections [aria-pressed=true]{background:var(--control);border-color:transparent;color:var(--peach-text);font-weight:600}
.nav-count{font:12px "DM Mono",ui-monospace,monospace;color:var(--muted)}
.profile-sections [aria-pressed=true] .nav-count{color:var(--peach-text)}
.nav-count:empty{display:none}
.profile-resume{display:flex;flex-direction:column;gap:8px}
.profile-resume .btn{width:100%}
.profile-resume p{margin:0}
.profile-resume>.meta{font:12px "DM Sans","Segoe UI",sans-serif}
.profile-app .profile-resume .btn{min-height:40px;padding:0 12px;font-size:15px}
.profile-resume .kicker{margin:8px 0 0}
.profile-copy{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:6px;border-top:1px solid var(--line);padding-top:8px;font-size:13px}
.profile-app .profile-copy .btn{width:auto;min-height:36px}
.profile-viewbar{display:flex;gap:4px;padding:4px;border:1px solid var(--edge);border-radius:30px;width:max-content;max-width:100%;background:var(--surface)}
.profile-app .profile-viewbar .btn{border:0;min-height:38px;padding:0 18px}
.profile-viewbar [aria-pressed=true]{background:var(--control);color:var(--peach-text);font-weight:600}
.profile-form{min-width:0}
.profile-section{padding:24px;border:1px solid var(--line);border-radius:16px;background:var(--surface)}
.profile-section h2{font-size:28px;margin:0 0 20px}
.profile-section h2:focus{outline:none}
.profile-field{display:flex;flex-direction:column;gap:8px;margin:0 0 18px;min-width:0}
.profile-field>label,.profile-field legend{font-weight:600}
.profile-app input:not([type=checkbox]):not([type=file]),.profile-app textarea,.profile-app select{width:100%;max-width:100%;min-width:0;background:var(--bg);color:var(--text);border:1px solid var(--edge);border-radius:8px;padding:12px;font:inherit;min-height:46px;box-sizing:border-box}
.profile-app input[aria-invalid=true]{border-color:var(--accent)}
.profile-app textarea{resize:vertical}
.profile-app fieldset{min-width:0;border:1px solid var(--line);border-radius:12px;padding:18px;margin:12px 0 20px}
.profile-app legend{padding:0 6px}
.profile-check{display:flex;align-items:center;gap:10px;min-height:44px;line-height:1.45}
.profile-check input{width:20px;height:20px;flex-shrink:0;accent-color:var(--accent)}
.profile-field.profile-check{flex-direction:row-reverse;justify-content:flex-end}
.profile-row-actions{display:flex;gap:8px;flex-wrap:wrap}
.profile-app .btn{min-height:44px}
.profile-app .btn:disabled{opacity:.45;cursor:default}
.profile-actions{display:flex;flex-wrap:wrap;align-items:center;gap:12px;margin-top:20px;padding:16px 0}
.profile-actions [role=status]{flex:1 1 100%;margin:0}
.profile-actions [role=status]:empty{display:none}
.profile-links{margin:4px 0 8px}
.profile-links-field{container-type:inline-size}
.profile-link{display:grid;grid-template-columns:minmax(0,170px) minmax(0,1fr) auto;gap:8px;align-items:center;margin:0 0 12px}
.profile-link>select{grid-area:1/1}
.profile-link>.link-url{grid-area:1/2}
.profile-link>.btn{grid-area:1/3}
.profile-link .link-custom,.profile-link .field-hint{grid-column:1/-1}
.profile-link .link-custom[hidden]{display:none}
@container (max-width:460px){.profile-link{grid-template-columns:minmax(0,1fr) auto}.profile-link>.btn{grid-area:1/2}.profile-link>.link-url{grid-area:auto/1/auto/-1}}
.field-hint{margin:0;color:var(--accent);font-size:13px}
.field-hint:empty{display:none}
.profile-links>.meta{margin:8px 0 0}
.skill-results{display:flex;gap:6px;flex-wrap:wrap;max-height:240px;overflow:auto;margin:12px 0}
.profile-skill legend{overflow-wrap:anywhere}
.profile-notice{padding:12px 16px;border:1px solid var(--line);border-left:3px solid var(--accent);border-radius:12px;background:var(--surface);margin:0 0 16px}
.profile-notice p{margin:0 0 8px}
.profile-review{max-width:min(760px,90vw);max-height:85vh;background:var(--surface);color:var(--text);border:1px solid var(--accent);border-radius:16px;padding:24px}
.profile-review .btn{margin:8px}
.profile-app [role=status]{overflow-wrap:anywhere}
.profile-app :focus-visible{outline:2px solid var(--accent);outline-offset:3px;box-shadow:0 0 0 4px var(--accent-glow)}
.profile-preview{padding:20px;border:1px solid var(--line);border-radius:16px;background:var(--surface)}
.profile-preview>h2.kicker{margin:0 0 14px}
.preview-doc{font-size:14px;line-height:1.5;overflow-wrap:anywhere}
.preview-name{font-size:26px;line-height:1.1;margin:0 0 6px}
.preview-section{border-top:1px solid var(--line);margin-top:14px;padding-top:12px}
.preview-section h4{margin:0 0 8px;font-size:12px;font-weight:500;letter-spacing:0;line-height:1.35;color:var(--muted)}
.preview-add{display:flex;align-items:center;gap:2px;min-height:32px;margin-top:4px;padding:0;border:0;background:none;color:var(--muted);font:inherit;font-size:13px;cursor:pointer;text-align:left}
.preview-add:hover{color:var(--accent)}
.entry{margin:0 0 12px}.entry:last-child{margin-bottom:0}
.entry p{margin:0}
.entry-title strong{font-weight:600}
.entry-sub{margin-top:2px}
.entry .entry-meta{margin-top:2px;color:var(--muted);font-size:13px}
.entry .entry-text{margin-top:4px;white-space:pre-line}
.entries .entry+.entry{border-top:1px dashed var(--line);padding-top:10px}
.entry-links{display:flex;flex-wrap:wrap;gap:4px 14px;margin-top:4px}
.entry-bullets{margin:6px 0 0;padding-left:18px}
.entry-bullets li{margin:2px 0}
.entry .chips,.entry-skills .chips{margin:6px 0 8px}
.entry-skills .entry-meta{margin:0;color:var(--muted);font-size:12px}
.chip.custom{border-style:dashed}
.entry-facts{display:grid;gap:8px;margin:0}
.entry-facts dt{font-size:12px;color:var(--muted)}
.entry-facts dd{margin:0}
.profile-skeleton i{display:block;height:14px;margin:0 0 16px;border-radius:6px;background:var(--surface-2)}
.profile-skeleton i:nth-child(3n+1){width:45%;height:22px}
.profile-skeleton i:nth-child(3n+2){width:85%}
.resume-import{border:1px solid var(--line);padding:20px;border-radius:16px;margin:0 0 20px;background:var(--surface)}
.resume-import>.resume-review-heading{font-size:28px;margin:0 0 10px}
.resume-review-cards{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,300px),1fr));gap:12px;margin:16px 0}
.resume-card{border:1px solid var(--line);border-radius:12px;padding:16px;margin:0;overflow-wrap:anywhere;background:var(--bg);display:flex;flex-direction:column;gap:10px;align-items:flex-start}
.resume-card>*{max-width:100%}
.resume-card .entry,.resume-card .entries,.resume-card .entry-facts,.resume-card .entry-skills{align-self:stretch}
.resume-card-head{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:8px;align-self:stretch}
.resume-card-head h3{margin:0}
.resume-card label{display:block;margin:0;font-weight:600}
.resume-card select{display:block;max-width:100%}
@media(min-width:1024px){
  .profile-shell{grid-template-columns:200px minmax(0,1fr) 300px;gap:20px}
  .profile-viewbar{display:none}
  .profile-rail,.profile-preview{position:sticky;top:104px;max-height:calc(100vh - 120px);overflow-y:auto;overscroll-behavior:contain;scrollbar-width:thin}
}
@media(min-width:1280px){.profile-shell{grid-template-columns:232px minmax(0,1fr) minmax(340px,30%);gap:28px}}
@media(max-width:1023px){
  .profile-app[data-view=preview] .profile-main{display:none}
  .profile-app:not([data-view=preview]) .profile-preview{display:none}
  .profile-sections{flex-flow:row wrap;padding:2px 2px 6px}
  .profile-app .profile-sections .btn{flex:0 0 auto;min-height:40px}
  .profile-app .profile-resume .btn{min-height:44px;font-size:16px}
  .profile-resume{flex-direction:row;flex-wrap:wrap;align-items:center}
  .profile-resume .btn{width:auto;flex:1 1 140px}
  .profile-resume p,.profile-copy{flex-basis:100%}
}
@media(min-width:700px) and (max-width:1023px){.profile-rail{grid-template-columns:minmax(0,1fr) minmax(0,1fr)}.profile-sections{grid-column:1/-1}.profile-checklist{grid-template-columns:1fr 1fr}}
@media(max-width:600px){.profile-section,.profile-preview,.resume-import{padding:16px}.profile-app fieldset{padding:12px}.profile-row-actions{gap:6px}.profile-row-actions .btn{font-size:12px;padding:8px}.profile-actions .btn{flex:1 1 auto;white-space:nowrap}.profile-section h2,.resume-import>.resume-review-heading{font-size:24px}}
.profile-app[data-mode=saved]{width:min(920px,100%);margin-inline:auto}
.profile-identity{display:flex;flex-wrap:wrap;align-items:flex-start;justify-content:space-between;gap:12px 20px;margin:0 0 16px;padding:16px 18px;border:1px solid var(--line);border-radius:16px;background:var(--surface);overflow-wrap:break-word}
.profile-identity-copy{min-width:0;flex:1 1 220px}
.profile-identity h1{margin:0;font-size:clamp(26px,3vw,34px);line-height:1.12;letter-spacing:-.02em}
.profile-identity .entry-sub,.profile-identity .muted{margin:8px 0 0}
.profile-identity .entry-meta,.profile-identity .entry-links{margin-top:8px}
.profile-identity-actions{display:flex;flex-direction:column;align-items:flex-start;gap:8px}
.profile-identity-actions .btn{min-height:44px}
.profile-empty-card{padding:18px 20px;border:1px dashed var(--line);border-radius:16px;background:var(--surface)}
.profile-empty-card h2{margin:0 0 8px;font-size:20px}
.profile-empty-card p{margin:0 0 14px;max-width:62ch;color:var(--muted)}
.profile-saved{display:grid;gap:12px;min-width:0}
.profile-saved-stack{display:grid;gap:12px;align-content:start;min-width:0}
.profile-saved-section{min-width:0;padding:18px 20px;border:1px solid var(--line);border-radius:16px;background:var(--surface);overflow-wrap:anywhere}
.profile-saved-section h2{margin:0 0 10px;font-size:22px}
.profile-panel{display:flex;flex-direction:column;min-width:0;background:var(--surface);border:1px solid var(--line);border-radius:16px}
.profile-panel > .profile-split{position:absolute;right:100%;top:0;bottom:0;min-height:0}
.profile-panel-bar{display:flex;flex-wrap:wrap;gap:8px;align-items:center;padding:12px 16px;border-bottom:1px solid var(--line);background:var(--header)}
.profile-panel-bar .btn{min-height:40px}
.profile-panel-bar .btn:disabled{opacity:.45;cursor:default}
.profile-panel>.profile-app{flex:1;min-height:0;overflow:auto;overscroll-behavior:contain;padding:16px 16px 32px}
.profile-panel .profile-shell{display:flex;flex-direction:column;gap:10px}
.profile-panel .profile-preview,.profile-panel .profile-viewbar{display:none}
.profile-panel .profile-rail{display:contents}
.profile-panel .profile-preview{position:static;max-height:none}
.profile-panel .profile-sections{order:1;flex-flow:row wrap;min-width:0}
.profile-panel .profile-tools{order:2;border:1px solid var(--line);border-radius:12px;background:var(--surface);padding:0 12px}
.profile-panel .profile-tools>summary{display:flex;align-items:center;min-height:36px;cursor:pointer;font-size:14px;font-weight:600}
.profile-panel .profile-tools[open]{padding-bottom:12px}
.profile-panel .profile-tools .profile-completion,.profile-panel .profile-tools .profile-resume{margin-top:8px}
.profile-panel .profile-main{order:3}
.profile-panel .profile-top{margin:0 0 8px}
.profile-panel .profile-top h1{font-size:20px;line-height:1.2}
.profile-panel .profile-app .profile-sections .btn{min-height:32px;padding:0 10px;font-size:13px}
.profile-app .profile-sections .btn{max-width:100%;white-space:normal}
.profile-panel .profile-section{padding:12px 14px}
.profile-panel .profile-section h2{font-size:20px;margin:0 0 12px}
.profile-panel .profile-field{margin:0 0 12px}
.profile-panel .profile-actions{position:sticky;bottom:0;z-index:1;margin:8px 0 0;padding:12px 0;background:var(--bg);border-top:1px solid var(--line)}
.profile-panel .profile-actions .btn{flex:1 1 auto}
.profile-panel .profile-identity{padding:12px 14px;margin:0 0 12px;gap:8px 12px}
.profile-panel .profile-identity h1{font-size:22px;letter-spacing:-.02em}
.profile-panel .profile-saved-section,.profile-panel .profile-empty-card{padding:14px}
.profile-panel>.profile-app{padding-bottom:0}
.profile-panel .profile-app[data-mode=saved]{width:auto;margin:0}
@media(min-width:860px){
  .profile-app[data-mode=saved] .profile-saved[data-balance=split]{grid-template-columns:minmax(0,1.55fr) minmax(220px,.85fr);align-items:start}
  .profile-saved[data-balance=split]>.profile-saved-stack{grid-row:1}
  .profile-saved[data-balance=split]>.profile-saved-stack[data-stack=main]{grid-column:1}
  .profile-saved[data-balance=split]>.profile-saved-stack[data-stack=support]{grid-column:2}
  .profile-saved[data-balance=split]>.profile-empty-card{grid-column:1/-1}
  .profile-saved[data-balance=split]:has(>.profile-notice)>.profile-notice{grid-column:1/-1;grid-row:1}
  .profile-saved[data-balance=split]:has(>.profile-notice)>.profile-saved-stack{grid-row:2}
}
.profile-panel .profile-app[data-mode=saved] .profile-saved[data-balance=split]{grid-template-columns:minmax(0,1fr)}
.profile-panel .profile-saved[data-balance=split]>.profile-saved-stack,
.profile-panel .profile-saved[data-balance=split]>.profile-empty-card,
.profile-panel .profile-saved[data-balance=split]>.profile-notice,
.profile-panel .profile-saved[data-balance=split]:has(>.profile-notice)>.profile-saved-stack{grid-column:auto;grid-row:auto}

@media(max-width:720px){

  .profile-identity-actions,.profile-identity-actions .btn{width:100%}
}

/* Jobs workspace */
.jobs-intro { display:flex; align-items:center; flex-wrap:wrap; gap:8px 12px; }
.jobs-intro .page-title { font-size:clamp(21px, 2.2vw, 27px); line-height:1.2; margin:0; }
.jobs-intro .meta { margin:0; }
.jobs-intro button[hidden] { display:none; }
.jobs-intro .notice { flex:1 1 100%; margin:0; }
.browse,.cards { gap:12px; }
.cards .card { min-width:0; gap:6px; padding:16px; border-radius:14px; overflow-wrap:anywhere; }
.cards .card :is(h2, .meta) { margin:0; }
.cards .card h2 { line-height:1.2; }
.cards .card .chips { padding-top:4px; }
.cards .card[aria-current="page"] { border-color:var(--accent); background:color-mix(in srgb,var(--surface) 92%,var(--control)); }
.jobs-view-switch, .search-sort { display:flex; flex-wrap:wrap; gap:4px; }
.jobs-view-switch[hidden], .matching-browse [hidden] { display:none; }
.jobs-view-switch .btn[aria-pressed="true"], .search-sort .btn[aria-pressed="true"] { border-color:var(--accent); color:var(--accent); background:var(--surface-2); }
.jobs-shell .browse.matching-browse { grid-template-columns:minmax(0,1fr); grid-template-rows:auto 1fr; }
.matching-browse .results { grid-column:1; grid-row:auto; }
.matching-browse .results, .matching-band, .match-why { min-width:0; overflow-wrap:anywhere; }
.search-controls, .search-overview, .matching-summary { display:grid; gap:10px; }
.search-controls { margin-bottom:12px; }
.matching-summary { width:100%; max-width:720px; padding:12px; background:var(--surface); border:1px solid var(--line); border-radius:16px; }
.matching-summary :is(h2, p), .search-dialog :is(h2, p) { margin:0; }
.search-toolbar, .search-actions, .search-chips { display:flex; flex-wrap:wrap; align-items:center; gap:6px 8px; }
.search-toolbar { justify-content:space-between; }
.matching-summary h2, .search-dialog h2 { font-size:18px; }
.search-picker { min-width:0; border:1px solid var(--edge); border-radius:10px; }
.search-picker summary { padding:8px 10px; cursor:pointer; overflow-wrap:anywhere; }
.search-picker summary span { margin-right:8px; color:var(--muted); font-size:14px; }
.search-picker-content { display:grid; gap:8px; padding:0 10px 10px; }
.search-picker-list, .search-lines { list-style:none; padding:0; margin:0; }
.search-picker-list { display:flex; flex-wrap:wrap; gap:6px; }
.search-picker-list :is(li, button) { min-width:0; max-width:100%; overflow-wrap:anywhere; }
.search-picker-list button[aria-pressed="true"] { color:var(--accent); border-color:var(--accent); }
.search-lines li { display:grid; grid-template-columns:minmax(0,1fr) auto; align-items:center; gap:8px; padding:3px 0; border-top:1px solid var(--line); font-size:14px; }
.btn.search-chip { min-width:0; max-width:100%; min-height:26px; align-items:center; gap:5px; padding:2px 7px; font-size:13px; line-height:1.35; overflow-wrap:anywhere; }
.search-status:empty { display:none; }
.search-dialog { color:var(--text); background:var(--surface); border:1px solid var(--edge); border-radius:16px; width:min(420px,calc(100% - 24px)); max-width:none; max-height:calc(100dvh - 24px); padding:16px; overflow:auto; overflow-wrap:anywhere; }
.search-dialog::backdrop { background:#1010129c; }
.search-dialog form { display:grid; gap:12px; }
.search-dialog label { display:grid; gap:6px; }
.matching-browse .match-message, .matching-browse .match-narrowed { margin:12px 0; }
.match-narrowed p, .match-message p { margin:0 0 8px; }
.match-message .actions:empty { display:none; }
.match-new { position:sticky; top:calc(var(--site-header, 89px) + 8px); z-index:2; margin-bottom:12px; }
.match-new .btn { background:var(--surface); color:var(--accent); border-color:var(--accent); }
.matching-band + .matching-band { margin-top:20px; }
.matching-band-title { font-size:16px; margin:4px 0 8px; }
.matching-page-actions { display:flex; flex-wrap:wrap; gap:8px; margin-top:12px; }
.match-card-head { display:grid; grid-template-columns:minmax(0,1fr) auto; align-items:start; gap:8px; }
.match-card-title { display:grid; gap:4px; min-width:0; }
.match-score { font-weight:600; max-width:100%; }
.match-score[data-band="0"], .match-skills { color:var(--ok); }
.match-score[data-band="1"] { color:var(--info); }
.match-why { padding:12px 14px; margin:0 0 12px; border:1px solid var(--line); border-radius:12px; background:var(--surface); }
.match-why h2 { font-size:16px; margin:0; }
.match-why ul { margin:8px 0 0; padding-left:20px; font-size:14px; }
.match-why li + li { margin-top:3px; }
.match-why p { margin:8px 0 0; }
.matching-filters { margin:0; gap:10px; font-size:14px; }
.matching-filters fieldset, .matching-filters label:not(.check), .matching-more-filters[open] { min-width:0; }
.matching-filters label:not(.check), .matching-more-filters[open] { display:grid; gap:6px; }
.matching-filters :is(textarea, input[type="number"], select) { width:100%; min-width:0; }
.matching-filters :is(select, textarea) { color:var(--text); background:var(--surface); border:1px solid var(--edge); border-radius:8px; font:inherit; padding:8px; }
.matching-filters textarea { resize:vertical; }
.matching-choices { max-height:190px; overflow:auto; }
.matching-filters .meta { margin:-6px 0 0; }
.matching-years { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:6px; }
.matching-filter-actions { display:flex; flex-wrap:wrap; gap:6px; }
.matching-browse[data-profile-needed] .search-controls { display:none; }
.filters-rail .filters { gap:12px; padding:8px; font-size:14px; }
.filters-rail fieldset { min-width:0; padding:8px; }
.filters-rail legend { margin-bottom:0; padding-inline:4px; }
.filters-rail :is(.choices label, .check) { line-height:1.35; }
.filters-rail .check { margin-top:8px; }
.filters-rail .fresher-filter { margin-top:0; padding-inline:8px; }
.filters-rail input[type="search"] { min-width:0; padding-inline:8px; }
@media (width >= 900px) {
  .filters-rail .choices label { min-height:36px; }
}
.filters-rail .years { gap:8px; grid-template-columns:repeat(auto-fit,minmax(min(100%,56px),1fr)); }
.filters-rail .actions { gap:8px; }
.filters-rail .actions .btn { padding-inline:12px; }
.filters-toggle-label { gap:6px; padding:0 10px; border-color:var(--line); border-radius:10px; font-weight:600; font-size:13px; }
.filters-toggle-label svg { width:17px; height:17px; flex:none; }
.jobs-shell[data-folded-filters] .filters-toggle:not(:checked) + label { width:42px; min-height:42px; padding:0; }
.jobs-shell[data-folded-filters] .filters-toggle:not(:checked) + label > span { position:absolute; width:1px; height:1px; overflow:hidden; clip-path:inset(50%); }
.job-panel-scroll,.profile-panel>.profile-app { min-width:0; overflow-wrap:anywhere; scrollbar-width:thin; }
.jobs-shell .profile-panel-bar { background:var(--surface); border-radius:inherit; }
.jobs-shell .profile-panel-bar :is(.btn, a) { min-height:36px; }
.jobs-shell .profile-panel-bar .panel-label { font-weight:700; flex:1 1 auto; }
.jobs-shell .profile-panel-bar [data-back-to-job] { color:var(--accent); }
.jobs-shell .profile-panel-bar .pane-icon { min-width:36px; }
.jobs-shell:not([data-expanded="profile"]) .profile-full-editor { display:none; }
.jobs-shell .filters .btn { min-width:0; white-space:normal; }
.jobs-shell:not([data-slots]) :is([data-pane-expand], [data-close-job], [data-jobs-profile]) { display:none; }

/* Shared panel surfaces */
.job-panel-bar { gap:6px; margin:0 0 12px; }
.job-panel-bar [data-panel-close] { margin-left:0; }
.job-panel-bar .btn.icon,.share-menu summary.btn.icon { width:32px; min-width:32px; min-height:34px; }
.job-panel-bar .btn.icon { border-color:transparent; border-radius:9px; }
.job-panel-bar .btn:hover,.job-panel-bar .btn:focus-visible { background:var(--surface-2); }
.job-crumb { display:flex; flex:1 1 64px; align-items:center; min-width:0; gap:6px; font-size:13px; color:var(--muted); }
.job-crumb strong { overflow:hidden; text-overflow:ellipsis; white-space:nowrap; color:var(--text); }
.job-stepper { flex:0 0 auto; }
.job-stepper .btn { border-color:var(--line); border-radius:8px; min-height:32px; }
.job-step-count { padding-inline:2px; }
[data-job-actions] { width:69px; }
.job-heading { display:block; }
.job-company-row { display:flex; align-items:center; gap:10px; min-width:0; }
.job-company-row .job-heading-copy { flex:1 1 0; min-width:0; }
.job-company-row .meta { margin:3px 0 0; font-family:inherit; font-size:13px; overflow-wrap:anywhere; }
.job-company-row .meta:empty { display:none; }
.job-company-row .company { margin:0; }
.job-company-row .apply-missing { align-self:center; flex:0 0 min(140px,33%); font-size:11px; line-height:1.25; }
.job-company-row .btn.primary { min-width:74px; border-radius:9px; }
.job-apply-placeholder { flex-basis:74px; }
.identity-tile { display:grid; place-items:center; width:42px; height:42px; flex:0 0 42px; border:1px solid var(--line); border-radius:12px; background:color-mix(in srgb,var(--surface-2) 86%,var(--control)); color:var(--accent); font-weight:700; font-size:14px; }
.job-heading h1 { margin:12px 0 0; font-size:clamp(24px,2.1vw,35px); line-height:1.12; letter-spacing:-.035em; }
.job-heading h1:focus { outline:none; }
.job-panel .job-facts { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,97px),1fr)); gap:0; padding:4px; margin:12px 0 0; border:1px solid var(--line); border-radius:13px; background:var(--surface); }
.job-panel .job-facts div { min-width:0; padding:9px 6px; border-inline-end:1px solid var(--line); }
.job-panel .job-facts div:last-child { border-inline-end:0; }
.job-panel .job-facts dt { font-family:inherit; font-size:12px; text-transform:none; letter-spacing:0; }
.job-panel .job-facts dd { margin-top:4px; font-size:14px; line-height:1.35; }
.job-panel .job-facts .fact-note { font-size:11px; }
.job-panel .description { border-top:0; margin-top:12px; padding:0 0 12px; line-height:1.65; }
.job-panel .description p,.job-panel .description ul { margin:0 0 16px; }
.job-panel .description li+li { margin-top:7px; }
.job-panel .description li::marker { color:var(--accent); }
.job-panel .description h3 { font-size:16px; margin:24px 0 8px; }
.job-panel-bar .share-menu[open] > div { right:0; left:auto; }
@media (width < 900px) {
  .job-panel-bar [data-panel-close] { order:-3; }
  .job-panel-bar .job-crumb { order:-2; flex-basis:calc(100% - 78px); }
  .job-panel-bar [data-close-job] { order:-1; }
  .job-panel-bar [data-jobs-profile] { margin-left:auto; }
  .job-panel-bar .share-menu[open] > div { right:0; }
  .job-panel .job-facts { grid-template-columns:repeat(2,minmax(0,1fr)); }
  .job-panel .job-facts div:nth-child(even) { border-inline-end:0; }
  .job-panel .job-facts div:nth-child(n+3) { border-block-start:1px solid var(--line); }
  .job-panel .job-facts div:last-child:nth-child(odd) { grid-column:span 2; }
}
/* Give a pay range its natural width while keeping the facts in reading order. */
.job-panel .job-facts:has(> .fact-pay-range) { display:flex; flex-wrap:wrap; row-gap:4px; }
.job-panel .job-facts:has(> .fact-pay-range) > div {
  flex:1 1 97px; border:0; border-inline-start:1px solid var(--line);
}
.job-panel .job-facts:has(> .fact-pay-range) > .fact-pay-range { flex:2 1 max-content; }
.fact-pay-terms { display:block; }
.jobs-shell .profile-panel>.profile-app { padding:12px 14px 22px; }
.profile-panel .profile-identity { align-items:center; flex-wrap:nowrap; padding:14px; }
.profile-panel .profile-identity-copy { flex:1 1 0; min-width:0; overflow-wrap:anywhere; }
.profile-panel .profile-identity .identity-tile { border-radius:50%; }
.profile-panel .profile-identity-actions { flex:0 0 auto; align-items:flex-end; gap:5px; width:auto; }
.profile-panel .profile-identity-actions .btn { min-height:33px; width:auto; }
.profile-panel .profile-identity-actions :is(.meta,[role=status]) { font-size:11px; margin:0; }
.profile-location { margin-top:8px; font-size:12px; }
.profile-intro-grid { display:grid; grid-template-columns:repeat(auto-fit,minmax(min(100%,174px),1fr)); gap:12px; margin-bottom:12px; }
.profile-panel .profile-saved-section h2 { font-size:17px; }
.profile-section-bar { display:flex; flex-wrap:wrap; align-items:center; gap:8px; margin-bottom:8px; }
.profile-section-bar :is(h2,.meta) { margin:0!important; }
.profile-section-bar button:first-of-type { margin-left:auto; }
.profile-section-bar button { min-height:32px; }
.profile-panel .entry { display:grid; grid-template-columns:30px minmax(0,1fr) minmax(0,32%); column-gap:8px; }
.profile-panel .entry > :not(.entry-tile,.entry-period) { grid-column:2 / -1; margin-block:0 4px; }
.profile-panel .entry > .entry-tile { grid-column:1; grid-row:1 / span 2; width:30px; height:30px; border-radius:9px; }
.profile-panel .entry > .entry-period { grid-column:3; grid-row:1; text-align:right; margin:0; font-size:11px; color:var(--muted); }
.profile-panel .entry:has(.entry-period) > .entry-title { grid-column:2; grid-row:1; }
.entry-clamp:not(.entry-unclamped) { display:-webkit-box; -webkit-line-clamp:2; -webkit-box-orient:vertical; overflow:hidden; }
.entry-more { justify-self:start; border:0; padding:4px 0; color:var(--accent); background:none; cursor:pointer; font:inherit; font-size:13px; text-decoration:underline; }
.profile-editor-dialog { color:var(--text); background:var(--surface); border:1px solid var(--line); border-radius:16px; width:min(560px,calc(100% - 24px)); max-width:none; max-height:calc(100dvh - 24px); padding:0; overflow:auto; overscroll-behavior:contain; }
.profile-dialog-bar { display:flex; justify-content:flex-end; align-items:center; gap:8px; padding:10px 14px 0; }
.profile-editor-dialog::backdrop { background:#1010129c; }
.profile-editor-dialog[open] { display:flex; flex-direction:column; overflow:hidden; }
.profile-dialog-bar { flex:none; }
.profile-editor-dialog > .profile-app { width:auto; margin:0; min-height:0; padding:16px; overflow:auto; overscroll-behavior:contain; }
.profile-editor-dialog .profile-top .page-title { font-size:24px; }
.profile-editor-dialog .profile-section { padding:0; border:none; }
.profile-editor-dialog .profile-sections { overflow:visible; }
.profile-editor-dialog .profile-app .profile-actions { background:var(--surface); padding-block:10px 2px; }
.profile-panel [data-back-to-job] { order:2; flex:0 0 max-content; margin-right:auto; }
@media (width < 450px) {
  .profile-panel .profile-identity { flex-wrap:wrap; }
  .profile-panel .profile-identity-actions { flex:1 0 100%; flex-direction:row; align-items:center; flex-wrap:wrap; }
}
@media (prefers-reduced-motion:no-preference) {
  .jobs-shell[data-workspace-overlay] > :is(.job-panel,.profile-panel):not([hidden]) { animation:workspace-enter 160ms ease-out both; }
  @keyframes workspace-enter { from { opacity:.6; clip-path:inset(0 0 0 3%); } to { opacity:1; clip-path:inset(0); } }
}


/* Keep a rounded fallback and deepen the radius where superelliptic corners are available. */
@supports (corner-shape: squircle) {
  :is(.card, .step, .panel, .empty, .account-panel, .profile-section,
    .profile-preview, .resume-import, .profile-identity, .profile-saved-section, .profile-empty-card, dialog) {
    corner-shape: squircle;
    border-radius: 26px;
  }
  .cards .card { border-radius: 24px; }
  :is(.account-menu > div, .share-menu[open] > div, .filters-rail fieldset, .job-panel .job-facts, .match-why,
    .profile-completion, .profile-resume, .resume-card, .profile-panel .profile-tools) {
    corner-shape: squircle;
    border-radius: 16px;
  }
  :is(.btn, button.btn, .chip, .password-toggle, .filters-toggle-label, .share-menu > div .share-row) {
    corner-shape: squircle;
    border-radius: 24px;
  }
  :is(.password-toggle, .filters-toggle-label, .share-menu > div .share-row,
    .job-panel-bar .btn.icon, .job-stepper .btn, .job-company-row .btn.primary, .profile-app .profile-sections .btn) {
    border-radius: 13px;
  }
  @media (width >= 900px) {
    .jobs-shell:not([data-panel-standalone], [data-workspace-overlay]) > :is(.job-panel, .profile-panel) {
      corner-shape: squircle;
      border-radius: 26px;
    }
    .profile-panel-bar { corner-shape: inherit; }
  }
}

:where(.btn:not(:disabled), .filters-toggle-label):hover { border-color: var(--edge); }
.btn:not(.primary, :disabled):hover, .filters-toggle-label:hover { background-color: var(--surface-2); }
a.card:is(:hover, :focus-visible) { border-color: var(--accent); }
:is(.btn:not(:disabled), a.card):hover:not(:focus-visible) { box-shadow: 0 3px 8px #10101230; }
a.card[aria-current="page"]:hover { background-color: color-mix(in srgb, var(--surface-2) 92%, var(--control)); }
a.card:is(:hover, :focus-visible) .chip:not(.type) { border-color: var(--edge); }
a:not(.btn, .card, .share-row):is(:hover, :focus-visible) { text-decoration: underline; }
.nav a[href]:not(.btn):is(:hover, :focus-visible) { color: var(--accent); }

@media (prefers-reduced-motion: no-preference) {
  :is(a:not(.wordmark), button, summary.btn, .chip, .filters-toggle-label) {
    transition: color 170ms ease, background-color 170ms ease, border-color 170ms ease,
      box-shadow 170ms ease, translate 170ms ease;
  }
  @media (hover: hover) {
    :is(.btn:not(:disabled, .password-toggle), a.card, .filters-toggle-label):hover { translate: 0 -1px; }
  }
  :is(.btn:not(:disabled, .password-toggle), a.card, .filters-toggle-label):active { translate: 0 1px; }
}

/* Branded waiting screen. It is a fixed layer, including over a native dialog. */
.brand-wait { position:fixed; inset:0; z-index:100; display:grid; place-content:center; justify-items:center; gap:20px; background:var(--bg); pointer-events:none; }
.brand-wait-mark { display:block; width:106px; max-width:45vw; fill:none; stroke:var(--accent); stroke-width:2.2; stroke-linecap:round; stroke-linejoin:round; filter:drop-shadow(0 0 7px var(--accent-glow)); }
.brand-wait p { margin:0; color:var(--muted); font:500 12px "DM Mono",ui-monospace,monospace; letter-spacing:.13em; }
.brand-wait[data-initial-jobs]:has(~ #content) { display:none; }
body:has([data-google-callback]) :is(.header,footer,.skip) { display:none; }
body:has([data-google-callback]) #content { padding:0; }
@media (prefers-reduced-motion:no-preference) {
  .brand-wait-mark path { stroke-dasharray:1; stroke-dashoffset:1; animation:brand-mark-draw 650ms ease-out forwards; }
  .brand-wait-mark path:nth-child(2) { animation-delay:80ms; }
  .brand-wait-mark path:nth-child(3) { animation-delay:160ms; }
  .brand-wait-mark path:nth-child(4) { animation-delay:220ms; }
  @keyframes brand-mark-draw { to { stroke-dashoffset:0; } }
}

`.trim();

export const COVERAGE_CSS = `
.coverage-page { max-width: 1120px; margin: clamp(4px, 3vw, 36px) auto 0; overflow-wrap: anywhere; }
.coverage-intro { margin-bottom: clamp(22px, 4vw, 42px); }
.coverage-intro h1 { font-size: clamp(42px, 5vw, 72px); margin-bottom: 10px; }
.coverage-intro p { margin: 0; }
.coverage-totals {
  display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); margin: 0; overflow: hidden;
  border: 1px solid var(--line); border-radius: 18px; corner-shape: squircle; background: var(--surface);
}
.coverage-totals > div { display: flex; flex-direction: column-reverse; gap: 6px; padding: clamp(14px, 2.6vw, 28px); }
.coverage-totals > div + div { border-inline-start: 1px solid var(--line); }
.coverage-totals dt { color: var(--muted); font-size: 14px; }
.coverage-totals dd, .coverage-systems dd { margin: 0; font-family: "DM Mono", ui-monospace, monospace; }
.coverage-totals dd { color: var(--accent); font-size: clamp(25px, 4vw, 42px); line-height: 1.1; }
.coverage-updated { font-size: 14px; margin: 10px 0 0; }
.coverage-summary {
  display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: clamp(24px, 5vw, 72px); align-items: start; margin-block: clamp(30px, 5vw, 60px);
}
.coverage-page h2 { font-size: clamp(24px, 3vw, 32px); margin-bottom: 14px; line-height: 1.1; }
.coverage-method p { line-height: 1.55; max-width: 65ch; }
.coverage-method p:last-child { margin-bottom: 0; }
.coverage-systems dl, .coverage-companies { margin: 0; display: grid; column-gap: clamp(20px, 4vw, 48px); }
.coverage-systems dl { grid-template-columns: repeat(auto-fit, minmax(min(100%, 174px), 1fr)); }
.coverage-systems dl > div { display: flex; gap: 12px; justify-content: space-between; padding-block: 8px; border-top: 1px solid var(--line); }
.coverage-systems dd { flex-shrink: 0; }
.coverage-directory { scroll-margin-block-start: 120px; padding-top: 24px; border-top: 1px solid var(--line); }
.coverage-directory form { margin-bottom: 18px; }
.coverage-directory form > div { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.coverage-directory input { width: min(100%, 320px); min-width: 120px; flex: 0 1 320px; }
.coverage-companies { grid-template-columns: repeat(2, minmax(0, 1fr)); list-style: none; padding: 0; }
.coverage-companies li { display: grid; gap: 2px; padding: 10px 0; border-top: 1px solid var(--line); }
.coverage-companies li span { font-size: 14px; color: var(--muted); }
.coverage-unavailable { margin-top: 28px; padding: 18px; border: 1px solid var(--line); border-radius: 14px; background: var(--surface); }
@media (max-width: 700px) {
  .coverage-summary, .coverage-companies { grid-template-columns: minmax(0, 1fr); }
  .coverage-totals { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .coverage-totals > div:nth-child(3) { border-inline-start: 0; }
  .coverage-totals > div:nth-child(n+3) { border-top: 1px solid var(--line); }
  .coverage-directory input { flex: 1 1 120px; }
}
`;

export const ADMIN_CSS = `
.owner-dashboard { max-width: 1120px; margin: clamp(4px, 3vw, 28px) auto 0; }
.owner-kpis { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); column-gap: 10px; row-gap: 8px; margin: 18px 0; }
.usage-metrics { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; margin-top: 12px; }
.usage-value { font-size: 16px; line-height: 1.3; white-space: normal; }
@media (max-width: 700px) { .usage-metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
.kpi { display: grid; grid-row: span 2; grid-template-rows: subgrid; align-items: start; min-width: 0; border: 1px solid var(--line); border-radius: 16px; background: var(--surface); }
.kpi h2 { margin: 0; padding: 12px 12px 0; color: var(--muted); font-size: 13px; font-weight: 500; letter-spacing: 0; line-height: 1.25; overflow-wrap: normal; }
.kpi-body { min-width: 0; padding: 0 12px 12px; }
.kpi-value { margin: 0; color: var(--accent); font-family: "DM Mono", ui-monospace, monospace; font-size: 22px; line-height: 1.1; overflow-wrap: normal; }
.usage-metrics .kpi { display: block; grid-row: auto; grid-template-rows: none; padding: 14px; }
.usage-metrics .kpi h2 { margin: 0 0 8px; padding: 0; font-size: 14px; line-height: 1.3; }
.usage-metrics .usage-value { font-size: 16px; line-height: 1.3; white-space: normal; overflow-wrap: anywhere; }
.kpi-text { font-size: 16px; line-height: 1.3; white-space: nowrap; }
.kpi:has(.kpi-text) { grid-column: 1 / -1; }
.kpi-unit, .kpi-range { margin: 4px 0 0; color: var(--muted); font-size: 12px; line-height: 1.3; }
@media (min-width: 900px) {
  .owner-kpis { grid-template-columns: repeat(4, minmax(0, 1fr)); column-gap: 12px; row-gap: 10px; }
  .kpi h2 { padding: 14px 14px 0; font-size: 14px; }
  .kpi-body { padding: 0 14px 14px; }
  .kpi-value { font-size: 32px; }
  .kpi-unit, .kpi-range { font-size: 13px; }
}
.owner-note { max-width: 72ch; color: var(--muted); font-size: 14px; }
.owner-panel { margin-top: 28px; }
.owner-panel h2 { font-size: clamp(22px, 3vw, 32px); }
.owner-empty, .owner-unavailable { padding: 16px; border: 1px solid var(--line); border-radius: 14px; background: var(--surface); }
.signup-chart { width: 100%; border-collapse: collapse; }
.signup-chart thead { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); }
.signup-chart tbody { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 4px; }
.signup-chart tr { display: flex; flex-direction: column; align-items: center; gap: 2px; min-width: 0; padding: 4px 2px; border: 1px solid var(--line); border-radius: 8px; }
.signup-chart th, .signup-chart td { padding: 0; border: 0; text-align: center; font-weight: 500; }
.signup-chart th { color: var(--text); font-size: 12px; line-height: 1.2; }
.signup-day { display: none; }
.signup-when { display: block; }
.signup-plot { display: flex; align-items: center; width: 100%; height: 4px; }
.signup-bar { display: block; width: calc(var(--n) / var(--max) * 100%); min-width: 2px; height: 4px; border-radius: 99px; background: #c2410c; }
.signup-count { color: var(--text); font-family: "DM Mono", ui-monospace, monospace; font-size: 13px; }
.owner-boards { display: grid; grid-template-columns: 168px minmax(0, 1fr); gap: 20px; align-items: center; }
.donut { position: relative; width: 160px; height: 160px; }
.donut-svg { display: block; width: 100%; height: 100%; }
.donut-total { position: absolute; inset: 28px; display: grid; place-content: center; margin: 0; text-align: center; }
.donut-total strong { font-family: "DM Mono", ui-monospace, monospace; font-size: 22px; }
.donut-total span, .board-legend span { color: var(--muted); font-size: 13px; }
.board-legend { width: 100%; margin: 0; padding: 0; list-style: none; }
.board-legend li { display: flex; flex-wrap: wrap; gap: 8px; align-items: baseline; min-width: 0; padding: 8px 0; border-top: 1px solid var(--line); }
.board-legend strong { margin-inline-start: auto; font-family: "DM Mono", ui-monospace, monospace; }
.swatch { width: 10px; height: 10px; border-radius: 99px; }
.owner-panel ul { max-width: 72ch; padding-inline-start: 1.2em; }
.owner-panel li { margin: 0 0 8px; }
@media (max-width: 700px) {
  .owner-boards { grid-template-columns: minmax(0, 1fr); justify-items: center; }
  .board-legend { max-width: 420px; }
}
@media (min-width: 720px) {
  .signup-chart tbody { display: flex; align-items: flex-end; gap: 2px; height: auto; }
  .signup-chart tr { flex: 1 1 0; flex-direction: column-reverse; justify-content: flex-start; gap: 0; padding: 0; border: 0; border-radius: 0; }
  .signup-chart th { display: flex; align-items: center; justify-content: center; width: 100%; height: 32px; overflow: visible; font-size: 12px; line-height: 1.15; writing-mode: horizontal-tb; }
  .signup-chart td { display: flex; flex-direction: column; justify-content: flex-end; align-items: center; width: 100%; height: 124px; }
  .signup-day { display: inline; }
  .signup-when { display: none; }
  .signup-plot { align-items: flex-end; justify-content: center; height: 108px; }
  .signup-bar { width: 8px; max-width: 14px; height: calc(var(--n) / var(--max) * 100%); min-width: 0; min-height: 2px; }
  .signup-count { height: 16px; font-size: 11px; line-height: 16px; }
}
.admin-suite { max-width: 1120px; margin: clamp(4px, 3vw, 28px) auto 0; }
.admin-label { margin: 0 0 12px; color: var(--muted); font-size: 14px; }
.admin-nav { display: flex; flex-wrap: wrap; gap: 18px 28px; margin: 12px 0 20px; }
.admin-nav-group { min-width: min(100%, 180px); }
.admin-nav-label { margin: 0 0 6px; color: var(--muted); font-size: 13px; }
.admin-nav ul { margin: 0; padding: 0; list-style: none; }
.admin-nav a { display: inline-flex; align-items: center; min-height: 44px; }
.admin-nav a[aria-current="page"] { color: var(--accent); }
.admin-form, .admin-field { display: grid; gap: 6px; min-width: 0; }
.admin-form { max-width: 640px; margin: 16px 0; padding: 16px; border: 1px solid var(--line); border-radius: 14px; background: var(--surface); }
.admin-field label, .admin-form legend { font-weight: 600; }
.admin-form :is(input, select, textarea) { width: 100%; min-width: 0; min-height: 44px; padding: 8px 10px; border: 1px solid var(--edge); border-radius: 8px; background: var(--bg); color: var(--text); font: 400 16px/1.4 "DM Sans", sans-serif; }
.admin-form textarea { min-height: 88px; resize: vertical; }
.admin-check { display: flex; gap: 8px; align-items: center; min-height: 44px; }
.admin-table { width: 100%; border-collapse: collapse; margin: 12px 0; }
.admin-table caption { text-align: left; font-weight: 600; margin-bottom: 8px; }
.admin-table th, .admin-table td { padding: 8px; border-top: 1px solid var(--line); text-align: left; vertical-align: top; overflow-wrap: anywhere; }
.admin-payload { max-height: 320px; overflow: auto; padding: 12px; border: 1px solid var(--line); border-radius: 12px; background: var(--bg); white-space: pre-wrap; }
.admin-suite dialog { color: var(--text); background: var(--surface); border: 1px solid var(--edge); border-radius: 16px; width: min(480px, calc(100% - 24px)); padding: 16px; }
.admin-suite dialog::backdrop { background: #10101288; }

.adm-page {
  --ok-bg: #3dd68c1f;
  --warn-bg: #f5c4511f;
  --err-bg: #ff8b9a1f;
  --info-bg: #9dc2ff1f;
  --warn-border: #f5c45180;
  --adm-eyebrow: #8a8a96;
  --adm-nav-text: #d4d4d8;
  margin: 0;
  min-height: 100vh;
  background: var(--bg);
  color: var(--text);
  font-family: "DM Sans", "Segoe UI", sans-serif;
  font-size: 15px;
  line-height: 1.5;
}
html[data-theme="light"] .adm-page {
  --ok-bg: #0478571a;
  --warn-bg: #b453091a;
  --err-bg: #be123c1a;
  --info-bg: #1d4ed81a;
  --warn-border: #b45309;
  --adm-eyebrow: #5c5c66;
  --adm-nav-text: #3f3f46;
}
.adm-page a { color: var(--accent); text-decoration: none; }
.adm-page a:hover { color: var(--accent-soft); text-decoration: underline; }
.adm-page :is(.adm-btn, .adm-card, .adm-chip, .adm-rowbtn, .adm-nav-link, .adm-fld, dialog) {
  corner-shape: initial;
}
.adm-page [hidden] { display: none !important; }
/* The public site fades button and link color over 170ms. Admin theme switches
   repaint the page background immediately, so that fade leaves the previous
   theme's text on the new background (light gray on the light header). */
body.adm-page :is(a, button, summary, input, select, textarea, .adm-chip) { transition: none; }
.adm-sr { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0 0 0 0); white-space: nowrap; }

.adm-header {
  position: sticky; top: 0; z-index: 20;
  display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between;
  gap: 12px; padding: 14px 28px; min-height: 72px; box-sizing: border-box;
  border-bottom: 1px solid var(--line); background: var(--header); backdrop-filter: blur(20px);
  font-size: 14px;
}
.adm-brand { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; min-width: 0; }
.adm-page .adm-wordmark {
  font: 600 22px "Bricolage Grotesque", sans-serif; letter-spacing: -0.02em;
  color: var(--text); text-decoration: none; white-space: nowrap;
}
.adm-page .adm-wordmark span { color: var(--accent); font-weight: 500; margin-left: 1px; }
.adm-pill {
  font: 500 12px/1 "DM Mono", ui-monospace, monospace; letter-spacing: 0.06em;
  padding: 6px 10px; border: 1px solid var(--accent); border-radius: 999px; color: var(--accent);
  white-space: nowrap;
}
.adm-role-label { font-size: 13px; color: var(--muted); }
.adm-top-site {
  display: inline-flex; align-items: center; min-height: 44px; padding: 0 4px;
  font-size: 13px; font-weight: 500; color: var(--accent);
}
.adm-top-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 10px 16px; margin-left: auto; }
.adm-status-text { display: inline-flex; align-items: center; gap: 8px; color: var(--muted); font-size: 14px; }
.adm-dot { display: inline-block; width: 8px; height: 8px; border-radius: 50%; background: var(--adm-eyebrow); flex: none; }
.adm-dot.ok { background: var(--ok); }
.adm-page .adm-top-link, .adm-page .adm-top-btn {
  display: inline-flex; align-items: center; min-height: 44px; padding: 0 4px;
  color: var(--adm-nav-text); background: none; border: 0; font: inherit; cursor: pointer; text-decoration: none;
}
.adm-page .adm-top-link:hover, .adm-page .adm-top-btn:hover { color: var(--accent); text-decoration: underline; }
.adm-theme-form { display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: 6px; margin: 0; }
.adm-header-status:empty { display: none; }
.adm-header-status { flex: 1 0 100%; margin: 0; color: var(--err); font-size: 13px; }
.adm-menu-btn {
  display: none; width: 44px; height: 44px; min-width: 44px; min-height: 44px;
  align-items: center; justify-content: center;
  border: 1px solid var(--edge); border-radius: 12px; background: transparent; color: var(--text); cursor: pointer;
}
.adm-mobile-strip {
  position: relative; z-index: 19;
  display: none; justify-content: space-between; align-items: center; gap: 10px;
  padding: 4px 16px; background: var(--surface); border-bottom: 1px solid var(--line);
  font-size: 12px; color: var(--muted);
}
.adm-mobile-strip > span { display: inline-flex; align-items: center; gap: 6px; min-width: 0; white-space: nowrap; }
.adm-strip-actions { display: inline-flex; align-items: center; gap: 12px; flex: none; }
.adm-page .adm-strip-link {
  display: inline-flex; align-items: center; min-height: 44px; padding: 0 4px;
  color: var(--adm-nav-text); background: none; border: 0; font: 500 13px "DM Sans", sans-serif;
  cursor: pointer; text-decoration: none; white-space: nowrap;
}
.adm-page .adm-strip-link:hover { color: var(--accent); text-decoration: underline; }
.adm-unlock-staff { display: none; }
.adm-strip-lock {
  background: none; border: 0; color: var(--accent); font: 600 13px "DM Sans", sans-serif;
  min-height: 44px; padding: 0 4px; cursor: pointer; white-space: nowrap;
}
.adm-drawer { position: fixed; inset: 0; z-index: 40; display: flex; }
.adm-drawer-backdrop { position: fixed; inset: 0; background: #10101288; }
.adm-drawer-panel {
  position: relative; z-index: 1; width: min(320px, 88vw); height: 100dvh; overflow-y: auto;
  background: var(--bg); border-right: 1px solid var(--line);
  display: flex; flex-direction: column; padding: 12px 14px 24px; box-sizing: border-box;
}
.adm-drawer-head {
  display: flex; align-items: center; justify-content: space-between; gap: 10px;
  padding: 4px 4px 12px; border-bottom: 1px solid var(--line);
}
.adm-drawer-close { display: inline-flex; }
.adm-drawer-role { font-size: 13px; color: var(--muted); padding: 12px 12px 4px; }
.adm-drawer-nav { margin-top: 4px; }
.adm-drawer-foot {
  margin-top: auto; padding-top: 16px; border-top: 1px solid var(--line);
  display: flex; flex-direction: column; gap: 8px;
}
.adm-drawer-theme { display: grid; margin: 0; }
.adm-drawer-foot .adm-btn { width: 100%; justify-content: center; }

.adm-shell { display: flex; flex-wrap: nowrap; max-width: 1680px; margin: 0 auto; min-height: calc(100vh - 72px); }
.adm-nav {
  flex: 0 0 256px; width: 256px; padding: 8px 14px 32px;
  border-right: 1px solid var(--line); box-sizing: border-box;
}
.adm-nav-group-label {
  font: 500 11px/1 "DM Mono", ui-monospace, monospace; letter-spacing: 0.08em;
  color: var(--adm-eyebrow); margin: 20px 12px 8px; text-transform: uppercase;
}
.adm-page .adm-nav-link {
  display: flex; align-items: center; gap: 10px;
  min-height: 44px; padding: 0 12px; border-radius: 10px; font-size: 14px;
  color: var(--adm-nav-text); text-decoration: none;
}
.adm-nav-icon { flex: none; width: 18px; height: 18px; color: var(--muted); }
.adm-nav-label { flex: 1 1 auto; min-width: 0; }
.adm-page .adm-nav-link:hover { background: var(--surface); color: var(--text); text-decoration: none; }
.adm-page .adm-nav-link:hover .adm-nav-icon { color: var(--text); }
.adm-page .adm-nav-link[aria-current="page"] { background: var(--surface-2); color: var(--text); font-weight: 600; }
.adm-page .adm-nav-link[aria-current="page"] .adm-nav-icon { color: var(--accent); }
.adm-nav-count {
  font: 500 12px/20px "DM Mono", ui-monospace, monospace; min-width: 22px;
  padding: 0 6px; border-radius: 999px; text-align: center;
  background: var(--surface-2); color: var(--muted); flex: none; margin-left: auto;
}
.adm-nav-count.warn { background: var(--warn-bg); color: var(--warn); }

.adm-page[data-admin-locked="1"] :is(.adm-nav, #admin-panel, [data-staff-banner]) {
  opacity: 0.18; pointer-events: none; user-select: none;
}
.adm-page[data-admin-locked="1"] .adm-nav-link:hover {
  background: transparent; color: var(--adm-nav-text);
}
.adm-page[data-admin-locked="1"] .adm-nav-link:hover .adm-nav-icon {
  color: var(--muted);
}
.adm-page[data-admin-locked="1"] .adm-nav-link[aria-current="page"]:hover {
  background: var(--surface-2); color: var(--text);
}
.adm-page[data-admin-locked="1"] .adm-nav-link[aria-current="page"]:hover .adm-nav-icon {
  color: var(--accent);
}
.adm-lock-overlay {
  position: fixed; inset: 0; z-index: 15;
  display: flex; align-items: center; justify-content: center;
  padding: 88px 20px 24px; overflow-y: auto; box-sizing: border-box;
  background: transparent;
}
.adm-lock-overlay .adm-card {
  width: min(460px, 100%); padding: 26px 24px; margin: auto 0;
  background: var(--surface); border-color: var(--edge);
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.55);
}
html[data-theme="light"] .adm-lock-overlay .adm-card {
  box-shadow: 0 20px 48px rgba(24, 24, 27, 0.18);
}

.adm-main { flex: 1 1 560px; min-width: 0; padding: 32px 40px 56px; box-sizing: border-box; overflow-wrap: anywhere; }
.adm-auth-main { max-width: 560px; width: 100%; margin: 0 auto; padding: 56px 20px; box-sizing: border-box; overflow-wrap: anywhere; }
.adm-auth-narrow { max-width: 460px; width: 100%; margin: 0 auto; }

.adm-eb { font: 500 12px/1 "DM Mono", ui-monospace, monospace; letter-spacing: 0.08em; text-transform: uppercase; color: var(--adm-eyebrow); margin: 0 0 12px; }
.adm-page .adm-h1 { font: 500 clamp(30px, 4vw, 40px)/1.05 "Bricolage Grotesque", sans-serif; letter-spacing: -0.03em; margin: 0; color: var(--text); }
.adm-page .adm-h2 { font: 600 18px/1.3 "DM Sans", sans-serif; letter-spacing: 0; margin: 0; color: var(--text); }
.adm-page .adm-h3 { font: 600 15px/1.35 "DM Sans", sans-serif; letter-spacing: 0; margin: 0; color: var(--text); }
.adm-lead { color: var(--muted); margin: 10px 0 24px; max-width: 760px; line-height: 1.5; font-size: 15px; }
.adm-lbl { font-size: 13px; color: var(--muted); margin: 0; }
.adm-hint { color: var(--adm-eyebrow); font-size: 12px; margin: 4px 0 0; line-height: 1.45; }
.adm-mono { font-family: "DM Mono", ui-monospace, monospace; overflow-wrap: anywhere; }
.adm-num { font: 500 34px/1.1 "DM Mono", ui-monospace, monospace; margin: 10px 0 6px; color: var(--text); }
.adm-num.sm { font-size: 22px; margin: 6px 0 0; }

.adm-card {
  background: var(--surface); border: 1px solid var(--line); border-radius: 16px;
  padding: 20px; box-sizing: border-box; min-width: 0; overflow-wrap: anywhere;
}
.adm-card.warn-card { border-color: var(--warn-border); }
.adm-card-warn-num { color: var(--warn); }
.adm-card-ok-num { color: var(--ok); }
.adm-subcard {
  background: var(--surface-2); border-radius: 12px; padding: 14px;
  box-sizing: border-box; min-width: 0; overflow-wrap: anywhere;
}

.adm-page .adm-btn {
  display: inline-flex; align-items: center; justify-content: center; gap: 8px;
  min-height: 44px; padding: 8px 18px; border-radius: 12px; max-width: 100%;
  border: 1px solid var(--edge); background: transparent; color: var(--text);
  font: 500 14px/1.25 "DM Sans", sans-serif; cursor: pointer; text-decoration: none;
  box-sizing: border-box; text-align: center;
}
.adm-page .adm-btn:hover:not(:disabled) { border-color: var(--text); background: var(--surface-2); text-decoration: none; }
.adm-page .adm-btn.pri { background: var(--control); border-color: var(--control); color: var(--peach-text); font-weight: 600; }
.adm-page .adm-btn.pri:hover:not(:disabled) { background: var(--accent-soft); border-color: var(--accent-soft); color: var(--peach-text); }
.adm-page .adm-btn.danger { border-color: var(--err); color: var(--err); }
.adm-page .adm-btn.tiny, .adm-page .adm-lock-btn { min-height: 44px; padding: 0 14px; font-size: 13px; }
.adm-page .adm-btn:disabled { opacity: 0.6; cursor: not-allowed; }
.adm-page .adm-rowbtn {
  display: inline-flex; align-items: center; justify-content: center;
  min-height: 44px; padding: 0 14px; border-radius: 10px;
  border: 1px solid var(--edge); background: transparent; color: var(--text);
  font: 500 13px "DM Sans", sans-serif; cursor: pointer; text-decoration: none; white-space: nowrap;
}
.adm-page .adm-rowbtn:hover { border-color: var(--text); background: var(--surface-2); text-decoration: none; }
.adm-page .adm-linkbtn {
  background: none; border: 0; padding: 0; min-height: 44px;
  color: var(--accent); font: 500 14px "DM Sans", sans-serif; cursor: pointer; text-align: left;
}
.adm-page .adm-linkbtn:hover { color: var(--accent-soft); text-decoration: underline; }

.adm-fl { display: block; font-weight: 600; font-size: 14px; margin: 14px 0 6px; color: var(--text); }
.adm-fl-sm { display: block; font-weight: 500; font-size: 12px; margin: 0 0 5px; color: var(--muted); }
.adm-fld {
  box-sizing: border-box; width: 100%; min-width: 0; min-height: 44px; padding: 0 14px;
  border-radius: 12px; border: 1px solid var(--edge); background: var(--surface-2);
  color: var(--text); font: 400 14px "DM Sans", sans-serif;
}
textarea.adm-fld { min-height: 88px; padding: 10px 14px; resize: vertical; line-height: 1.45; }
.adm-code-fld {
  box-sizing: border-box; width: 100%; height: 60px; padding: 0 18px; border-radius: 14px;
  border: 1px solid var(--edge); background: var(--surface-2); color: var(--text);
  font: 500 28px "DM Mono", ui-monospace, monospace; letter-spacing: 0.4em;
}
.adm-code-fld.backup { font-size: 20px; letter-spacing: 0.12em; }
.adm-char-count { font-size: 12px; color: var(--adm-eyebrow); margin: 4px 0 0; text-align: right; }

.adm-chip {
  display: inline-block; font: 500 12px/1 "DM Sans", sans-serif;
  padding: 5px 9px; border-radius: 999px; background: var(--surface-2); color: var(--muted); white-space: nowrap;
}
.adm-chip.ok { background: var(--ok-bg); color: var(--ok); }
.adm-chip.warn { background: var(--warn-bg); color: var(--warn); }
.adm-chip.err { background: var(--err-bg); color: var(--err); }
.adm-chip.info { background: var(--info-bg); color: var(--info); }

.adm-grid-4 { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 16px; margin-bottom: 28px; }
.adm-grid-3 { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; margin-bottom: 24px; }
.adm-grid-2 { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 20px; margin-bottom: 24px; }
.adm-tiles-3 { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; }
.adm-facts-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; }
.adm-split { display: flex; flex-wrap: wrap; gap: 24px; align-items: flex-start; width: 100%; min-width: 0; max-width: 100%; }
.adm-split-main { flex: 999 1 520px; min-width: 0; max-width: 100%; }
.adm-split-side { flex: 1 1 320px; max-width: 420px; min-width: 0; }
.adm-split-form { flex: 1 1 360px; max-width: 460px; min-width: 0; }
.adm-filters { display: flex; flex-wrap: wrap; gap: 10px 12px; align-items: flex-end; margin-bottom: 14px; }
.adm-filter-item { display: flex; flex-direction: column; min-width: 0; }
.adm-filter-grow { flex: 1 1 240px; min-width: 180px; }
.adm-actions { display: flex; flex-wrap: wrap; gap: 10px; align-items: center; margin-top: 16px; }

.adm-table-wrap {
  display: block; width: 100%; max-width: 100%; min-width: 0;
  overflow-x: auto; border: 1px solid var(--line);
  border-radius: 16px; background: var(--surface);
}
.adm-table { width: 100%; border-collapse: collapse; font-size: 14px; }
.adm-table th {
  font: 500 12px "DM Mono", ui-monospace, monospace; letter-spacing: 0.06em;
  color: var(--adm-eyebrow); text-align: left; padding: 10px 14px;
  border-bottom: 1px solid var(--line); white-space: nowrap; text-transform: uppercase;
}
.adm-table td {
  padding: 12px 14px; border-bottom: 1px solid var(--line); vertical-align: middle;
  overflow-wrap: break-word;
}
.adm-table tbody tr:last-child td { border-bottom: 0; }
.adm-cell-label { display: none; }
.adm-table tr[data-selected="1"] td { background: var(--surface-2); }
.adm-table-actions { text-align: right; white-space: nowrap; }
.adm-page .adm-row-pick {
  background: none; border: 0; padding: 6px 0; min-height: 44px; text-align: left;
  color: var(--text); font: 500 14px "DM Sans", sans-serif; cursor: pointer;
}
.adm-page .adm-row-pick:hover { color: var(--accent); text-decoration: underline; }

.adm-list { display: flex; flex-direction: column; gap: 10px; }
.adm-list-item {
  width: 100%; text-align: left; background: var(--surface); border: 1px solid var(--line);
  border-radius: 14px; padding: 14px 16px; color: var(--text); font: inherit; cursor: pointer;
  display: block; box-sizing: border-box; text-decoration: none;
}
.adm-list-item:hover { border-color: var(--edge); background: var(--surface-2); text-decoration: none; }
.adm-list-item[aria-current="true"], .adm-list-item[data-selected="1"] {
  border-color: var(--accent); background: var(--surface-2);
}

.adm-tabs { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 16px; }
.adm-page .adm-tab {
  display: inline-flex; align-items: center; gap: 6px; min-height: 44px; padding: 0 14px;
  border-radius: 999px; border: 1px solid var(--line); background: transparent;
  color: var(--muted); font: 500 13px "DM Sans", sans-serif; text-decoration: none; cursor: pointer;
}
.adm-page .adm-tab[aria-selected="true"] {
  background: var(--surface-2); border-color: var(--edge); color: var(--text); font-weight: 600;
}

.adm-alert {
  padding: 12px 14px; border-radius: 12px; font-size: 14px; line-height: 1.5; margin-bottom: 16px;
  border: 1px solid var(--line); background: var(--surface-2); color: var(--text);
}
.adm-alert.warn { background: var(--warn-bg); border-color: var(--warn-border); }
.adm-alert.ok { background: var(--ok-bg); border-color: var(--ok); }
.adm-alert.err { background: var(--err-bg); border-color: var(--err); }
.adm-alert.info { background: var(--info-bg); border-color: var(--info); }

.adm-toast {
  display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 12px;
  padding: 12px 16px; border-radius: 12px; margin-bottom: 18px;
  background: var(--ok-bg); border: 1px solid var(--ok); font-size: 14px;
}
.adm-skeleton-row { height: 14px; border-radius: 7px; background: var(--surface-2); margin-top: 10px; }

.adm-run-dots { display: inline-flex; align-items: center; gap: 6px; }
.adm-run-dot { width: 10px; height: 10px; border-radius: 3px; background: var(--surface-2); display: inline-block; }
.adm-run-dot.ok { background: var(--ok); }
.adm-run-dot.bad { background: var(--control); }

.adm-steps { list-style: none; padding: 0; margin: 14px 0; display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
.adm-steps li {
  padding: 10px 12px; border-radius: 10px; border: 1px solid var(--line);
  background: var(--surface-2); font-size: 13px; color: var(--muted);
}
.adm-steps li[data-step="done"] { border-color: var(--ok); color: var(--text); }
.adm-steps li[data-step="now"] { border-color: var(--accent); color: var(--text); font-weight: 600; }

.adm-check { display: flex; align-items: flex-start; gap: 10px; min-height: 44px; padding: 8px 0; cursor: pointer; font-size: 14px; }
.adm-check input { width: 20px; height: 20px; margin-top: 2px; flex: none; accent-color: var(--control); }
.adm-radio-card {
  display: flex; gap: 10px; align-items: flex-start; padding: 12px 14px; border: 1px solid var(--line);
  border-radius: 12px; margin-bottom: 8px; cursor: pointer; font-size: 14px;
}
.adm-radio-card input { width: 18px; height: 18px; margin-top: 2px; flex: none; accent-color: var(--control); }

.adm-banner-preview {
  padding: 14px 16px; border-radius: 12px; background: var(--control); color: var(--peach-text);
  font: 500 14px/1.45 "DM Sans", sans-serif;
}
.adm-codes-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; margin: 12px 0; }
.adm-code-pill {
  padding: 10px 12px; border-radius: 10px; background: var(--surface-2);
  font: 500 14px "DM Mono", ui-monospace, monospace; text-align: center; overflow-wrap: anywhere;
}

.adm-page dialog {
  color: var(--text); background: var(--surface); border: 1px solid var(--edge);
  border-radius: 16px; width: min(460px, calc(100% - 24px)); padding: 22px; box-sizing: border-box;
}
.adm-page dialog::backdrop { background: #1010129c; }

@media (max-width: 1023px) {
  .adm-header { padding: 10px 16px; min-height: 64px; }
  .adm-brand { flex-wrap: nowrap; }
  .adm-page :is(.adm-role-label, .adm-top-site) { display: none; }
  .adm-page[data-has-menu="1"] .adm-header { flex-wrap: nowrap; }
  .adm-page[data-has-menu="1"] .adm-top-actions > :not(.adm-menu-btn) { display: none; }
  .adm-page[data-has-menu="1"] .adm-menu-btn { display: inline-flex; }
  .adm-page[data-has-menu="0"] .adm-top-actions > :not(.adm-theme-form) { display: none; }
  .adm-page[data-has-menu="0"] .adm-theme-form .adm-btn { padding: 0 12px; font-size: 13px; white-space: nowrap; }
  .adm-unlock-staff {
    display: flex; flex-wrap: wrap; align-items: center; gap: 2px 8px;
    margin: 10px 0 -8px; font-size: 14px; color: var(--muted);
  }
  .adm-unlock-staff strong { color: var(--text); font-weight: 600; }
  .adm-unlock-staff a { display: inline-flex; align-items: center; min-height: 44px; padding: 0 4px; font-weight: 500; }
  .adm-lock-overlay { padding: 112px 16px 24px; }
  .adm-mobile-strip { display: flex; }
  .adm-shell { display: block; }
  .adm-shell > .adm-nav { display: none; }
  .adm-main { padding: 18px 16px 44px; }
  .adm-auth-main { padding: 28px 16px 48px; }
  .adm-split-side, .adm-split-form { max-width: none; }
}
@media (max-width: 720px) {
  .adm-table thead { display: none; }
  .adm-table, .adm-table tbody, .adm-table tr, .adm-table td { display: block; width: 100%; min-width: 0; }
  .adm-table tr { padding: 8px 0; border-bottom: 1px solid var(--line); }
  .adm-table td { border: 0; padding: 4px 14px; }
  .adm-cell-label { display: inline; font: 500 13px "DM Sans", sans-serif; color: var(--muted); margin-right: 6px; }
  .adm-table-actions { white-space: normal; text-align: left; }
  .adm-table-actions .adm-rowbtn { margin: 4px 8px 4px 0; }
  .adm-grid-4 { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
  .adm-grid-3 { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
  .adm-grid-2, .adm-facts-grid, .adm-steps, .adm-codes-grid { grid-template-columns: minmax(0, 1fr); }
  .adm-tiles-3 { gap: 8px; }
  .adm-num { font-size: 24px; }
}

.adm-profile-sec { margin-top: 18px; padding-top: 16px; border-top: 1px solid var(--line); }
.adm-profile-head { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: baseline; gap: 6px 12px; margin-bottom: 10px; }
.adm-profile-entry { padding: 12px 14px; border-radius: 12px; background: var(--surface-2); margin-top: 8px; min-width: 0; overflow-wrap: anywhere; }
.adm-profile-entry ul { margin: 8px 0 0; padding-left: 18px; font-size: 13px; line-height: 1.5; color: var(--muted); }
.adm-skill-row { display: flex; flex-wrap: wrap; gap: 6px; min-width: 0; }
.adm-chip.adm-skill-chip {
  white-space: normal; max-width: 100%; overflow-wrap: anywhere; line-height: 1.3;
  border: 1px solid transparent;
}
.adm-table tr[data-selected="1"] .adm-chip.adm-skill-chip,
.adm-profile-entry .adm-chip.adm-skill-chip,
.adm-subcard .adm-chip.adm-skill-chip {
  background: var(--surface); border-color: var(--line);
}
[data-profile-reason-form], [data-profile-detail] { scroll-margin-top: 84px; }
`;

export const TRACKER_CSS = `
.job-report { margin: 16px 0; padding: 12px; border: 1px solid var(--line); border-radius: 12px; background: var(--surface); }
.job-report form, .job-report .admin-field { display: grid; gap: 8px; }
.job-report :is(input, select, textarea) { width: 100%; min-width: 0; min-height: 44px; padding: 8px 10px; border: 1px solid var(--edge); border-radius: 8px; background: var(--bg); color: var(--text); font: inherit; }
.job-tracker { margin: 0 0 14px; padding: 10px; border: 1px solid var(--line); border-radius: 12px; background: var(--surface); }
.tracker-actions { display: flex; flex-wrap: wrap; gap: 6px; align-items: center; }
.tracker-actions .btn { min-width: 0; min-height: 36px; white-space: normal; }
.job-tracker [aria-pressed="true"] { color: var(--accent); border-color: var(--accent); }
.job-tracker [data-track-status] { margin: 8px 0 4px; }
.job-tracker :is([data-track-status], [data-track-extra]):empty { display: none; }
.jobs-shell .cards a.card[hidden], .matching-band[hidden] { display: none; }
.tracker-toast:not([hidden]):not([inert]) { position: fixed; z-index: 6; inset: auto 16px 16px auto; display: flex; align-items: center; flex-wrap: wrap; gap: 10px; max-width: calc(100% - 32px); padding: 8px 12px; border: 1px solid var(--edge); border-radius: 12px; background: var(--surface); }
.tracker-toast[inert] { display: none; }
.tracker-toast p { margin: 0; }
.tracker-body { container-type: inline-size; }
.tracker-body h1 { margin: 0 0 6px; font-size: clamp(24px, 4vw, 34px); line-height: 1.08; letter-spacing: -.035em; }
.tracker-body :is(h2, p) { margin: 0; }
.tracker-body > .meta { margin-bottom: 14px; }
.tracker-body > .btn { margin-bottom: 12px; }
.tracker-empty { margin-top: 12px; padding: 16px; border: 1px solid var(--line); border-radius: 14px; background: var(--surface); }
.tracker-empty h2 { font-size: 19px; }
.tracker-empty p { margin: 8px 0 12px; color: var(--muted); }
.tracker-count { font: 13px "DM Mono", monospace; }
.tracker-board { display: grid; gap: 10px; }
.tracker-board + .meta { margin-top: 12px; }
.tracker-lane { min-width: 0; padding: 10px; border: 1px solid var(--line); border-radius: 12px; background: var(--bg); }
.tracker-lane[aria-labelledby="tracker-lane-interview"] { border-top-color: var(--accent); }
.tracker-lane[aria-labelledby="tracker-lane-offer"] { border-top-color: var(--ok); }
.tracker-lane h2 { display: flex; justify-content: space-between; align-items: center; gap: 4px; font-size: 15px; line-height: 1.3; }
.tracker-lane-count { flex: none; color: var(--muted); font: 12px "DM Mono", monospace; }
.tracker-lane-empty > p { margin-top: 6px; font-size: 13px; }
.tracker-cards { display: grid; gap: 7px; list-style: none; padding: 0; margin: 8px 0 0; }
.tracker-card { width: 100%; display: grid; gap: 5px; color: var(--text); padding: 9px; background: var(--surface); border: 1px solid var(--line); border-radius: 8px; font: 650 14px/1.35 "DM Sans", sans-serif; text-align: left; cursor: pointer; overflow-wrap: anywhere; }
.tracker-card:hover { border-color: var(--edge); }
.tracker-card :is(.meta, .tracker-next, .tracker-closed) { font-size: 12px; font-weight: 400; }
.tracker-next { color: var(--accent); }
.tracker-closed { display: block; color: var(--warn); }
.tracker-editing > .tracker-closed { margin: 0 0 12px; }
.tracker-snapshot { margin-bottom: 12px; }
.tracker-snapshot > p { margin-top: 6px; white-space: pre-line; }
.tracker-editor { display: grid; gap: 14px; align-items: start; }
.tracker-fields { display: grid; gap: 9px; min-width: 0; }
.tracker-field { display: grid; min-width: 0; gap: 4px; font-weight: 600; font-size: 14px; }
.tracker-field :is(input, select, textarea) { width: 100%; min-width: 0; min-height: 40px; padding: 7px 9px; border: 1px solid var(--edge); border-radius: 8px; background: var(--bg); color: var(--text); font: 400 16px/1.4 "DM Sans", sans-serif; }
.tracker-field textarea { resize: vertical; }
.tracker-field[hidden], .tracker-step-actions > button[hidden] { display: none; }
.tracker-status { display: grid; gap: 4px; min-width: 0; }
.tracker-status-hint { font-size: 13px; }
.tracker-nudge { margin: 0 0 14px; padding: 10px 12px; border: 1px solid var(--edge); border-radius: 12px; background: var(--bg); }
.tracker-nudge p { margin-bottom: 8px; font-weight: 600; }
.tracker-timeline { padding: 10px 12px; border: 1px solid var(--line); border-radius: 12px; background: var(--bg); }
.tracker-timeline h2 { font-size: 17px; }
.tracker-timeline ol { list-style: none; padding: 0 0 0 12px; margin: 8px 0 0; border-left: 1px solid var(--line); }
.tracker-timeline li { position: relative; display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 4px 12px; font-size: 13px; }
.tracker-timeline li + li { margin-top: 5px; }
.tracker-timeline li::before { content: ""; position: absolute; left: -16px; top: .55em; width: 7px; height: 7px; border-radius: 50%; background: var(--edge); }
.tracker-timeline li:first-child::before { background: var(--accent); }
.tracker-timeline time { color: var(--muted); font-family: "DM Mono", monospace; }
.tracker-step-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 8px; }
.tracker-step-actions > .btn { min-height: 24px; }
.tracker-date-edit { display: grid; flex-basis: 100%; min-width: 0; gap: 6px; margin: 2px 0 6px; }
.tracker-form-actions { margin-top: 3px; }
.tracker-feedback:empty { display: none; }
@media (width < 900px) {
  .tracker-lane-empty { display: none; }
}
@media (width >= 900px) {
  .tracker-board { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@container (width >= 700px) {
  .tracker-board { grid-template-columns: repeat(4, minmax(0, 1fr)); }
  .tracker-editor { grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr); }
  .tracker-timeline { grid-column: 2; grid-row: 1; }
  .tracker-fields { grid-column: 1; grid-row: 1; grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .tracker-fields > :is(.tracker-status, .tracker-actions, .tracker-feedback, :has(textarea)) { grid-column: 1 / -1; }
}
`;

export const LANDING_CSS = `
.landing-page { --landing-width: min(1200px, calc(100% - 48px)); }
.landing-page :is(.header-inner, .wrap) { width: var(--landing-width); }
.landing-page .header-inner { justify-content: space-between; gap: 8px 12px; min-width: 0; }
.landing-page .nav { min-width: 0; flex: 1 1 220px; justify-content: flex-end; font-size: 14px; gap: 4px 14px; }
.landing-page .nav > a { display: inline-flex; align-items: center; min-height: 44px; }
.landing-page .nav button { min-height: 44px; }
.landing-page .nav form { position: relative; }
.landing-page .theme-status:not(:empty) {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  width: min(280px, calc(100vw - 40px));
  padding: 12px;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 8px;
}
.landing-page {
  --home-header: 90px;
  --diagram-line: color-mix(in srgb, var(--edge) 44%, transparent);
  --diagram-ink: color-mix(in srgb, var(--control) 78%, var(--accent));
  --diagram-grid: color-mix(in srgb, var(--edge) 12%, transparent);
  --diagram-wash: color-mix(in srgb, var(--control) 12%, var(--surface));
}
.landing-page #content { padding-block: clamp(18px, 3vw, 36px) clamp(36px, 6vw, 88px); }
.landing-page :is(#content, .pair) { scroll-margin-top: calc(var(--home-header) + 10px); }
.home-hero { display: grid; gap: clamp(22px, 4vw, 68px); align-items: center; padding-bottom: clamp(30px, 5vw, 68px); }
.home-hero h1 {
  font-size: clamp(44px, 5.65vw, 72px);
  letter-spacing: -0.045em;
  line-height: 0.98;
  margin-block: 0 18px;
}
.home-hero h1 span { display: block; color: var(--accent); }
.home-hero .lede { max-width: 38ch; margin-block: 0 24px; font-size: 18px; }
.home-hero .actions, .peach .actions { gap: 12px; }
:is(.home-hero, .peach) .btn { min-height: 52px; padding-inline: 26px; font-size: 18px; }
.home-hero .stats {
  margin-top: 28px;
  padding-top: 18px;
  border-top: 1px solid var(--line);
  align-items: baseline;
  gap: 8px clamp(18px, 3vw, 38px);
}
.home-hero .stats div { font-size: 14px; }
.home-hero .stats strong { font: 400 clamp(24px, 3vw, 35px)/1.1 "DM Mono", ui-monospace, monospace; }
.home-hero .stats .meta { flex-basis: 100%; }

.listing-story {
  --listing-paper: color-mix(in srgb, var(--surface) 95%, var(--control));
  --listing-edge: color-mix(in srgb, var(--control) 58%, var(--edge));
  --listing-light: color-mix(in srgb, var(--control) 20%, transparent);
  position: relative;
  margin-bottom: clamp(36px, 6vw, 84px);
}
.listing-stage { position: relative; }
.listing-world {
  overflow: clip;
  --gather: 0;
  --merge: 0;
  --rank: 0;
  --copies: 0.83;
  position: relative;
  isolation: isolate;
  display: grid;
  place-items: center;
  height: clamp(286px, 47vw, 555px);
  perspective: 1050px;
  color: var(--text);
  background: radial-gradient(ellipse at 54% 53%, var(--listing-light), transparent 67%);
}
.listing-orbit {
  position: absolute;
  inset: 13% 8%;
  z-index: -1;
  border: 1px solid var(--diagram-line);
  border-radius: 50%;
  transform: rotateX(37deg) rotateZ(calc(-31deg + var(--gather) * 17deg + var(--rank) * 7deg)) scale(1.04);
}
.listing-orbit::before, .listing-orbit::after {
  position: absolute;
  content: "";
  border: 1px solid var(--diagram-grid);
  border-radius: 50%;
}
.listing-orbit::before { inset: -11%; border-top-color: var(--listing-edge); }
.listing-orbit::after { inset: 13%; border-bottom-color: var(--listing-edge); }
.listing-front, .listing-source, .listing-rank-stack, .listing-rank-stack::after {
  width: clamp(188px, 52%, 330px);
  border: 1px solid var(--listing-edge);
  border-radius: clamp(12px, 1.5vw, 19px);
  background: var(--listing-paper);
  box-shadow: 0 16px 40px #08060835;
}
.listing-front {
  z-index: 2;
  position: relative;
  overflow: hidden;
  transform: translate(
      calc(-2% - var(--gather) * 3% + var(--merge) * 5%),
      calc(-2% + var(--gather) * 30% - var(--merge) * 28% - var(--rank) * 8%)
    ) rotateX(calc(7deg - var(--merge) * 7deg))
    rotateZ(calc(-8deg + var(--gather) * 5deg + var(--merge) * 3deg))
    scale(calc(1.045 - var(--gather) * 0.15 + var(--merge) * 0.105 + var(--rank) * 0.04));
  background:
    linear-gradient(147deg, var(--diagram-wash), transparent 64%),
    var(--listing-paper);
}
.listing-front::after {
  position: absolute;
  content: "";
  height: 36%;
  width: 28%;
  right: 4%;
  top: 20%;
  clip-path: polygon(28% 0, 100% 0, 72% 100%, 0 100%);
  background: repeating-linear-gradient(133deg, transparent 0 7px, var(--diagram-line) 7px 8px);
  pointer-events: none;
}
.listing-masthead {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 4px;
  padding: clamp(8px, 1.2vw, 16px) clamp(10px, 1.8vw, 24px);
  border-bottom: 1px solid var(--diagram-line);
  color: var(--muted);
  font-size: clamp(9px, 0.9vw, 12px);
}
.listing-wordmark { color: var(--text); font: 600 clamp(13px, 1.5vw, 20px)/1 "Bricolage Grotesque", sans-serif; }
.listing-wordmark b { color: var(--accent); font-weight: 500; }
.listing-body { position: relative; z-index: 1; padding: clamp(10px, 1.85vw, 26px); }
.listing-status, .listing-source > span {
  color: var(--accent);
  font: 500 clamp(10px, 1.05vw, 14px)/1.2 "DM Mono", monospace;
}
.listing-status > span { display: none; }
.listing-world:not([data-phase-state]) [data-listing-label="opening"],
.listing-world[data-phase-state="opening"] [data-listing-label="opening"],
.listing-world[data-phase-state="collect"] [data-listing-label="collect"],
.listing-world[data-phase-state="merge"] [data-listing-label="merge"],
.listing-world[data-phase-state="match"] [data-listing-label="match"] { display: block; }
.listing-title {
  display: block;
  margin-block: 6px 10px;
  font: 500 clamp(26px, 3.7vw, 54px)/0.94 "Bricolage Grotesque", sans-serif;
  letter-spacing: -0.055em;
}
.listing-skills { display: flex; flex-wrap: wrap; gap: 4px; }
.listing-skills span {
  padding: 2px 6px;
  border: 1px solid var(--diagram-line);
  border-radius: 4px;
  color: var(--muted);
  font-size: clamp(9px, 1vw, 12px);
}
.listing-reason {
  margin-top: calc(var(--rank) * 11px);
  max-height: calc(var(--rank) * 72px);
  overflow: hidden;
  opacity: calc(var(--rank) * var(--rank));
  padding-inline-start: 8px;
  border-inline-start: 2px solid var(--accent);
  color: var(--text);
  font-size: clamp(11px, 1.14vw, 15px);
  line-height: 1.25;
}
.listing-reason strong { color: var(--accent); }
.listing-apply {
  display: block;
  margin-top: clamp(9px, 1.2vw, 16px);
  color: var(--accent);
  font-size: clamp(9px, 1vw, 13px);
}
.listing-source {
  --fan: 18%;
  --spread: calc(22% + var(--gather) * var(--fan) - var(--merge) * (22% + var(--fan)));
  --tilt: calc(13deg - var(--gather) * 6deg - var(--merge) * 7deg);
  position: absolute;
  z-index: 1;
  display: grid;
  align-content: start;
  gap: 6px;
  height: 44%;
  padding: clamp(10px, 1.5vw, 22px);
  opacity: var(--copies);
}
.listing-source strong { font: 500 clamp(13px, 1.6vw, 23px)/1.1 "Bricolage Grotesque", sans-serif; }
.listing-source i {
  display: block;
  width: 42%;
  height: 19px;
  background: repeating-linear-gradient(0deg, var(--diagram-line) 0 1px, transparent 1px 7px);
}
.listing-source-career {
  transform: translate(calc(-1 * var(--spread)), calc(-12% - var(--gather) * 39% + var(--merge) * 51%))
    rotateZ(calc(-1 * var(--tilt))) scale(0.88);
}
.listing-source-ats {
  transform: translate(var(--spread), calc(-2% - var(--gather) * 45% + var(--merge) * 47%))
    rotateZ(var(--tilt)) scale(0.88);
}
.listing-rank-stack {
  position: absolute;
  height: 44%;
  opacity: var(--rank);
  transform: translateY(calc(10% + var(--rank) * 23%)) scale(0.96);
}
.listing-rank-stack::after {
  position: absolute;
  content: "";
  inset: 12% 0 -10%;
  width: 100%;
  z-index: -1;
  transform: translateY(7%) scale(0.91);
  border-color: var(--diagram-line);
}
.listing-controls { display: none; }
.listing-steps { padding-top: clamp(24px, 5vw, 72px); }
.listing-steps h2 { font-size: clamp(36px, 4.65vw, 64px); margin: 0 0 20px; }
.listing-step { border-top: 1px solid var(--line); padding-block: clamp(18px, 3vh, 32px); }
.listing-step h3 { font-size: clamp(28px, 4vw, 54px); margin-bottom: 10px; }
.listing-step p { color: var(--muted); font-size: 18px; max-width: 34ch; margin: 0; }
.scene-art {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  border: 1px solid var(--line);
  background:
    radial-gradient(ellipse at 50% 60%, var(--diagram-wash), transparent 72%),
    linear-gradient(90deg, var(--diagram-grid) 1px, transparent 1px) center / 24px 24px,
    linear-gradient(var(--diagram-grid) 1px, transparent 1px) center / 24px 24px,
    var(--surface);
}

.pair { position: relative; }
.pair-stage {
  --scene-progress: 0.65;
  position: relative;
  display: grid;
  align-items: center;
  padding-block: clamp(32px, 6vh, 62px);
  border-top: 1px solid var(--line);
}
.pair-grid, .pair-visual, .pair-cards { display: grid; min-width: 0; }
.pair-grid { gap: clamp(22px, 4vw, 52px); }
.pair-visual { gap: 12px; }
.pair-cards { gap: 10px; }
.pair-copy h2 { font-size: clamp(36px, 4.65vw, 64px); line-height: 0.98; margin: 0 0 14px; }
.pair-copy > p, .pair-card > p { margin: 0; color: var(--muted); font-size: 18px; line-height: 1.4; }
.pair-copy > p { max-width: 35ch; }
.pair-card {
  min-width: 0;
  padding: clamp(14px, 1.8vw, 24px);
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 18px;
}
.pair-card h3 { margin: 0 0 7px; font-size: clamp(21px, 2.2vw, 28px); line-height: 1.05; }
.pair-card strong { color: var(--text); }
.pair-progress, .pair-steps { display: none; }

.scene-art {
  height: clamp(176px, 27vw, 320px);
  border-radius: 22px;
  pointer-events: none;
}
.scene-art-rings { display: grid; place-items: center; }
.domain-ring {
  --ring-width: clamp(118px, 18vw, 235px);
  position: absolute;
  display: grid;
  place-items: center;
  width: var(--ring-width);
  aspect-ratio: 1;
  border: 1px solid var(--diagram-ink);
  border-radius: 50%;
  background: color-mix(in srgb, var(--control) 7%, transparent);
}
.domain-ring-software { transform: translateX(calc(-39% + var(--scene-progress) * 10%)); }
.domain-ring-hardware { transform: translateX(calc(39% - var(--scene-progress) * 10%)); }
.domain-ring i {
  position: absolute;
  inset: 7%;
  border: 1px dashed var(--diagram-line);
  border-top-color: var(--diagram-ink);
  border-radius: 50%;
  transform: rotate(calc(var(--scene-progress) * 130deg));
}
.domain-ring span { text-align: center; font-size: clamp(14px, 1.65vw, 22px); line-height: 1.12; }
.domain-ring-software span { transform: translateX(-17%); }
.domain-ring-hardware span { transform: translateX(17%); }
.ring-overlap {
  position: absolute;
  padding: 3px 7px;
  border-radius: 20px;
  background: var(--control);
  color: var(--peach-text);
  font: 500 clamp(10px, 1.1vw, 14px)/1.2 "DM Mono", monospace;
  transform: scale(calc(0.8 + var(--scene-progress) * 0.2));
}

.scene-art-panels { display: grid; align-content: center; justify-items: center; gap: clamp(8px, 1.2vw, 16px); padding: 12px; }
.range-board {
  width: min(90%, 460px);
  padding: clamp(7px, 1.5vw, 22px);
  border: 1px solid var(--diagram-line);
  border-radius: 12px;
  background: var(--surface);
  transform: translateX(calc(10px - var(--scene-progress) * 18px));
}
.range-scale, .range-row { display: grid; grid-template-columns: clamp(60px, 8vw, 104px) 1fr; align-items: center; }
.range-scale { display: flex; justify-content: space-between; margin-left: clamp(60px, 8vw, 104px); color: var(--muted); }
.range-scale, .range-track i, .range-unknown { font: 400 clamp(10px, 1.1vw, 14px)/1 "DM Mono", monospace; }
.range-row { margin-top: 7px; font-size: clamp(11px, 1.1vw, 14px); }
.range-track {
  display: grid;
  align-items: center;
  height: clamp(19px, 2.5vw, 31px);
  background: repeating-linear-gradient(90deg, var(--diagram-grid) 0 1px, transparent 1px 25%);
  border-right: 1px solid var(--diagram-grid);
}
.range-track i {
  display: grid;
  place-items: center;
  width: 37.5%;
  margin-left: 50%;
  height: 84%;
  border: 1px solid var(--accent);
  border-radius: 4px;
  color: var(--accent);
  font-style: normal;
}
.range-row:last-child i {
  width: 12.5%;
  min-width: 26px;
  margin-left: 62.5%;
  transform: translateX(calc((1 - var(--scene-progress)) * 16px));
  border-color: transparent;
  background: var(--control);
  color: var(--peach-text);
}
.range-unknown { padding: 5px 8px; border: 1px dashed var(--edge); border-radius: 5px; background: var(--surface); color: var(--muted); }

.peach {
  margin-top: clamp(12px, 3vw, 28px);
  padding: clamp(28px, 5vw, 64px);
  background: var(--peach);
  color: var(--peach-text);
  border-radius: 28px;
}
.peach h2 { margin: 0 0 12px; color: var(--peach-text); font-size: clamp(36px, 5vw, 64px); line-height: 1.02; }
.peach p { margin: 0 0 22px; max-width: 46ch; color: var(--peach-muted); font-size: 18px; line-height: 1.45; }
.peach .btn.primary { background: var(--peach-text); color: var(--peach); border-color: transparent; }
.peach .btn:not(.primary) { color: var(--peach-text); border-color: var(--peach-text); background: transparent; }
.landing-page footer { border-top: 1px solid var(--line); padding-block: 18px 28px; }
.landing-page footer .muted a { display: inline-flex; align-items: center; min-height: 32px; }

@supports (corner-shape: squircle) {
  .scene-art, .pair-card, .peach { corner-shape: squircle; border-radius: 32px; }
}
@media (width >= 720px) {
  .pair-cards { grid-template-columns: repeat(var(--phase-count), minmax(0, 1fr)); }
}
@media (width >= 960px) {
  .pair-grid { grid-template-columns: minmax(0, 0.72fr) minmax(0, 1.28fr); align-items: center; }
}
@media (width >= 1051px) and (height >= 760px) {
  .listing-story { display: grid; grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.05fr); column-gap: clamp(12px, 3vw, 46px); }
  .listing-track { grid-column: 2; grid-row: 1; align-self: start; }
  .listing-steps { grid-column: 1 / -1; }
  .home-hero { min-height: calc(100svh - var(--home-header) - 40px); }
  .listing-story[data-listing-motion="desktop"] .listing-track { grid-row: 1 / span 2; align-self: stretch; }
  .listing-story[data-listing-motion="desktop"] .listing-steps { grid-column: 1; }
  .listing-stage {
    min-height: calc(100svh - var(--home-header));
    display: grid;
    align-content: center;
  }
  .listing-story[data-listing-motion="desktop"] .listing-stage { position: sticky; top: var(--home-header); }
  .listing-story[data-listing-motion="desktop"] .listing-step { min-height: 54svh; }
  .listing-story[data-listing-motion="desktop"] .listing-step:last-child { min-height: 83svh; }
  .listing-controls:not([hidden]) {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 8px;
    position: relative;
    padding: 7px;
  }
  .listing-controls button {
    min-height: 44px;
    border-radius: 8px;
    padding-inline: 13px;
    border: 1px solid var(--edge);
    color: var(--text);
    background: var(--surface);
    font-size: 14px;
    cursor: pointer;
  }
  .listing-controls button[aria-pressed="true"] {
    color: var(--peach-text);
    border-color: transparent;
    background: var(--control);
  }
}
@media (width >= 1051px) and (height >= 760px) and (prefers-reduced-motion: no-preference) {
  .pair[data-motion="pinned"]::after { content: ""; display: block; block-size: clamp(480px, 70svh, 720px); }
  .pair[data-motion="pinned"] .pair-stage {
    position: sticky;
    top: var(--home-header);
    min-block-size: calc(100svh - var(--home-header));
  }
  .pair-steps:not([hidden]) { display: grid; gap: 4px; margin-top: 20px; }
  .pair-steps button {
    display: flex;
    align-items: center;
    gap: 10px;
    width: fit-content;
    min-height: 44px;
    padding: 6px 12px;
    border: 1px solid transparent;
    border-radius: 8px;
    background: transparent;
    color: var(--muted);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .pair-steps button::before {
    content: "";
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--edge);
  }
  .pair-steps button[aria-pressed="true"], .pair-steps button:hover {
    color: var(--text);
    border-color: var(--line);
    background: var(--surface);
  }
  .pair-steps button[aria-pressed="true"]::before { background: var(--accent); }
  .pair[data-motion="pinned"] .pair-card {
    opacity: var(--card-reveal, 1);
    transform: translateY(calc((1 - var(--card-reveal, 1)) * 22px));
  }
  .pair[data-motion="pinned"] .pair-progress {
    display: block;
    position: absolute;
    bottom: 16px;
    left: 0;
    width: 100%;
    height: 1px;
    background: var(--line);
  }
  .pair-progress i {
    display: block;
    height: 1px;
    background: var(--accent);
    transform-origin: left;
    transform: scaleX(var(--scene-progress));
  }
}
@media (prefers-reduced-motion: no-preference) {
  .pair[data-motion="flow"] .pair-card { transform: translateY(calc((1 - var(--card-reveal, 1)) * 10px)); }
}
@media (prefers-reduced-motion: no-preference) and (height >= 650px) and (width < 1051px),
       (prefers-reduced-motion: no-preference) and (650px <= height < 760px) {
  .listing-story[data-listing-motion="touch"] .listing-track {
    position: sticky;
    z-index: 2;
    top: var(--home-header);
    background: linear-gradient(var(--bg) 82%, transparent);
  }
  .listing-story[data-listing-motion="touch"] .listing-world { height: clamp(270px, 40svh, 345px); }
  .listing-story[data-listing-motion="touch"] #how { scroll-margin-top: calc(var(--home-header) + clamp(270px, 40svh, 345px)); }
  .listing-story[data-listing-motion="touch"] .listing-step { min-height: clamp(215px, 34svh, 310px); }
}
@media (prefers-reduced-motion: reduce) {
  .listing-world {
    --gather: 0 !important;
    --merge: 0 !important;
    --rank: 0 !important;
    --copies: 0.83 !important;
  }
  .listing-controls { display: none !important; }
  .scene-art { --scene-progress: 0.65; }
}
@media (width < 960px) {
  .landing-page { --home-header: 138px; }
}
@media (width < 720px) {
  .landing-page { --landing-width: calc(100% - 32px); }
  .landing-page .header-inner { gap: 1px 10px; padding-block: 6px; }
  .landing-page .nav { justify-content: flex-start; gap: 0 10px; font-size: 13px; }
  .landing-page .nav button { font-size: 12px; }
  .home-hero { padding-bottom: 0; }
  .home-hero h1 { margin-bottom: 12px; }
  .home-hero .lede { margin-bottom: 16px; }
  .home-hero .stats { margin-top: 18px; padding-top: 12px; }
  .home-hero .stats div:not(.meta) { flex: 1 1 0; min-width: 0; }
  .domain-ring-software span { transform: translateX(-24%); }
  .domain-ring-hardware span { transform: translateX(24%); }
  .listing-source { --fan: 32%; width: 49%; height: 43%; }
  .listing-source-career { padding-left: 14px; padding-right: 16%; }
  .listing-source-ats { padding-left: 16%; padding-right: 14px; text-align: right; }
  .listing-source-ats i { justify-self: end; }
  .listing-steps h2 { margin-bottom: 24px; }
}
`;
