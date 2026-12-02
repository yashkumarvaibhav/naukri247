import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import type { Page, TestInfo } from "@playwright/test";

test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Job facts need the isolated API with seeded jobs");

async function capture(page: Page, info: TestInfo, name: string): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true);
  const path = info.outputPath(`${name}-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: false });
  await info.attach(name, { path, contentType: "image/png" });
}

async function useTheme(page: Page, theme: "dark" | "light"): Promise<void> {
  await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: "http://127.0.0.1:4173/" }]);
  if (await page.locator("html").getAttribute("data-theme") === theme) return;
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
}

function split(page: Page) {
  return page.getByRole("separator", { name: "Resize job detail" });
}

async function expectWidth(page: Page, project: string): Promise<void> {
  const box = await page.locator("#job-panel").boundingBox();
  expect(box).not.toBeNull();
  if (project === "mobile-360") {
    await expect(split(page)).toHaveCount(0);
    expect(box!.x).toBeLessThanOrEqual(1);
    expect(box!.width).toBeGreaterThanOrEqual(350);
    return;
  }
  await expect(split(page)).toBeVisible();
  await expect(page.locator("[data-panel-standalone]")).toHaveCount(0);
  expect(box!.width).toBeLessThanOrEqual(540);
  expect(box!.x).toBeGreaterThan(600);
}

async function openFromList(page: Page, listPath: string, link: RegExp, heading: string): Promise<void> {
  await page.goto(listPath);
  await page.getByRole("link", { name: link }).click();
  await expect(page.getByRole("heading", { level: 1, name: heading })).toBeVisible();
  await expect(page.locator("#job-panel")).toBeVisible();
}

test("employer pay, stipend, foreign pay and suggested years in both themes", async ({ page, request }, info) => {
  info.setTimeout(120_000);
  const signedOut = await request.get("/jobs/9001");
  expect(signedOut.headers()["cache-control"] ?? "").toContain("no-store");
  const preview = await signedOut.text();
  expect(preview).toContain("Sr Software Engineer");
  expect(preview).toContain("Sign in to see the full job and apply");
  for (const leaked of ["₹", "Naukri24x7 suggested", "2400000", "CTC", "<dt>Experience", "<dt>Pay", "Bengaluru"]) {
    expect(preview.includes(leaked), leaked).toBe(false);
  }

  await isolatedSession(page, request, "facts-" + info.project.name);
  await page.goto("/jobs?q=BlackRock");
  await expect(page.locator(".cards")).toContainText("Experience not stated");
  await expect(page.locator(".cards")).not.toContainText("Naukri24x7 suggested");
  await page.goto("/jobs?ymin=5&ymax=7&unknown=0");
  await expect(page.locator(".cards")).toContainText("PayPal");
  await expect(page.locator(".cards")).not.toContainText("AI Scientist");
  await expect(page.locator(".cards")).not.toContainText("Naukri24x7 suggested");

  for (const theme of ["dark", "light"] as const) {
    await useTheme(page, theme);
    await openFromList(page, "/jobs?q=paypal", /Sr Software Engineer/, "Sr Software Engineer");
    await expect(page.locator(".detail")).toContainText("4–7 years");
    await expect(page.locator(".detail")).toContainText("₹24,00,000–₹36,00,000 a year, CTC");
    await expect(page.locator(".detail dt:text-is('Work mode') + dd")).toContainText("Hybrid");
    await expect(page.locator(".detail dt:text-is('Work mode') + dd")).toContainText("From the description");
    await expect(page.locator(".detail")).not.toContainText("Naukri24x7 suggested");
    await expectWidth(page, info.project.name);
    await capture(page, info, `facts-pay-panel-${theme}`);

    const direct = await page.goto("/jobs/9001");
    expect(direct?.headers()["cache-control"] ?? "").toContain("no-store");
    await expect(page.locator(".detail")).toContainText("₹24,00,000–₹36,00,000 a year, CTC");
    await expectWidth(page, info.project.name);
    await capture(page, info, `facts-pay-direct-${theme}`);

    await openFromList(page, "/jobs?q=BlackRock", /AI Scientist/, "AI Scientist");
    const note = page.locator(".suggested-experience .fact-note");
    await expect(note).toHaveText("Naukri24x7 suggested");
    await expect(note).toBeVisible();
    expect(await note.evaluate((element) => getComputedStyle(element).borderLeftWidth)).toBe("3px");
    expect(await note.getAttribute("aria-hidden")).toBeNull();
    await expect(page.locator(".suggested-years")).toHaveText("5–7 years");
    await expect(page.locator(".detail dt").filter({ hasText: /^Pay$/ })).toHaveCount(0);
    await expectWidth(page, info.project.name);
    await capture(page, info, `facts-suggested-panel-${theme}`);

    await page.goto("/jobs/9004");
    await expect(page.locator(".fact-note")).toHaveText("Naukri24x7 suggested");
    await expectWidth(page, info.project.name);
    await capture(page, info, `facts-suggested-direct-${theme}`);

    for (const [id, label, name] of [
      ["9009", "Experience not stated", "legacy-years"],
      ["9015", "0–1 years", "marked-years"],
      ["9024", "6 months", "exact-months"],
      ["9023", "18+ months", "minimum-months"],
      ["9022", "Up to 6 months", "maximum-months"],
      ["9021", "0 months", "zero-months"],
    ] as const) {
      await page.goto(`/jobs/${id}`);
      const detail = page.locator(".detail");
      const experience = detail.locator("dt:text-is('Experience') + dd");
      if (id === "9009") await expect(experience).toHaveCount(0);
      else await expect(experience).toHaveText(label);
      await expect(detail).not.toContainText("Naukri24x7 suggested");
      await expectWidth(page, info.project.name);
      if (id !== "9009") await experience.scrollIntoViewIfNeeded();
      await capture(page, info, `facts-${name}-${theme}`);
    }
  }

  await page.goto("/jobs/9015");
  await expect(page.locator(".detail")).toContainText("0–1 years");
  await expect(page.locator(".detail")).toContainText("₹25,000 a month");
  await expect(page.locator("dt").filter({ hasText: "Stipend" })).toBeVisible();
  await expect(page.locator(".detail")).not.toContainText("Naukri24x7 suggested");
  await expectWidth(page, info.project.name);
  await capture(page, info, "facts-stipend-direct");

  await page.goto("/jobs/9006");
  await expect(page.locator(".detail dt").filter({ hasText: /^Experience$/ })).toHaveCount(0);
  await expect(page.locator(".detail")).toContainText("USD 100000-120000");
  await expect(page.locator(".detail .fact-note")).toHaveText("Not converted to INR");
  await expect(page.locator(".detail")).not.toContainText("₹");
  await expectWidth(page, info.project.name);
  await capture(page, info, "facts-foreign-direct");

  await page.goto("/jobs/9010");
  await expect(page.locator(".detail")).toContainText("1–2 years");
  await expect(page.locator(".detail dt").filter({ hasText: /^Pay$/ })).toHaveCount(0);
  await expect(page.locator(".detail")).not.toContainText("9990001");

  await page.goto("/jobs/9002");
  await expect(page.locator(".detail")).toContainText("7+ years");
  await expect(page.locator(".detail")).toContainText("From ₹18,00,000 a year");
});
