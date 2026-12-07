/**
 * Standalone owner-dashboard crawl history panel.
 *
 * Pass the JSON object printed by ops/crawl_operations.py. This module renders
 * that object. It does not read a report directory, call the network, or register a route.
 *
 * Integration contract: CRAWL_HISTORY_PANEL_CONTRACT.
 * Insert css once. Insert html where the panel should appear.
 * data-theme on the section is "dark" or "light".
 * data-value is present only for a recorded number, including a recorded zero.
 * A missing summary, an unsupported summary, an empty window, or a window whose
 * files could not be read omits data-value so it cannot be read as a zero-result run.
 * Totals are copied from the summary. The panel does not add the runs up again.
 */

import { CRAWL_HISTORY_PANEL_CSS } from "./crawl-history-panel.css.ts";

export const CRAWL_HISTORY_SCHEMA_VERSION = 1;
export const CRAWL_HISTORY_GENERATOR = "naukri247-crawl-operations";

export const CRAWL_HISTORY_PANEL_CONTRACT = {
  schemaVersion: CRAWL_HISTORY_SCHEMA_VERSION,
  generator: CRAWL_HISTORY_GENERATOR,
  module: "web/src/crawl-history-panel.ts",
  stylesheet: "web/src/crawl-history-panel.css.ts",
  render: "renderCrawlHistoryPanel(summary, options?)",
  preview: "renderCrawlHistoryDocument(summary, options?)",
  mount: '[data-crawl-history-panel="true"]',
  themeAttribute: "data-theme",
  themes: ["dark", "light"],
  panelStates: ["ready", "missing", "unreadable"],
  metricStates: ["recorded", "unavailable", "malformed", "complete", "partial"],
  exactValueAttribute: "data-value",
  durationNanosecondsAttribute: "data-value-ns",
  missingReport: "Panels in the missing or unreadable state omit data-value. A recorded zero keeps data-value 0 and the visible word Recorded.",
  totals: "Job, board, and duration totals come from summary.totals. Failure reasons come from summary.failure_categories and each run. The panel does not recompute them.",
  route: "No Worker route. The Worker entry does not import this module.",
  feed: "The caller supplies one summary object. This module does not open a live report feed.",
} as const;

export interface CrawlHistoryPanelOptions {
  theme?: "dark" | "light";
  title?: string;
}

export interface CrawlHistoryPanel {
  html: string;
  css: string;
  panelState: "ready" | "missing" | "unreadable";
  reason: string | null;
}

type CountState = "recorded" | "unavailable" | "malformed";
type RollupState = "complete" | "partial" | "unavailable" | "malformed";
type FailureState = "recorded" | "complete" | "partial" | "unavailable" | "malformed";

interface NumberFact {
  kind: "number";
  state: "recorded" | "complete" | "partial";
  value: number;
  detail: string;
  nanoseconds?: number;
  unit?: "ms";
}

interface TextFact {
  kind: "text";
  state: "unavailable" | "malformed" | "partial" | "complete" | "recorded";
  detail: string;
}

type Fact = NumberFact | TextFact;

interface ReasonRow {
  reason: string;
  count: number;
}

interface FailureFact {
  state: FailureState;
  rows: ReasonRow[];
  detail: string;
  recordedZero: boolean;
  mismatch: boolean;
}

interface RunView {
  file: string;
  stamp: string;
  startedAt: string;
  startedAtLocal: string;
  heading: string;
  timeSource: string;
  duration: Fact;
  boards: Array<{ field: string; label: string; fact: Fact }>;
  jobs: Array<{ field: string; label: string; fact: Fact }>;
  failures: FailureFact;
}

interface SelectionView {
  duplicateFiles: number;
  ignoredEntries: number;
  malformedFiles: number;
  matchedStamps: number;
  omittedStamps: number;
  selectedStamps: number;
  skippedSymlinks: number;
}

interface FileNote {
  file: string;
  reason: string;
  stamp: string | null;
}

interface DuplicateNote {
  file: string;
  kept: string;
  stamp: string;
}

interface SummaryView {
  timezone: string;
  limit: number;
  selection: SelectionView;
  runs: RunView[];
  hiddenRuns: number;
  totals: Array<{ metric: string; label: string; fact: Fact }>;
  failures: FailureFact;
  malformed: FileNote[];
  duplicates: DuplicateNote[];
  filenameTimes: boolean;
}

const BOARD_FIELDS = [
  ["boards.ok", "Boards OK", "ok"],
  ["boards.not_modified", "Boards unchanged", "not_modified"],
  ["boards.failed", "Boards failed", "failed"],
  ["boards.truncated", "Boards truncated", "truncated"],
  ["boards.challenged", "Boards challenged", "challenged"],
] as const;

const JOB_FIELDS = [
  ["jobs.added", "Jobs added", "added"],
  ["jobs.updated", "Jobs updated", "updated"],
  ["jobs.expired", "Jobs expired", "expired"],
] as const;

const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
const REASON_PATTERN = /^[A-Za-z0-9_.:-]{1,80}$/;
const MALFORMED_TEXT: Record<string, string> = {
  invalid_json: "The file is not valid JSON.",
  not_object: "The file is not a report object.",
  invalid_stamp: "The file name is not a real run time.",
  unreadable: "The file could not be read.",
  too_large: "The file is larger than the reader allows.",
  invalid_encoding: "The file is not UTF-8.",
};

export function renderCrawlHistoryPanel(summary: unknown, options: CrawlHistoryPanelOptions = {}): CrawlHistoryPanel {
  const theme = options.theme === "light" ? "light" : "dark";
  const parsed = readSummary(summary);
  if (parsed.ok === false) {
    return {
      html: shell(theme, "missing", parsed.reason, null, [
        heading(),
        `<p class="ch-missing">${esc(parsed.message)}</p>`,
      ]),
      css: CRAWL_HISTORY_PANEL_CSS,
      panelState: "missing",
      reason: parsed.reason,
    };
  }
  const view = parsed.view;
  const notes = windowNotes(view);
  if (view.runs.length === 0 && view.malformed.length === 0 && view.hiddenRuns === 0 && view.selection.matchedStamps === 0) {
    return {
      html: shell(theme, "missing", "no_reports", CRAWL_HISTORY_SCHEMA_VERSION, [
        heading(),
        `<p class="ch-missing">No crawl report was found. This is not a run with zero jobs.</p>`,
        noteBlock(notes),
        sourceLine(),
      ]),
      css: CRAWL_HISTORY_PANEL_CSS,
      panelState: "missing",
      reason: "no_reports",
    };
  }
  if (view.runs.length === 0) {
    const message = view.malformed.length > 0
      ? "Report files were found, but none could be read as a run. They are not shown as zero jobs added, updated, or expired."
      : "Runs in this summary could not be shown. They are not counted as zero jobs.";
    return {
      html: shell(theme, "unreadable", "no_readable_run", CRAWL_HISTORY_SCHEMA_VERSION, [
        heading(),
        `<p class="ch-missing">${esc(message)}</p>`,
        noteBlock(notes),
        fileList("Files not read", "These files are outside the totals.", view.malformed),
        duplicateList(view.duplicates),
        sourceLine(),
      ]),
      css: CRAWL_HISTORY_PANEL_CSS,
      panelState: "unreadable",
      reason: "no_readable_run",
    };
  }
  return {
    html: shell(theme, "ready", null, CRAWL_HISTORY_SCHEMA_VERSION, [
      heading(),
      noteBlock(notes),
      `<section class="ch-totals" aria-label="Window totals">`,
      `<h3>Window totals</h3>`,
      `<div class="ch-metrics">`,
      ...view.totals.map(metricCard),
      `</div>`,
      `</section>`,
      failureBlock("Failure reasons", view.failures, "section"),
      `<section aria-label="Recent runs">`,
      `<h3>Recent runs</h3>`,
      `<ol class="ch-runs">`,
      ...view.runs.map(runCard),
      `</ol>`,
      `</section>`,
      fileList("Files not read", "These files are outside the run list and outside the totals.", view.malformed),
      duplicateList(view.duplicates),
      sourceLine(),
    ]),
    css: CRAWL_HISTORY_PANEL_CSS,
    panelState: "ready",
    reason: null,
  };
}

export function renderCrawlHistoryDocument(summary: unknown, options: CrawlHistoryPanelOptions = {}): string {
  const panel = renderCrawlHistoryPanel(summary, options);
  const theme = options.theme === "light" ? "light" : "dark";
  const title = options.title ?? "naukri247 crawl history preview";
  const page = theme === "light" ? "#f4f4f5" : "#101012";
  return [
    "<!DOCTYPE html>",
    `<html lang="en" data-theme="${theme}">`,
    "<head>",
    '<meta charset="utf-8">',
    '<meta name="viewport" content="width=device-width, initial-scale=1">',
    `<title>${esc(title)}</title>`,
    "<style>",
    `html,body{margin:0;background:${page};color-scheme:${theme}}`,
    panel.css,
    ".crawl-history-panel{margin:16px auto;max-width:1120px}",
    "</style>",
    "</head>",
    "<body>",
    "<!-- Synthetic crawl history preview. It is not a live report feed. -->",
    panel.html.trimEnd(),
    "</body>",
    "</html>",
    "",
  ].join("\n");
}

function heading(): string {
  return "<h2>Crawl history</h2>";
}

function sourceLine(): string {
  return `<p class="ch-source">${esc(CRAWL_HISTORY_GENERATOR)} schema ${CRAWL_HISTORY_SCHEMA_VERSION}</p>`;
}

function shell(theme: "dark" | "light", panelState: CrawlHistoryPanel["panelState"], reason: string | null, schema: number | null, parts: string[]): string {
  const attributes = attrs({
    class: "crawl-history-panel",
    "data-crawl-history-panel": "true",
    "data-panel-state": panelState,
    "data-reason": reason,
    "data-schema-version": schema,
    "data-theme": theme,
  });
  return `<section${attributes}>\n${parts.filter((part) => part !== "").join("\n")}\n</section>\n`;
}

function noteBlock(lines: string[]): string {
  if (lines.length === 0) return "";
  return `<div class="ch-window">\n${lines.map((line) => `<p>${esc(line)}</p>`).join("\n")}\n</div>`;
}

function metricCard(item: { metric: string; label: string; fact: Fact }): string {
  return [
    `<article class="ch-metric"${factAttrs(item.metric, item.fact, "data-metric")}>`,
    `<h3 class="ch-label">${esc(item.label)}</h3>`,
    factValue(item.fact),
    `<p class="ch-state">${esc(item.fact.detail)}</p>`,
    "</article>",
  ].join("\n");
}

function runCard(run: RunView): string {
  return [
    `<li class="ch-run"${attrs({ "data-file": run.file })}>`,
    `<h3><time datetime="${esc(run.startedAtLocal)}">${esc(run.heading)}</time></h3>`,
    `<p class="ch-stamp"><span class="ch-exact">${esc(run.startedAtLocal)}</span> <span class="ch-exact">${esc(run.startedAt)}</span></p>`,
    `<p class="ch-file">${esc(run.file)}</p>`,
    run.timeSource === "filename" ? "" : `<p class="ch-note">Time source: ${esc(run.timeSource)}</p>`,
    `<div class="ch-run-fields">`,
    fieldBlock("Duration", [outcome("duration", "Duration", run.duration)]),
    fieldBlock("Boards", run.boards.map((item) => outcome(item.field, item.label, item.fact))),
    fieldBlock("Jobs", run.jobs.map((item) => outcome(item.field, item.label, item.fact))),
    failureBlock("Failure reasons", run.failures, "div"),
    "</div>",
    "</li>",
  ].filter((part) => part !== "").join("\n");
}

function fieldBlock(title: string, rows: string[]): string {
  return [`<section class="ch-field">`, `<h4>${esc(title)}</h4>`, `<ul class="ch-outcomes">`, ...rows, "</ul>", "</section>"].join("\n");
}

function outcome(field: string, label: string, fact: Fact): string {
  const exact = fact.kind === "number"
    ? [`<span class="ch-exact">${esc(factText(fact))}</span>`, fact.nanoseconds === undefined ? "" : `<span class="ch-exact">${esc(group(fact.nanoseconds))} ns</span>`].filter((part) => part !== "").join(" ")
    : "";
  const pieces = [`<span class="ch-label">${esc(label)}</span>`, exact, `<span class="ch-state">${esc(fact.detail)}</span>`].filter((part) => part !== "");
  return `<li class="ch-outcome"${factAttrs(field, fact, "data-field")}>${pieces.join(" ")}</li>`;
}

function failureBlock(title: string, failure: FailureFact, tag: "section" | "div"): string {
  const className = tag === "section" ? "ch-failures" : "ch-field";
  const headingTag = tag === "section" ? "h3" : "h4";
  const rows = failure.rows.map((row) => (
    `<li${attrs({ "data-reason": row.reason, "data-value": row.count })}><span class="ch-label">${esc(row.reason)}</span> <span class="ch-exact">${esc(group(row.count))}</span></li>`
  ));
  const list = rows.length === 0 ? "" : `<ul class="ch-reasons">\n${rows.join("\n")}\n</ul>`;
  const mismatch = failure.mismatch ? `<p class="ch-note">The listed reasons do not match the failed board count.</p>` : "";
  return [
    `<${tag} class="${className}"${attrs({
      "data-field": "failure_categories",
      "data-state": failure.state,
      "data-value": failure.recordedZero ? 0 : null,
    })}>`,
    `<${headingTag}>${esc(title)}</${headingTag}>`,
    list,
    `<p class="ch-state">${esc(failure.detail)}</p>`,
    mismatch,
    `</${tag}>`,
  ].filter((part) => part !== "").join("\n");
}

function fileList(title: string, intro: string, files: FileNote[]): string {
  if (files.length === 0) return "";
  const items = files.map((file) => (
    `<li${attrs({ "data-unreadable-file": file.file })}><span class="ch-label">${esc(file.file)}</span><span>${esc(fileReason(file))}</span></li>`
  ));
  return [
    `<section class="ch-aside" aria-label="${esc(title)}">`,
    `<h3>${esc(title)}</h3>`,
    `<p class="ch-note">${esc(intro)}</p>`,
    `<ul class="ch-files">`,
    ...items,
    "</ul>",
    "</section>",
  ].join("\n");
}

function duplicateList(duplicates: DuplicateNote[]): string {
  if (duplicates.length === 0) return "";
  const items = duplicates.map((item) => (
    `<li${attrs({ "data-duplicate-file": item.file })}><span class="ch-label">${esc(item.file)}</span><span>Kept ${esc(item.kept)} for ${esc(item.stamp)}.</span></li>`
  ));
  return [
    `<section class="ch-aside" aria-label="Duplicate files">`,
    "<h3>Duplicate files</h3>",
    `<p class="ch-note">These copies are not included again.</p>`,
    `<ul class="ch-files">`,
    ...items,
    "</ul>",
    "</section>",
  ].join("\n");
}

function factAttrs(name: string, fact: Fact, nameAttribute: "data-metric" | "data-field"): string {
  return attrs({
    [nameAttribute]: name,
    "data-state": fact.state,
    "data-value": fact.kind === "number" ? fact.value : null,
    "data-value-ns": fact.kind === "number" ? fact.nanoseconds ?? null : null,
  });
}

function factValue(fact: Fact): string {
  if (fact.kind !== "number") return "";
  return `<p class="ch-value"><span class="ch-exact">${esc(factText(fact))}</span></p>`;
}

function factText(fact: NumberFact): string {
  if (fact.unit === "ms" || fact.nanoseconds !== undefined) return `${group(fact.value)} ms`;
  return group(fact.value);
}

function fileReason(file: FileNote): string {
  const known = MALFORMED_TEXT[file.reason];
  if (known) return file.stamp ? `${known} Stamp ${file.stamp}.` : known;
  return "The file could not be read.";
}

function windowNotes(view: SummaryView): string[] {
  const lines = [
    `File names are read as ${view.timezone}.`,
    `Up to ${group(view.limit)} newest runs are included.`,
  ];
  if (view.runs.length > 0 && view.filenameTimes) lines.push("Run times come from the file names.");
  const selection = view.selection;
  if (selection.matchedStamps === 0) lines.push("No report file matched.");
  else if (selection.selectedStamps > 0) lines.push(`${countNoun(selection.selectedStamps, "report time is", "report times are")} in this window.`);
  if (view.hiddenRuns > 0) lines.push(`${countNoun(view.hiddenRuns, "run could not be shown and is not counted as zero", "runs could not be shown and are not counted as zero")}.`);
  if (selection.omittedStamps > 0) {
    lines.push(`${countNoun(selection.omittedStamps, "older report time is", "older report times are")} outside this window and not included in the totals.`);
  }
  if (selection.skippedSymlinks > 0) {
    lines.push(`${countNoun(selection.skippedSymlinks, "symlink was", "symlinks were")} skipped and not read as a run.`);
  }
  if (selection.ignoredEntries > 0) {
    lines.push(`${countNoun(selection.ignoredEntries, "other entry was", "other entries were")} left out of the summary.`);
  }
  return lines;
}

function countNoun(count: number, singular: string, plural: string): string {
  return `${group(count)} ${count === 1 ? singular : plural}`;
}

function group(value: number): string {
  return String(value).replace(/\B(?=(\d{3})+(?!\d))/g, ",");
}

function attrs(map: Record<string, string | number | null>): string {
  const parts: string[] = [];
  for (const key of Object.keys(map).sort()) {
    const value = map[key];
    if (value === null) continue;
    parts.push(`${key}="${esc(String(value))}"`);
  }
  return parts.length === 0 ? "" : ` ${parts.join(" ")}`;
}

function esc(value: string): string {
  return value.replace(/[&<>"']/g, (character) => {
    if (character === "&") return "&amp;";
    if (character === "<") return "&lt;";
    if (character === ">") return "&gt;";
    if (character === '"') return "&quot;";
    return "&#39;";
  });
}

type ReadResult = { ok: true; view: SummaryView } | { ok: false; reason: string; message: string };

function readSummary(summary: unknown): ReadResult {
  if (!isRecord(summary)) {
    return { ok: false, reason: "no_summary", message: "No crawl report is available. This is not a run with zero jobs." };
  }
  if (summary.schema_version !== CRAWL_HISTORY_SCHEMA_VERSION) {
    return { ok: false, reason: "unsupported_schema", message: "This summary is not crawl history schema 1. Totals are not shown." };
  }
  if (summary.generator !== CRAWL_HISTORY_GENERATOR || !isRecord(summary.selection) || !isRecord(summary.totals) || !Array.isArray(summary.runs) || !Array.isArray(summary.malformed) || !Array.isArray(summary.duplicates)) {
    return { ok: false, reason: "unsupported_summary", message: "This summary is not a naukri247 crawl operations document. Totals are not shown." };
  }
  const timezone = typeof summary.timezone === "string" && summary.timezone.trim() !== "" && summary.timezone.length <= 100
    ? summary.timezone
    : null;
  const limit = whole(summary.limit);
  const selection = readSelection(summary.selection);
  if (timezone === null || limit === null || limit < 1 || selection === null) {
    return { ok: false, reason: "unsupported_summary", message: "This summary is not a naukri247 crawl operations document. Totals are not shown." };
  }
  const parsedRuns = summary.runs.map((run) => readRun(run, timezone));
  const runs = parsedRuns.filter((run): run is RunView => run !== null);
  const jobs = isRecord(summary.totals.jobs) ? summary.totals.jobs : {};
  const boards = isRecord(summary.totals.boards) ? summary.totals.boards : {};
  const totals = [
    ...JOB_FIELDS.map(([metric, label, key]) => ({ metric, label, fact: readRollup(jobs[key]) })),
    ...BOARD_FIELDS.map(([metric, label, key]) => ({ metric, label, fact: readRollup(boards[key]) })),
    { metric: "duration", label: "Duration", fact: readRollup(summary.totals.duration_ms, true) },
  ];
  return {
    ok: true,
    view: {
      timezone,
      limit,
      selection,
      runs,
      hiddenRuns: summary.runs.length - runs.length,
      totals,
      failures: readFailureWindow(summary.failure_categories),
      malformed: summary.malformed.map(readFileNote).filter((item): item is FileNote => item !== null),
      duplicates: summary.duplicates.map(readDuplicate).filter((item): item is DuplicateNote => item !== null),
      filenameTimes: runs.every((run) => run.timeSource === "filename"),
    },
  };
}

function readSelection(value: Record<string, unknown>): SelectionView | null {
  const duplicateFiles = whole(value.duplicate_files);
  const ignoredEntries = whole(value.ignored_entries);
  const malformedFiles = whole(value.malformed_files);
  const matchedStamps = whole(value.matched_stamps);
  const omittedStamps = whole(value.omitted_stamps);
  const selectedStamps = whole(value.selected_stamps);
  const skippedSymlinks = whole(value.skipped_symlinks);
  if (duplicateFiles === null || ignoredEntries === null || malformedFiles === null || matchedStamps === null || omittedStamps === null || selectedStamps === null || skippedSymlinks === null) return null;
  return { duplicateFiles, ignoredEntries, malformedFiles, matchedStamps, omittedStamps, selectedStamps, skippedSymlinks };
}

function readRun(value: unknown, timezone: string): RunView | null {
  if (!isRecord(value)) return null;
  const record = value;
  const file = shortText(record.file, 200) ?? "Unnamed run";
  const stamp = shortText(record.stamp, 80) ?? "";
  const startedAt = shortText(record.started_at, 80) ?? "Time not recorded";
  const startedAtLocal = shortText(record.started_at_local, 80) ?? startedAt;
  const timeSource = shortText(record.time_source, 80) ?? "unknown";
  const boards = isRecord(record.boards) ? record.boards : {};
  const jobs = isRecord(record.jobs) ? record.jobs : {};
  return {
    file,
    stamp,
    startedAt,
    startedAtLocal,
    heading: headingFor(startedAtLocal, timezone),
    timeSource,
    duration: readDuration(record.duration),
    boards: BOARD_FIELDS.map(([field, label, key]) => ({ field, label, fact: readCount(boards[key]) })),
    jobs: JOB_FIELDS.map(([field, label, key]) => ({ field, label, fact: readCount(jobs[key]) })),
    failures: readRunFailures(record.failure_categories),
  };
}

function headingFor(local: string, timezone: string): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})([+-]\d{2}:\d{2}|Z)$/.exec(local);
  if (!match) return local;
  const month = MONTHS[Number(match[2]) - 1];
  if (!month) return local;
  const zone = local.endsWith("+05:30") ? " IST" : timezone === "Asia/Kolkata" ? " IST" : "";
  return `${Number(match[3])} ${month} ${match[1]}, ${match[4]}:${match[5]}${zone}`;
}

function readCount(value: unknown): Fact {
  if (!isRecord(value) || (value.state !== "recorded" && value.state !== "unavailable" && value.state !== "malformed")) {
    return textFact("malformed", "Unreadable");
  }
  if (value.state === "recorded") {
    const number = whole(value.value);
    if (number === null) return textFact("malformed", "Unreadable");
    return { kind: "number", state: "recorded", value: number, detail: "Recorded" };
  }
  return textFact(value.state, value.state === "unavailable" ? "Not recorded" : "Unreadable");
}

function readDuration(value: unknown): Fact {
  if (!isRecord(value) || (value.state !== "recorded" && value.state !== "unavailable" && value.state !== "malformed")) {
    return textFact("malformed", "Unreadable");
  }
  if (value.state !== "recorded") return textFact(value.state, value.state === "unavailable" ? "Not recorded" : "Unreadable");
  const milliseconds = whole(value.milliseconds);
  const nanoseconds = whole(value.nanoseconds);
  if (milliseconds === null || nanoseconds === null || Math.floor(nanoseconds / 1_000_000) !== milliseconds) {
    return textFact("malformed", "Unreadable");
  }
  return { kind: "number", state: "recorded", value: milliseconds, nanoseconds, detail: "Recorded" };
}

function readRollup(value: unknown, milliseconds = false): Fact {
  if (!isRecord(value)) return textFact("malformed", "Unreadable");
  const state = value.state;
  const recorded = whole(value.recorded_runs);
  const unavailable = whole(value.unavailable_runs);
  const malformed = whole(value.malformed_runs);
  if ((state !== "complete" && state !== "partial" && state !== "unavailable" && state !== "malformed") || recorded === null || unavailable === null || malformed === null) {
    return textFact("malformed", "Unreadable");
  }
  const coverage = coverageText(recorded, unavailable, malformed);
  const sum = value.sum === null ? null : whole(value.sum);
  if (value.sum !== null && sum === null) return textFact("malformed", "Unreadable");
  if ((state === "complete" || state === "partial") && sum !== null) {
    const lead = state === "complete" ? "Complete" : "Partial";
    return { kind: "number", state, value: sum, detail: joinDetail(lead, coverage), ...(milliseconds ? { unit: "ms" as const } : {}) };
  }
  if (state === "partial") return textFact("partial", joinDetail("Partial. No numeric total", coverage));
  if (state === "malformed" || state === "complete") return textFact("malformed", joinDetail("Unreadable", coverage));
  return textFact("unavailable", joinDetail("Not recorded", coverage));
}

function readFailureWindow(value: unknown): FailureFact {
  if (!isRecord(value)) return failureText("malformed", "Unreadable");
  const state = value.state;
  if (state !== "complete" && state !== "partial" && state !== "unavailable" && state !== "malformed") return failureText("malformed", "Unreadable");
  const recorded = whole(value.recorded_runs);
  const partial = whole(value.partial_runs);
  const unavailable = whole(value.unavailable_runs);
  const malformed = whole(value.malformed_runs);
  if (recorded === null || partial === null || unavailable === null || malformed === null) return failureText("malformed", "Unreadable");
  const parsed = readReasons(value.categories);
  const coverage = [
    recorded > 0 ? countNoun(recorded, "run recorded reasons", "runs recorded reasons") : "",
    partial > 0 ? countNoun(partial, "run had rows that could not be read", "runs had rows that could not be read") : "",
    unavailable > 0 ? countNoun(unavailable, "run did not record reasons", "runs did not record reasons") : "",
    malformed > 0 ? countNoun(malformed, "run had unreadable reasons", "runs had unreadable reasons") : "",
    parsed.dropped > 0 ? countNoun(parsed.dropped, "reason could not be shown", "reasons could not be shown") : "",
  ].filter((part) => part !== "").join(". ");
  if (state === "unavailable") return { state, rows: [], detail: joinDetail("Not recorded", coverage), recordedZero: false, mismatch: false };
  if (state === "malformed") return { state, rows: [], detail: joinDetail("Unreadable", coverage), recordedZero: false, mismatch: false };
  if (parsed.rows.length === 0 && parsed.dropped === 0) {
    return { state, rows: [], detail: joinDetail(state === "complete" ? "Complete. 0 reasons" : "Partial. 0 reasons", coverage), recordedZero: true, mismatch: false };
  }
  const lead = state === "complete" ? "Complete" : "Partial";
  return { state, rows: parsed.rows, detail: joinDetail(lead, coverage), recordedZero: false, mismatch: false };
}

function readRunFailures(value: unknown): FailureFact {
  if (!isRecord(value) || (value.state !== "recorded" && value.state !== "partial" && value.state !== "unavailable" && value.state !== "malformed")) {
    return failureText("malformed", "Unreadable");
  }
  if (value.state === "unavailable") return failureText("unavailable", "Not recorded");
  if (value.state === "malformed") return failureText("malformed", "Unreadable");
  const parsed = readReasons(value.categories);
  const malformedRows = whole(value.malformed_rows);
  const listed = whole(value.listed);
  const parts = [
    value.state === "recorded" ? "Recorded" : "Partial",
    parsed.rows.length === 0 && parsed.dropped === 0 ? "0 reasons" : "",
    malformedRows !== null && malformedRows > 0 ? countNoun(malformedRows, "row could not be read", "rows could not be read") : "",
    parsed.dropped > 0 ? countNoun(parsed.dropped, "reason could not be shown", "reasons could not be shown") : "",
  ].filter((part) => part !== "");
  const shown = parsed.rows.reduce((sum, row) => sum + row.count, 0);
  if (listed !== null && listed !== shown) parts.push("The listed total does not match the rows.");
  const mismatch = value.matches_boards_failed === false;
  return {
    state: value.state,
    rows: parsed.rows,
    detail: parts.join(". ") + ".",
    recordedZero: parsed.rows.length === 0 && parsed.dropped === 0,
    mismatch,
  };
}

function readReasons(value: unknown): { rows: ReasonRow[]; dropped: number } {
  if (!Array.isArray(value)) return { rows: [], dropped: 1 };
  const rows: ReasonRow[] = [];
  let dropped = 0;
  for (const item of value) {
    if (!isRecord(item) || typeof item.reason !== "string" || !REASON_PATTERN.test(item.reason)) {
      dropped += 1;
      continue;
    }
    const count = whole(item.count);
    if (count === null || count < 1) {
      dropped += 1;
      continue;
    }
    rows.push({ reason: item.reason, count });
  }
  return { rows, dropped };
}

function readFileNote(value: unknown): FileNote | null {
  if (!isRecord(value) || typeof value.file !== "string" || typeof value.reason !== "string") return null;
  const file = shortText(value.file, 200);
  const reason = shortText(value.reason, 80);
  if (file === null || reason === null) return null;
  return { file, reason, stamp: shortText(value.stamp, 80) };
}

function readDuplicate(value: unknown): DuplicateNote | null {
  if (!isRecord(value)) return null;
  const file = shortText(value.file, 200);
  const kept = shortText(value.kept, 200);
  const stamp = shortText(value.stamp, 80);
  if (file === null || kept === null || stamp === null) return null;
  return { file, kept, stamp };
}

function coverageText(recorded: number, unavailable: number, malformed: number): string {
  return [
    recorded > 0 ? countNoun(recorded, "run recorded", "runs recorded") : "",
    unavailable > 0 ? countNoun(unavailable, "run did not record this field", "runs did not record this field") : "",
    malformed > 0 ? countNoun(malformed, "run was unreadable", "runs were unreadable") : "",
  ].filter((part) => part !== "").join(". ");
}

function joinDetail(lead: string, coverage: string): string {
  const text = coverage === "" ? lead : `${lead}. ${coverage}`;
  return text.endsWith(".") ? text : `${text}.`;
}

function textFact(state: TextFact["state"], detail: string): TextFact {
  return { kind: "text", state, detail };
}

function failureText(state: FailureState, detail: string): FailureFact {
  return { state, rows: [], detail, recordedZero: false, mismatch: false };
}

function whole(value: unknown): number | null {
  if (typeof value !== "number" || !Number.isSafeInteger(value) || value < 0) return null;
  return value;
}

function shortText(value: unknown, max: number): string | null {
  if (typeof value !== "string" || value.length === 0 || value.length > max) return null;
  if (/[\u0000-\u001f]/.test(value)) return null;
  return value;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
