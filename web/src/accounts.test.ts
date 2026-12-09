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

test("matching is a private same-origin POST with an unchanged JSON body", async () => {
  const origin = "https://naukri247.tech";
  const path = "/api/matching/jobs";
  const env = { NAUKRI247_API_ORIGIN: "https://api.test", NAUKRI247_GATEWAY_KEY: "fixture" };
  const body = JSON.stringify({ filters: { locations: ["Pune"] }, cursor: "fixture-cursor" });
  const headers = { origin, cookie: "__Host-naukri247_session=fixture", "x-csrf-token": "fixture-token", "content-type": "application/json" };
  let calls = 0;
  const upstream: typeof fetch = async (url, init) => {
    calls++;
    assert.equal(String(url), "https://api.test" + path);
    assert.equal(init?.method, "POST");
    const sent = new Headers(init.headers);
    for (const [key, value] of Object.entries(headers)) assert.equal(sent.get(key), value);
    assert.equal(sent.get("x-naukri247-gateway"), "fixture");
    assert.equal(new TextDecoder().decode(init.body), body);
    return Response.json({ code: "too_many_searches" }, { status: 429, headers: { "retry-after": "4", "cache-control": "public" } });
  };
  const refused = [
    [new Request(origin + path), 404],
    [new Request(origin + path + "?cursor=fixture", { method: "POST", body, headers }), 400],
    [new Request(origin + path, { method: "POST", body, headers: { ...headers, origin: "https://other.test" } }), 403],
    [new Request(origin + path, { method: "POST", body: "x".repeat(8193), headers }), 413],
  ] as const;
  for (const [request, status] of refused) {
    const response = await forwardAccount(request, env, upstream);
    assert.equal(response.status, status);
    assert.equal(response.headers.get("cache-control"), "private, no-store");
  }
  assert.equal(calls, 0);
  const response = await forwardAccount(new Request(origin + path, { method: "POST", body, headers }), env, upstream);
  assert.equal(calls, 1);
  assert.equal(response.status, 429);
  assert.equal(response.headers.get("retry-after"), "4");
  assert.equal(response.headers.get("cache-control"), "private, no-store");
});

test("the search Worker forwards only fixed routes and keeps search bodies private", async () => {
  const origin = "https://naukri247.tech";
  const env = { NAUKRI247_API_ORIGIN: "https://api.test" };
  const headers = { origin, cookie: "__Host-naukri247_session=fixture", "x-csrf-token": "fixture-token", "content-type": "application/json" };
  const body = '{"name":"Synthetic search","filters":{"locations":["Pune"]}}';
  let calls = 0;
  const upstream: typeof fetch = async (url, init) => {
    calls++;
    assert.equal(new URL(String(url)).search, "");
    assert.equal(new Headers(init?.headers).get("cookie"), headers.cookie);
    assert.equal(new Headers(init?.headers).get("x-csrf-token"), headers["x-csrf-token"]);
    if (init?.body) assert.equal(new TextDecoder().decode(init.body), body);
    return Response.json({}, { headers: { "cache-control": "public" } });
  };
  for (const [method, path, status, data, host] of [
    ["POST", "preferences", 404, body, origin], ["GET", "default", 404, undefined, origin],
    ["PATCH", "saved", 404, body, origin], ["GET", "saved/fixture", 404, undefined, origin],
    ["GET", "preferences?name=fixture", 400, undefined, "https://www.naukri247.tech"],
    ["POST", "saved", 413, "x".repeat(8193), origin],
  ] as const) {
    const response = await forwardAccount(new Request(host + "/api/search/" + path, { method, headers, body: data }), env, upstream);
    assert.equal(response.status, status);
    assert.equal(response.headers.get("cache-control"), "private, no-store");
    assert.equal(response.headers.has("location"), false);
  }
  assert.equal(calls, 0);
  for (const [method, path] of [["GET", "preferences"], ["PUT", "default"], ["DELETE", "default"], ["POST", "saved"], ["PUT", "saved"], ["DELETE", "saved"]]) {
    const response = await forwardAccount(new Request(origin + "/api/search/" + path, { method, headers, body: method === "GET" ? undefined : body }), env, upstream);
    assert.equal(response.status, 200);
    assert.equal(response.headers.get("cache-control"), "private, no-store");
  }
  assert.equal(calls, 6);
});

test("jobs activity forwards the session and a prefetch purpose without a query", async () => {
  const origin = "https://naukri247.tech";
  const path = "/api/account/usage-activity";
  const env = { NAUKRI247_API_ORIGIN: "https://api.test" };
  const headers = { origin, cookie: "__Host-naukri247_session=fixture", "x-csrf-token": "fixture-token", "content-type": "application/json", "sec-purpose": "prefetch", purpose: "prefetch" };
  let seen: Headers | undefined;
  const upstream: typeof fetch = async (_url, init) => {
    seen = new Headers(init?.headers);
    return new Response(null, { status: 204 });
  };
  const query = await forwardAccount(new Request(origin + path + "?day=2026-12-07", { method: "POST", body: "{}", headers }), env, upstream);
  assert.equal(query.status, 400);
  assert.equal(seen, undefined);
  const response = await forwardAccount(new Request(origin + path, { method: "POST", body: "{}", headers }), env, upstream);
  assert.equal(response.status, 204);
  assert.equal(response.headers.get("cache-control"), "private, no-store");
  assert.equal(seen?.get("cookie"), headers.cookie);
  assert.equal(seen?.get("x-csrf-token"), "fixture-token");
  assert.equal(seen?.get("sec-purpose"), "prefetch");
  assert.equal(seen?.get("purpose"), "prefetch");
  assert.equal(seen?.get("x-naukri247-usage-probe"), null);
  const probe = "11111111-1111-1111-1111-111111111111";
  let bound: Headers | undefined;
  const boundResponse = await forwardAccount(new Request(origin + path, {
    method: "POST", body: "{}", headers: { ...headers, "x-naukri247-usage-probe": probe },
  }), env, async (_url, init) => {
    bound = new Headers(init?.headers);
    return new Response(null, { status: 204 });
  });
  assert.equal(boundResponse.status, 204);
  assert.equal(bound?.get("x-naukri247-usage-probe"), probe);
  const read = await forwardAccount(new Request(origin + path, { headers: { cookie: headers.cookie } }), env, async () => Response.json({ enabled: false, collectionEnabled: false }));
  assert.equal(read.status, 200);
  assert.equal(read.headers.get("cache-control"), "private, no-store");
});

test("admin overview forwards only the session cookie and refuses other methods", async () => {
  let seen: Headers | undefined;
  const env = { NAUKRI247_API_ORIGIN: "https://api.test", NAUKRI247_GATEWAY_KEY: "fixture" };
  const read = await readApi(new Request("https://naukri247.tech/admin", {
    headers: { cookie: "__Host-naukri247_session=secret", "x-naukri247-owner": "1", "x-owner-account-id": "424242424242" },
  }), env, async (_url, init) => {
    seen = new Headers(init?.headers);
    return Response.json({ ok: true });
  }, "/api/admin/overview");
  assert.equal(read?.status, 200);
  assert.equal(seen?.get("cookie"), "__Host-naukri247_session=secret");
  assert.equal(seen?.get("x-naukri247-overview"), "2");
  assert.equal(seen?.has("x-naukri247-owner"), false);
  assert.equal(seen?.has("x-owner-account-id"), false);
  assert.equal(await readApi(new Request("https://naukri247.tech/admin"), env, async () => { throw new Error("query is not an owner read"); }, "/api/admin/overview?owner=1"), null);
  const refused = await forwardAccount(new Request("https://naukri247.tech/api/admin/overview", {
    method: "POST",
    body: "{}",
    headers: { "x-naukri247-owner": "1", "content-type": "application/json" },
  }), env, async () => { throw new Error("must not forward"); });
  assert.equal(refused.status, 404);
  assert.equal(refused.headers.get("cache-control"), "private, no-store");
  assert.deepEqual(await refused.json(), { code: "not_found" });
  let unlockUa: string | null = null;
  const unlocked = await forwardAccount(new Request("https://naukri247.tech/api/admin/session", {
    method: "POST",
    body: "{}",
    headers: { origin: "https://naukri247.tech", "x-naukri247-admin": "1", "content-type": "application/json", "user-agent": "Mozilla/5.0 Chrome/131.0" },
  }), env, async (_url, init) => {
    unlockUa = new Headers(init?.headers).get("user-agent");
    return new Response(JSON.stringify({ mode: "open" }), {
      status: 200,
      headers: { "content-type": "application/json", "set-cookie": "__Host-n247_admin=opened; Path=/; Secure; HttpOnly; SameSite=Strict" },
    });
  });
  assert.equal(unlockUa, "Mozilla/5.0 Chrome/131.0");
  assert.equal(unlocked.headers.getSetCookie()[0], "__Host-n247_admin=opened; Path=/; Secure; HttpOnly; SameSite=Strict");
  const missingHeader = await forwardAccount(new Request("https://naukri247.tech/api/admin/session", {
    method: "POST",
    body: "{}",
    headers: { origin: "https://naukri247.tech", "content-type": "application/json" },
  }), env, async () => { throw new Error("must not forward"); });
  assert.equal(missingHeader.status, 403);
  const crossSite = await forwardAccount(new Request("https://naukri247.tech/api/jobs/1042/report", {
    method: "POST",
    body: "{}",
    headers: { origin: "https://example.test", "content-type": "application/json" },
  }), env, async () => { throw new Error("must not forward"); });
  assert.equal(crossSite.status, 403);
  let announcement = "";
  const banner = await forwardAccount(new Request("https://naukri247.tech/api/announcements/active"), env, async (input) => {
    announcement = new URL(String(input)).pathname;
    return Response.json({ text: "Hello" });
  });
  assert.equal(banner.status, 200);
  assert.equal(announcement, "/api/announcements/active");
});
