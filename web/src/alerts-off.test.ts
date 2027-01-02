import assert from "node:assert/strict";
import test from "node:test";
import { handleRequest } from "./http.ts";
import { loadPreview } from "./snapshot.ts";

const ORIGIN = "https://preview.local", KEY = "Ab_-".repeat(15), PAGE = `${ORIGIN}/alerts/off?key=${KEY}`;
const env = { NAUKRI247_PUBLIC_ORIGIN: ORIGIN, NAUKRI247_API_ORIGIN: "https://api.test", NAUKRI247_GATEWAY_KEY: "unit-test-gateway" };
const empty = loadPreview(null, null);
interface Call { url: string; init: RequestInit }

async function visit(url: string, init: RequestInit = {}, api: () => Response | Promise<Response> = () => Response.json({ enabled: false })): Promise<{ response: Response; html: string; calls: Call[] }> {
  const calls: Call[] = [];
  const response = await handleRequest(new Request(url, init), empty, env, async (input, request) => {
    calls.push({ url: String(input), init: request ?? {} });
    return api();
  });
  return { response, html: await response.text(), calls };
}
const form = (body: string, headers: Record<string, string> = {}): RequestInit =>
  ({ method: "POST", body, headers: { "content-type": "application/x-www-form-urlencoded", ...headers } });
const main = (html: string): string => /<main[\s\S]*?<\/main>/.exec(html)![0];

test("opening the link asks nobody and changes nothing, whoever opens it", async () => {
  for (const method of ["GET", "HEAD"]) {
    const { response, html, calls } = await visit(PAGE, { method, headers: { cookie: "__Host-naukri247_session=someone" } });
    assert.equal(response.status, 200);
    assert.deepEqual(calls, []);
    assert.equal(response.headers.get("cache-control"), "private, no-store");
    assert.equal(response.headers.get("referrer-policy"), "strict-origin");
    assert.equal(response.headers.get("x-robots-tag"), "noindex");
    assert.equal(response.headers.has("set-cookie"), false);
    assert.match(main(html), new RegExp(`<form method="post" action="/alerts/off\\?key=${KEY}"><input type="hidden" name="alerts" value="off"><button class="btn" type="submit">Turn off job alerts</button></form>`));
    assert.equal(html.match(/<link rel="preload" href="\/fonts\/[a-z-]+\.woff2" [^>]* referrerpolicy="no-referrer">/g)?.length, 2);
    // The key is in the forms of this page and in no link or theme field.
    assert.equal(html.split(KEY).length - 1, 2);
  }
});

test("links without one well-formed key get one calm page", async () => {
  const pages = new Set<string>();
  for (const query of ["", "?key=", "?key=short", `?key=${KEY}A`, `?key=${KEY}&key=${KEY}`, `?key=${KEY.slice(1)}%22`, `?other=${KEY}`]) {
    const { response, html, calls } = await visit(ORIGIN + "/alerts/off" + query);
    assert.equal(response.status, 404);
    assert.deepEqual(calls, []);
    pages.add(main(html));
  }
  assert.equal(pages.size, 1);
  const [page] = pages;
  assert.match(page!, /This link doesn’t work/);
  assert.match(page!, /href="\/accounts\?next=%2Faccounts"/);
  assert.doesNotMatch(page!, /<form|data-ask/);
});

test("the mail provider's one-click request turns alerts off in both encodings", async () => {
  const multipart = new FormData();
  multipart.set("List-Unsubscribe", "One-Click");
  for (const init of [form("List-Unsubscribe=One-Click"), { method: "POST", body: multipart }]) {
    const { response, html, calls } = await visit(PAGE, init);
    assert.equal(response.status, 200);
    assert.match(html, /Job alerts are off/);
    assert.equal(calls.length, 1);
    const [{ url, init: sent }] = calls as [Call];
    assert.equal(url, "https://api.test/api/alerts/link");
    assert.equal(sent.method, "POST");
    assert.deepEqual(JSON.parse(String(sent.body)), { key: KEY, enabled: false });
    const headers = new Headers(sent.headers);
    assert.equal(headers.get("origin"), ORIGIN);
    assert.equal(headers.get("x-naukri247-gateway"), "unit-test-gateway");
    assert.equal(headers.has("cookie"), false);
  }
});

test("the page's own request gets a part, the button without script a whole page", async () => {
  const cookie = "__Host-naukri247_session=someone";
  const part = await visit(PAGE, form("alerts=on", { "x-naukri247-alerts": "1", cookie }), () => Response.json({ enabled: true }));
  assert.equal(part.response.headers.get("x-naukri247-alerts"), "1");
  assert.match(part.html, /^<h1 tabindex="-1">Job alerts are on<\/h1>/);
  assert.match(part.html, /only when there are new Strong or Good matches\./);
  assert.match(part.html, /value="off"><button class="btn" type="submit">Turn them off<\/button>/);
  assert.equal(new Headers(part.calls[0]!.init.headers).has("cookie"), false);
  assert.deepEqual(JSON.parse(String(part.calls[0]!.init.body)), { key: KEY, enabled: true });

  const page = await visit(PAGE, form("alerts=off"));
  assert.match(page.html, /^<!DOCTYPE html>/);
  assert.match(main(page.html), /Job alerts are off[\s\S]*value="on"><button class="btn" type="submit">Turn them on again/);
  assert.doesNotMatch(main(page.html), /data-ask/);
});

test("anything else in the request changes nothing", async () => {
  for (const init of [form(""), form("alerts=maybe"), form("List-Unsubscribe=Later"), form("alerts=off&" + "x".repeat(5000)),
    { method: "POST" }, { method: "POST", body: '{"alerts":"off"}', headers: { "content-type": "application/json" } }, { method: "PUT", body: "alerts=off" }, { method: "DELETE" }]) {
    const { response, html, calls } = await visit(PAGE, init);
    assert.ok(response.status === 400 || response.status === 405, String(response.status));
    assert.deepEqual(calls, []);
    assert.doesNotMatch(main(html), /data-ask/);
  }
  const alias = await visit(PAGE.replace("preview.local", "www.preview.local"), form("alerts=off"));
  assert.equal(alias.response.status, 403);
  assert.deepEqual(alias.calls, []);
});

test("every answer of the API has a calm page", async () => {
  const cases: [() => Response | Promise<Response>, number, RegExp][] = [
    [() => Response.json({ code: "invalid_link" }, { status: 404 }), 404, /This link doesn’t work/],
    [() => Response.json({ code: "settings_required" }, { status: 409 }), 409, /Job alerts are still off[\s\S]*Account settings/],
    [() => Response.json({ code: "alerts_unavailable" }, { status: 503 }), 503, /That didn’t go through[\s\S]*value="on"><button class="btn" type="submit">Try again/],
    [() => Response.json({ code: "not_found" }, { status: 404 }), 503, /That didn’t go through/],
    [() => Response.json({ enabled: false }), 503, /That didn’t go through/],
    [() => new Response("<h1>Tunnel error</h1>", { status: 530 }), 503, /That didn’t go through/],
    [() => { throw new Error("offline"); }, 503, /That didn’t go through/],
  ];
  for (const [api, status, text] of cases) {
    const { response, html } = await visit(PAGE, form("alerts=on"), api);
    assert.equal(response.status, status);
    assert.match(main(html), text);
    assert.equal(response.headers.get("referrer-policy"), "strict-origin");
  }
});

test("the API address behind the link is no browser route", async () => {
  const { response, calls } = await visit(ORIGIN + "/api/alerts/link", { method: "POST", body: JSON.stringify({ key: KEY, enabled: false }), headers: { "content-type": "application/json", origin: ORIGIN } });
  assert.equal(response.status, 404);
  assert.deepEqual(calls, []);
});
