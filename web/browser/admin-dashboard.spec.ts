import { isolateFixtures } from "./fixture-control.ts";
import { isolatedSession } from "./auth-fixture.ts";
import { expect, test } from "./ci-test.ts";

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

test("an ordinary account sees no owner metrics", async ({ page, request }, info) => {
  test.skip(!live, "Needs the connected API");
  await isolatedSession(page, request, "admin-ordinary-" + info.project.name);
  const response = await page.goto("/admin");
  expect(response?.status()).toBe(403);
  expect(response?.headers()["cache-control"]).toBe("private, no-store");
  await expect(page.getByRole("heading", { name: "This page isn't available" })).toBeVisible();
  await expect(page.locator("main")).not.toContainText("Sign-in activity");
  await expect(page.locator("main")).not.toContainText("Published jobs");
  await expect(page.locator("main")).not.toContainText("Owner");
});

test("the owner dashboard fits both themes at the project width", async ({ page, request }, info) => {
  test.setTimeout(60_000);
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
    await expect(page.getByRole("article", { name: "Published jobs" }).locator(".kpi-value")).toHaveText("24");
    await expect(page.getByRole("article", { name: "Companies tracked" }).locator(".kpi-value")).toHaveText("7");
    const legend = page.getByRole("list", { name: "Tracked boards by hiring system" });
    await expect(legend).toContainText("Greenhouse");
    await expect(legend).toContainText("4");
    const total = await legend.getAttribute("data-board-total");
    const counts = await legend.locator("[data-boards]").evaluateAll((items) => items.reduce((sum, item) => sum + Number(item.getAttribute("data-boards")), 0));
    expect(String(counts)).toBe(total);
    expect(total).toBe("9");
    await expect(page.locator("main")).not.toContainText("PayPal");
    await expect(page.locator("main")).not.toContainText("@");
    await page.evaluate(() => document.fonts.ready);
    const overflow = await page.evaluate(() =>
      [document.documentElement, document.body, ...document.querySelectorAll<HTMLElement>(".owner-dashboard, .owner-kpis, .signup-chart, .owner-boards")]
        .filter((element) => element.scrollWidth > element.clientWidth + 1)
        .map((element) => element.className || element.tagName));
    expect(overflow, `${theme} ${info.project.name}`).toEqual([]);
    await page.screenshot({ path: info.outputPath(`admin-dashboard-${theme}-${info.project.name}.png`), fullPage: true, animations: "disabled" });
  }
});
