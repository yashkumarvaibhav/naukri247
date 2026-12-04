import { isolateFixtures } from "./fixture-control.ts";
import { expect, test } from "./ci-test.ts";
const connected = process.env.NAUKRI247_ACCOUNT_CI === "1";
test.skip(!connected, "Connected API job supplies ephemeral providers and Postgres");

test("served loopback alias establishes canonical browser origin before Google state and safe job return", async ({ page, request }) => {
  await isolateFixtures(request);
  const canonical = "http://127.0.0.1:4173", alias = "http://localhost:4173";
  const destination = "/jobs/9001?from=%2Fjobs%3Fq%3Dpaypal";
  const path = "/signin?next=" + encodeURIComponent(destination);
  const response = await page.goto(alias + path);
  expect(response!.status()).toBe(200);
  await expect(page).toHaveURL(canonical + path);
  await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible();
  const cookies = await page.context().cookies();
  expect(cookies.some((cookie) => cookie.domain === "localhost")).toBe(false);
  expect(cookies.find((cookie) => cookie.name === "__Host-naukri247_preauth")?.domain).toBe("127.0.0.1");
  const denied = await request.post(alias + "/api/auth/google/start", { data: {}, headers: { Origin: alias }, maxRedirects: 0 });
  expect(denied.status()).toBe(403); expect(denied.headers()["location"]).toBeUndefined(); expect(denied.headers()["set-cookie"]).toBeUndefined();
  const boot = await request.get(alias + "/api/auth/bootstrap", { maxRedirects: 0 });
  expect(boot.status()).toBe(308); expect(boot.headers()["location"]).toBe(canonical + "/api/auth/bootstrap"); expect(boot.headers()["set-cookie"]).toBeUndefined();
  await request.get("http://127.0.0.1:8799/configure?email=alias@example.test&sub=alias-google");
  const state = await (await page.request.get("/api/auth/bootstrap")).json() as { csrf: string };
  const started = await page.request.post("/api/auth/google/start", { data: {}, headers: { Origin: canonical, "X-CSRF-Token": state.csrf } });
  expect(started.status()).toBe(200);
  const { url } = await started.json() as { url: string };
  expect(new URL(url).searchParams.get("redirect_uri")).toBe(canonical + "/api/auth/google/callback");
  const provider = await request.get(url, { maxRedirects: 0 }); expect(provider.status()).toBe(302);
  const callback = new URL(provider.headers()["location"]!);
  expect(callback.origin).toBe(canonical);
  // Deliberately arrive at the enabled alias with the provider's actual code/state. The Worker
  // forwards neither the callback nor its host-only cookie until the canonical GET is reached.
  const aliasCallback = await request.get(alias + callback.pathname + callback.search, { maxRedirects: 0 });
  expect(aliasCallback.status()).toBe(308); expect(aliasCallback.headers()["location"]).toBe(callback.href);
  expect(aliasCallback.headers()["set-cookie"]).toBeUndefined();
  await page.goto(alias + callback.pathname + callback.search);
  await expect(page.getByRole("heading", { name: "Finish your Google signup" })).toBeVisible();
  expect(new URL(page.url()).origin).toBe(canonical);
  await page.getByLabel("Username", { exact: true }).fill("alias.member"); await page.getByLabel("Full name", { exact: true }).fill("Alias Person");
  await page.getByRole("button", { name: "Continue", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Add two-step security" })).toBeVisible();
  await page.getByRole("button", { name: "Skip for now", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Complete your profile for personalized job matching" })).toBeVisible();
  await page.getByRole("button", { name: "Skip for now", exact: true }).click(); await expect(page).toHaveURL(canonical + destination);
  await expect(page.locator("#job-panel").getByRole("heading", { name: "Sr Software Engineer", exact: true })).toBeVisible();
  await page.goto(alias + "/signin?next=" + encodeURIComponent("https://evil.test/jobs"));
  await expect(page).toHaveURL(canonical + "/jobs");
});
