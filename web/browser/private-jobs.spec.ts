import { expect, test, onlyLoopback } from "./ci-test.ts";
import { isolatedSession, FIXTURE_PASSWORD } from "./auth-fixture.ts";
test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1", "Uses the real isolated account API");
test("server session gates jobs, onboarding, intended paths, revocation and expiry", async ({ page, context, request, browser }, info) => {
  await page.goto("/"); let html = await page.content();
  for (const forbidden of ["PayPal", "BlackRock", "RTL Design Engineer", "soft-paypal", "example.com/jobs/paypal"]) expect(html.includes(forbidden)).toBe(false);
  await page.goto("/jobs?q=paypal&field=software_it"); await expect(page).toHaveURL(/\/signin\?/);
  expect(new URL(page.url()).searchParams.get("next")).toBe("/jobs?q=paypal&field=software_it");
  await context.addCookies([{ name: "__Host-naukri247_session", value: "arbitrary-cookie", domain: "127.0.0.1", path: "/", secure: true, httpOnly: true, sameSite: "Lax" }]);
  expect((await page.request.get("/jobs/9001", { maxRedirects: 0 })).status()).toBe(303);
  const actor = await isolatedSession(page, request, "private-" + info.project.name, false);
  const pending = await page.request.get("/jobs?q=paypal&field=software_it", { maxRedirects: 0 });
  expect(pending.status()).toBe(303); expect(pending.headers().location).toContain("/accounts/welcome?");
  const jobPending = await page.request.get("/jobs/9001", { maxRedirects: 0 });
  expect(jobPending.status()).toBe(303);
  const welcome = new URL(jobPending.headers().location!, "http://127.0.0.1:4173");
  expect(welcome.pathname).toBe("/accounts/welcome");
  expect(welcome.searchParams.get("next")).toBe("/jobs/9001");
  expect(await jobPending.text()).toBe("");
  await page.goto(pending.headers().location!); await expect(page.getByRole("heading", { name: "Complete your profile for personalized job matching" })).toBeVisible();
  await page.getByRole("button", { name: "Skip for now", exact: true }).click(); await expect(page).toHaveURL(/\/jobs\?q=paypal&field=software_it$/);
  await expect(page.locator(".cards > .card")).toHaveCount(1); await expect(page.locator(".cards")).toContainText("PayPal");
  await page.goto("/jobs/9001"); await expect(page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" })).toHaveAttribute("href", "https://example.com/jobs/paypal");
  await page.goto("/signin?next=https%3A%2F%2Fevil.test%2Fjobs"); await expect(page).toHaveURL(/127\.0\.0\.1:4173\/jobs$/);
  for (const alternate of ["/api/jobs", "/snapshot.json", "/data/preview-snapshot.json", "/fixtures/preview-snapshot.json", "/assets/preview-snapshot.json", "/data/preview-snapshot.json?raw", "/@id/__x00__virtual:naukri247/snapshot", "/@fs" + process.cwd() + "/data/preview-snapshot.json"]) {
    const response = await page.request.get(alternate); html = await response.text();
    expect(response.status(), alternate).not.toBe(200); expect(html.includes("example.com/jobs/paypal")).toBe(false); expect(html.includes("Sr Software Engineer")).toBe(false);
  }
  const live = await context.storageState();
  for (const status of ["locked", "deleting"]) {
    expect((await request.get("http://127.0.0.1:8799/status?email=" + encodeURIComponent(actor.email) + "&status=" + status)).status()).toBe(200);
    const blocked = await browser.newContext({ storageState: live }); await onlyLoopback(blocked);
    const denied = await blocked.newPage(); await denied.goto("http://127.0.0.1:4173/jobs/9001");
    await expect(denied).toHaveURL(/\/signin\?/); await expect(denied.locator(".detail,.cards .card")).toHaveCount(0); await blocked.close();
  }
  await request.get("http://127.0.0.1:8799/status?email=" + encodeURIComponent(actor.email) + "&status=active");
  const stale = await context.storageState(); const other = await browser.newContext({ storageState: stale });
  await onlyLoopback(other);
  const oldPage = await other.newPage(); await oldPage.goto("http://127.0.0.1:4173/jobs/9001"); await expect(oldPage.locator(".detail")).toBeVisible(); await oldPage.goto("http://127.0.0.1:4173/");
  const me = await (await page.request.get("/api/auth/me")).json() as { csrf: string };
  expect((await page.request.post("/api/auth/signout", { data: {}, headers: { Origin: "http://127.0.0.1:4173", "X-CSRF-Token": me.csrf } })).status()).toBe(200);
  await oldPage.goBack(); await expect(oldPage).toHaveURL(/\/signin\?/); await expect(oldPage.locator(".detail")).toHaveCount(0); await other.close();
  await page.goto("/signin"); await page.getByLabel("Username or email").fill(actor.username); await page.getByLabel("Password", { exact: true }).fill(FIXTURE_PASSWORD); await page.getByRole("button", { name: "Sign in", exact: true }).click(); await expect(page).toHaveURL(/\/jobs$/);
  // Freeze the signed-in cookies before advancing. No page can update this copy in flight.
  const signedIn = await context.storageState();
  await page.close();
  await request.get("http://127.0.0.1:8799/advance?seconds=2678400");
  const expired = await browser.newContext({ storageState: signedIn, baseURL: "http://127.0.0.1:4173" });
  await onlyLoopback(expired);
  const expiredPage = await expired.newPage();
  await expiredPage.goto("/jobs/9001"); await expect(expiredPage).toHaveURL(/\/signin\?/);
  expect(new URL(expiredPage.url()).searchParams.get("next")).toBe("/jobs/9001");
  await expect(expiredPage.locator(".shared-preview, .detail, .cards .card")).toHaveCount(0);
  await expiredPage.goto("/jobs"); await expect(expiredPage).toHaveURL(/\/signin\?/); await expect(expiredPage.locator(".cards .card")).toHaveCount(0);
  await expired.close();
});
