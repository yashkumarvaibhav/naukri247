import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
test.skip(process.env.NAUKRI247_OUTAGE_SETUP !== "1", "Separate setup before stopping the isolated API");
test("save only an actually validated session for the stopped-backend test", async ({ page, context, request }) => {
  await isolatedSession(page, request, "outage-session");
  await page.goto("/jobs"); await expect(page.locator(".cards > .card")).toHaveCount(14);
  expect((await page.request.get("/api/auth/me")).status()).toBe(200);
  await context.storageState({ path: process.env.NAUKRI247_OUTAGE_SAVE! });
});
