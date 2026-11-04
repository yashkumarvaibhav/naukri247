import { expect, test } from "@playwright/test";
test.skip(process.env.NAUKRI247_ACCOUNT_CI === "1", "Missing-config evidence runs in the normal preview job");
test("missing API configuration stays calm and public jobs stay available", async ({ page, context }, info) => {
  await context.addCookies([{ name: "__Host-naukri247_session", value: "arbitrary-cookie-cannot-authenticate", domain: "127.0.0.1", path: "/", secure: true, httpOnly: true, sameSite: "Lax" }]);
  await page.goto("/accounts"); await expect(page.getByRole("heading", { name: "Sign-in is taking a break" })).toBeVisible();
  await expect(page.getByText("We can't reach our servers right now. You can still browse jobs.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Account & sessions" })).toHaveCount(0);
  const path = info.outputPath(`account-unavailable-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: true }); await info.attach("unavailable", { path, contentType: "image/png" });
  await page.goto("/jobs"); await expect(page.locator(".cards > .card")).toHaveCount(14);
});
