import assert from "node:assert/strict";
import { test } from "node:test";
import type { APIRequestContext, APIResponse } from "@playwright/test";
import { isolateFixtures } from "./fixture-control.ts";

function fixtureRequest(...outcomes: (number | Error)[]) {
  let calls = 0;
  const request: Pick<APIRequestContext, "get"> = {
    async get(url, options) {
      calls++;
      assert.equal(url, "http://127.0.0.1:8799/isolate");
      assert.equal(options?.headers?.Connection, "close");
      assert.equal(options?.failOnStatusCode, false);
      assert.equal(options?.maxRedirects, 0);
      const result = outcomes.shift();
      if (result instanceof Error) throw result;
      assert.notEqual(result, undefined, "unexpected fixture retry");
      return { status: () => result } as APIResponse;
    },
  };
  return { request, calls: () => calls };
}

test("retries only transport failures with a fresh connection", async () => {
  const fixture = fixtureRequest(
    new Error("apiRequestContext.get: socket hang up"),
    Object.assign(new Error("connect failed"), { code: "ECONNREFUSED" }),
    new Error("apiRequestContext.get: read ECONNRESET\nCall log:"),
    200,
  );
  await isolateFixtures(fixture.request);
  assert.equal(fixture.calls(), 4);
});

test("persistent connection failures surface after four attempts", async () => {
  const reset = new Error("apiRequestContext.get: socket hang up (ECONNRESET)");
  const fixture = fixtureRequest(reset, reset, reset, reset);
  await assert.rejects(isolateFixtures(fixture.request), error => error === reset);
  assert.equal(fixture.calls(), 4);
});

test("HTTP responses, timeouts and assertions fail immediately", async () => {
  for (const status of [302, 500, 503]) {
    const fixture = fixtureRequest(status, 200);
    await assert.rejects(isolateFixtures(fixture.request), new RegExp(String(status)));
    assert.equal(fixture.calls(), 1);
  }
  for (const error of [new Error("request timed out"), new assert.AssertionError({ message: "fixture assertion" })]) {
    const fixture = fixtureRequest(error, 200);
    await assert.rejects(isolateFixtures(fixture.request), caught => caught === error);
    assert.equal(fixture.calls(), 1);
  }
});
