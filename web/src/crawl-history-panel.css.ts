/**
 * Styles for the standalone crawl history panel.
 * Mobile is the base layout. Wider viewports add columns.
 * Tokens follow the naukri247 dark and light palettes.
 */
export const CRAWL_HISTORY_PANEL_CSS = `
.crawl-history-panel {
  --ch-bg: #101012;
  --ch-surface: #18181b;
  --ch-text: #f4f4f5;
  --ch-muted: #b4b4bc;
  --ch-line: #303035;
  --ch-ok: #3dd68c;
  --ch-warn: #f5c451;
  --ch-err: #ff8b9a;
  box-sizing: border-box;
  width: 100%;
  max-width: 100%;
  margin: 0;
  padding: 16px;
  color: var(--ch-text);
  background: var(--ch-surface);
  border: 1px solid var(--ch-line);
  border-radius: 16px;
  corner-shape: squircle;
  color-scheme: dark;
  font-family: "DM Sans", "Segoe UI", sans-serif;
  font-size: 16px;
  line-height: 1.45;
}
.crawl-history-panel[data-theme="light"] {
  --ch-bg: #f4f4f5;
  --ch-surface: #ffffff;
  --ch-text: #18181b;
  --ch-muted: #5c5c66;
  --ch-line: #d4d4d8;
  --ch-ok: #064e3b;
  --ch-warn: #78350f;
  --ch-err: #881337;
  color-scheme: light;
}
.crawl-history-panel *,
.crawl-history-panel *::before,
.crawl-history-panel *::after { box-sizing: border-box; }
.crawl-history-panel h2,
.crawl-history-panel h3,
.crawl-history-panel h4,
.crawl-history-panel p,
.crawl-history-panel ul,
.crawl-history-panel ol { margin: 0; }
.crawl-history-panel h2 {
  font-family: "Bricolage Grotesque", "DM Sans", sans-serif;
  font-size: 32px;
  font-weight: 500;
  letter-spacing: -0.04em;
  line-height: 1.15;
}
.crawl-history-panel h3,
.crawl-history-panel h4 {
  font-size: 18px;
  font-weight: 600;
  line-height: 1.3;
}
.crawl-history-panel .ch-window,
.crawl-history-panel .ch-missing,
.crawl-history-panel .ch-source,
.crawl-history-panel .ch-note { margin-top: 12px; }
.crawl-history-panel .ch-window p,
.crawl-history-panel .ch-missing,
.crawl-history-panel .ch-source,
.crawl-history-panel .ch-note { color: var(--ch-muted); }
.crawl-history-panel .ch-missing { max-width: 40rem; font-size: 18px; color: var(--ch-text); }
.crawl-history-panel .ch-window p + p,
.crawl-history-panel .ch-field .ch-outcome + .ch-outcome { margin-top: 8px; }
.crawl-history-panel .ch-metrics,
.crawl-history-panel .ch-run-fields {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 12px;
  margin-top: 16px;
  min-width: 0;
}
.crawl-history-panel .ch-metric,
.crawl-history-panel .ch-field,
.crawl-history-panel .ch-failures,
.crawl-history-panel .ch-run,
.crawl-history-panel .ch-aside {
  min-width: 0;
  padding: 12px;
  background: var(--ch-bg);
  border: 1px solid var(--ch-line);
  border-radius: 12px;
}
.crawl-history-panel .ch-failures,
.crawl-history-panel .ch-runs,
.crawl-history-panel .ch-aside { margin-top: 16px; }
.crawl-history-panel .ch-runs,
.crawl-history-panel .ch-outcomes,
.crawl-history-panel .ch-reasons,
.crawl-history-panel .ch-files { list-style: none; padding: 0; }
.crawl-history-panel .ch-run + .ch-run,
.crawl-history-panel .ch-files li + li { margin-top: 12px; }
.crawl-history-panel .ch-value {
  margin-top: 8px;
  font-family: "DM Mono", ui-monospace, monospace;
  font-size: 28px;
  line-height: 1.2;
  letter-spacing: -0.03em;
}
.crawl-history-panel .ch-exact {
  font-family: "DM Mono", ui-monospace, monospace;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.crawl-history-panel .ch-state { margin-top: 8px; }
.crawl-history-panel .ch-metric[data-state="unavailable"] .ch-state,
.crawl-history-panel .ch-metric[data-state="malformed"] .ch-state { font-size: 20px; }
.crawl-history-panel [data-state="complete"] .ch-state,
.crawl-history-panel [data-state="recorded"] .ch-state { color: var(--ch-ok); }
.crawl-history-panel [data-state="partial"] .ch-state { color: var(--ch-warn); }
.crawl-history-panel [data-state="unavailable"] .ch-state { color: var(--ch-muted); }
.crawl-history-panel [data-state="malformed"] .ch-state { color: var(--ch-err); }
.crawl-history-panel .ch-outcome,
.crawl-history-panel .ch-reasons li,
.crawl-history-panel .ch-files li {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: baseline;
  justify-content: space-between;
  min-width: 0;
  padding-top: 8px;
  border-top: 1px solid var(--ch-line);
}
.crawl-history-panel .ch-label { flex: 1 1 8rem; min-width: 0; overflow-wrap: anywhere; }
.crawl-history-panel .ch-stamp,
.crawl-history-panel .ch-file { margin-top: 6px; overflow-wrap: anywhere; }
.crawl-history-panel .ch-file,
.crawl-history-panel .ch-source { font-family: "DM Mono", ui-monospace, monospace; font-size: 16px; line-height: 1.4; }
.crawl-history-panel .ch-file { color: var(--ch-muted); }
.crawl-history-panel .ch-field h4,
.crawl-history-panel .ch-failures h3,
.crawl-history-panel .ch-aside h3 { margin-bottom: 4px; }
@media (min-width: 960px) {
  .crawl-history-panel { padding: 24px; }
  .crawl-history-panel h2 { font-size: 40px; }
  .crawl-history-panel .ch-metrics { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .crawl-history-panel .ch-run-fields { grid-template-columns: repeat(4, minmax(0, 1fr)); }
}
`.trim();
