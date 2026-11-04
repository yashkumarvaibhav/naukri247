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
.btn.block { display: flex; width: 100%; }
.btn.sm { min-height: 38px; padding: 0 14px; font-size: 14px; }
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
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.chip.on { border-color: var(--control); color: var(--text); background: var(--surface-2); }
.chip.ok { border-color: #7fcf9a55; color: #7fcf9a; }
.chip.warn { border-color: #ffd16655; color: #ffd166; }
.chip.err { border-color: #ff7a6b55; color: #ff7a6b; }
.note { border-radius: 10px; padding: 12px 14px; font-size: 14px; border: 1px solid var(--line); background: var(--surface-2); margin-bottom: 14px; }
.note.warn { border-color: #ffd16644; background: #ffd16612; color: #ffe39a; }
.note.err { border-color: #ff7a6b44; background: #ff7a6b12; color: #ff9f94; }
.note.info { border-color: #9cc3ff44; background: #9cc3ff12; color: #bed9ff; }
.drop { border: 2px dashed #ff9b5770; border-radius: 14px; padding: 24px 16px; text-align: center; background: #ff9b5708; }
.drop.dragover { border-color: var(--accent); background: #ff9b5718; }
.sec { display: flex; justify-content: space-between; align-items: center; padding: 12px 14px; border: 1px solid var(--line); border-radius: 10px; background: var(--surface); }
.sec + .sec { margin-top: 8px; }
.sec b { font-weight: 600; font-size: 14px; }
.otp { display: flex; gap: 8px; justify-content: center; margin: 12px 0; }
.otp input { width: 44px; height: 50px; border-radius: 8px; border: 1px solid var(--line); background: var(--surface-2); text-align: center; font-family: "DM Mono", ui-monospace, monospace; font-size: 22px; font-weight: 600; color: var(--text); }
.otp input:focus { border-color: var(--control); outline: none; }
.auth-wrapper {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: calc(85vh - 120px);
  padding: 24px 0 48px;
}
.auth-box {
  width: 100%;
  max-width: 500px;
  margin: 0 auto;
  padding: 36px 32px 32px;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 20px;
  box-shadow: 0 16px 40px rgba(0, 0, 0, 0.4);
}
@media (max-width: 520px) {
  .auth-wrapper { min-height: auto; padding: 12px 0 24px; }
  .auth-box { padding: 24px 18px 20px; border-radius: 16px; }
}
.auth-box .page-title {
  font-size: clamp(24px, 3.5vw, 30px);
  margin: 0 0 8px;
  line-height: 1.25;
}
.auth-box .lede {
  font-size: 14.5px;
  color: var(--muted);
  margin: 0 0 22px;
  line-height: 1.45;
}
.auth-divider {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 18px 0 16px;
  color: var(--muted);
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0.1em;
}
.auth-divider::before, .auth-divider::after { content: ""; flex: 1; height: 1px; background: var(--line); }
.btn-google {
  background: #f5eee7;
  color: #15110f;
  border-color: #f5eee7;
  font-weight: 600;
  min-height: 46px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  text-decoration: none;
}
.btn-google.disabled,
.btn-google:disabled {
  background: var(--surface-2);
  color: var(--muted);
  border: 1px dashed var(--line);
  opacity: 0.65;
  cursor: not-allowed;
  pointer-events: none;
}
.btn-google.disabled .google-icon {
  opacity: 0.45;
  filter: grayscale(80%);
}
.chip-soon {
  font-size: 10.5px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding: 2px 7px;
  border-radius: 10px;
  background: var(--line);
  color: var(--muted);
  margin-left: 6px;
}
.auth-hint {
  font-family: inherit;
  font-size: 13.5px;
  color: var(--muted);
  text-align: center;
  margin: 14px 0 0;
  line-height: 1.5;
}
.auth-hint a {
  color: var(--accent);
  text-decoration: none;
  font-weight: 500;
  white-space: nowrap;
}
.auth-hint a:hover {
  text-decoration: underline;
}
.auth-privacy {
  font-family: inherit;
  font-size: 12px;
  color: #8a7568;
  line-height: 1.5;
  text-align: center;
  margin: 18px 0 0;
}
.locked-card {
  padding: 36px 24px;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 16px;
}
.locked-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 58px;
  height: 58px;
  border-radius: 50%;
  background: #ff9b5718;
  color: var(--accent);
  border: 1px solid #ff9b5733;
  margin: 0 auto 16px;
}
.locked-icon svg {
  width: 28px;
  height: 28px;
  stroke: var(--accent);
}
.pwd-wrap {
  position: relative;
  display: flex;
  align-items: center;
  width: 100%;
}
.pwd-wrap input {
  padding-right: 48px;
}
.pwd-toggle {
  position: absolute;
  right: 6px;
  top: 50%;
  transform: translateY(-50%);
  background: transparent;
  border: none;
  padding: 8px;
  color: var(--muted);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  transition: color 0.15s ease, background 0.15s ease;
}
.pwd-toggle:hover {
  color: var(--text);
  background: var(--line);
}
.pwd-toggle:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 1px;
}
.locked-card h3 {
  font-size: 20px;
  margin: 0 0 8px;
}
.locked-card p {
  max-width: 38ch;
}
.qr { width: 128px; height: 128px; border-radius: 10px; background: #f5eee7; padding: 8px; display: grid; grid-template-columns: repeat(11, 1fr); gap: 1px; }
.qr i { background: #15110f; border-radius: 1px; }
.qr i.w { background: transparent; }
.codes { display: grid; grid-template-columns: repeat(2, 1fr); gap: 8px; font-size: 13px; font-family: "DM Mono", ui-monospace, monospace; }
.codes span { background: var(--surface-2); border: 1px solid var(--line); border-radius: 6px; padding: 6px 10px; text-align: center; }
.sumline { display: flex; justify-content: space-between; gap: 10px; padding: 10px 0; border-bottom: 1px solid var(--line); font-size: 14px; }
.sumline a { color: var(--accent); text-decoration: none; font-size: 13px; font-weight: 600; }
.profile-tabs { display: flex; flex-wrap: wrap; gap: 8px; margin-bottom: 24px; border-bottom: 1px solid var(--line); padding-bottom: 12px; }
.profile-tab { background: transparent; border: 0; color: var(--muted); padding: 6px 12px; border-radius: 20px; font: inherit; cursor: pointer; }
.profile-tab.active { background: var(--surface-2); color: var(--text); font-weight: 600; }
.field { margin-bottom: 16px; width: 100%; }
.field-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
}
@media (max-width: 600px) {
  .field-row {
    grid-template-columns: 1fr;
    gap: 0;
  }
}
.field-hint {
  font-size: 11.5px;
  color: var(--muted);
  margin-top: 5px;
  line-height: 1.35;
}
.field label { display: block; font-size: 13px; color: var(--muted); margin-bottom: 6px; }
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
input[type="search"],
input[type="text"],
input[type="number"],
input[type="email"],
input[type="password"],
textarea,
select {
  display: block;
  width: 100%;
  min-height: 46px;
  border-radius: 10px;
  border: 1px solid var(--line);
  background: var(--surface-2);
  color: var(--text);
  font: inherit;
  font-size: 15px;
  padding: 10px 14px;
  box-sizing: border-box;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
input[type="search"]:focus,
input[type="text"]:focus,
input[type="number"]:focus,
input[type="email"]:focus,
input[type="password"]:focus,
textarea:focus,
select:focus {
  border-color: var(--control);
  outline: none;
  box-shadow: 0 0 0 3px #ff9b5722;
}
input::placeholder,
textarea::placeholder {
  color: #8a7568;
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
`.trim();
