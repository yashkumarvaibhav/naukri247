import { expect, test } from "./ci-test.ts";

const live = process.env.NAUKRI247_ACCOUNT_CI === "1";
const control = "http://127.0.0.1:8799";

type Counts = { enabled: boolean; beats: number; canaryDays: number; counted: number };
type Canary = Counts & { token: string; csrf: string };

test("a broken activity route cannot certify a day the database probe can still run", async ({ page, context, request }) => {
  test.skip(!live, "Needs the connected API");
  try {
    const enabled = await request.get(`${control}/usage-collection?enabled=true`);
    expect(enabled.status()).toBe(200);
    const brokenResponse = await request.get(`${control}/usage-route?origin=${encodeURIComponent("http://127.0.0.1:8799")}`);
    expect(brokenResponse.status()).toBe(200);
    const broken = (await brokenResponse.json()) as Counts & { probeOk: boolean; delivered: boolean };
    expect(broken.probeOk, JSON.stringify(broken)).toBe(true);
    expect(broken.delivered, JSON.stringify(broken)).toBe(false);

    const prepared = await request.get(`${control}/usage-canary`);
    expect(prepared.status()).toBe(200);
    const session = (await prepared.json()) as Canary;
    expect(session.enabled).toBe(true);
    expect(session.token).toHaveLength(43);
    await context.addCookies([{
      name: "__Host-naukri247_session",
      value: session.token,
      domain: "127.0.0.1",
      path: "/",
      secure: true,
      httpOnly: true,
      sameSite: "Lax",
    }]);
    await page.goto("/privacy", { waitUntil: "domcontentloaded" });
    const status = await page.evaluate(async (csrf: string) => {
      const response = await fetch("/api/account/usage-activity", {
        method: "POST",
        credentials: "same-origin",
        cache: "no-store",
        headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
        body: "{}",
      });
      return response.status;
    }, session.csrf);
    expect(status).toBe(204);
    const afterResponse = await request.get(`${control}/usage-counts`);
    expect(afterResponse.status()).toBe(200);
    const after = (await afterResponse.json()) as Counts;
    expect(after.canaryDays, JSON.stringify(after)).toBeGreaterThan(0);
    expect(after.counted, JSON.stringify(after)).toBe(0);
    expect(after.beats, JSON.stringify(after)).toBeGreaterThan(session.beats);
  } finally {
    await context.clearCookies();
    await request.get(`${control}/usage-collection?enabled=false`);
  }
});
