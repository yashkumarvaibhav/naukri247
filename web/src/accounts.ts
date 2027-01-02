import { PROFILE_SCRIPT } from "./profile.ts";
import { ACCOUNT_SETTINGS_SCRIPT } from "./account-settings.ts";
import { adminGetAllowed, adminWriteAllowed, suitePublicRoute } from "./admin-suite.ts";

export interface AccountEnv { NAUKRI247_PUBLIC_ORIGIN?: string; NAUKRI247_API_ORIGIN?: string; NAUKRI247_GATEWAY_KEY?: string }
const routes: Record<string, readonly string[]> = {
  "/api/matching/jobs": ["POST"],
  "/api/tracker": ["GET"], "/api/tracker/suppressed": ["GET"], "/api/tracker/session": ["GET"],
  "/api/search/preferences": ["GET"], "/api/search/default": ["PUT", "DELETE"],
  "/api/search/saved": ["POST", "PUT", "DELETE"],
  "/api/profile/resume": ["GET", "POST"],
  "/api/profile": ["GET", "PUT"], "/api/profile/catalog": ["GET"],
  "/api/auth/bootstrap": ["GET"], "/api/auth/me": ["GET"], "/api/auth/username": ["GET"],
  "/api/auth/signup/username": ["POST"], "/api/auth/signup/credentials": ["POST"], "/api/auth/signup/back": ["POST"],
  "/api/auth/flow/resend": ["POST"], "/api/auth/flow/verify": ["POST"], "/api/auth/flow/cancel": ["POST"],
  "/api/auth/signup/totp/setup": ["POST"], "/api/auth/signup/totp/confirm": ["POST"],
  "/api/auth/signup/totp/recovery": ["POST"], "/api/auth/signup/totp/finish": ["POST"], "/api/auth/signup/totp/skip": ["POST"],
  "/api/auth/password": ["POST"], "/api/auth/factor": ["POST"], "/api/auth/login/complete": ["POST"],
  "/api/auth/reset/start": ["POST"], "/api/auth/reset/finish": ["POST"],
  "/api/auth/google/start": ["POST"], "/api/auth/google/callback": ["GET"], "/api/auth/google/onboard": ["POST"],
  "/api/account": ["DELETE"],
  "/api/account/email-alerts": ["GET", "PUT"],
  "/api/account/usage-activity": ["GET", "PUT", "POST"],
  "/api/account/step-up/email": ["POST"], "/api/account/step-up/verify": ["POST"],
  "/api/account/password": ["POST"], "/api/account/sessions/revoke-others": ["POST"],
  "/api/account/totp/setup": ["POST"], "/api/account/totp/confirm": ["POST"],
  "/api/account/totp/finish": ["POST"], "/api/account/totp/disable": ["POST"], "/api/account/totp/recovery": ["POST"],
  "/api/auth/accept": ["POST"], "/api/auth/signout": ["POST"], "/api/account/profile-prompt": ["POST"], "/api/account/sessions": ["GET"],
};
function unavailable(callback = false): Response {
  return new Response(callback ? null : JSON.stringify({ code: "unavailable" }), {
    status: callback ? 303 : 503,
    headers: { "content-type": "application/json", "cache-control": "private, no-store", ...(callback ? { location: "/signin?notice=unavailable" } : {}) },
  });
}
// The public origin is shared with API Origin/Google callback configuration. Never infer it
// from Host/forwarded headers: every served Worker alias must converge before cookies/state.
export function canonicalOriginResponse(request: Request, env: AccountEnv): Response | null {
  const url = new URL(request.url);
  if ((url.pathname.startsWith("/api/search/") || url.pathname === "/api/matching/jobs" || /^\/api\/tracker(?:\/|$)/.test(url.pathname) || /^\/api\/account(?:\/|$)/.test(url.pathname)) &&
      (url.search || url.href.endsWith("?"))) {
    return Response.json({ code: url.pathname === "/api/matching/jobs" ? "invalid_matching_filters" : url.pathname.startsWith("/api/search/") ? "invalid_search" : "invalid_request" }, {
      status: 400, headers: { "cache-control": "private, no-store", "referrer-policy": "no-referrer" },
    });
  }
  let canonical: URL;
  try {
    const configured = env.NAUKRI247_PUBLIC_ORIGIN ?? "https://naukri247.tech";
    canonical = new URL(configured);
    if (configured !== canonical.origin || canonical.username || canonical.password ||
      !(canonical.protocol === "https:" || (canonical.protocol === "http:" && canonical.hostname === "127.0.0.1"))) return unavailable();
  } catch { return unavailable(); }
  if (url.origin === canonical.origin) return null;
  const headers = new Headers({ "cache-control": "private, no-store", "referrer-policy": "no-referrer", "x-content-type-options": "nosniff" });
  if (request.method !== "GET" && request.method !== "HEAD") {
    // Do not replay a credential-bearing mutation across origins or relax the API's CSRF rule.
    headers.set("content-type", "application/json");
    return new Response(JSON.stringify({ code: "canonical_origin" }), { status: 403, headers });
  }
  // String concatenation keeps even a //-prefixed path on the fixed canonical origin.
  headers.set("location", canonical.origin + url.pathname + url.search);
  return new Response(null, { status: 308, headers });
}
function apiOrigin(env: AccountEnv): URL | null {
  if (!env.NAUKRI247_API_ORIGIN) return null;
  try {
    const origin = new URL(env.NAUKRI247_API_ORIGIN);
    if (origin.username || origin.password || origin.pathname !== "/" || origin.search || origin.hash ||
      !(origin.protocol === "https:" || (origin.protocol === "http:" && origin.hostname === "127.0.0.1"))) return null;
    return origin;
  } catch { return null; }
}
function apiHeaders(request: Request, env: AccountEnv, copy: readonly string[]): Headers {
  const headers = new Headers();
  for (const name of copy) {
    const value = request.headers.get(name);
    if (value) headers.set(name, value);
  }
  headers.set("accept", "application/json");
  if (env.NAUKRI247_GATEWAY_KEY) {
    headers.set("x-naukri247-gateway", env.NAUKRI247_GATEWAY_KEY);
    // Cloudflare overwrites CF-Connecting-IP at ingress. Never trust client forwarding headers off-platform.
    if (request.cf) {
      const ip = request.headers.get("cf-connecting-ip");
      if (ip) headers.set("x-naukri247-client-ip", ip);
    }
  }
  return headers;
}
/** The body, or null when it is larger than the limit. */
export async function boundedBody(stream: ReadableStream<Uint8Array>, limit: number): Promise<Uint8Array<ArrayBuffer> | null> {
  const reader = stream.getReader();
  // A fixed buffer bounds memory even when an untrusted stream supplies tiny chunks.
  const buffer = new Uint8Array(limit); let length = 0;
  for (;;) {
    const part = await reader.read(); if (part.done) break;
    if (length + part.value.length > limit) { await reader.cancel(); return null; }
    buffer.set(part.value, length); length += part.value.length;
  }
  return buffer.subarray(0, length);
}

/**
 * Job alerts on or off with the key from a mail (AL-5). No visitor cookie goes along, and the key
 * travels in the body. Not a browser route: the API path is absent from the forwarding allowlist.
 */
export async function changeAlerts(request: Request, env: AccountEnv, upstream: typeof fetch, key: string, choice: "on" | "off"): Promise<"on" | "off" | "settings" | "invalid" | "failed"> {
  const origin = apiOrigin(env);
  if (origin === null) return "failed";
  const headers = apiHeaders(request, env, []);
  headers.set("content-type", "application/json");
  headers.set("origin", new URL(request.url).origin);
  try {
    const response = await upstream(new URL("/api/alerts/link", origin), {
      method: "POST", headers, body: JSON.stringify({ key, enabled: choice === "on" }), redirect: "manual", signal: AbortSignal.timeout(10000),
    });
    const answer = await response.json() as { enabled?: unknown; code?: unknown };
    if (response.status === 200 && answer.enabled === (choice === "on")) return choice;
    if (response.status === 409 && answer.code === "settings_required") return "settings";
    if (response.status === 404 && answer.code === "invalid_link") return "invalid";
  } catch { /* an unreachable or unexpected API is a failed try */ }
  return "failed";
}

/** Gateway-only reads that don't send a visitor cookie. */
export function anonymousRead(pathAndQuery: string): boolean {
  return pathAndQuery === "/api/stats" || pathAndQuery === "/api/coverage" || /^\/api\/jobs\/[A-Za-z0-9_-]{1,64}\/preview$/.test(pathAndQuery);
}

/**
 * Worker-internal read of the jobs API (D-068, D-064). Not a browser route: /api/jobs is absent
 * from the forwarding allowlist. The public preview does not send the visitor's cookie. Null
 * means unreachable or misconfigured.
 */
export async function readApi(request: Request, env: AccountEnv, upstream: typeof fetch, pathAndQuery: string, timeoutMs = 4000): Promise<Response | null> {
  const origin = apiOrigin(env);
  const anonymous = anonymousRead(pathAndQuery);
  const ownerOverview = pathAndQuery === "/api/admin/overview";
  const adminRead = adminGetAllowed(pathAndQuery);
  if (origin === null || !(anonymous || ownerOverview || adminRead || pathAndQuery.startsWith("/api/jobs") || pathAndQuery === "/api/tracker/suppressed")) return null;
  try {
    const headers = apiHeaders(request, env, anonymous ? [] : ["cookie"]);
    // The Worker asks for the Jobs activity section. The previous API ignores this header.
    if (pathAndQuery === "/api/jobs/outage/catalog") headers.set("x-naukri247-publication", "2");
    if (pathAndQuery === "/api/jobs/outage/catalog" || pathAndQuery === "/api/tracker/suppressed")
      headers.set("x-naukri247-openings", "1");
    if (ownerOverview) headers.set("x-naukri247-overview", "2");
    return await upstream(new URL(pathAndQuery, origin), { method: "GET", headers, redirect: "manual", cache: "no-store", signal: AbortSignal.timeout(timeoutMs) });
  } catch { return null; }
}

export async function forwardAccount(request: Request, env: AccountEnv, upstream: typeof fetch = fetch): Promise<Response> {
  const canonical = canonicalOriginResponse(request, env);
  if (canonical) return canonical;
  const url = new URL(request.url);
  const callback = url.pathname === "/api/auth/google/callback";
  const tracker = /^\/api\/tracker(?:\/|$)/.test(url.pathname);
  const trackerMethods = /^\/api\/tracker\/jobs\/[1-9][0-9]{0,17}$/.test(url.pathname) ? ["GET", "PUT"]
    : /^\/api\/tracker\/[a-f0-9-]{36}$/.test(url.pathname) ? ["GET", "PUT", "DELETE"]
    : /^\/api\/tracker\/[a-f0-9-]{36}\/(?:timeline\/[1-9][0-9]{0,9}|no-reply-dismissal)$/.test(url.pathname) ? ["PUT"] : [];
  const adminPath = url.pathname.startsWith("/api/admin");
  const adminMethods = adminPath && request.method === "GET" && adminGetAllowed(url.pathname + url.search) ? ["GET"]
    : adminPath && adminWriteAllowed(url.pathname, request.method) ? [request.method]
    : suitePublicRoute(url.pathname, request.method) && url.search === "" ? [request.method]
    : null;
  const methods = adminMethods ?? routes[url.pathname] ?? (tracker ? trackerMethods : /^\/api\/(?:account\/sessions|profile\/resume)\/[a-f0-9-]{36}$/.test(url.pathname) ? ["DELETE"] : []);
  if (!methods.includes(request.method)) return new Response(JSON.stringify({ code: "not_found" }), { status: 404, headers: { "content-type": "application/json", "cache-control": "private, no-store" } });
  const adminMutation = adminPath && request.method !== "GET" && request.method !== "HEAD";
  const reportMutation = request.method === "POST" && /^\/api\/jobs\/[1-9][0-9]{0,17}\/report$/.test(url.pathname);
  if (adminMutation || reportMutation) {
    const guard = { "cache-control": "private, no-store", "referrer-policy": "no-referrer" };
    if (request.headers.get("origin") !== url.origin) return Response.json({ code: "csrf" }, { status: 403, headers: guard });
    if (adminMutation && request.headers.get("x-naukri247-admin") !== "1") return Response.json({ code: "csrf" }, { status: 403, headers: guard });
  }
  if (url.pathname === "/api/matching/jobs" || ((tracker || url.pathname.startsWith("/api/search/") || /^\/api\/account(?:\/|$)/.test(url.pathname)) && request.method !== "GET")) {
    const headers = { "cache-control": "private, no-store", "referrer-policy": "no-referrer" };
    if (request.headers.get("origin") !== url.origin) return Response.json({ code: "csrf" }, { status: 403, headers });
  }
  const origin = apiOrigin(env);
  if (origin === null) return unavailable(callback);
  const forwardHeaders = url.pathname === "/api/admin/session" && request.method === "POST"
    ? ["cookie", "content-type", "origin", "x-csrf-token", "x-naukri247-admin", "user-agent"]
    : ["cookie", "content-type", "origin", "x-csrf-token", "x-naukri247-admin", "x-naukri247-usage-probe", "sec-purpose", "purpose", "x-purpose", "x-moz"];
  const headers = apiHeaders(request, env, forwardHeaders);
  let body: Uint8Array<ArrayBuffer> | undefined;
  if (request.body) {
    const limit = url.pathname === "/api/profile/resume" && request.method === "POST" ? 2097152 : url.pathname === "/api/profile" && request.method === "PUT" ? 262144 : tracker ? 49152 : url.pathname.startsWith("/api/admin") ? 65536 : 8192;
    const read = await boundedBody(request.body, limit);
    if (read === null) return new Response(null, { status: 413, headers: { "cache-control": "private, no-store" } });
    body = read;
  }
  try {
    const response = await upstream(new URL(url.pathname + url.search, origin), { method: request.method, headers, body, redirect: "manual", signal: AbortSignal.timeout(15000) });
    if (callback && response.status !== 303) return unavailable(true);
    const out = new Headers({ "cache-control": "private, no-store", "x-content-type-options": "nosniff", "referrer-policy": "no-referrer" });
    for (const name of ["content-type", "retry-after", "content-disposition"]) {
      const value = response.headers.get(name);
      if (value && value.length <= 200 && !/[\r\n]/.test(value)) out.set(name, value);
    }
    if (response.status === 409 && response.headers.get("x-matching-needs-skills") === "1")
      out.set("x-matching-needs-skills", "1");
    // __Host-n247_admin is already Path=/. Leave Set-Cookie unchanged.
    for (const cookie of response.headers.getSetCookie()) out.append("set-cookie", cookie);
    if (response.headers.has("location")) {
      const location = response.headers.get("location")!;
      if (!/^\/(?:accounts|signup|signin)(?:\?|$)/.test(location) || location.includes("\\") || /[\r\n]/.test(location)) return unavailable(callback);
      out.set("location", location);
    }
    // 204, 205 and 304 cannot carry a body. Reusing the upstream stream throws and becomes a 503
    // after the collector has already recorded the request.
    if (response.status === 204 || response.status === 205 || response.status === 304) {
      await response.body?.cancel();
      return new Response(null, { status: response.status, headers: out });
    }
    return new Response(response.body, { status: response.status, headers: out });
  } catch { return unavailable(callback); }
}

// Authored examples only. Never populate the wall from a listing or session.
const examples = [
  ["Firmware Engineer", "Hyderabad · 3–5 years", 91],
  ["Backend Engineer, Payments", "Bengaluru · 2–4 years", 86],
  ["SDE Intern", "Gurugram · 0–1 years", 78],
  ["ASIC Verification Engineer", "Bengaluru · 4–7 years", 72],
  ["Data Engineer", "Pune · 1–3 years", 84],
  ["Frontend Developer, React", "Remote, India · 2+ years", 69],
  ["Embedded Systems Engineer", "Chennai · 0–2 years", 88],
  ["Machine Learning Engineer", "Hyderabad · 3+ years", 74],
  ["Site Reliability Engineer", "Noida · 4+ years", 66],
  ["Physical Design Engineer", "Bengaluru · 5+ years", 81],
  ["Android Developer", "Mumbai · 2–5 years", 70],
  ["Graduate Engineer Trainee", "Noida · 0 years", 90],
  ["QA Automation Engineer", "Chennai · 1–3 years", 64],
  ["Analog Layout Engineer", "Hyderabad · 3–6 years", 77],
  ["DevOps Engineer", "Pune · 2–4 years", 83],
] as const;
const systems = ["Workday", "Greenhouse", "Keka", "Ashby", "Lever", "Company site", "Workable"];
const wall = [0, 1, 2].map(column => {
  const cards = examples.filter((_, i) => i % 3 === column).map(([role, city, score], row) =>
    `<div>via ${systems[column + row]}<strong>${role}</strong>${city}<br><b class="${score >= 80 ? "strong" : "good"}">${score}% · ${score >= 80 ? "Strong" : "Good"} match</b></div>`
  ).join("");
  return `<div>${cards}${cards}</div>`;
}).join("");

export const ACCOUNT_MAIN = `<section class="account-page">
  <template id="google-mark"><svg width="20" height="20" viewBox="0 0 48 48" aria-hidden="true"><path fill="#FFC107" d="M43.6 20.1H42V20H24v8h11.3C33.7 32.7 29.2 36 24 36c-6.6 0-12-5.4-12-12s5.4-12 12-12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34.1 6.1 29.3 4 24 4 12.9 4 4 12.9 4 24s8.9 20 20 20 20-8.9 20-20c0-1.3-.1-2.6-.4-3.9z"/><path fill="#FF3D00" d="m6.3 14.7 6.6 4.8C14.7 15.1 19 12 24 12c3.1 0 5.8 1.2 7.9 3.1l5.7-5.7C34.1 6.1 29.3 4 24 4 16.3 4 9.7 8.3 6.3 14.7z"/><path fill="#4CAF50" d="M24 44c5.2 0 9.9-2 13.4-5.2l-6.2-5.2C29.2 35.1 26.7 36 24 36c-5.2 0-9.6-3.3-11.3-7.9l-6.5 5C9.5 39.6 16.2 44 24 44z"/><path fill="#1976D2" d="M43.6 20.1H42V20H24v8h11.3c-.8 2.2-2.2 4.2-4.1 5.6l6.2 5.2C37 39.2 44 34 44 24c0-1.3-.1-2.6-.4-3.9z"/></svg></template>
  <div class="account-intro">
    <a class="wordmark" href="/">naukri<span>24x7</span></a>
    <div class="auth-wall" aria-hidden="true">${wall}</div>
    <div class="auth-caption">Every opening from company career sites, ranked for you.<small id="auth-count"></small></div>
  </div>
  <div class="auth-column">
    <a class="auth-home" href="/">← Home</a>
    <div class="account-panel" id="account-panel" aria-busy="true"><p role="status">Connecting securely…</p></div>
    <div class="auth-links"><a href="/privacy">Privacy notice</a><a href="/terms">Terms of Use</a><a href="/coverage">Coverage</a><a href="/bot">Crawler policy</a></div>
  </div>
</section>`;

// Browser state is restored from the API; routes and client fields never authorize a transition.
export const accountScript = (welcome:boolean) => String.raw`(function(){
 var panel=document.getElementById("account-panel");if(!panel)return;
 var nextPath=panel.getAttribute("data-next")||"/jobs";try{var target=new URL(nextPath,location.origin);var adminPath=target.pathname==="/admin"||target.pathname==="/admin/invite"||/^\/admin\/sections\/[a-z0-9-]{1,40}$/.test(target.pathname);if(target.origin!==location.origin||target.hash||(!adminPath&&nextPath!=="/accounts"&&!/^(?:\/profile|\/jobs(?:\/[A-Za-z0-9_-]{1,64})?)$/.test(target.pathname)))nextPath="/jobs";else if(adminPath)nextPath=target.pathname;}catch(e){nextPath="/jobs";}
 var csrf="",state={},timer=null,lastUsername="",recoveryCodes=[];
 function el(tag,text,attrs){var node=document.createElement(tag);if(text)node.textContent=text;Object.entries(attrs||{}).forEach(function(p){node.setAttribute(p[0],p[1]);});return node;}
 function button(text,action,cls){var node=el("button",text,{type:"button",class:cls||"btn primary"});node.addEventListener("click",action);return node;}
 function decorate(path){
  var page=panel.closest(".account-page");
  page.classList.toggle("settings-page",path==="/accounts");
  if(path==="/accounts")return;
  panel.classList.remove("settings-step");
  panel.dataset.view=path||"";
  page.querySelector(".auth-caption").firstChild.textContent=path==="/signin"?"Pick up where you left off. New matches are waiting.":"Every opening from company career sites, ranked for you.";
  if(path==="/signin"||path==="/signup/username"){
   var tabs=el("nav","",{class:"auth-tabs","aria-label":"Account access"});
   var suffix="?next="+encodeURIComponent(nextPath);
   tabs.append(link("Sign in","/signin"+suffix),link("Create account","/signup"+suffix));
   tabs.children[path==="/signin"?0:1].setAttribute("aria-current","page");
   panel.prepend(tabs);
  }
  var step=["/signup/username","/signup/credentials","/signup/verify","/signup/totp"].indexOf(path)+1;
  if(step){
   var progress=el("div","",{class:"auth-bars",role:"img","aria-label":"Step "+step+" of 4"});
   for(var i=0;i<4;i++)progress.append(el("i","",{class:i<step?"filled":""}));
   panel.querySelector("h2").before(progress);
  }
 }
 function clear(title,path){if(timer)clearInterval(timer);var heading=el("h2",title,{tabindex:"-1"});panel.replaceChildren(heading);decorate(path);panel.setAttribute("aria-busy","false");heading.focus({preventScroll:true});if(path)history.replaceState(null,"",path+(path.startsWith("/accounts")&&path!=="/accounts/welcome"?"":"?next="+encodeURIComponent(nextPath)));var accountLink=document.querySelector('.nav a[href="/signin"],.nav a[href="/accounts"]');if(accountLink&&state.adminOnly!==true){accountLink.setAttribute("href",state.authenticated?"/accounts":"/signin");accountLink.textContent=state.authenticated?"Account":"Sign in";}var signupLink=document.querySelector('.nav a[href="/signup"]');if(signupLink)signupLink.hidden=!!state.authenticated;document.querySelectorAll(".nav a[aria-current]").forEach(function(link){link.removeAttribute("aria-current");});var active=state.authenticated&&location.pathname.startsWith("/accounts")?"/accounts":location.pathname.startsWith("/signup")?"/signup":(location.pathname.startsWith("/signin")||location.pathname.startsWith("/reset-password"))?"/signin":null;if(active){var nav=document.querySelector('.nav a[href="'+active+'"]');if(nav)nav.setAttribute("aria-current","page");}}
 function clearFieldErrors(){
  panel.querySelectorAll('[aria-describedby~="auth-error"]').forEach(function(field){
   var ids=field.getAttribute("aria-describedby").split(/\s+/).filter(function(id){return id!=="auth-error";});
   if(ids.length)field.setAttribute("aria-describedby",ids.join(" "));
   else field.removeAttribute("aria-describedby");
   field.removeAttribute("aria-invalid");
  });
 }
 function status(text,code){var node=panel.querySelector(".account-message");if(!node){node=el("p","",{role:"status",class:"account-message"});panel.append(node);}node.textContent=text;
  if(panel.closest(".settings-page"))return;
  clearFieldErrors();
  var ok=/^(Recovery codes copied|Password reset|If this email)/.test(text);
  node.classList.toggle("success",ok);
  if(ok)return;
  node.id="auth-error";
  var selector=code==="username_taken"||code==="invalid_username"?"[name=username]":/^That code/.test(text)?".code-boxes input":/password/i.test(text)?"[name=password],[name=confirmation]":/username/i.test(text)?"[name=username]":/authenticator/i.test(text)?"[name=factor],[name=totp]":/full name/i.test(text)?"[name=fullname]":"";
  if(selector)panel.querySelectorAll(selector).forEach(function(field){
   field.setAttribute("aria-invalid","true");
   field.setAttribute("aria-describedby",((field.getAttribute("aria-describedby")||"")+" "+node.id).trim());
  });
  var form=panel.querySelector("form");
  if(form){form.before(node);if(!matchMedia("(prefers-reduced-motion: reduce)").matches)form.animate([{translate:"0"},{translate:"-6px"},{translate:"6px"},{translate:"0"}],280);}
 }
 panel.addEventListener("input",function(event){
  if(!event.target.matches('[aria-describedby~="auth-error"]'))return;
  clearFieldErrors();
  panel.querySelector("#auth-error")?.remove();
 });
 function message(data){if(data.code==="invalid_code")return "That code doesn't match. You have "+(data.triesLeft||0)+" tries left.";if(data.code==="rate_limited"){var seconds=data.retryAfter||120;return "Too many tries. Please wait "+(seconds>=120?Math.ceil(seconds/60)+" minutes":seconds+" seconds")+" before trying again.";}return ({account_unavailable:"This account is unavailable right now. Please try again later.",current_password_invalid:"That current password didn't match. Try again.",step_up_required:"Verify it's you again to continue.",factor_required:"Two-step verification is on. Go back and use your authenticator or a recovery code.",setup_expired:"This setup has expired. Go back to start again.",username_confirmation:"Enter your username exactly as shown.",password_invalid:"That username/email and password don't match. Try again, or reset your password.",password_mismatch:"Those passwords don't match. Please enter them again.",weak_password:"Choose at least 10 characters and avoid common passwords. You can use a long phrase.",invalid_full_name:"Enter your full name (2–120 characters).",username_taken:"That username is taken. Try a suggestion or another one.",invalid_username:"Use 3–30 lowercase letters, numbers, dots, underscores or hyphens.",signup_unavailable:"We couldn't finish this signup. Sign in to an existing account or reset its password.",flow_expired:"This step has expired. Start again to continue securely.",claim_expired:"Your username reservation has expired. Start signup again.",wrong_step:"That step isn't available yet. Refresh to continue from your saved step.",invalid_factor:"That authenticator or recovery code didn't work. Try another code.",recovery_not_saved:"Confirm that you've saved your recovery codes before continuing.",reset_invalid:"We couldn't reset this account. Start password recovery again.",google_email_unverified:"Your Google account's email isn't verified, so we can't use it. Continue with email instead.",google_failed:"Google sign-in didn't finish. Try again, or sign in with your password.",google_unavailable:"Google sign-in isn't available right now. Try again later.",code_expired:"This code has expired. Request a new one below.",csrf:"This page has expired. Refresh it before trying again.",signed_out:"Your session has ended. Sign in again.",email_unavailable:"We couldn't send a code right now. Wait a minute and try again.",busy:"Sign-in is busy right now. Wait a moment and try again."})[data.code]||"We can't reach our servers right now. Please try again in a moment. Sign-in is needed to see jobs.";}
 async function api(path,data,method){try{var response=await fetch(path,{method:method||(data?"POST":"GET"),credentials:"same-origin",cache:"no-store",headers:data?{"Content-Type":"application/json","X-CSRF-Token":csrf}:{},body:data?JSON.stringify(data):undefined});var result=await response.json();if(result.csrf)csrf=result.csrf;return {ok:response.ok,data:result};}catch(e){return {ok:false,data:{code:"unavailable"}};}}
 function input(form,label,type,name,autocomplete){
  var id="account-"+name;form.append(el("label",label,{for:id}));var field=el("input","",{id:id,name:name,type:type,required:"",autocomplete:autocomplete||"off"});
  if(type!=="password"){form.append(field);return field;}
  field.maxLength=256;field.setAttribute("data-sensitive","");var wrap=el("div","",{class:"password-field"});wrap.append(field);
  var toggle=el("button","",{type:"button",class:"password-toggle","aria-label":"Show "+label.toLowerCase(),"aria-pressed":"false","aria-controls":id,title:"Show "+label.toLowerCase()});
  var ns="http://www.w3.org/2000/svg",svg=document.createElementNS(ns,"svg");Object.entries({viewBox:"0 0 24 24",fill:"none",stroke:"currentColor","stroke-width":"1.8","stroke-linecap":"round","stroke-linejoin":"round","aria-hidden":"true",focusable:"false"}).forEach(function(pair){svg.setAttribute(pair[0],pair[1]);});
  var outline=document.createElementNS(ns,"path");outline.setAttribute("d","M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z");var pupil=document.createElementNS(ns,"circle");pupil.setAttribute("cx","12");pupil.setAttribute("cy","12");pupil.setAttribute("r","3");var slash=document.createElementNS(ns,"path");slash.setAttribute("d","M3 3l18 18");slash.setAttribute("display","none");svg.append(outline,pupil,slash);toggle.append(svg);
  toggle.addEventListener("pointerdown",function(event){if(document.activeElement===field)event.preventDefault();});
  toggle.addEventListener("click",function(){var focused=document.activeElement===field,start=field.selectionStart,end=field.selectionEnd,direction=field.selectionDirection,show=field.type==="password";field.type=show?"text":"password";toggle.setAttribute("aria-pressed",show?"true":"false");var action=(show?"Hide ":"Show ")+label.toLowerCase();toggle.setAttribute("aria-label",action);toggle.title=action;slash.setAttribute("display",show?"inline":"none");if(start!==null&&end!==null)field.setSelectionRange(start,end,direction||"none");if(focused)field.focus({preventScroll:true});});
  wrap.append(toggle);form.append(wrap);
  if(name==="password"&&autocomplete==="new-password"&&!panel.closest(".settings-page")){
   var meter=el("div","",{class:"auth-bars","aria-hidden":"true"}),hint=el("small","",{"aria-live":"polite"});
   for(var i=0;i<4;i++)meter.append(el("i"));
   form.append(meter,hint);
   function paint(){
    var value=field.value;
    var level=!value?0:value.length<10||/^(password|1234567890|qwerty)/i.test(value)?1:
      2+Number(value.length>=14)+Number(/[a-z]/.test(value)&&/[A-Z]/.test(value)&&/[^a-zA-Z]/.test(value));
    meter.dataset.level=String(level);
    Array.from(meter.children).forEach(function(bar,index){bar.classList.toggle("filled",index<level);});
    hint.textContent=["","Too short or too common.","Okay. Longer is stronger.","Good password.","Strong password."][level];
   }
   field.addEventListener("input",paint);
   form.addEventListener("auth-settled",paint);
  }
  return field;
 }

 function submit(form,label,handler){var control=el("button",label,{type:"submit",class:"btn primary"});form.append(control);form.addEventListener("submit",async function(event){event.preventDefault();control.disabled=true;control.setAttribute("aria-busy","true");try{await handler();}finally{control.disabled=false;control.removeAttribute("aria-busy");form.dispatchEvent(new Event("auth-settled"));}});return control;}
 function link(label,path){return el("a",label,{href:path,class:"account-link"});}
 function needsProfilePrompt(){return state.adminOnly!==true&&state.profilePrompt&&nextPath!=="/accounts";}
 function adminDestination(path){return path==="/admin"||path==="/admin/invite"||/^\/admin\/sections\/[a-z0-9-]{1,40}$/.test(path);}
 function inviteFragment(){
  return nextPath==="/admin/invite"&&/^#[A-Za-z0-9_-]{8,200}$/.test(location.hash)?location.hash:"";
 }
 function landingPath(fragment=inviteFragment()){
  if(state.adminOnly===true)return adminDestination(nextPath)?nextPath:"/admin";
  if(fragment&&nextPath==="/admin/invite")return nextPath+fragment;
  return needsProfilePrompt()?"/accounts/welcome?next="+encodeURIComponent(nextPath):nextPath;
 }
 function update(data){if(data.csrf)csrf=data.csrf;state=data;if(state.authenticated){if(state.acceptanceRequired){acceptance();return;}location.assign(landingPath());return;}show();}
 function flowData(extra){return Object.assign({flowId:state.flowId},extra||{});}
 async function action(path,extra){var result=await api(path,flowData(extra));if(result.ok)update(result.data);else status(message(result.data));return result;}
 async function signingIn(path,data){
  var stop=window.naukri247Wait?.("SIGNING YOU IN");
  try{return await api(path,data);}finally{if(stop)stop();}
 }
 function google(){panel.append(button("Continue with Google",async function(event){event.currentTarget.disabled=true;var result=await signingIn("/api/auth/google/start",{});if(result.ok){location.assign(result.data.url);return;}status(message(result.data));panel.querySelector(".google").disabled=false;},"btn google"));
  var googleButton=panel.lastElementChild;
  googleButton.prepend(document.getElementById("google-mark").content.cloneNode(true));
  var divider=googleButton.previousElementSibling;
  panel.querySelector("form").before(googleButton,divider);
 }
 function signin(){clear("Sign in","/signin");panel.append(el("p","Welcome back. Use your username or verified email.",{class:"muted"}));var form=el("form");var identifier=input(form,"Username or email","text","identifier","username");var password=input(form,"Password","password","password","current-password");submit(form,"Sign in",async function(){var result=await signingIn("/api/auth/password",{identifier:identifier.value,password:password.value});password.value="";if(result.ok)update(result.data);else status(message(result.data));});var row=el("div","",{class:"password-row"});
 form.querySelector(".password-field").before(row);
 row.append(form.querySelector("label[for=account-password]"),link("Forgot password?","/reset-password"));
 panel.append(form,el("p","or",{class:"account-divider"}));google();}
 function consent(form){
  var label=el("label","",{class:"legal-consent"});
  var box=el("input","",{type:"checkbox",name:"accepted","aria-describedby":"consent-error"});
  var words=el("span","I'm 18 or older and I agree to the ");
  function legalLink(text,path){return el("a",text,{href:path,target:"_blank",rel:"noopener noreferrer"});}
  words.append(legalLink("Terms of Use","/terms")," and the ",legalLink("Privacy notice","/privacy"),".");
  label.append(box,words);
  var error=el("span","",{id:"consent-error",role:"alert"});
  box.addEventListener("change",function(){error.textContent="";box.removeAttribute("aria-invalid");});
  form.append(label,error);
  form.addEventListener("submit",function(event){
   if(box.checked)return;
   event.preventDefault();
   event.stopImmediatePropagation();
   box.setAttribute("aria-invalid","true");
   error.textContent="Tick the box to continue.";
   box.focus();
  });
 }
 function acceptance(){
  // clear() removes the inherited fragment. Keep it only in this form's closure until AU-4 takes over.
  var pendingInvite=inviteFragment();
  clear("We've added Terms of Use","/accept");
  var form=el("form");
  consent(form);
  submit(form,"Continue",async function(){
   var result=await api("/api/auth/accept",{accepted:true});
   if(result.ok&&result.data.ok===true){
    var destination=landingPath(pendingInvite);
    pendingInvite="";
    location.replace(destination);
   }
   else status("We couldn't save your agreement just now. Please try again.");
  });
  panel.append(form,button("Sign out",async function(){
   pendingInvite="";
   var result=await api("/api/auth/signout",{});
   if(result.ok)location.replace("/signin");
   else status("We couldn't sign out right now. Try again.");
  },"btn"));
 }
 function privacyNotice(){var notice=el("p","Creating an account means you accept our ",{class:"muted privacy-consent"});var ending=el("span","",{class:"privacy-ending"});ending.append(link("privacy notice","/privacy"),document.createTextNode("."));notice.append(ending);panel.append(notice);}
 function username(googleFlow){clear(googleFlow?"Finish your Google signup":"Choose your username",googleFlow?"/signup/google_username":"/signup/username");if(!googleFlow)privacyNotice();panel.append(el("p","Your public name on naukri24x7. It can't be changed later."));var form=el("form");var field=input(form,"Username","text","username","username");field.minLength=3;field.maxLength=30;field.value=state.username||lastUsername||(state.suggestions||[])[0]||"";form.append(el("p","3–30 lowercase letters, numbers, dots, underscores or hyphens.",{class:"muted"}));var live=el("p","",{role:"status"});var suggestions=el("div","",{class:"username-suggestions"});form.append(live,suggestions);var name=null;if(googleFlow){name=input(form,"Full name","text","fullname","name");name.value=state.fullName||"";form.append(el("p","Google has verified your email. No extra password or email code is needed.",{class:"success auth-note"}));}
 live.id="username-check";
 field.setAttribute("aria-describedby",live.id);
 var sequence=0,delay;
 function invalidate(){
  clearTimeout(delay);
  sequence++;
  suggestions.replaceChildren();
  live.className="";
  live.textContent="";
  field.removeAttribute("aria-invalid");
 }
 function changed(immediate){
  invalidate();
  var value=field.value,current=sequence;
  if(!value){live.textContent="Choose a username to check availability.";return;}
  live.textContent="Checking…";
  async function check(){
   var result=await api("/api/auth/username?name="+encodeURIComponent(value));
   if(current!==sequence||field.value!==value||!field.isConnected)return;
   if(!result.ok){
    live.textContent=message(result.data);
    if(result.data.code==="invalid_username"||result.data.code==="username_taken"){
     field.setAttribute("aria-invalid","true");live.className="taken";
    }
    return;
   }
   var available=result.data.available;
   live.textContent=available?"Available ✓":"That username is taken or isn't allowed.";
   field.setAttribute("aria-invalid",String(!available));
   live.className=available?"success":"taken";
   if(!available)(result.data.suggestions||[]).forEach(function(value){
    suggestions.append(button(value,function(){
     field.value=value;field.focus();field.dispatchEvent(new Event("input",{bubbles:true}));
    },"btn tiny"));
   });
  }
  if(immediate)check();else delay=setTimeout(check,250);
 }
 field.addEventListener("input",function(){changed(false);});
 changed(true);
 if(googleFlow)consent(form);
 submit(form,googleFlow?"Finish signup":"Continue",async function(){
  clearFieldErrors();panel.querySelector("#auth-error")?.remove();
  invalidate();
  var submitted=sequence;
  lastUsername=field.value;
  var result=await api(googleFlow?"/api/auth/google/onboard":"/api/auth/signup/username",googleFlow?flowData({accepted:true,username:field.value,fullName:name.value}):{username:field.value});
  if(result.ok)update(result.data);
  else if(submitted===sequence&&field.isConnected)status(message(result.data),result.data.code);
 });
 panel.append(form);if(!googleFlow){panel.append(el("p","or",{class:"account-divider"}));google();}}
 function credentials(){clear("Create your account","/signup/credentials");panel.append(el("p","@"+state.username,{class:"account-handle"}));var form=el("form");var name=input(form,"Full name","text","fullname","name");name.value=state.fullName||"";var email=input(form,"Email address","email","email","email");email.value=state.email||"";var password=input(form,"Password","password","password","new-password");password.minLength=10;var confirmation=input(form,"Confirm password","password","confirmation","new-password");confirmation.minLength=10;form.append(el("p","Use at least 10 characters. No special mix of symbols is required.",{class:"muted"}));consent(form);submit(form,"Send verification code",async function(){if(password.value!==confirmation.value){password.value="";confirmation.value="";status(message({code:"password_mismatch"}));return;}var result=await api("/api/auth/signup/credentials",flowData({accepted:true,fullName:name.value,email:email.value,password:password.value,confirmation:confirmation.value}));password.value="";confirmation.value="";if(result.ok||result.data.stage==="verify"){update(result.data);if(!result.ok)status(message(result.data));}else status(message(result.data));});panel.append(form,el("p","We'll use your email to verify your account.",{class:"muted consent"}));panel.querySelector("h2").before(button("Back to username",async function(){var result=await api("/api/auth/flow/cancel",flowData());if(result.ok){state={};username(false);}else status(message(result.data));},"text-button"));}
 function verification(){clear("Verify your email",state.kind==="reset"?"/reset-password/verify":"/signup/verify");panel.append(el("p","If this email can be used, we've sent a 6-digit code to it. It works for 10 minutes."),el("p",state.email,{class:"account-email mono"}));var form=el("form");form.append(el("label","6-digit code",{id:"code-label"}));var boxes=el("div","",{class:"code-boxes",role:"group","aria-labelledby":"code-label","data-sensitive":""});var fields=[];
 for(var i=0;i<6;i++){(function(index){var digit=el("input","",{type:"text",inputmode:"numeric",pattern:"[0-9]",maxlength:"1",required:"","aria-label":"Digit "+(index+1),autocomplete:index===0?"one-time-code":"off"});fields.push(digit);boxes.append(digit);digit.addEventListener("input",function(){digit.value=digit.value.replace(/[^0-9]/g,"").slice(-1);if(digit.value&&index<5)fields[index+1].focus();});digit.addEventListener("keydown",function(e){if(e.key==="Backspace"&&!digit.value&&index>0)fields[index-1].focus();});digit.addEventListener("paste",function(e){var value=e.clipboardData.getData("text").trim();if(/^[0-9]{6}$/.test(value)){e.preventDefault();value.split("").forEach(function(char,j){fields[j].value=char;});fields[5].focus();}});})(i);}form.append(boxes);submit(form,"Verify email",async function(){var result=await api("/api/auth/flow/verify",flowData({code:fields.map(function(field){return field.value;}).join("")}));fields.forEach(function(field){field.value="";});if(result.ok)update(result.data);else{status(message(result.data));if(result.data.code==="code_expired"){var renewed=await api("/api/auth/flow/resend",flowData());if(renewed.ok){resendAt=Date.now()+60000;status("This code has expired. We've sent you a new one.");}else status(message(renewed.data));}}});panel.append(form);
 var resendAt=Date.now()+((state.retryAfter===undefined?60:state.retryAfter)*1000);var resend=button("",async function(){resend.disabled=true;var result=await api("/api/auth/flow/resend",flowData());resendAt=Date.now()+(result.data.retryAfter||60)*1000;status(result.ok?"If this email can be used, we've sent a 6-digit code to it. It works for 10 minutes.":message(result.data));},"btn");function tick(){var seconds=Math.max(0,Math.ceil((resendAt-Date.now())/1000));resend.disabled=seconds>0;resend.textContent=seconds?"Resend in "+Math.floor(seconds/60)+":"+String(seconds%60).padStart(2,"0"):"Resend code";}tick();timer=setInterval(tick,1000);panel.append(resend);panel.querySelector("h2").before(button("Wrong email?",async function(){if(state.kind==="signup")await action("/api/auth/signup/back");else{var result=await api("/api/auth/flow/cancel",flowData());if(result.ok){state={};resetStart();}else status(message(result.data));}},"text-button"));}
 function authenticatorSetup(setup,onConfirm){
  var canvas=el("canvas","",{"data-sensitive":"","aria-label":"Authenticator QR code",role:"img"});
  var rows=setup.qr||[];canvas.width=rows.length*4;canvas.height=rows.length*4;
  var context=canvas.getContext("2d");context.fillStyle="#fff";context.fillRect(0,0,canvas.width,canvas.height);
  context.fillStyle="#000";rows.forEach(function(row,y){row.split("").forEach(function(value,x){if(value==="1")context.fillRect(x*4,y*4,4,4);});});
  panel.append(canvas,el("p","Or enter this key manually:",{class:"muted"}),el("p",setup.secret,{class:"mono totp-key","data-sensitive":"",id:"totp-key"}));
  var form=el("form");var field=input(form,"Authenticator code","text","totp","one-time-code");field.inputMode="numeric";field.maxLength=6;field.setAttribute("data-sensitive","");
  submit(form,"Confirm authenticator",async function(){var code=field.value;field.value="";await onConfirm(code);});panel.append(form);
 }
 function totpSetup(setup){
  clear("Add two-step security","/signup/totp");panel.append(el("p","Optional: use an authenticator app to protect password sign-in. You can skip this for now."));
  if(setup&&setup.secret)authenticatorSetup(setup,async function(code){
   var result=await api("/api/auth/signup/totp/confirm",flowData({code:code}));
   if(result.ok){recoveryCodes=result.data.recoveryCodes||[];update(result.data);}else status(message(result.data));
  });else panel.append(button("Set up authenticator",async function(){var result=await api("/api/auth/signup/totp/setup",flowData());if(result.ok)totpSetup(result.data);else status(message(result.data));}));
  panel.append(button("Skip for now",async function(){await action("/api/auth/signup/totp/skip");},"btn"));
 }
 function recoveryControls(finishLabel,onFinish){
  var list=el("pre",recoveryCodes.join("\n"),{class:"recovery-codes","data-sensitive":"",id:"recovery-codes"});panel.append(list);
  panel.append(button("Copy codes",async function(){try{await navigator.clipboard.writeText(recoveryCodes.join("\n"));status("Recovery codes copied.");}catch(e){status("Select and copy the codes above, or download them.");}},"btn"));
  panel.append(button("Download codes",function(){var url=URL.createObjectURL(new Blob(["naukri24x7 recovery codes\n\n"+recoveryCodes.join("\n")],{type:"text/plain"}));var anchor=el("a","",{href:url,download:"naukri247-recovery-codes.txt"});anchor.click();setTimeout(function(){URL.revokeObjectURL(url);},1000);},"btn"));
  var label=el("label","",{class:"save-recovery"});var checkbox=el("input","",{type:"checkbox",id:"recovery-saved"});
  label.append(checkbox,document.createTextNode(" I've saved my recovery codes"));panel.append(label);
  var finish=button(finishLabel,async function(){finish.disabled=true;try{await onFinish();}finally{finish.disabled=!checkbox.checked;}});
  finish.disabled=true;checkbox.addEventListener("change",function(){finish.disabled=!checkbox.checked;});panel.append(finish);
 }
 function recovery(){
  clear("Save your recovery codes","/signup/recovery");panel.append(el("p","These ten one-use codes let you sign in if you lose your authenticator. Keep them somewhere safe."));
  if(!recoveryCodes.length){panel.append(button("Generate new recovery codes",async function(){var result=await api("/api/auth/signup/totp/recovery",flowData());if(result.ok){recoveryCodes=result.data.recoveryCodes;recovery();}else status(message(result.data));}));return;}
  recoveryControls("Finish signup",async function(){var result=await api("/api/auth/signup/totp/finish",flowData({saved:true}));if(result.ok){recoveryCodes=[];update(result.data);}else status(message(result.data));});
 }
 function factor(){clear("Two-step verification",state.kind==="reset"?"/reset-password/reset_factor":"/signin/factor");panel.append(el("p","Enter a current authenticator code or one unused recovery code."));var form=el("form");var code=input(form,"Authenticator or recovery code","text","factor","one-time-code");code.maxLength=100;code.setAttribute("data-sensitive","");submit(form,"Verify and continue",async function(){var result=await signingIn("/api/auth/factor",flowData({code:code.value}));code.value="";if(result.ok)update(result.data);else status(message(result.data));});panel.querySelector("h2").before(link("Back to sign in","/signin"));panel.append(form);}
 function resetStart(){clear("Reset your password","/reset-password");panel.append(el("p","We'll email a verification code. Two-step verification is also required if you enabled it."));var form=el("form");var email=input(form,"Email address","email","email","email");submit(form,"Send recovery code",async function(){var result=await api("/api/auth/reset/start",{email:email.value});if(result.ok||result.data.stage==="verify"){update(result.data);if(!result.ok)status(message(result.data));}else status(message(result.data));});panel.querySelector("h2").before(link("Back to sign in","/signin"));panel.append(form);}
 function resetPassword(){clear("Choose a new password","/reset-password/reset_password");panel.append(el("p","All existing sessions will be signed out. Then sign in using your new password."));var form=el("form");var password=input(form,"New password","password","password","new-password");password.minLength=10;var confirmation=input(form,"Confirm new password","password","confirmation","new-password");confirmation.minLength=10;submit(form,"Reset password",async function(){if(password.value!==confirmation.value){password.value="";confirmation.value="";status(message({code:"password_mismatch"}));return;}var result=await api("/api/auth/reset/finish",flowData({password:password.value,confirmation:confirmation.value}));password.value="";confirmation.value="";if(result.ok){state={};signin();status("Password reset. Sign in with your new password.");}else status(message(result.data));});panel.append(form);}
 function profile(){
 ${welcome?"":'location.replace("/accounts/welcome?next="+encodeURIComponent(nextPath));return;'}
 clear("Complete your profile for personalized job matching","/accounts/welcome");panel.append(el("p","You're signed in. Build your profile by hand, or explore jobs and come back whenever you're ready."));var badge=el("div","✓",{class:"profile-ready","aria-hidden":"true"});panel.prepend(badge);
 var openReview=${welcome?PROFILE_SCRIPT:"null;"}
 var picker=el("input","",{type:"file",accept:".pdf,.docx",hidden:""});
 var notice=el("p","",{role:"status","aria-atomic":"true",class:"welcome-notice"});
 function feedback(text,reading){
  notice.classList.toggle("account-message",!!text&&!reading);
  notice.textContent=text;
  if(text)notice.scrollIntoView({block:"nearest",behavior:"instant"});
 }
 panel.append(picker);
 picker.addEventListener("change",async function(){
  var file=picker.files[0];picker.value="";
  if(!file)return;
  var buttons=panel.querySelectorAll("button");
  buttons.forEach(function(b){b.disabled=true;});
  try{await openReview(file,csrf,state.sessionId,feedback);}
  finally{buttons.forEach(function(b){b.disabled=false;});}
 });
 function choice(label,upload,detail){var card=button("",async function(){
  if(upload){picker.click();return;}
  feedback("");
  var result=await api("/api/account/profile-prompt",{});if(result.ok)location.assign("/profile?edit=1");else feedback(message(result.data));
 },"btn profile-choice");
  card.setAttribute("aria-label",label);
  var copy=el("span");copy.append(el("strong",label),el("small",detail));
  card.append(el("span",upload?"↑":"✎",{"aria-hidden":"true"}),copy);
  panel.append(card);
 }
 choice("Upload résumé",true,"PDF or DOCX up to 2 MB. Review the details before saving.");
 panel.append(notice);
 choice("Start from scratch",false,"Add your skills, years and places by hand.");
 panel.append(button("Skip for now",async function(){feedback("");var result=await api("/api/account/profile-prompt",{});if(result.ok)location.assign(nextPath);else feedback(message(result.data));}));panel.append(link("Account settings","/accounts?view=sessions"));}
 ${ACCOUNT_SETTINGS_SCRIPT}
 function show(){if(state.authenticated){if(state.adminOnly===true){if(location.pathname==="/accounts")account();else location.assign(landingPath());return;}if(state.profilePrompt&&location.pathname!=="/accounts")profile();else account();return;}if(state.stage==="credentials")credentials();else if(state.stage==="google_username")username(true);else if(state.stage==="verify")verification();else if(state.stage==="totp")totpSetup();else if(state.stage==="recovery")recovery();else if(state.stage==="login_factor"||state.stage==="reset_factor")factor();else if(state.stage==="login_ready"){action("/api/auth/login/complete");}else if(state.stage==="reset_password")resetPassword();else if(location.pathname.startsWith("/signup"))username(false);else if(location.pathname.startsWith("/reset-password"))resetStart();else signin();}
 async function boot(target){var notice=new URL(location.href).searchParams.get("notice");var path=target||location.pathname;var result=await api("/api/auth/bootstrap");if(!result.ok){clear(path==="/accept"?"We've added Terms of Use":"Sign-in is taking a break");status(path==="/accept"?"We couldn't check your agreement just now. Please try again.":message(result.data));panel.append(button("Try again",function(){boot();},"btn"));return;}csrf=result.data.csrf;state=result.data;if(state.authenticated){if(state.acceptanceRequired){acceptance();return;}if(path==="/accept"){location.replace(landingPath());return;}if(state.adminOnly===true){if(path==="/accounts"){account();return;}location.assign(landingPath());return;}if((path.startsWith("/signin")||path.startsWith("/signup")||path.startsWith("/reset-password"))&&!needsProfilePrompt()){location.assign(nextPath);return;}show();return;}if(path==="/signin")signin();else if(path==="/reset-password"&&state.kind!=="reset")resetStart();else if(path.startsWith("/signup")&&state.kind&&state.kind!=="signup"&&state.kind!=="google"){var cancelled=await api("/api/auth/flow/cancel",flowData());if(!cancelled.ok){clear("Continue securely");status(message(cancelled.data));panel.append(button("Try again",function(){boot(path);},"btn"));return;}state=cancelled.data;username(false);}else show();if(notice)status(message({code:notice}));}
 if(location.pathname!=="/accounts"){
  fetch("/home/catalog",{credentials:"omit",cache:"no-store"}).then(function(response){return response.json();}).then(function(data){
   if(Number.isSafeInteger(data.jobs)&&data.jobs>=0)document.getElementById("auth-count").textContent=(data.cached?"Last known count · ":"")+data.jobs.toLocaleString("en-IN")+" open tech jobs";
  }).catch(function(){});
 }
 boot();
})();`;
