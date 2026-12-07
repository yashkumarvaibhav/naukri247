import { expect, test } from "./ci-test.ts";

const live = process.env.NAUKRI247_ACCOUNT_CI === "1";
const control = "http://127.0.0.1:8799";

type RouteProof = {
  probeOk: boolean;
  delivered: boolean;
  beats: number;
  canaryDays: number;
  counted: number;
};

test("a broken activity route cannot certify a day the database probe can still run", async ({ request }) => {
  test.skip(!live, "Needs the connected API");
  const enabled = await request.get(`${control}/usage-collection?enabled=true`);
  expect(enabled.status()).toBe(200);
  try {
    const brokenResponse = await request.get(`${control}/usage-route?origin=${encodeURIComponent("http://127.0.0.1:8799")}`);
    expect(brokenResponse.status()).toBe(200);
    const broken = (await brokenResponse.json()) as RouteProof;
    expect(broken.probeOk).toBe(true);
    expect(broken.delivered).toBe(false);

    const healthyResponse = await request.get(`${control}/usage-route?origin=${encodeURIComponent("http://127.0.0.1:4173")}`);
    expect(healthyResponse.status()).toBe(200);
    const healthy = (await healthyResponse.json()) as RouteProof;
    expect(healthy.probeOk, JSON.stringify(healthy)).toBe(true);
    expect(healthy.delivered, JSON.stringify(healthy)).toBe(true);
    expect(healthy.canaryDays).toBeGreaterThan(0);
    expect(healthy.counted).toBe(0);
    expect(healthy.beats).toBeGreaterThan(broken.beats);
  } finally {
    await request.get(`${control}/usage-collection?enabled=false`);
  }
});
