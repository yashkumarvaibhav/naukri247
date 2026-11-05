import { expect, test } from "./ci-test.ts";
test.skip(process.env.NAUKRI247_ACCOUNT_CI === "1", "Runs without a configured/reachable API");
test("missing or stopped API fails closed without exposing job data", async ({ page, context }, info) => {
  if (!process.env.NAUKRI247_OUTAGE_STORAGE) await context.addCookies([{ name: "__Host-naukri247_session", value: "arbitrary-cookie-cannot-authenticate", domain: "127.0.0.1", path: "/", secure: true, httpOnly: true, sameSite: "Lax" }]);
  else expect((await context.cookies()).some((cookie) => cookie.name === "__Host-naukri247_session")).toBe(true);
  for (const path of ["/jobs?q=paypal", "/jobs/soft-paypal", "/profile"]) {
    const response = await page.request.get(path, { maxRedirects: 0 });
    expect(response.status()).toBe(303); expect(await response.text()).toBe("");
    expect(response.headers().location).toContain("/signin?"); expect(response.headers()["cache-control"]).toContain("no-store");
  }
  await page.goto("/jobs"); await expect(page).toHaveURL(/\/signin\?/);
  await expect(page.getByRole("heading", { name: "Sign-in is taking a break" })).toBeVisible();
  await expect(page.getByText("We can't reach our servers right now. Please try again in a moment. Sign-in is needed to see jobs.")).toBeVisible();
  await expect(page.locator(".cards .card")).toHaveCount(0);
  const path = info.outputPath(`account-unavailable-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: true }); await info.attach("unavailable", { path, contentType: "image/png" });
  await page.goto("/"); const html = await page.content();
  for (const forbidden of ["PayPal", "BlackRock", "RTL Design Engineer", "soft-paypal", "example.com/jobs/paypal"]) expect(html.includes(forbidden)).toBe(false);
});
