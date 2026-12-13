import { isolateFixtures } from "./fixture-control.ts";
import { expect } from "./ci-test.ts";
import type { APIRequestContext, Page } from "@playwright/test";
export const FIXTURE_PASSWORD = "River lanterns in November 2026";
export async function isolatedSession(page: Page, request: APIRequestContext, label: string, acknowledge = true): Promise<{ email: string; username: string }> {
  await isolateFixtures(request);
  const username = label.toLowerCase().replace(/[^a-z0-9._-]/g, "").slice(0, 30), email = username + "@example.test";
  await page.goto("/signin"); await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible();
  const boot = await (await page.request.get("/api/auth/bootstrap")).json() as { csrf: string };
  let csrf = boot.csrf;
  async function post(path: string, data: object): Promise<Record<string, unknown>> {
    const response = await page.request.post(path, { data, headers: { Origin: "http://127.0.0.1:4173", "X-CSRF-Token": csrf } });
    expect(response.status()).toBe(200); const result = await response.json() as Record<string, unknown>;
    if (typeof result.csrf === "string") csrf = result.csrf; return result;
  }
  const flow = await post("/api/auth/signup/username", { username }); const flowId = flow.flowId;
  await post("/api/auth/signup/credentials", { accepted: true, flowId, fullName: "Browse Fixture", email, password: FIXTURE_PASSWORD, confirmation: FIXTURE_PASSWORD });
  const { code } = await (await request.get("http://127.0.0.1:8799/mail?email=" + encodeURIComponent(email))).json() as { code: string };
  await post("/api/auth/flow/verify", { flowId, code }); await post("/api/auth/signup/totp/skip", { flowId });
  if (acknowledge) await post("/api/account/profile-prompt", {});
  return { email, username };
}
