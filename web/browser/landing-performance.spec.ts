import { mkdir, writeFile } from "node:fs/promises";
import { dirname } from "node:path";
import { expect, onlyLoopback, test } from "./ci-test.ts";

test("sample cold mobile homepage LCP in the production Worker", async ({ browser }, info) => {
  test.skip(process.env.NAUKRI247_LANDING_PERF !== "1" || info.project.name !== "mobile-360", "Dedicated production build run");
  test.setTimeout(90_000);
  const origin = "http://127.0.0.1:4173";
  const viewport = { width: 360, height: 800 };
  const mobile = { viewport, deviceScaleFactor: 2, isMobile: true, hasTouch: true };
  const cpuRate = 4;
  const network = { offline: false, latency: 150, downloadThroughput: 200_000, uploadThroughput: 93_750 };
  const samples = [];

  for (let run = 0; run < 5; run++) {
    const context = await browser.newContext({ ...mobile, baseURL: origin });
    try {
      await onlyLoopback(context);
      const page = await context.newPage();
      const session = await context.newCDPSession(page);
      await session.send("Emulation.setCPUThrottlingRate", { rate: cpuRate });
      await session.send("Network.enable");
      await session.send("Network.setCacheDisabled", { cacheDisabled: true });
      await session.send("Network.emulateNetworkConditions", network);
      const response = await page.goto("/");
      expect(response?.status()).toBe(200);
      await expect(page.getByRole("group", { name: "Job catalog totals" }).locator("[data-catalog-jobs-label]")).toHaveText("Live job totals are temporarily unavailable.");
      await page.evaluate(async () => {
        await document.fonts.ready;
        await new Promise<void>((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve())));
      });
      const sample = await page.evaluate(async () => {
        const lcp = await new Promise<PerformanceEntry | null>((resolve) => {
          if (!PerformanceObserver.supportedEntryTypes.includes("largest-contentful-paint")) {
            resolve(null);
            return;
          }
          const observer = new PerformanceObserver((list) => {
            clearTimeout(timeout);
            observer.disconnect();
            resolve(list.getEntries().at(-1) ?? null);
          });
          const timeout = setTimeout(() => { observer.disconnect(); resolve(null); }, 1500);
          observer.observe({ type: "largest-contentful-paint", buffered: true });
        });
        const nav = performance.getEntriesByType("navigation")[0] as PerformanceNavigationTiming;
        return { lcpMs: lcp?.startTime ?? null, ttfbMs: nav.responseStart, htmlDecodedBytes: nav.decodedBodySize };
      });
      samples.push(sample);
    } finally {
      await context.close();
    }
  }

  const readings = samples.flatMap(({ lcpMs }) => lcpMs === null ? [] : [lcpMs]).sort((a, b) => a - b);
  const result = {
    chromium: browser.version(), cpuRate, network, mobile,
    server: "production Worker preview on loopback, empty release fallback, no API",
    samples, medianLcpMs: readings.length === samples.length ? readings[2] : null,
  };
  const path = info.outputPath("landing-performance.json");
  await mkdir(dirname(path), { recursive: true });
  await writeFile(path, JSON.stringify(result, null, 2) + "\n");
  console.log("Landing performance " + JSON.stringify(result));
  if (result.medianLcpMs === null) test.info().annotations.push({ type: "measurement", description: "LCP unavailable in this browser run" });
});
