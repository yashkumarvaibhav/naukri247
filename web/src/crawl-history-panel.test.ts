import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import {
  CRAWL_HISTORY_PANEL_CONTRACT,
  renderCrawlHistoryDocument,
  renderCrawlHistoryPanel,
} from "./crawl-history-panel.ts";

const root = fileURLToPath(new URL("../..", import.meta.url));
const exampleSummary = readFileSync(new URL("../fixtures/crawl-history/example-summary.json", import.meta.url), "utf8");
const examplePreview = readFileSync(new URL("../fixtures/crawl-history/example-preview.html", import.meta.url), "utf8");

function summarise(reports: string, limit = "24"): { stdout: string; summary: unknown } {
  const stdout = execFileSync("python3", ["ops/crawl_operations.py", "--reports", reports, "--limit", limit], {
    cwd: root,
    encoding: "utf8",
  });
  return { stdout, summary: JSON.parse(stdout) };
}

function writeReport(directory: string, name: string, body: unknown): void {
  writeFileSync(join(directory, name), JSON.stringify(body));
}

function tags(html: string): string[] {
  return html.match(/<[^/!][^>]*>/g) ?? [];
}

function oneTag(html: string, marker: string): string {
  const found = tags(html).filter((tag) => tag.includes(marker));
  assert.equal(found.length, 1, marker);
  return found[0] ?? "";
}

function runHtml(html: string, file: string): string {
  const marker = `data-file="${file}"`;
  const start = html.indexOf(marker);
  assert.notEqual(start, -1, file);
  const next = html.indexOf("data-file=", start + marker.length);
  return html.slice(start, next === -1 ? html.length : next);
}

test("example summary matches the audited crawl operations tool and the preview", () => {
  const { stdout, summary } = summarise("ops/tests/fixtures/crawl-operations/example");
  assert.equal(stdout, exampleSummary);
  assert.equal(renderCrawlHistoryDocument(summary), examplePreview);
  const html = renderCrawlHistoryPanel(summary).html;
  assert.equal(oneTag(html, 'data-metric="jobs.added"').includes('data-state="complete"'), true);
  assert.equal(oneTag(html, 'data-metric="jobs.added"').includes('data-value="4"'), true);
  assert.equal(oneTag(html, 'data-metric="jobs.updated"').includes('data-value="2"'), true);
  assert.equal(oneTag(html, 'data-metric="jobs.expired"').includes('data-value="1"'), true);
  assert.equal(oneTag(html, 'data-metric="boards.ok"').includes('data-value="6"'), true);
  assert.equal(oneTag(html, 'data-metric="boards.failed"').includes('data-value="2"'), true);
  assert.equal(oneTag(html, 'data-metric="boards.challenged"').includes('data-state="partial"'), true);
  assert.equal(oneTag(html, 'data-metric="boards.challenged"').includes('data-value="0"'), true);
  assert.match(html, /Partial\. 1 run recorded\. 2 runs did not record this field\./);
  assert.equal(oneTag(html, 'data-metric="duration"').includes('data-value="1500"'), true);
  assert.match(html, /1,500 ms/);
  assert.equal(tags(html).filter((tag) => tag.includes('data-reason="http_429"') && tag.includes('data-value="1"')).length, 2);

  const newest = runHtml(html, "report-20261203-1330.json");
  assert.match(newest, /3 Dec 2026, 13:30 IST/);
  assert.match(newest, /2026-12-03T13:30:00\+05:30/);
  assert.match(newest, /2026-12-03T08:00:00Z/);
  assert.match(oneTag(newest, 'data-field="duration"'), /data-value="0"/);
  assert.match(oneTag(newest, 'data-field="duration"'), /data-value-ns="0"/);
  assert.match(oneTag(newest, 'data-field="duration"'), /data-state="recorded"/);
  assert.match(oneTag(newest, 'data-field="jobs.added"'), /data-value="0"/);
  assert.match(oneTag(newest, 'data-field="jobs.added"'), /data-state="recorded"/);
  assert.match(oneTag(newest, 'data-field="failure_categories"'), /data-state="unavailable"/);
  assert.equal(oneTag(newest, 'data-field="failure_categories"').includes("data-value"), false);
  assert.match(newest, /Not recorded/);
  assert.doesNotMatch(newest, /http_429/);

  const middle = runHtml(html, "report-20261202-0530.json");
  assert.match(oneTag(middle, 'data-field="duration"'), /data-value="1500"/);
  assert.match(oneTag(middle, 'data-field="duration"'), /data-value-ns="1500000000"/);
  assert.match(middle, /1,500,000,000 ns/);
  assert.match(oneTag(middle, 'data-reason="http_429"'), /data-value="1"/);

  const oldest = runHtml(html, "report-20261201-2130.json");
  assert.match(oneTag(oldest, 'data-field="duration"'), /data-state="unavailable"/);
  assert.equal(oneTag(oldest, 'data-field="duration"').includes("data-value"), false);
  assert.match(oneTag(oldest, 'data-field="jobs.updated"'), /data-value="2"/);
  assert.match(oneTag(oldest, 'data-field="boards.challenged"'), /data-state="unavailable"/);
  assert.equal(oneTag(oldest, 'data-field="boards.challenged"').includes("data-value"), false);
});

test("the panel shows tool totals instead of adding the runs again", () => {
  const summary = JSON.parse(exampleSummary) as { totals: { jobs: { added: { sum: number } } } };
  summary.totals.jobs.added.sum = 9;
  const html = renderCrawlHistoryPanel(summary).html;
  assert.match(oneTag(html, 'data-metric="jobs.added"'), /data-value="9"/);
  assert.match(oneTag(runHtml(html, "report-20261202-0530.json"), 'data-field="jobs.added"'), /data-value="4"/);
});

test("a missing summary is not a zero-result run", () => {
  for (const input of [null, undefined, {}, { schema_version: 2 }, "report-missing.json"]) {
    const panel = renderCrawlHistoryPanel(input);
    assert.equal(panel.panelState, "missing");
    assert.equal(panel.html.includes("data-value"), false);
    assert.equal(panel.html.includes("Jobs added"), false);
    assert.match(panel.html, /Totals are not shown|not a run with zero jobs/);
  }
  const directory = mkdtempSync(join(tmpdir(), "naukri247-crawl-history-"));
  const panel = renderCrawlHistoryPanel(summarise(directory).summary);
  assert.equal(panel.panelState, "missing");
  assert.equal(panel.reason, "no_reports");
  assert.equal(panel.html.includes("data-value"), false);
  assert.match(panel.html, /No crawl report was found\. This is not a run with zero jobs\./);
  assert.match(panel.html, /No report file matched\./);
});

test("older saved reports keep absent jobs and show recorded failure reasons", () => {
  const { summary } = summarise("crawler/internal/crawl/testdata/last-checked/reports", "10");
  const html = renderCrawlHistoryPanel(summary).html;
  assert.equal(oneTag(html, 'data-metric="jobs.added"').includes("data-value"), false);
  assert.match(oneTag(html, 'data-metric="jobs.added"'), /data-state="unavailable"/);
  assert.match(html, /Not recorded/);
  assert.equal(tags(html).filter((tag) => tag.includes('data-reason="challenged"') && tag.includes('data-value="1"')).length, 2);
  assert.equal(tags(html).filter((tag) => tag.includes('data-reason="robots_429"') && tag.includes('data-value="1"')).length, 2);
  const incomplete = runHtml(html, "report-20261203-1330.json");
  assert.equal(oneTag(incomplete, 'data-field="jobs.added"').includes("data-value"), false);
  assert.match(oneTag(incomplete, 'data-field="jobs.added"'), /data-state="unavailable"/);
  assert.match(oneTag(incomplete, 'data-field="boards.ok"'), /data-value="1"/);
});

test("partial, malformed, duplicate, and omitted tool output keep their states", () => {
  const partialDir = mkdtempSync(join(tmpdir(), "naukri247-crawl-history-"));
  writeReport(partialDir, "report-20261205-2130.json", {
    BoardsOK: 0,
    BoardsNotModified: 0,
    BoardsFailed: 2,
    BoardsTruncated: "1",
    New: 0,
    Updated: 3,
    Expired: null,
    Duration: 0,
    Failures: [
      { Platform: "lever", Board: "acme", Reason: "http_429" },
      { Reason: "timeout" },
      { Reason: "" },
      "nope",
    ],
  });
  const partial = renderCrawlHistoryPanel(summarise(partialDir).summary).html;
  const partialRun = runHtml(partial, "report-20261205-2130.json");
  assert.match(oneTag(partialRun, 'data-field="jobs.added"'), /data-state="recorded"/);
  assert.match(oneTag(partialRun, 'data-field="jobs.added"'), /data-value="0"/);
  assert.match(oneTag(partialRun, 'data-field="jobs.expired"'), /data-state="unavailable"/);
  assert.equal(oneTag(partialRun, 'data-field="jobs.expired"').includes("data-value"), false);
  assert.match(oneTag(partialRun, 'data-field="boards.truncated"'), /data-state="malformed"/);
  assert.equal(oneTag(partialRun, 'data-field="boards.truncated"').includes("data-value"), false);
  assert.match(oneTag(partial, 'data-metric="jobs.expired"'), /data-state="unavailable"/);
  assert.equal(oneTag(partial, 'data-metric="jobs.expired"').includes("data-value"), false);
  assert.match(oneTag(partial, 'data-metric="boards.truncated"'), /data-state="malformed"/);
  assert.match(partialRun, /http_429/);
  assert.match(partialRun, /timeout/);
  assert.match(partialRun, /do not match the failed board count/);
  assert.match(partialRun, /2 rows could not be read/);

  const brokenDir = mkdtempSync(join(tmpdir(), "naukri247-crawl-history-"));
  writeFileSync(join(brokenDir, "report-20261207-0530.json"), "{");
  writeFileSync(join(brokenDir, "report-20261207-1330.json"), "[]");
  writeReport(brokenDir, "report-20261207-2130.json", {
    BoardsOK: 1, BoardsNotModified: 0, BoardsFailed: 0, New: 2, Updated: 0, Expired: 0, Duration: 1_000_000, Failures: [],
  });
  const broken = renderCrawlHistoryPanel(summarise(brokenDir).summary).html;
  assert.match(oneTag(broken, 'data-metric="jobs.added"'), /data-value="2"/);
  assert.equal(tags(broken).filter((tag) => tag.includes("data-file=")).length, 1);
  assert.match(broken, /data-unreadable-file="report-20261207-0530.json"/);
  assert.match(broken, /The file is not valid JSON/);
  assert.match(broken, /The file is not a report object/);
  assert.match(broken, /outside the run list and outside the totals/);

  const emptyReasons = mkdtempSync(join(tmpdir(), "naukri247-crawl-history-"));
  writeReport(emptyReasons, "report-20261206-0530.json", {
    BoardsOK: 1, BoardsNotModified: 0, BoardsFailed: 0, Failures: null, New: 0, Updated: 0, Expired: 0,
  });
  const emptyHtml = renderCrawlHistoryPanel(summarise(emptyReasons).summary).html;
  const failureTags = tags(emptyHtml).filter((tag) => tag.includes('data-field="failure_categories"'));
  assert.equal(failureTags.length, 2);
  assert.equal(failureTags.every((tag) => tag.includes('data-value="0"')), true);
  assert.match(emptyHtml, /Recorded\. 0 reasons\./);
  assert.match(emptyHtml, /Complete\. 0 reasons\./);

  const copies = mkdtempSync(join(tmpdir(), "naukri247-crawl-history-"));
  const body = { BoardsOK: 1, BoardsNotModified: 0, BoardsFailed: 0, New: 5, Updated: 0, Expired: 0, Duration: 2_000_000, Failures: [] };
  writeReport(copies, "report-20261204-0530.json", body);
  writeReport(copies, "report-20261204-0530 (1).json", { ...body, BoardsOK: 9, New: 100 });
  const copied = renderCrawlHistoryPanel(summarise(copies).summary).html;
  assert.match(oneTag(copied, 'data-metric="jobs.added"'), /data-value="5"/);
  assert.match(copied, /data-duplicate-file="report-20261204-0530 \(1\)\.json"/);
  assert.match(copied, /These copies are not included again/);

  const limited = mkdtempSync(join(tmpdir(), "naukri247-crawl-history-"));
  for (const [stamp, added] of [["20261201-0530", 1], ["20261202-0530", 10], ["20261203-0530", 100]] as const) {
    writeReport(limited, `report-${stamp}.json`, {
      BoardsOK: 1, BoardsNotModified: 0, BoardsFailed: 0, New: added, Updated: 0, Expired: 0, Failures: [],
    });
  }
  const windowed = renderCrawlHistoryPanel(summarise(limited, "2").summary).html;
  assert.match(oneTag(windowed, 'data-metric="jobs.added"'), /data-value="110"/);
  assert.match(windowed, /1 older report time is outside this window and not included in the totals/);
  assert.equal(windowed.includes("report-20261201-0530.json"), false);
});

test("unreadable files are not presented as a successful empty run", () => {
  const directory = mkdtempSync(join(tmpdir(), "naukri247-crawl-history-"));
  writeFileSync(join(directory, "report-20261207-0530.json"), "{");
  const panel = renderCrawlHistoryPanel(summarise(directory).summary);
  assert.equal(panel.panelState, "unreadable");
  assert.equal(panel.html.includes("data-value"), false);
  assert.equal(panel.html.includes("Jobs added"), false);
  assert.match(panel.html, /none could be read as a run/);
  assert.match(panel.html, /not shown as zero jobs/);
  assert.match(panel.html, /data-unreadable-file="report-20261207-0530.json"/);
});

test("text from the summary is escaped", () => {
  const summary = JSON.parse(exampleSummary) as { runs: Array<{ file: string }> };
  summary.runs[0] = { ...summary.runs[0], file: `"><script>alert(1)</script>` };
  const html = renderCrawlHistoryPanel(summary).html;
  assert.equal(html.includes("<script>"), false);
  assert.match(html, /&quot;&gt;&lt;script&gt;/);
});

test("the panel stays outside the worker and names its integration contract", () => {
  const workerEntry = readFileSync(new URL("./index.ts", import.meta.url), "utf8");
  const routes = readFileSync(new URL("./http.ts", import.meta.url), "utf8");
  const render = readFileSync(new URL("./render.ts", import.meta.url), "utf8");
  assert.equal(workerEntry.includes("crawl-history"), false);
  assert.equal(routes.includes("crawl-history"), false);
  assert.equal(render.includes("crawl-history"), false);
  assert.equal(CRAWL_HISTORY_PANEL_CONTRACT.schemaVersion, 1);
  assert.equal(CRAWL_HISTORY_PANEL_CONTRACT.generator, "naukri247-crawl-operations");
  assert.equal(CRAWL_HISTORY_PANEL_CONTRACT.mount, '[data-crawl-history-panel="true"]');
  assert.match(readFileSync(new URL("./crawl-history-panel.css.ts", import.meta.url), "utf8"), /grid-template-columns: minmax\(0, 1fr\)/);
  assert.match(readFileSync(new URL("./crawl-history-panel.css.ts", import.meta.url), "utf8"), /@media \(min-width: 960px\)/);
});
