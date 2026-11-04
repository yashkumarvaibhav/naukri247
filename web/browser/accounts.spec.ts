import { expect, test } from "./ci-test.ts";
import type { Page, TestInfo } from "@playwright/test";
const connected = process.env.NAUKRI247_ACCOUNT_CI === "1";
test.skip(!connected, "Connected API job supplies ephemeral providers and Postgres");
async function capture(page: Page, info: TestInfo, name: string): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  await page.evaluate(() => window.scrollTo({ top: 0, behavior: "instant" }));
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
  const path = info.outputPath(`${name}-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: true }); await info.attach(name, { path, contentType: "image/png" });
}
test("real Worker → API email, username, sessions and signout", async ({ page, request }, info) => {
  const email = `browser-${info.project.name}@example.test`;
  const bootstrap = await page.request.get("/api/auth/bootstrap");
  expect(bootstrap.status(), "Worker must reach the real isolated API before rendering sign-in").toBe(200);
  await page.goto("/accounts"); await expect(page.getByRole("heading", { name: "Sign up or sign in" })).toBeVisible();
  await capture(page, info, "01-signin");
  await page.getByLabel("Email address").fill(email); await page.getByRole("button", { name: "Continue with email" }).click();
  await expect(page.getByRole("heading", { name: "Check your email" })).toBeVisible(); await capture(page, info, "02-code");
  const response = await request.get(`http://127.0.0.1:8799/mail?email=${encodeURIComponent(email)}`);
  const { code } = await response.json() as { code: string };
  for (let i = 0; i < 6; i++) await page.getByLabel(`Digit ${i + 1}`, { exact: true }).fill(code[i]!);
  await page.getByRole("button", { name: "Verify and continue" }).click();
  await expect(page.getByRole("heading", { name: "Choose your username" })).toBeVisible();
  await expect(page.getByText("Available ✓")).toBeVisible(); await capture(page, info, "03-username");
  await page.getByLabel("Username", { exact: true }).fill(info.project.name === "mobile-360" ? "member".repeat(5) : `member-${info.project.name}`);
  await page.getByRole("button", { name: "Choose username", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Account & sessions" })).toBeVisible();
  await expect(page.getByText("This session", { exact: true })).toBeVisible(); await capture(page, info, "04-sessions");
  await page.reload(); await expect(page.getByRole("heading", { name: "Account & sessions" })).toBeVisible();
  await page.getByRole("button", { name: "Sign out", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Sign up or sign in" })).toBeVisible();
  expect((await page.request.get("/api/auth/me")).status()).toBe(401);
});
test("real local OIDC redirects and verified Google account", async ({ page, request }, info) => {
  await request.get(`http://127.0.0.1:8799/configure?email=google-${info.project.name}@example.test&sub=google-${info.project.name}`);
  await page.goto("/accounts"); await page.getByRole("button", { name: "Continue with Google" }).click();
  await expect(page.getByRole("heading", { name: "Choose your username" })).toBeVisible();
  await page.getByLabel("Username", { exact: true }).fill(`google-${info.project.name}`);
  await page.getByRole("button", { name: "Choose username", exact: true }).click();
  await expect(page.getByText("Google linked · Email-code sign-in")).toBeVisible(); await capture(page, info, "05-google");
  await page.getByRole("button", { name: "Sign out this session", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Sign up or sign in" })).toBeVisible();
});
