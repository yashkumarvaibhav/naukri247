import { execFileSync } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import type { Page } from "@playwright/test";
import { renderCrawlHistoryDocument } from "../src/crawl-history-panel.ts";
import { expect, test } from "./ci-test.ts";

const root = fileURLToPath(new URL("../..", import.meta.url));

function summarise(reports: string): unknown {
  return JSON.parse(execFileSync("python3", ["ops/crawl_operations.py", "--reports", reports, "--limit", "24"], {
    cwd: root,
    encoding: "utf8",
  }));
}

async function contrastProblems(page: Page): Promise<string[]> {
  return page.evaluate(() => {
    const problems: string[] = [];
    const parse = (color: string): [number, number, number, number] | null => {
      const match = color.match(/rgba?\(\s*([\d.]+)[,\s]+([\d.]+)[,\s]+([\d.]+)(?:[,\s/]+([\d.]+))?\s*\)/);
      if (!match) return null;
      return [Number(match[1]), Number(match[2]), Number(match[3]), match[4] === undefined ? 1 : Number(match[4])];
    };
    const channel = (value: number): number => {
      const unit = value / 255;
      return unit <= 0.04045 ? unit / 12.92 : ((unit + 0.055) / 1.055) ** 2.4;
    };
    const luminance = (rgb: [number, number, number]): number => 0.2126 * channel(rgb[0]) + 0.7152 * channel(rgb[1]) + 0.0722 * channel(rgb[2]);
    const ratio = (a: [number, number, number], b: [number, number, number]): number => {
      const left = luminance(a);
      const right = luminance(b);
      return (Math.max(left, right) + 0.05) / (Math.min(left, right) + 0.05);
    };
    const mix = (over: [number, number, number, number], under: [number, number, number]): [number, number, number] => {
      const alpha = over[3];
      if (alpha >= 1) return [over[0], over[1], over[2]];
      if (alpha <= 0) return under;
      return [
        over[0] * alpha + under[0] * (1 - alpha),
        over[1] * alpha + under[1] * (1 - alpha),
        over[2] * alpha + under[2] * (1 - alpha),
      ];
    };
    const backdrop = (element: Element): [number, number, number] => {
      const chain: Element[] = [];
      let node: Element | null = element;
      while (node) {
        chain.push(node);
        node = node.parentElement;
      }
      let color: [number, number, number] = [16, 16, 18];
      for (let index = chain.length - 1; index >= 0; index -= 1) {
        const layer = chain[index];
        if (!layer) continue;
        const parsed = parse(getComputedStyle(layer).backgroundColor);
        if (parsed) color = mix(parsed, color);
      }
      return color;
    };
    const panel = document.querySelector("[data-crawl-history-panel]");
    if (!panel) return ["panel missing"];
    for (const element of panel.querySelectorAll("h2, h3, h4, p, li, span, time")) {
      const style = getComputedStyle(element);
      if (style.display === "none" || style.visibility === "hidden") continue;
      const box = element.getBoundingClientRect();
      if (box.width < 2 || box.height < 2) continue;
      const parsed = parse(style.color);
      if (!parsed) {
        problems.push("missing color");
        continue;
      }
      const fill = mix(parsed, backdrop(element));
      const score = ratio(fill, backdrop(element));
      if (score < 4.5) problems.push(`${(element.textContent || "").trim().replace(/\s+/g, " ").slice(0, 42)} ${score.toFixed(2)}`);
    }
    if (document.documentElement.scrollWidth > window.innerWidth + 1) problems.push("horizontal overflow");
    return problems;
  });
}

test("crawl history is exact and legible on this viewport", async ({ page }, info) => {
  const summary = summarise("ops/tests/fixtures/crawl-operations/example");
  const wide = info.project.name === "desktop-1280";
  for (const theme of ["dark", "light"] as const) {
    await page.setContent(renderCrawlHistoryDocument(summary, { theme }), { waitUntil: "load" });
    await expect(page.getByRole("heading", { level: 2, name: "Crawl history" })).toBeVisible();
    await expect(page.locator('[data-metric="jobs.added"]')).toHaveAttribute("data-value", "4");
    await expect(page.locator('[data-metric="jobs.added"]')).toContainText("4");
    await expect(page.locator('[data-metric="jobs.added"]')).toContainText("Complete");
    await expect(page.locator('[data-metric="jobs.updated"]')).toContainText("2");
    await expect(page.locator('[data-metric="jobs.expired"]')).toContainText("1");
    await expect(page.locator('[data-metric="boards.ok"]')).toContainText("6");
    await expect(page.locator('[data-metric="boards.failed"]')).toContainText("2");
    const challenged = page.locator('[data-metric="boards.challenged"]');
    await expect(challenged).toHaveAttribute("data-state", "partial");
    await expect(challenged).toHaveAttribute("data-value", "0");
    await expect(challenged).toContainText("Partial");
    await expect(challenged).toContainText("2 runs did not record this field");
    await expect(page.locator('[data-metric="duration"]')).toContainText("1,500 ms");
    await expect(page.getByText("3 Dec 2026, 13:30 IST")).toBeVisible();
    await expect(page.getByText("2026-12-03T13:30:00+05:30")).toBeVisible();
    await expect(page.getByText("2026-12-03T08:00:00Z")).toBeVisible();
    const newest = page.locator('[data-file="report-20261203-1330.json"]');
    await expect(newest.locator('[data-field="duration"]')).toHaveAttribute("data-value", "0");
    await expect(newest.locator('[data-field="duration"]')).toContainText("Recorded");
    await expect(newest.locator('[data-field="failure_categories"]')).toContainText("Not recorded");
    await expect(newest.locator('[data-field="failure_categories"]')).not.toHaveAttribute("data-value", /./);
    const oldest = page.locator('[data-file="report-20261201-2130.json"]');
    await expect(oldest.locator('[data-field="duration"]')).toContainText("Not recorded");
    await expect(oldest.locator('[data-field="duration"]')).not.toHaveAttribute("data-value", /./);
    await expect(oldest.locator('[data-field="jobs.updated"]')).toContainText("2");
    await expect(page.locator('[data-reason="http_429"]')).toHaveCount(2);
    const columns = await page.locator(".ch-run-fields").first().evaluate((element) => getComputedStyle(element).gridTemplateColumns.split(" ").filter(Boolean).length);
    const metricColumns = await page.locator(".ch-metrics").evaluate((element) => getComputedStyle(element).gridTemplateColumns.split(" ").filter(Boolean).length);
    expect(columns).toBe(wide ? 4 : 1);
    expect(metricColumns).toBe(wide ? 3 : 1);
    expect(await contrastProblems(page)).toEqual([]);
    const path = info.outputPath(`crawl-history-example-${theme}.png`);
    await page.screenshot({ path, fullPage: true });
    await info.attach(`crawl-history-example-${theme}`, { path, contentType: "image/png" });
  }
});

test("a missing crawl report does not look like zero jobs", async ({ page }, info) => {
  await page.setContent(renderCrawlHistoryDocument(null), { waitUntil: "load" });
  await expect(page.getByText("No crawl report is available. This is not a run with zero jobs.")).toBeVisible();
  await expect(page.locator("[data-value]")).toHaveCount(0);
  await expect(page.getByText("Jobs added")).toHaveCount(0);
  expect(await contrastProblems(page)).toEqual([]);
  const path = info.outputPath("crawl-history-missing.png");
  await page.screenshot({ path, fullPage: true });
  await info.attach("crawl-history-missing", { path, contentType: "image/png" });
});

test("partial tool output keeps unreadable and unrecorded fields", async ({ page }, info) => {
  const directory = mkdtempSync(join(tmpdir(), "naukri247-crawl-history-"));
  writeFileSync(join(directory, "report-20261205-2130.json"), JSON.stringify({
    BoardsOK: 0,
    BoardsNotModified: 0,
    BoardsFailed: 2,
    BoardsTruncated: "1",
    New: 0,
    Updated: 3,
    Expired: null,
    Duration: 0,
    Failures: [{ Reason: "http_429" }, { Reason: "" }],
  }));
  await page.setContent(renderCrawlHistoryDocument(summarise(directory)), { waitUntil: "load" });
  const run = page.locator('[data-file="report-20261205-2130.json"]');
  await expect(run.locator('[data-field="jobs.added"]')).toContainText("Recorded");
  await expect(run.locator('[data-field="jobs.added"]')).toContainText("0");
  await expect(run.locator('[data-field="jobs.expired"]')).toContainText("Not recorded");
  await expect(run.locator('[data-field="jobs.expired"]')).not.toHaveAttribute("data-value", /./);
  await expect(run.locator('[data-field="boards.truncated"]')).toContainText("Unreadable");
  await expect(run.locator('[data-field="boards.truncated"]')).not.toHaveAttribute("data-value", /./);
  await expect(page.locator('[data-metric="jobs.expired"]')).toContainText("Not recorded");
  await expect(page.locator('[data-reason="http_429"]')).toHaveCount(2);
  expect(await contrastProblems(page)).toEqual([]);
  const path = info.outputPath("crawl-history-partial.png");
  await page.screenshot({ path, fullPage: true });
  await info.attach("crawl-history-partial", { path, contentType: "image/png" });
});
