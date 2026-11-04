import { parseJobQuery, queryJobs } from "./filter.ts";
import {
  FAVICON_SVG,
  renderAccounts,
  renderHome,
  renderJob,
  renderJobs,
  renderStatus,
} from "./render.ts";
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

function htmlResponse(body: string, status: number, cookies: string[] = []): Response {
  const headers = new Headers();
  headers.set("content-type", "text/html; charset=utf-8");
  headers.set("x-content-type-options", "nosniff");
  headers.set("referrer-policy", "strict-origin-when-cross-origin");
  headers.set("x-robots-tag", "noindex");
  headers.set(
    "content-security-policy",
    "default-src 'none'; style-src 'unsafe-inline' https://fonts.googleapis.com; font-src https://fonts.gstatic.com; img-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'",
  );
  headers.set("cache-control", "no-store");
  for (const cookie of cookies) headers.append("set-cookie", cookie);
  return new Response(body, { status, headers });
}

function motionOf(cookies: Map<string, string>): "on" | "paused" {
  return cookies.get("naukri247_motion") === "paused" ? "paused" : "on";
}

export function renderFailure(): Response {
  const body = renderStatus(null, null, "on", "This page didn't load", "Something went wrong while drawing this page. Browse the job list again in a moment.", `<a class="btn primary" href="/jobs">Browse jobs</a><a class="btn" href="/">Home</a>`);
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
  const motion = motionOf(cookies);
  const secure = url.protocol === "https:";

  if (request.method === "POST" && (path === "/motion" || path === "/skip-intro")) {
    const form = await request.formData();
    const nextRaw = form.get("next");
    const next = safeNext(typeof nextRaw === "string" ? nextRaw : null, "/");
    if (path === "/skip-intro") {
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
    const state = form.get("state");
    if (state !== "paused" && state !== "on") {
      const body = renderStatus(
        loaded.ok ? loaded.snapshot : null,
        loaded.ok ? loaded.meta : null,
        motion,
        "Motion",
        "That motion setting isn't available.",
        `<a class="btn" href="/">Home</a>`,
      );
      return htmlResponse(body, 400);
    }
    return new Response(null, {
      status: 303,
      headers: {
        location: next,
        "set-cookie": cookieHeader("naukri247_motion", state, secure),
        "cache-control": "no-store",
        "x-robots-tag": "noindex",
      },
    });
  }

  if (request.method !== "GET" && request.method !== "HEAD") {
    const body = renderStatus(
      loaded.ok ? loaded.snapshot : null,
      loaded.ok ? loaded.meta : null,
      motion,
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
      motion,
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
    return htmlResponse(renderHome(snapshot, meta, motion, intro), 200, setCookies);
  }
  if (path === "/jobs") {
    const query = parseJobQuery(url);
    const result = queryJobs(snapshot.jobs, query);
    return htmlResponse(renderJobs(snapshot, meta, query, result, motion), 200);
  }
  if (path === "/accounts") {
    return htmlResponse(renderAccounts(snapshot, meta, motion), 200);
  }
  const jobMatch = /^\/jobs\/([A-Za-z0-9_-]{1,64})$/.exec(path);
  if (jobMatch) {
    const id = jobMatch[1];
    if (id === undefined) {
      return htmlResponse(renderStatus(snapshot, meta, motion, "Job not found", "That job isn't in this preview.", `<a class="btn" href="/jobs">Browse jobs</a>`), 404);
    }
    const job = snapshot.jobs.find((item) => item.id === id);
    if (job === undefined) {
      const body = renderStatus(
        snapshot,
        meta,
        motion,
        "Job not found",
        "That job isn't in this preview. It may be outside this snapshot, or the link is out of date.",
        `<a class="btn primary" href="/jobs">Browse jobs</a>`,
      );
      return htmlResponse(body, 404);
    }
    const from = safeNext(url.searchParams.get("from"), "/jobs");
    return htmlResponse(renderJob(snapshot, meta, job, from, motion), 200);
  }

  const body = renderStatus(
    snapshot,
    meta,
    motion,
    "Page not found",
    "That page isn't part of this preview.",
    `<a class="btn primary" href="/">Home</a><a class="btn" href="/jobs">Browse jobs</a>`,
  );
  return htmlResponse(body, 404);
}
