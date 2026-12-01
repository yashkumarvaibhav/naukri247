import { test } from "node:test";
import assert from "node:assert/strict";
import { forwardAccount, readApi } from "./accounts.ts";

test("missing or malformed API is calm and cannot authenticate", async () => {
  for (const origin of [undefined, "http://evil.test", "https://u:p@evil.test", "https://api.test/path"]) {
    const response = await forwardAccount(new Request("https://naukri247.tech/api/auth/bootstrap", { headers: { cookie: "__Host-naukri247_session=anything" } }), { NAUKRI247_API_ORIGIN: origin });
    assert.equal(response.status, 503); assert.equal(response.headers.has("set-cookie"), false);
  }
});
test("fixed upstream strips forged proxy headers and relays cookies without caching", async () => {
  let observed: RequestInit | undefined;
  const response = await forwardAccount(new Request("https://naukri247.tech/api/auth/password", {
    method: "POST", body: JSON.stringify({ email: "a@example.test" }), headers: { origin: "https://evil.test", "x-csrf-token": "wrong", "x-forwarded-for": "1.2.3.4", "x-naukri247-client-ip": "1.2.3.4", "cf-connecting-ip": "1.2.3.4" },
  }), { NAUKRI247_API_ORIGIN: "https://fixed-api.test", NAUKRI247_GATEWAY_KEY: "ephemeral-ci-boundary" }, async (url, init) => {
    assert.equal(String(url), "https://fixed-api.test/api/auth/password"); observed = init;
    return new Response("{}", { headers: { "set-cookie": "__Host-naukri247_preauth=sample; Secure; HttpOnly; Path=/; SameSite=Lax" } });
  });
  const headers = new Headers(observed!.headers); assert.equal(headers.get("origin"), "https://evil.test");
  assert.equal(headers.get("x-csrf-token"), "wrong"); assert.equal(headers.has("x-forwarded-for"), false); assert.equal(headers.has("x-naukri247-client-ip"), false);
  assert.equal(response.headers.get("cache-control"), "private, no-store"); assert.equal(response.headers.getSetCookie().length, 1);
});
test("public job preview is gateway-only and is not a browser route", async () => {
  assert.equal((await forwardAccount(new Request("https://naukri247.tech/api/jobs/9001/preview", { headers: { cookie: "__Host-naukri247_session=secret" } }), { NAUKRI247_API_ORIGIN: "https://api.test" }, async () => { throw new Error("must not forward"); })).status, 404);
  let cookie: string | null = "unset";
  const preview = await readApi(new Request("https://naukri247.tech/jobs/9001", { headers: { cookie: "__Host-naukri247_session=secret" } }), { NAUKRI247_API_ORIGIN: "https://api.test", NAUKRI247_GATEWAY_KEY: "ephemeral-ci-boundary" }, async (_url, init) => {
    cookie = new Headers(init?.headers).get("cookie");
    return Response.json({ title: "T", company: "C" });
  }, "/api/jobs/9001/preview");
  assert.equal(preview?.status, 200);
  assert.equal(cookie, null);
  const detail = await readApi(new Request("https://naukri247.tech/jobs/9001", { headers: { cookie: "__Host-naukri247_session=secret" } }), { NAUKRI247_API_ORIGIN: "https://api.test" }, async (_url, init) => {
    cookie = new Headers(init?.headers).get("cookie");
    return Response.json({});
  }, "/api/jobs/9001");
  assert.equal(detail?.status, 200);
  assert.match(cookie ?? "", /secret/);
});
test("unknown API routes never forward and callback failures land calmly", async () => {
  assert.equal((await forwardAccount(new Request("https://naukri247.tech/api/test/mail"), {})).status, 404);
  const r = await forwardAccount(new Request("https://naukri247.tech/api/auth/google/callback?code=secret"), {});
  assert.equal(r.status, 303); assert.equal(r.headers.get("location"), "/signin?notice=unavailable");
});
test("unreachable upstream cannot authenticate an arbitrary cookie", async () => {
  const r = await forwardAccount(new Request("https://naukri247.tech/api/auth/bootstrap", { headers: { cookie: "__Host-naukri247_session=forged" } }), { NAUKRI247_API_ORIGIN: "https://fixed-api.test" }, async () => { throw new Error("offline"); });
  assert.equal(r.status, 503); assert.equal(r.headers.has("set-cookie"), false); assert.deepEqual(await r.json(), { code: "unavailable" });
});
test("superseded passwordless entry points never forward", async () => {
  for (const route of ["request", "verify"]) {
    const response = await forwardAccount(new Request(`https://naukri247.tech/api/auth/email/${route}`, { method: "POST", body: "{}" }), { NAUKRI247_API_ORIGIN: "https://fixed-api.test" }, async () => { throw new Error("must not forward"); });
    assert.equal(response.status, 404);
  }
});

test("direct API forwarding refuses alias mutations and canonicalizes callback before upstream", async () => {
  let calls = 0;
  const upstream: typeof fetch = async () => { calls++; return Response.json({}); };
  const env = { NAUKRI247_API_ORIGIN: "https://api.test" };
  const mutation = await forwardAccount(new Request("https://www.naukri247.tech/api/auth/signup/username", { method: "POST", body: "{}" }), env, upstream);
  assert.equal(mutation.status, 403); assert.equal(mutation.headers.has("location"), false);
  const callback = await forwardAccount(new Request("https://preview.example.workers.dev/api/auth/google/callback?code=fixture&state=fixture"), env, upstream);
  assert.equal(callback.status, 308); assert.equal(callback.headers.get("location"), "https://naukri247.tech/api/auth/google/callback?code=fixture&state=fixture");
  assert.equal(callback.headers.has("set-cookie"), false); assert.equal(calls, 0);
});
