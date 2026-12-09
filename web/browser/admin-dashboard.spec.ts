import { rmSync } from "node:fs";
import type { APIRequestContext } from "@playwright/test";
import { isolateFixtures } from "./fixture-control.ts";
import { isolatedSession } from "./auth-fixture.ts";
import { expect, test } from "./ci-test.ts";

function removeOutageCatalog(): void {
  const root = process.env.RUNNER_TEMP;
  if (!root) return;
  rmSync(`${root}/naukri247-outage-catalog/outage-catalog.v1`, { force: true });
}

async function clearDashboardFixture(request: APIRequestContext): Promise<void> {
  await request.get("http://127.0.0.1:8799/owner-catalog-freshness?state=unavailable");
  // A populated freshness row is a qualifying catalog time, so the CI outage publisher may
  // write its file. Remove the row first, then the file, including a write already in flight.
  removeOutageCatalog();
  await new Promise((resolve) => setTimeout(resolve, 2000));
  removeOutageCatalog();
}

const live = process.env.NAUKRI247_ACCOUNT_CI === "1";

test("signed-out admin uses the existing sign-in and drops a query", async ({ request }) => {
  const signedOut = await request.get("/admin", { maxRedirects: 0 });
  expect(signedOut.status()).toBe(303);
  expect(signedOut.headers()["cache-control"]).toBe("private, no-store");
  expect(signedOut.headers()["referrer-policy"]).toBe("no-referrer");
  expect(signedOut.headers()["location"]).toBe("/signin?next=%2Fadmin");
  const query = await request.get("/admin?owner=1", { maxRedirects: 0 });
  expect(query.status()).toBe(303);
  expect(query.headers()["location"]).toBe("/admin");
  expect(query.headers()["cache-control"]).toBe("private, no-store");
});

test("an ordinary account sees the locked or denied suite, not owner metrics", async ({ page, request }, info) => {
  test.skip(!live, "Needs the connected API");
  await isolatedSession(page, request, "admin-ordinary-" + info.project.name);
  const response = await page.goto("/admin");
  expect(response?.headers()["cache-control"]).toBe("private, no-store");
  expect(response?.headers()["referrer-policy"]).toBe("no-referrer");
  expect([200, 403]).toContain(response?.status());
  expect(page.url()).not.toContain("/signin");
  const heading = (await page.getByRole("heading", { level: 1 }).first().textContent())?.trim();
  expect(["Admin mode is locked", "This page isn't available"]).toContain(heading);
  if (heading === "Admin mode is locked") expect(response?.status()).toBe(200);
  if (heading === "This page isn't available") expect(response?.status()).toBe(403);
  await expect(page.locator("main")).not.toContainText("Sign-in activity");
  await expect(page.locator("main")).not.toContainText("Published jobs");
  await expect(page.locator("main")).not.toContainText("Daily active accounts");
  await expect(page.locator("main")).not.toContainText("Owner");
});

test("the owner dashboard fits both themes at the project width", async ({ page, request }, info) => {
  test.setTimeout(120_000);
  test.skip(!live, "Needs the connected API and its published fixtures");
  await isolateFixtures(request);
  const session = await request.get("http://127.0.0.1:8799/owner-session");
  expect(session.status()).toBe(200);
  const body = await session.json() as { token?: string };
  expect(typeof body.token).toBe("string");
  expect((body.token ?? "").length).toBeGreaterThan(20);
  await page.context().addCookies([{
    name: "__Host-naukri247_session",
    value: body.token ?? "",
    domain: "127.0.0.1",
    path: "/",
    secure: true,
    httpOnly: true,
    sameSite: "Lax",
  }]);
  try {
    for (const freshness of ["unavailable", "populated"]) {
      const fixture = await request.get(`http://127.0.0.1:8799/owner-catalog-freshness?state=${freshness}`);
      expect(fixture.status()).toBe(200);
      for (const theme of ["dark", "light"]) {
        await page.context().addCookies([{ name: "naukri247_theme", value: theme, domain: "127.0.0.1", path: "/" }]);
        const response = await page.goto("/admin");
        expect(response?.status()).toBe(200);
        expect(response?.headers()["cache-control"]).toBe("private, no-store");
        expect(response?.headers()["referrer-policy"]).toBe("no-referrer");
        await expect(page).toHaveTitle("Owner dashboard — naukri24x7");
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
        await expect(page.getByRole("heading", { name: "Owner dashboard", exact: true })).toBeVisible();
        await expect(page.locator("time")).toHaveCount(30);
        await expect(page.locator(".signup-count")).toHaveCount(30);
        const nonzero = await page.locator(".signup-count").evaluateAll((nodes) => nodes.filter((node) => (node.textContent ?? "").trim() !== "0").length);
        expect(nonzero).toBeGreaterThanOrEqual(3);
        await expect(page.getByRole("article", { name: "Published jobs" }).locator(".kpi-value")).toHaveText("24");
        await expect(page.getByRole("article", { name: "Companies tracked" }).locator(".kpi-value")).toHaveText("7");
        const freshnessValue = page.getByRole("article", { name: "Catalog freshness" }).locator(".kpi-value");
        await expect(freshnessValue).toHaveText(freshness === "unavailable" ? "Unavailable" : "2026-12-06 13:45 IST");
        const freshnessLines = await freshnessValue.evaluate((element) => element.getClientRects().length);
        expect(freshnessLines).toBe(1);
        const legend = page.getByRole("list", { name: "Tracked boards by hiring system" });
        await expect(legend).toContainText("Greenhouse");
        await expect(legend).toContainText("4");
        const total = await legend.getAttribute("data-board-total");
        const counts = await legend.locator("[data-boards]").evaluateAll((items) => items.reduce((sum, item) => sum + Number(item.getAttribute("data-boards")), 0));
        expect(String(counts)).toBe(total);
        expect(total).toBe("9");
        await expect(page.getByRole("heading", { name: "Jobs activity", exact: true })).toBeVisible();
        await expect(page.locator("[data-usage-activity]")).toContainText("Opt-in population");
        await expect(page.locator("[data-usage-activity]")).toContainText("Collection has not started");
        await expect(page.locator("[data-usage-activity]")).toContainText("is still open, so it is not counted as zero");
        for (const name of ["Daily active accounts", "Weekly active accounts", "Monthly active accounts", "DAU/MAU"]) {
          await expect(page.getByRole("article", { name }).locator(".kpi-value")).toHaveText("Not measured");
        }
        await expect(page.locator(".owner-kpis")).not.toContainText("Daily active accounts");
        await expect(page.locator("main")).not.toContainText("PayPal");
        await expect(page.locator("main")).not.toContainText("@");
        if (info.project.name.includes("1280")) {
          const tick = page.locator(".signup-chart th").first();
          expect(await tick.evaluate((element) => getComputedStyle(element).writingMode)).toBe("horizontal-tb");
          expect(await tick.evaluate((element) => parseFloat(getComputedStyle(element).fontSize))).toBeGreaterThanOrEqual(12);
          const bottoms = await page.locator(".signup-plot").evaluateAll((elements) => elements.map((element) => element.getBoundingClientRect().bottom));
          expect(Math.max(...bottoms) - Math.min(...bottoms)).toBeLessThan(1.5);
        }
        if (info.project.name.includes("360")) {
          const chartHeight = await page.locator(".signup-chart").evaluate((element) => element.getBoundingClientRect().height);
          expect(chartHeight).toBeLessThan(420);
        }
        await page.evaluate(() => document.fonts.ready);
        const kpiRows = await page.locator(".owner-kpis .kpi").evaluateAll((cards) => {
          const measured = cards.flatMap((card) => {
            const label = card.querySelector("h2");
            const value = card.querySelector(".kpi-value:not(.kpi-text)");
            if (!label || !value) return [];
            return [{
              label: label.textContent ?? "",
              labelHeight: label.getBoundingClientRect().height,
              valueTop: value.getBoundingClientRect().top,
            }];
          }).sort((left, right) => left.valueTop - right.valueTop);
          const groups: { tops: number[]; heights: number[]; labels: string[] }[] = [];
          for (const item of measured) {
            const previous = groups.at(-1);
            const anchor = previous?.tops[0];
            if (!previous || anchor === undefined || item.valueTop - anchor > 24) groups.push({ tops: [], heights: [], labels: [] });
            const current = groups.at(-1);
            if (!current) continue;
            current.tops.push(item.valueTop);
            current.heights.push(item.labelHeight);
            current.labels.push(item.label);
          }
          return groups.map((group) => ({
            count: group.labels.length,
            valueSpread: Math.max(...group.tops) - Math.min(...group.tops),
            labelSpread: Math.max(...group.heights) - Math.min(...group.heights),
            labels: group.labels,
          }));
        });
        const sameRow = kpiRows.filter((row) => row.count >= 2);
        expect(sameRow.length, `${theme} ${info.project.name}`).toBeGreaterThan(0);
        for (const row of sameRow) {
          expect(row.valueSpread, `${theme} ${info.project.name} ${row.labels.join(" | ")}`).toBeLessThan(1.5);
        }
        expect(sameRow.some((row) => row.labels.some((label) => label.length < 20) && row.labels.some((label) => label.length > 28))).toBe(true);
        if (info.project.name.includes("1280")) {
          expect(sameRow.every((row) => row.count === 4), "desktop rows").toBe(true);
        }
        if (info.project.name.includes("360")) {
          expect(sameRow.every((row) => row.count === 2), "mobile rows").toBe(true);
          expect(sameRow.some((row) => row.labelSpread > 8), "a wrapped label still shares the value line").toBe(true);
        }
        const overflow = await page.evaluate(() =>
          [document.documentElement, document.body, ...document.querySelectorAll<HTMLElement>(".owner-dashboard, .owner-kpis, .usage-metrics, .signup-chart, .owner-boards, .kpi-text")]
            .filter((element) => element.scrollWidth > element.clientWidth + 1)
            .map((element) => element.className || element.tagName));
        expect(overflow, `${theme} ${info.project.name} ${freshness}`).toEqual([]);
        await page.screenshot({ path: info.outputPath(`admin-dashboard-${theme}-${info.project.name}-${freshness}.png`), fullPage: true, animations: "disabled" });
      }
    }
  } finally {
    await clearDashboardFixture(request);
    await isolateFixtures(request);
  }
});
