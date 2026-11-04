import { parseJobQuery, queryJobs } from "./filter.ts";
import {
  FAVICON_SVG,
  renderAccounts,
  renderAccountSecurity,
  renderEmailVerification,
  renderForgotPassword,
  renderHome,
  renderJob,
  renderJobs,
  renderJobsGate,
  renderPrivacy,
  renderProfileBuildStart,
  renderProfileEditor,
  renderResumeReview,
  renderSignIn,
  renderSignUp,
  renderStatus,
  renderTwoStepSetup,
  renderUsernameChoice,
} from "./render.ts";
import type { Chrome } from "./render.ts";
import type { LoadedPreview } from "./snapshot.ts";

const BASE = "https://preview.local";

export function safeNext(raw: string | null, fallback: string): string {
  if (raw === null || raw.length === 0 || raw.length > 500 || raw.includes("\\")) return fallback;
  let url: URL;
  try {
    url = new URL(raw, BASE);
  } catch {
    return fallback;
  }
  if (url.origin !== BASE || url.username !== "" || url.password !== "" || url.hash !== "") return fallback;
  return url.pathname + url.search;
}

function readCookies(header: string | null): Map<string, string> {
  const cookies = new Map<string, string>();
  if (header === null || header === "") return cookies;
  for (const part of header.split(";")) {
    const eq = part.indexOf("=");
    if (eq <= 0) continue;
    const name = part.slice(0, eq).trim();
    const value = part.slice(eq + 1).trim();
    if (name !== "") cookies.set(name, value);
  }
  return cookies;
}

function cookieHeader(name: string, value: string, secure: boolean): string {
  const parts = [`${name}=${value}`, "Path=/", "Max-Age=31536000", "SameSite=Lax", "HttpOnly"];
  if (secure) parts.push("Secure");
  return parts.join("; ");
}

const PAGE_SCRIPT = `(function(){
  var form=document.querySelector("form.filters");
  if(form){
    var timer=0;
    form.addEventListener("change",function(event){var t=event.target;if(!t||t.type==="radio"||t.type==="checkbox")form.requestSubmit();});
    form.addEventListener("input",function(event){var t=event.target;if(!t||t.type==="radio"||t.type==="checkbox"||t.type==="hidden")return;window.clearTimeout(timer);timer=window.setTimeout(function(){form.requestSubmit();},350);});
  }
  var intro=document.querySelector(".intro");
  var reduce=window.matchMedia("(prefers-reduced-motion: reduce)");
  if(intro && !reduce.matches){
    document.documentElement.classList.add("intro-on");
    intro.addEventListener("animationend",function(){document.documentElement.classList.remove("intro-on");intro.remove();});
  }
  document.querySelectorAll(".pair").forEach(function(scene){
    var stage=scene.querySelector(".pair-stage");
    var copy=scene.querySelector(".pair-copy");
    var cards=[].slice.call(scene.querySelectorAll(".pair-card"));
    var steps=[].slice.call(scene.querySelectorAll("[data-phase]"));
    var bar=scene.querySelector(".pair-progress i");
    function renderPair(){
      var still=reduce.matches||window.innerWidth<960||window.innerHeight<740;
      scene.classList.toggle("is-static", still);
      if(still){
        scene.style.removeProperty("--scene-height");
        cards.forEach(function(card){card.style.opacity="";card.style.transform="";});
        if(bar)bar.style.transform="";
        return;
      }
      var tall=330;
      if(copy)tall=Math.max(tall, copy.offsetHeight);
      cards.forEach(function(card){tall=Math.max(tall, card.offsetHeight);});
      scene.style.setProperty("--scene-height", Math.ceil(tall+88)+"px");
      var rect=scene.getBoundingClientRect();
      var p=Math.min(1, Math.max(0,(88-rect.top)/Math.max(1, scene.offsetHeight-stage.offsetHeight)));
      stage.style.setProperty("--scene-progress", p.toFixed(4));
      var mix=Math.min(1, Math.max(0,(p-0.12)/0.72));
      cards.forEach(function(card,i){
        card.style.opacity=i===0?"1":String(mix);
        card.style.transform=i===0?"translateY(-50%)":"translateY(-50%) translateX("+((1-mix)*180).toFixed(1)+"px)";
      });
      steps.forEach(function(btn,i){btn.setAttribute("aria-pressed", i===(mix>0.5?1:0)?"true":"false");});
      if(bar)bar.style.transform="scaleX("+Math.max(0.08,p).toFixed(3)+")";
    }
    steps.forEach(function(btn){
      btn.addEventListener("click", function(){
        if(scene.classList.contains("is-static"))return;
        var phase=Number(btn.getAttribute("data-phase"))||0;
        var top=scene.getBoundingClientRect().top+window.scrollY;
        var distance=scene.offsetHeight-stage.offsetHeight;
        window.scrollTo({top:top-88+distance*(phase?0.92:0.06), behavior:"smooth"});
      });
    });
    window.addEventListener("scroll", function(){window.requestAnimationFrame(renderPair);}, {passive:true});
    window.addEventListener("resize", function(){window.requestAnimationFrame(renderPair);});
    if(document.fonts&&document.fonts.ready)document.fonts.ready.then(function(){window.requestAnimationFrame(renderPair);});
    renderPair();
  });
  document.addEventListener("click", function(e){
    var btn = e.target && e.target.closest ? e.target.closest(".pwd-toggle") : null;
    if(!btn) return;
    var wrap = btn.closest(".pwd-wrap");
    if(!wrap) return;
    var input = wrap.querySelector("input");
    if(!input) return;
    var openEye = btn.querySelector(".eye-open");
    var closedEye = btn.querySelector(".eye-closed");
    if(input.type === "password"){
      input.type = "text";
      btn.setAttribute("aria-label", "Hide password");
      if(openEye) openEye.style.display = "none";
      if(closedEye) closedEye.style.display = "block";
    }else{
      input.type = "password";
      btn.setAttribute("aria-label", "Show password");
      if(openEye) openEye.style.display = "block";
      if(closedEye) closedEye.style.display = "none";
    }
  });
  var cooldownEl = document.getElementById("cooldown");
  if(cooldownEl){
    var remaining = parseInt(cooldownEl.textContent, 10) || 60;
    var timer = setInterval(function(){
      remaining--;
      if(remaining > 0){
        cooldownEl.textContent = remaining + "s";
      }else{
        clearInterval(timer);
        var container = cooldownEl.closest(".auth-hint");
        if(container){
          var form = document.querySelector('form[action="/accounts/verify"]');
          var emailInput = form ? form.querySelector('input[name="email"]') : null;
          var nextInput = form ? form.querySelector('input[name="next"]') : null;
          var emailVal = emailInput ? emailInput.value : "";
          var nextVal = nextInput ? nextInput.value : "/jobs";
          container.innerHTML = '<form method="post" action="/accounts/send-code" style="display:inline"><input type="hidden" name="email" value="' + emailVal + '"><input type="hidden" name="next" value="' + nextVal + '"><button type="submit" style="background:none;border:none;color:var(--accent);cursor:pointer;padding:0;font:inherit;font-weight:600;text-decoration:underline">Resend code</button></form> · <a href="/accounts/signup?next=' + encodeURIComponent(nextVal) + '">Wrong email?</a>';
        }else{
          cooldownEl.textContent = "0s";
        }
      }
    }, 1000);
  }
})();`;

function htmlResponse(body: string, status: number, cookies: string[] = []): Response {
  const nonce = crypto.randomUUID().replaceAll("-", "");
  const html = body.replace("</body>", `<script nonce="${nonce}">${PAGE_SCRIPT}</script></body>`);
  const headers = new Headers();
  headers.set("content-type", "text/html; charset=utf-8");
  headers.set("x-content-type-options", "nosniff");
  headers.set("referrer-policy", "strict-origin-when-cross-origin");
  headers.set("x-robots-tag", "noindex");
  headers.set(
    "content-security-policy",
    `default-src 'none'; script-src 'nonce-${nonce}'; style-src 'unsafe-inline' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; img-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'`,
  );
  headers.set("cache-control", "no-store");
  for (const cookie of cookies) headers.append("set-cookie", cookie);
  return new Response(html, { status, headers });
}

declare const __RESEND_KEY__: string | undefined;

function getResendKey(): string {
  try {
    if (typeof __RESEND_KEY__ !== "undefined" && __RESEND_KEY__) {
      return __RESEND_KEY__;
    }
  } catch {}
  if (typeof process !== "undefined" && process.env?.RESEND_API_KEY) {
    return process.env.RESEND_API_KEY;
  }
  return "";
}

async function sendResendCode(toEmail: string, code: string): Promise<boolean> {
  const apiKey = getResendKey();
  if (!apiKey) return false;
  try {
    const res = await fetch("https://api.resend.com/emails", {
      method: "POST",
      headers: {
        Authorization: `Bearer ${apiKey}`,
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        from: "naukri247 <no-reply@naukri247.tech>",
        to: [toEmail],
        subject: `Your verification code: ${code} — naukri247`,
        html: `<div style="font-family:sans-serif;max-width:480px;margin:0 auto;padding:24px;background:#15110f;color:#f5eee7;border-radius:12px;"><h2 style="color:#ff9b57;margin-top:0;">naukri<b>247</b></h2><p>Your 6-digit verification code is:</p><div style="font-size:32px;font-weight:bold;letter-spacing:6px;background:#211813;padding:16px;text-align:center;border-radius:8px;color:#ff9b57;">${code}</div><p style="color:#b4a79e;font-size:14px;margin-top:20px;">This code works for 10 minutes. If you did not request it, you can safely ignore this email.</p></div>`,
      }),
    });
    return res.ok;
  } catch {
    return false;
  }
}

function themeOf(cookies: Map<string, string>): "dark" | "light" {
  return cookies.get("naukri247_theme") === "light" ? "light" : "dark";
}

function isLoggedIn(cookies: Map<string, string>): boolean {
  return cookies.has("naukri247_session") && (cookies.get("naukri247_session") ?? "").length > 0;
}

function chromeOf(cookies: Map<string, string>, returnTo: string): Chrome {
  return { theme: themeOf(cookies), returnTo, loggedIn: isLoggedIn(cookies) };
}

function pageReturn(path: string, url: URL): string {
  const job = /^\/jobs\/([A-Za-z0-9_-]{1,64})$/.exec(path);
  if (job) return `${path}?from=${encodeURIComponent(safeNext(url.searchParams.get("from"), "/jobs"))}`;
  return safeNext(path + url.search, path === "" ? "/" : path);
}

export function renderFailure(): Response {
  const body = renderStatus(null, null, { theme: "dark", returnTo: "/" }, "This page didn't load", "Something went wrong while drawing this page. Browse the job list again in a moment.", `<a class="btn primary" href="/jobs">Browse jobs</a><a class="btn" href="/">Home</a>`);
  return htmlResponse(body, 500);
}

export async function handleRequest(request: Request, loaded: LoadedPreview): Promise<Response> {
  const url = new URL(request.url);
  let path = url.pathname;
  if (path.length > 1 && path.endsWith("/")) {
    path = path.slice(0, -1);
    return Response.redirect(new URL(path + url.search, url).toString(), 301);
  }
  if (path === "/favicon.svg" && request.method === "GET") {
    return new Response(FAVICON_SVG, {
      status: 200,
      headers: {
        "content-type": "image/svg+xml; charset=utf-8",
        "cache-control": "public, max-age=86400",
        "x-content-type-options": "nosniff",
      },
    });
  }

  const cookies = readCookies(request.headers.get("cookie"));
  const chrome = chromeOf(cookies, pageReturn(path, url));
  const secure = url.protocol === "https:";

  if (request.method === "POST") {
    if (path === "/skip-intro" || path === "/theme") {
      const form = await request.formData();
      const nextRaw = form.get("next");
      const next = safeNext(typeof nextRaw === "string" ? nextRaw : null, "/");
      if (path === "/theme") {
        const theme = form.get("theme");
        if (theme !== "light" && theme !== "dark") {
          const body = renderStatus(
            loaded.ok ? loaded.snapshot : null,
            loaded.ok ? loaded.meta : null,
            chrome,
            "Theme",
            "That theme isn't available.",
            `<a class="btn" href="/">Home</a>`,
          );
          return htmlResponse(body, 400);
        }
        return new Response(null, {
          status: 303,
          headers: {
            location: next,
            "set-cookie": cookieHeader("naukri247_theme", theme, secure),
            "cache-control": "no-store",
            "x-robots-tag": "noindex",
          },
        });
      }
      return new Response(null, {
        status: 303,
        headers: {
          location: next,
          "set-cookie": cookieHeader("naukri247_intro", "1", secure),
          "cache-control": "no-store",
          "x-robots-tag": "noindex",
        },
      });
    }

    if (path === "/accounts/signup") {
      const form = await request.formData();
      const fullNameRaw = form.get("full_name");
      const fullName = typeof fullNameRaw === "string" ? fullNameRaw.trim() : "";
      const usernameRaw = form.get("username");
      const username = typeof usernameRaw === "string" ? usernameRaw.trim().toLowerCase() : "";
      const emailRaw = form.get("email");
      const email = typeof emailRaw === "string" ? emailRaw.trim().toLowerCase() : "";
      const pwdRaw = form.get("password");
      const password = typeof pwdRaw === "string" ? pwdRaw : "";
      const pwdConfirmRaw = form.get("password_confirm");
      const passwordConfirm = typeof pwdConfirmRaw === "string" ? pwdConfirmRaw : "";
      const agree = form.get("agree_privacy");
      const nextRaw = form.get("next");
      const next = safeNext(typeof nextRaw === "string" ? nextRaw : null, "/jobs");

      const opt = { fullName, username, email, next };

      if (!agree) {
        const body = renderSignUp(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          { ...opt, error: "You must agree to the Privacy Policy to create an account." },
        );
        return htmlResponse(body, 400);
      }
      if (!fullName || fullName.length < 2) {
        const body = renderSignUp(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          { ...opt, error: "Please enter your full name." },
        );
        return htmlResponse(body, 400);
      }
      if (!username || !/^[a-z0-9._-]{3,30}$/.test(username)) {
        const body = renderSignUp(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          { ...opt, error: "Username must be 3–30 lowercase characters, digits, '.', '_' or '-'." },
        );
        return htmlResponse(body, 400);
      }
      if (!email || !email.includes("@") || !email.includes(".")) {
        const body = renderSignUp(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          { ...opt, error: "Enter a valid email address." },
        );
        return htmlResponse(body, 400);
      }
      if (password.length < 8) {
        const body = renderSignUp(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          { ...opt, error: "Password must be at least 8 characters." },
        );
        return htmlResponse(body, 400);
      }
      if (password !== passwordConfirm) {
        const body = renderSignUp(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          { ...opt, error: "Passwords do not match." },
        );
        return htmlResponse(body, 400);
      }

      const otpCode = String(Math.floor(100000 + Math.random() * 900000));
      await sendResendCode(email, otpCode);

      const headers = new Headers();
      headers.set("location", `/accounts/verify?email=${encodeURIComponent(email)}&username=${encodeURIComponent(username)}&name=${encodeURIComponent(fullName)}&next=${encodeURIComponent(next)}`);
      headers.set("cache-control", "no-store");
      headers.set("x-robots-tag", "noindex");
      headers.append("set-cookie", cookieHeader("naukri247_pending_otp", otpCode, secure));

      return new Response(null, {
        status: 303,
        headers,
      });
    }

    if (path === "/accounts/verify" || path === "/accounts/verify-code") {
      const form = await request.formData();
      const emailRaw = form.get("email");
      const email = typeof emailRaw === "string" ? emailRaw.trim().toLowerCase() : "";
      const codeRaw = form.get("code");
      const code = typeof codeRaw === "string" ? codeRaw.trim() : "";
      const nextRaw = form.get("next");
      const next = safeNext(typeof nextRaw === "string" ? nextRaw : null, "/jobs");

      const hasKey = Boolean(getResendKey());

      if (!/^\d{6}$/.test(code)) {
        const body = renderEmailVerification(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          { email, error: "Enter the 6-digit code sent to your email.", next, hasResend: hasKey },
        );
        return htmlResponse(body, 400);
      }

      const expectedOtp = cookies.get("naukri247_pending_otp");
      const isValid = (expectedOtp && code === expectedOtp) || (!hasKey && code === "123456");
      if (!isValid) {
        const body = renderEmailVerification(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          { email, error: "That code doesn't match. Please enter the code sent to your email.", next, hasResend: hasKey },
        );
        return htmlResponse(body, 400);
      }

      const sessionId = `n247_${crypto.randomUUID().replaceAll("-", "")}`;
      const target = next === "/accounts" || next === "/accounts/signup" || next === "/accounts/login" || next === "/jobs" ? "/profile/build" : next;
      const verifyHeaders = new Headers();
      verifyHeaders.set("location", `/accounts/2fa/setup?next=${encodeURIComponent(target)}`);
      verifyHeaders.set("cache-control", "no-store");
      verifyHeaders.set("x-robots-tag", "noindex");
      verifyHeaders.append("set-cookie", cookieHeader("naukri247_session", sessionId, secure));
      verifyHeaders.append("set-cookie", "naukri247_pending_otp=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax");

      return new Response(null, {
        status: 303,
        headers: verifyHeaders,
      });
    }

    if (path === "/accounts/2fa/confirm") {
      const form = await request.formData();
      const nextRaw = form.get("next");
      const next = safeNext(typeof nextRaw === "string" ? nextRaw : null, "/jobs");
      const codeRaw = form.get("code");
      const code = typeof codeRaw === "string" ? codeRaw.trim() : "";
      if (!/^\d{6}$/.test(code)) {
        const body = renderTwoStepSetup(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          {
            secretKey: "JBSW Y3DP EHPK 3PXP",
            otpauthUri: "otpauth://totp/naukri247:john.doe?secret=JBSWY3DPEHPK3PXP&issuer=naukri247",
            error: "Enter the 6-digit code shown in your authenticator app.",
            next,
          },
        );
        return htmlResponse(body, 400);
      }
      const recoveryCodes = [
        "A1B2-C3D4", "E5F6-G7H8", "J9K0-L1M2", "N3P4-Q5R6", "S7T8-U9V0",
        "W1X2-Y3Z4", "B5C6-D7E8", "F9G0-H1J2", "K3L4-M5N6", "P7Q8-R9S0",
      ];
      const body = renderTwoStepSetup(
        loaded.ok ? loaded.snapshot : null,
        loaded.ok ? loaded.meta : null,
        chrome,
        {
          secretKey: "JBSW Y3DP EHPK 3PXP",
          otpauthUri: "otpauth://totp/naukri247:john.doe?secret=JBSWY3DPEHPK3PXP&issuer=naukri247",
          recoveryCodes,
          next,
        },
      );
      return htmlResponse(body, 200);
    }

    if (path === "/accounts/login" || path === "/accounts/login-password") {
      const form = await request.formData();
      const identRaw = form.get("identifier");
      const identifier = typeof identRaw === "string" ? identRaw.trim() : "";
      const pwdRaw = form.get("password");
      const password = typeof pwdRaw === "string" ? pwdRaw : "";
      const nextRaw = form.get("next");
      const next = safeNext(typeof nextRaw === "string" ? nextRaw : null, "/jobs");

      if (!identifier || password.length < 8) {
        const body = renderSignIn(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          { identifier, error: "Invalid email/username or password (must be at least 8 characters).", next },
        );
        return htmlResponse(body, 400);
      }

      const sessionId = `n247_${crypto.randomUUID().replaceAll("-", "")}`;
      const target = next === "/accounts" || next === "/accounts/login" ? "/jobs" : next;
      return new Response(null, {
        status: 303,
        headers: {
          location: target,
          "set-cookie": cookieHeader("naukri247_session", sessionId, secure),
          "cache-control": "no-store",
          "x-robots-tag": "noindex",
        },
      });
    }

    if (path === "/accounts/forgot-password") {
      const form = await request.formData();
      const emailRaw = form.get("email");
      const email = typeof emailRaw === "string" ? emailRaw.trim().toLowerCase() : "";
      const nextRaw = form.get("next");
      const next = safeNext(typeof nextRaw === "string" ? nextRaw : null, "/jobs");

      if (!email || !email.includes("@") || !email.includes(".")) {
        const body = renderForgotPassword(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          { email, error: "Enter a valid email address.", next },
        );
        return htmlResponse(body, 400);
      }

      return new Response(null, {
        status: 303,
        headers: {
          location: `/accounts/login?msg=${encodeURIComponent("Password reset code sent to your email (rate limits apply).")}&next=${encodeURIComponent(next)}`,
          "cache-control": "no-store",
          "x-robots-tag": "noindex",
        },
      });
    }

    if (path === "/accounts/send-code") {
      const form = await request.formData();
      const emailRaw = form.get("email");
      const email = typeof emailRaw === "string" ? emailRaw.trim().toLowerCase() : "";
      const nextRaw = form.get("next");
      const next = safeNext(typeof nextRaw === "string" ? nextRaw : null, "/jobs");
      if (!email || !email.includes("@") || !email.includes(".")) {
        const body = renderAccounts(
          loaded.ok ? loaded.snapshot : null,
          loaded.ok ? loaded.meta : null,
          chrome,
          { view: "email", email, error: "Enter a valid email address.", next },
        );
        return htmlResponse(body, 400);
      }
      const otpCode = String(Math.floor(100000 + Math.random() * 900000));
      await sendResendCode(email, otpCode);
      const resendHeaders = new Headers();
      resendHeaders.set("location", `/accounts/verify?email=${encodeURIComponent(email)}&next=${encodeURIComponent(next)}`);
      resendHeaders.set("cache-control", "no-store");
      resendHeaders.set("x-robots-tag", "noindex");
      resendHeaders.append("set-cookie", cookieHeader("naukri247_pending_otp", otpCode, secure));
      return new Response(null, {
        status: 303,
        headers: resendHeaders,
      });
    }

    if (path === "/accounts/logout" || path === "/accounts/delete") {
      return new Response(null, {
        status: 303,
        headers: {
          location: "/accounts/login",
          "set-cookie": "naukri247_session=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax",
          "cache-control": "no-store",
          "x-robots-tag": "noindex",
        },
      });
    }
  }

  if (request.method !== "GET" && request.method !== "HEAD") {
    const body = renderStatus(
      loaded.ok ? loaded.snapshot : null,
      loaded.ok ? loaded.meta : null,
      chrome,
      "That action isn't available",
      "Use the buttons on the page.",
      `<a class="btn primary" href="/jobs">Browse jobs</a>`,
    );
    return htmlResponse(body, 405);
  }

  if (!loaded.ok) {
    const body = renderStatus(
      null,
      null,
      chrome,
      "Job list unavailable",
      "This preview can't read its job snapshot. The packaged list is missing, so there's nothing older to show.",
      `<a class="btn" href="/">Home</a>`,
    );
    return htmlResponse(body, 503);
  }

  const { snapshot, meta } = loaded;
  if (path === "/") {
    const intro = !cookies.has("naukri247_intro");
    const setCookies = intro ? [cookieHeader("naukri247_intro", "1", secure)] : [];
    return htmlResponse(renderHome(snapshot, meta, chrome, intro), 200, setCookies);
  }
  if (path === "/privacy") {
    return htmlResponse(renderPrivacy(snapshot, meta, chrome), 200);
  }
  if (path === "/jobs") {
    if (!isLoggedIn(cookies)) {
      return htmlResponse(renderJobsGate(snapshot, meta, chrome, pageReturn(path, url)), 200);
    }
    const query = parseJobQuery(url);
    const result = queryJobs(snapshot.jobs, query);
    return htmlResponse(renderJobs(snapshot, meta, query, result, chrome), 200);
  }
  if (path === "/accounts/signup" || path === "/signup") {
    const next = safeNext(url.searchParams.get("next"), "/jobs");
    const email = url.searchParams.get("email") || "";
    const username = url.searchParams.get("username") || "";
    const fullName = url.searchParams.get("name") || "";
    return htmlResponse(renderSignUp(snapshot, meta, chrome, { fullName, username, email, next }), 200);
  }
  if (path === "/accounts/verify") {
    const email = url.searchParams.get("email") || "";
    const next = safeNext(url.searchParams.get("next"), "/jobs");
    const hasResend = Boolean(getResendKey());
    return htmlResponse(renderEmailVerification(snapshot, meta, chrome, { email, next, hasResend }), 200);
  }
  if (path === "/accounts/forgot-password") {
    const email = url.searchParams.get("email") || "";
    const next = safeNext(url.searchParams.get("next"), "/jobs");
    return htmlResponse(renderForgotPassword(snapshot, meta, chrome, { email, next }), 200);
  }
  if (path === "/accounts/login" || path === "/login") {
    const next = safeNext(url.searchParams.get("next"), "/jobs");
    const msg = url.searchParams.get("msg") || "";
    return htmlResponse(renderSignIn(snapshot, meta, chrome, { next, message: msg }), 200);
  }
  if (path === "/accounts") {
    const viewRaw = url.searchParams.get("view");
    const view = viewRaw === "code" || viewRaw === "pwd" || viewRaw === "forgot" || viewRaw === "signup" || viewRaw === "verify" ? viewRaw : "email";
    const email = url.searchParams.get("email") || "";
    const next = safeNext(url.searchParams.get("next"), "/jobs");
    return htmlResponse(renderAccounts(snapshot, meta, chrome, { view, email, next }), 200);
  }
  if (path === "/accounts/username") {
    const suggestion = url.searchParams.get("suggestion") || "john.doe";
    return htmlResponse(renderUsernameChoice(snapshot, meta, chrome, { suggestion }), 200);
  }
  if (path === "/accounts/security") {
    const user = { email: "user@example.com", username: "john.doe", hasPassword: true, has2fa: false };
    const sessions = [{ id: "sess-1", userAgent: "Chrome on macOS", ipAddress: "103.21.244.1", current: true }];
    return htmlResponse(renderAccountSecurity(snapshot, meta, chrome, { user, sessions }), 200);
  }
  if (path === "/accounts/2fa/setup") {
    const next = safeNext(url.searchParams.get("next"), "/jobs");
    return htmlResponse(renderTwoStepSetup(snapshot, meta, chrome, {
      secretKey: "JBSW Y3DP EHPK 3PXP",
      otpauthUri: "otpauth://totp/naukri247:john.doe?secret=JBSWY3DPEHPK3PXP&issuer=naukri247",
      next,
    }), 200);
  }
  if (path === "/profile/build") {
    const next = safeNext(url.searchParams.get("next"), "/jobs");
    return htmlResponse(renderProfileBuildStart(snapshot, meta, chrome, { next }), 200);
  }
  if (path === "/profile/review") {
    return htmlResponse(renderResumeReview(snapshot, meta, chrome, {
      filename: "resume_2026.pdf",
      fileSize: 142000,
      statuses: {
        Basics: "Found",
        Education: "Found",
        Experience: "Check this",
        Projects: "Found",
        Skills: "Found",
        Achievements: "Found",
        Certifications: "Empty",
        "Work preferences": "Empty",
      },
      skills: ["Python", "Go", "PostgreSQL", "React", "Docker", "FastAPI", "PyTorch"],
      message: "We filled 6 of 8 sections. Check the ones marked below — you can edit everything.",
    }), 200);
  }
  if (path === "/profile" || path === "/profile/edit") {
    const mockProfile = {
      fullName: "John Doe",
      headline: "Software Engineer · Distributed Systems",
      currentCity: "Bengaluru",
      summary: "Backend engineer focused on high-throughput microservices.",
      yearsOfExperience: 2.0,
      yoeOverride: false,
      complete: false,
      skills: [{ skillName: "Go" }, { skillName: "Python" }, { skillName: "PostgreSQL" }, { skillName: "React" }, { skillName: "Docker" }],
      preferences: { targetRoles: ["backend", "full_stack"], preferredLocations: ["Bengaluru", "Remote"] },
    };
    const mockTaxonomy = [
      {
        id: "software_it",
        name: "Software & IT",
        subdomains: [
          { id: "backend", name: "Backend" },
          { id: "full_stack", name: "Full stack" },
          { id: "frontend", name: "Frontend" },
          { id: "ai_ml", name: "AI / ML" },
          { id: "devops_cloud", name: "DevOps / Cloud / SRE" },
        ],
      },
      {
        id: "hardware_electronics",
        name: "Chips & Electronics",
        subdomains: [
          { id: "embedded_firmware", name: "Embedded / firmware" },
          { id: "asic_digital_design", name: "Digital / ASIC / RTL design" },
        ],
      },
    ];
    return htmlResponse(renderProfileEditor(snapshot, meta, chrome, { profile: mockProfile, taxonomy: mockTaxonomy }), 200);
  }
  const jobMatch = /^\/jobs\/([A-Za-z0-9_-]{1,64})$/.exec(path);
  if (jobMatch) {
    if (!isLoggedIn(cookies)) {
      return htmlResponse(renderJobsGate(snapshot, meta, chrome, pageReturn(path, url)), 200);
    }
    const id = jobMatch[1];
    if (id === undefined) {
      return htmlResponse(renderStatus(snapshot, meta, chrome, "Job not found", "That job isn't in this preview.", `<a class="btn" href="/jobs">Browse jobs</a>`), 404);
    }
    const job = snapshot.jobs.find((item) => item.id === id);
    if (job === undefined) {
      const body = renderStatus(
        snapshot,
        meta,
        chrome,
        "Job not found",
        "That job isn't in this preview. It may be outside this snapshot, or the link is out of date.",
        `<a class="btn primary" href="/jobs">Browse jobs</a>`,
      );
      return htmlResponse(body, 404);
    }
    const from = safeNext(url.searchParams.get("from"), "/jobs");
    return htmlResponse(renderJob(snapshot, meta, job, from, chrome), 200);
  }

  const body = renderStatus(
    snapshot,
    meta,
    chrome,
    "Page not found",
    "That page isn't part of this preview.",
    `<a class="btn primary" href="/">Home</a><a class="btn" href="/jobs">Browse jobs</a>`,
  );
  return htmlResponse(body, 404);
}
