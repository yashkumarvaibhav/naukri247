import { expect, test } from "./ci-test.ts";
import { FIXTURE_PASSWORD, isolatedSession } from "./auth-fixture.ts";
import type { Page, TestInfo } from "@playwright/test";

// D-064: a signed-out /jobs/<id> shows title and company only. Signed-in rendering stays the full page.
test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Shared preview needs the isolated API with seeded jobs");

async function capture(page: Page, info: TestInfo, name: string): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true);
  await expect(page.locator("footer .footer-note")).toContainText("naukri24x7 is not affiliated with the companies listed.");
  const path = info.outputPath(`${name}-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: true });
  await info.attach(name, { path, contentType: "image/png" });
}

async function captureViewport(page: Page, info: TestInfo, name: string): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true);
  const path = info.outputPath(`${name}-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: false });
  await info.attach(name, { path, contentType: "image/png" });
}

const LEAKS = ["Bengaluru", "Hyderabad", "example.com/jobs/paypal", "Apply on the company", "About the job", "Role overview", "payment systems", "Platform Engineer", "Cisco", "US Only Engineer", "Sales Executive"];

test("signed-out share shows title and company, then sign-in returns to that job", async ({ page, context, request }, info) => {
  info.setTimeout(120_000);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);

  await page.goto("/jobs?q=paypal");
  await expect(page).toHaveURL(/\/signin\?/);
  expect(new URL(page.url()).searchParams.get("next")).toBe("/jobs?q=paypal");

  const forwarded = await page.request.get("/api/jobs/9001/preview");
  expect(forwarded.status()).toBe(404);
  expect((await forwarded.text()).includes("PayPal")).toBe(false);

  await page.goto("/jobs/9001");
  await expect(page).toHaveURL(/\/jobs\/9001$/);
  await expect(page.locator(".shared-preview")).toBeVisible();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Sr Software Engineer");
  await expect(page.locator(".shared-preview .meta")).toHaveText("PayPal");
  await expect(page.getByText("Sign in to save this job or track your application.")).toBeVisible();
  const signIn = page.getByRole("link", { name: "Sign in to see the full job and apply" });
  await expect(signIn).toHaveAttribute("href", "/signin?next=%2Fjobs%2F9001");
  await expect(page.locator('meta[name="robots"]')).toHaveAttribute("content", "noindex");
  await expect(page.locator('meta[property="og:title"]')).toHaveAttribute("content", "Sr Software Engineer");
  await expect(page.locator('meta[property="og:description"]')).toHaveAttribute("content", "PayPal");
  await expect(page.locator('meta[property="og:url"]')).toHaveAttribute("content", "http://127.0.0.1:4173/jobs/9001");
  await expect(page.locator(".detail, .cards .card")).toHaveCount(0);
  let html = await page.content();
  for (const forbidden of LEAKS) expect(html.includes(forbidden), forbidden).toBe(false);
  await capture(page, info, "shared-01-dark");
  await page.getByRole("button", { name: "Light theme" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Sr Software Engineer");
  await capture(page, info, "shared-02-light");

  const actor = await isolatedSession(page, request, "share-" + info.project.name);
  await page.goto("/jobs/9001");
  const apply = page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" });
  await expect(apply).toHaveAttribute("href", "https://example.com/jobs/paypal");
  await expect(page.locator(".shared-preview")).toHaveCount(0);
  await expect(page.locator('meta[property="og:title"]')).toHaveCount(0);

  await page.keyboard.press("Escape");
  await expect(page.locator("#job-panel")).toHaveCount(0);
  await page.locator(".account-menu summary").click();
  await page.getByRole("button", { name: "Sign out", exact: true }).click();
  await expect(page).toHaveURL(/\/signin/);

  const listFrom = "/jobs?q=paypal&page=2";
  await page.goto("/jobs/9001?from=" + encodeURIComponent(listFrom));
  await expect(page.locator(".shared-preview")).toBeVisible();
  html = await page.content();
  for (const forbidden of LEAKS) expect(html.includes(forbidden), forbidden).toBe(false);
  await page.getByRole("link", { name: "Sign in to see the full job and apply" }).click();
  await expect(page).toHaveURL(/\/signin\?next=%2Fjobs%2F9001%3Ffrom%3D%252Fjobs%253Fq%253Dpaypal%2526page%253D2$/);
  await page.getByLabel("Username or email").fill(actor.username);
  await page.getByLabel("Password", { exact: true }).fill(FIXTURE_PASSWORD);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/\/jobs\/9001\?from=%2Fjobs%3Fq%3Dpaypal%26page%3D2$/);
  await expect(page.locator("#job-panel-title")).toHaveText("Sr Software Engineer");
  await expect(page.locator(".shared-preview")).toHaveCount(0);
  await expect(page.locator("[data-copy-link]")).toHaveAttribute("data-copy-link", "http://127.0.0.1:4173/jobs/9001");
  await expect(apply).toHaveAttribute("href", "https://example.com/jobs/paypal");
  await expect(page.getByRole("link", { name: "Back to results" })).toHaveAttribute("href", "/jobs?q=paypal&page=2");
  if (info.project.name === "mobile-360") await expect(page.locator("#job-panel")).toBeFocused();
  await captureViewport(page, info, "shared-03-panel");
  await page.getByRole("link", { name: "Back to results" }).click();
  await expect(page).toHaveURL(/\/jobs\?q=paypal&page=2$/);
  await expect(page.locator("#job-panel")).toHaveCount(0);

  const signInWithoutContext = async (from: string) => {
    await context.clearCookies();
    await context.addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
    await page.goto("/jobs/9001?from=" + encodeURIComponent(from));
    await expect(page.locator(".shared-preview h1")).toHaveText("Sr Software Engineer");
    const signIn = page.getByRole("link", { name: "Sign in to see the full job and apply" });
    await expect(signIn).toHaveAttribute("href", "/signin?next=%2Fjobs%2F9001");
    await signIn.click();
    await page.getByLabel("Username or email").fill(actor.username);
    await page.getByLabel("Password", { exact: true }).fill(FIXTURE_PASSWORD);
    await page.getByRole("button", { name: "Sign in", exact: true }).click();
    await expect(page).toHaveURL(/\/jobs\/9001$/);
    await expect(page.locator("#job-panel-title")).toHaveText("Sr Software Engineer");
    await expect(page.locator("[data-panel-close]")).toHaveAttribute("href", "/jobs");
    await expect(page.locator(".shared-preview")).toHaveCount(0);
    expect(new URL(page.url()).searchParams.has("from")).toBe(false);
  };
  await signInWithoutContext("/profile");
  await signInWithoutContext("/jobs?q=" + "a".repeat(480));
  expect(page.url().includes("aaaa")).toBe(false);

  await context.clearCookies();
  for (const id of ["9025", "9026", "99999", "abc", "0"]) {
    const gone = await page.goto("/jobs/" + id);
    expect(gone?.status(), id).toBe(404);
    await expect(page.getByRole("heading", { name: "Job not found" })).toBeVisible();
    const body = await page.content();
    for (const forbidden of ["PayPal", "Sr Software Engineer", "US Only Engineer", "Sales Executive", "example.com", "Bengaluru"]) {
      expect(body.includes(forbidden), id + " " + forbidden).toBe(false);
    }
    await expect(page.locator(".shared-preview, .detail, .cards .card")).toHaveCount(0);
  }
  expect(errors).toEqual([]);
});
