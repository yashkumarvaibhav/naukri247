import { readFileSync } from "node:fs";
import type { Page } from "@playwright/test";
import { emptyQuery } from "../src/filter.ts";
import { parseLiveCard } from "../src/live.ts";
import { renderJobPanel, renderJobs, type ListView } from "../src/render.ts";
import { expect } from "./ci-test.ts";

// Compare calendar dates, independently of the Worker's elapsed-time arithmetic.
const india = new Intl.DateTimeFormat("en-CA", {
  timeZone: "Asia/Kolkata", year: "numeric", month: "2-digit", day: "2-digit",
});
const day = (time: number) => Date.parse(india.format(time)) / 86_400_000;

export function confirmationFixture() {
  // JobSeed's UPDATE RETURNING, including the row the API must never serve.
  const seed: Record<"setup" | "9001" | "9002" | "9027", string> =
    JSON.parse(readFileSync("../api/target/confirmation-seed.json", "utf8"));
  const setup = Date.parse(seed.setup);
  const start = Date.parse(india.format(setup) + "T00:00:00+05:30");
  const midnight = start + 86_400_000;
  const ages = (read: number) => (["9001", "9002", "9027"] as const)
    .map(id => day(read) - day(Date.parse(seed[id])));
  expect(ages(setup)).toEqual([2, 4, 8]);
  expect(ages(midnight - 1)).toEqual([2, 4, 8]);
  expect(ages(midnight)).toEqual([3, 5, 9]);
  return { seed, midnight, ages };
}

// page.clock cannot advance the separate Worker process. Also replay the connected
// rows through the card and detail renderers synchronously, without intercepting
// any navigation or using either renderer to compute expected text.
export async function checkConfirmationRender(page: Page, rows: unknown[], read: number, label: string, theme: "dark" | "light") {
  const jobs = rows.map(row => {
    const job = parseLiveCard(row);
    if (!job) throw new Error("Invalid connected job card");
    return job;
  });
  const view: ListView = {
    live: true, jobs, total: jobs.length, page: 1, pageCount: 1, problem: "none",
    prevHref: null, nextHref: null, firstHref: "/jobs", lastHref: null, savedAt: null, typePaused: false,
  };
  const now = Date.now;
  let markup: string[];
  try {
    Date.now = () => read;
    const cards = renderJobs(emptyQuery(), view, { theme, returnTo: "/jobs", account: true }, null, true);
    const details = jobs.map(job => renderJobPanel(job, "/jobs", "http://127.0.0.1:4173"));
    markup = [cards, ...details];
  } finally {
    Date.now = now;
  }
  const notes = await page.evaluate(parts => {
    const [doc, ...panels] = parts.map(html => new DOMParser().parseFromString(html, "text/html"));
    return ["9001", "9002"].map(id => {
      const card = doc?.querySelector(`.cards .card[href^="/jobs/${id}?"]`);
      const detail = panels.find(panel => panel.querySelector(`[data-job-id="${id}"]`))?.querySelector(".job-panel-head");
      if (!card || !detail) throw new Error("Missing confirmation fixture " + id);
      const labels = (root: Element) => Array.from(root.querySelectorAll(".meta.last-checked"), el => el.textContent);
      return { id, card: labels(card), detail: labels(detail) };
    });
  }, markup);
  expect(notes).toEqual([
    { id: "9001", card: [], detail: [] },
    { id: "9002", card: [label], detail: [label] },
  ]);
}
