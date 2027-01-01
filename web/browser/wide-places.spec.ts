import { expect, test } from "./ci-test.ts";
import { parseJobQuery } from "../src/filter.ts";
import { renderJobFrame, renderJobPanel, renderJobs } from "../src/render.ts";
import type { Chrome, ListView } from "../src/render.ts";
import type { PreviewJob } from "../src/types.ts";

// The web-only workflow has no account service. Exercise the production
// renderers in isolation here. The connected suite checks navigation and data.
test("employer place on all three layouts", async ({ page }, info) => {
  test.skip(process.env.NAUKRI247_ACCOUNT_CI === "1", "Connected coverage runs separately");
  const origin = "http://127.0.0.1:4173";
  const job: PreviewJob = {
    id: "7124", title: "Platform Engineer", company: "Coral Finch", domains: ["software_it"],
    applyUrl: "https://coral.example/careers/7124", locations: [], placeLine: "Remote, India",
    postedAt: "2026-12-22T10:00:00Z", experienceMin: 2, experienceMax: 4, jobType: "full-time",
  };
  const chrome: Chrome = { theme: "light", returnTo: "/jobs", account: true };
  const query = parseJobQuery(new URL("/jobs", origin));
  const view: ListView = { live: true, jobs: [job], page: 1, pageCount: 1, total: 1, problem: "none",
    prevHref: null, nextHref: null, firstHref: "/jobs", lastHref: null, savedAt: null, typePaused: false };
  const panel = renderJobPanel(job, "/jobs", origin);
  const open = { panel, selectedId: job.id, documentTitle: job.title };
  const layouts = {
    card: renderJobs(query, view, chrome),
    panel: renderJobs(query, view, chrome, open),
    page: renderJobFrame(panel, chrome, job.title, "", "job"),
  };
  for (const [name, body] of Object.entries(layouts)) {
    const path = "/wide-fixture/" + name;
    await page.route(path, route => route.fulfill({ contentType: "text/html", body }));
    await page.goto(path);
    const place = page.locator(name === "card" ? ".cards .card h2 + .meta" : "#job-panel [data-job-location]").first();
    await expect(place).toContainText("Remote, India");
    await place.scrollIntoViewIfNeeded();
    await expect(place).toBeInViewport();
    await page.evaluate(() => document.fonts.ready);
    const file = info.outputPath("wide-" + name + "-" + info.project.name + ".png");
    await page.screenshot({ path: file, animations: "disabled" });
    await info.attach(name, { path: file, contentType: "image/png" });
  }
});
