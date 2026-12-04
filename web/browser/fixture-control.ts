import assert from "node:assert/strict";
import { setTimeout as delay } from "node:timers/promises";
import type { APIRequestContext } from "@playwright/test";

const ISOLATE_URL = "http://127.0.0.1:8799/isolate";
const BACKOFF_MS = [100, 200, 400] as const;

export async function isolateFixtures(request: Pick<APIRequestContext, "get">): Promise<void> {
  for (let attempt = 0; ; attempt++) {
    let response;
    try {
      response = await request.get(ISOLATE_URL, {
        headers: { Connection: "close" },
        failOnStatusCode: false,
        maxRedirects: 0,
        timeout: 10_000,
      });
    } catch (error) {
      // Playwright wraps Node's transport codes in its message before the call log.
      const message = error instanceof Error ? error.message.split("\n", 1)[0] ?? "" : "";
      const code = error instanceof Error && "code" in error ? error.code : undefined;
      const transient = code === "ECONNRESET" || code === "ECONNREFUSED" ||
        /\b(?:ECONNRESET|ECONNREFUSED|socket hang up)\b/i.test(message);
      const backoff = BACKOFF_MS[attempt];
      if (backoff === undefined || !transient) throw error;
      await delay(backoff);
      continue;
    }
    const status = response.status();
    assert.equal(status, 200, `Connected fixture reset returned HTTP ${status}`);
    return;
  }
}
