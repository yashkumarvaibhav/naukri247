import { expect, onlyLoopback, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import { PROFILE, saveProfile } from "./profile-fixture.ts";
import type { APIRequestContext, Browser, BrowserContextOptions, Page, TestInfo } from "@playwright/test";

test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1", "Requires isolated connected API");
const ORIGIN = "http://127.0.0.1:4173", ALERTS = "/api/account/email-alerts";

/** A signed-in person with alerts on, and the link from a mail to that person. */
async function subscribed(page: Page, request: APIRequestContext, label: string): Promise<string> {
  const { email } = await isolatedSession(page, request, label);
  await saveProfile(page, { ...PROFILE, preferences: { ...PROFILE.preferences, roles: ["backend"] } });
  const { csrf } = await (await page.request.get("/api/auth/me")).json() as { csrf: string };
  const on = await page.request.put(ALERTS, { data: { enabled: true }, headers: { Origin: ORIGIN, "X-CSRF-Token": csrf } });
  expect(on.status()).toBe(200);
  const { url } = await (await request.get("http://127.0.0.1:8799/alert-link?email=" + encodeURIComponent(email))).json() as { url: string };
  expect(url).toMatch(/^http:\/\/127\.0\.0\.1:4173\/alerts\/off\?key=[A-Za-z0-9_-]{60}$/);
  return url;
}
const enabled = async (page: Page): Promise<boolean> => (await (await page.request.get(ALERTS)).json() as { enabled: boolean }).enabled;

/** Another browser, without the person's session. */
async function stranger(browser: Browser, options: BrowserContextOptions = {}): Promise<Page> {
  const context = await browser.newContext({ baseURL: ORIGIN, viewport: { width: 360, height: 800 }, ...options });
  await onlyLoopback(context);
  return context.newPage();
}

const widthOf = (info: TestInfo): number => info.project.name === "mobile-360" ? 360 : 640;
async function capture(page: Page, info: TestInfo, name: string): Promise<void> {
  const width = widthOf(info);
  await page.setViewportSize({ width, height: 800 });
  for (const theme of ["dark", "light"]) {
    await page.locator("html").evaluate((html, value) => html.setAttribute("data-theme", value), theme);
    await page.evaluate(() => document.fonts.ready);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await page.screenshot({ path: info.outputPath(`branded-page-${name}-${width}-${theme}.png`), fullPage: true });
  }
}

test("a scanner that only opens the link changes nothing, the page itself does", async ({ page, request, browser }, info) => {
  const link = await subscribed(page, request, `off-${info.project.name}`);
  for (let i = 0; i < 2; i++) expect((await request.get(link)).status()).toBe(200);
  expect((await request.head(link)).status()).toBe(200);
  expect(await enabled(page)).toBe(true);

  const visitor = await stranger(browser);
  const sent: string[] = [], referers: string[] = [];
  visitor.on("request", (seen) => {
    if (seen.method() === "POST") sent.push(new URL(seen.url()).pathname);
    const referer = seen.headers()["referer"];
    if (referer) referers.push(referer);
  });
  await visitor.goto(link);
  await expect(visitor.getByRole("heading", { name: "Job alerts are off" })).toBeVisible();
  expect(await enabled(page)).toBe(false);
  await capture(visitor, info, "off");

  await visitor.getByRole("button", { name: "Turn them on again" }).click();
  const on = visitor.getByRole("heading", { name: "Job alerts are on" });
  await expect(on).toBeVisible();
  await expect(on).toBeFocused();
  expect(await enabled(page)).toBe(true);
  await capture(visitor, info, "on");

  // A reload asks again instead of undoing the choice.
  await visitor.reload();
  await expect(visitor.getByRole("heading", { name: "Turn off job alerts?" })).toBeVisible();
  await visitor.waitForTimeout(500);
  expect(sent).toEqual(["/alerts/off", "/alerts/off"]);
  expect(await enabled(page)).toBe(true);
  expect(referers.filter((value) => value !== ORIGIN + "/")).toEqual([]);
  expect(await visitor.context().cookies()).toEqual(expect.not.arrayContaining([expect.objectContaining({ name: "__Host-naukri247_session" })]));

  // The link works a second time.
  const again = await stranger(browser);
  await again.goto(link);
  await expect(again.getByRole("heading", { name: "Job alerts are off" })).toBeVisible();
  expect(await enabled(page)).toBe(false);
  await visitor.context().close(); await again.context().close();
});

test("without script a button turns alerts off and on", async ({ page, request, browser }, info) => {
  const link = await subscribed(page, request, `plain-${info.project.name}`);
  const visitor = await stranger(browser, { javaScriptEnabled: false });
  await visitor.goto(link);
  await expect(visitor.getByRole("heading", { name: "Turn off job alerts?" })).toBeVisible();
  expect(await enabled(page)).toBe(true);
  await visitor.setViewportSize({ width: widthOf(info), height: 800 });
  await visitor.screenshot({ path: info.outputPath(`branded-page-without-script-${widthOf(info)}-dark.png`), fullPage: true });
  await visitor.getByRole("button", { name: "Turn off job alerts" }).click();
  await expect(visitor.getByRole("heading", { name: "Job alerts are off" })).toBeVisible();
  expect(await enabled(page)).toBe(false);
  await visitor.getByRole("button", { name: "Turn them on again" }).click();
  await expect(visitor.getByRole("heading", { name: "Job alerts are on" })).toBeVisible();
  expect(await enabled(page)).toBe(true);
  await visitor.context().close();
});

test("the mail provider's one-click request works without cookies or origin", async ({ page, request }, info) => {
  const link = await subscribed(page, request, `click-${info.project.name}`);
  const answer = await request.post(link, { form: { "List-Unsubscribe": "One-Click" }, maxRedirects: 0 });
  expect(answer.status()).toBe(200);
  expect(await enabled(page)).toBe(false);
});

test("old and changed links show one calm page, a lost connection offers another try", async ({ page, request, browser }, info) => {
  const link = await subscribed(page, request, `old-${info.project.name}`);
  const visitor = await stranger(browser);
  const wrong = visitor.getByRole("heading", { name: "This link doesn’t work" });
  await visitor.goto(link.slice(0, -1) + (link.endsWith("A") ? "B" : "A"));
  await expect(wrong).toBeVisible();
  const text = await visitor.locator("main").innerText();
  await expect(visitor.getByRole("link", { name: "Account settings" })).toHaveAttribute("href", "/accounts?next=%2Faccounts");
  await capture(visitor, info, "wrong-link");
  expect(await enabled(page)).toBe(true);

  await visitor.route("**/alerts/off?*", (route) => route.request().method() === "POST" ? route.abort() : route.continue());
  await visitor.goto(link);
  await expect(visitor.getByRole("heading", { name: "That didn’t go through" })).toBeVisible();
  await capture(visitor, info, "try-again");
  await visitor.unroute("**/alerts/off?*");
  await visitor.getByRole("button", { name: "Try again" }).click();
  await expect(visitor.getByRole("heading", { name: "Job alerts are off" })).toBeVisible();
  expect(await enabled(page)).toBe(false);

  await request.get(`http://127.0.0.1:8799/advance?seconds=${60 * 86400}`);
  await visitor.goto("/");
  await visitor.goto(link);
  await expect(wrong).toBeVisible();
  expect(await visitor.locator("main").innerText()).toBe(text);
  await visitor.context().close();
});
