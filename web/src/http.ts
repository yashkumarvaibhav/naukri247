import { PROFILE_SCRIPT } from "./profile.ts";
import { TRACKER_SCRIPT } from "./tracker.ts";
import { JOB_PANEL_SCRIPT } from "./panel.ts";
import { WAIT_DELAY_MS, WAIT_SCRIPT, waitMarkup } from "./waiting.ts";
import { ACCOUNT_SCRIPT, canonicalOriginResponse, forwardAccount, readApi } from "./accounts.ts";
import { decideAdmin, renderLocked, type AdminHeaderMeta } from "./admin-suite.ts";
import { ADMIN_SCRIPT, ANNOUNCEMENT_SCRIPT, REPORT_SCRIPT } from "./admin-script.ts";
import type { AccountEnv } from "./accounts.ts";
import { jobsHref, PAGE_SIZE, parseJobQuery, queryJobs } from "./filter.ts";
import { fetchLiveJob, fetchLiveList, fetchOutageCatalog, fetchSavedSuppressions, fetchSharedPreview } from "./live.ts";
import { edgeCoverageStore, publicCoverage, type CoverageStore } from "./coverage.ts";
import { catalogResponse, CATALOG_REFRESH_SCRIPT, edgeStatsStore, homeStats } from "./stats.ts";
import type { StatsStore } from "./stats.ts";
import type { Live, LiveList } from "./live.ts";
import type { JobQuery, LiveJob, PreviewJob } from "./types.ts";
import {
  CHECK_LIGHT_SVG,
  CHECK_SVG,
  FAVICON_SVG,
  escapeHtml,
  jobDocumentTitle,
  renderProfile,
  renderPrivacy,
  renderAccountDeleted,
  renderBot,
  renderCoverage,
  renderAccounts,
  renderHome,
  renderJobFrame,
  renderJobPanel,
  renderJobs,
  renderSharedJob,
  renderStatus,
  renderWaitingFrame,
  renderOwnerDashboard,
  renderAdminSuite,
} from "./render.ts";
import type { Chrome, ListView } from "./render.ts";
import { parseOwnerOverview } from "./admin.ts";
import type { OwnerView } from "./admin.ts";
import { KEY_DIRECTORY_PATH, webBotKeyDirectory } from "./web-bot-auth.ts";
import { visibleSavedJobs, type LoadedPreview, type SavedCatalog } from "./snapshot.ts";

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

export function safeAdminNext(raw: string | null): string {
  const next = safeNext(raw, "/admin");
  if (next === "/admin" || next === "/admin/invite") return next;
  const path = new URL(next, BASE).pathname;
  return /^\/admin\/sections\/[a-z0-9-]{1,40}$/.test(path) && next === path ? next : "/admin";
}

export function safeJobNext(raw: string | null): string {
  const next = safeNext(raw, "/jobs");
  if (next === "/accounts" || next === "/admin" || next === "/admin/invite") return next;
  const path = new URL(next, BASE).pathname;
  if (/^\/admin\/sections\/[a-z0-9-]{1,40}$/.test(path) && next === path) return next;
  return /^(?:\/profile|\/jobs(?:\/[A-Za-z0-9_-]{1,64})?)$/.test(path) ? next : "/jobs";
}

const SINGLE_JOB = /^\/jobs\/([A-Za-z0-9_-]{1,64})$/;

/**
 * The one jobs-list context for the signed-in panel and the sign-in return.
 * It must be a same-origin /jobs URL within 500 characters, with no credentials,
 * hash, backslash or repeated parameter. Supported filters and the page are kept
 * in canonical form. Any other parameter is omitted. Anything else is not a list.
 */
function jobsListContext(raw: string | null): string | null {
  if (raw === null || raw.length === 0 || raw.length > 500 || raw.includes("\\")) return null;
  let url: URL;
  try {
    url = new URL(raw, BASE);
  } catch {
    return null;
  }
  if (url.origin !== BASE || url.username !== "" || url.password !== "" || url.hash !== "") return null;
  if (url.pathname !== "/jobs") return null;
  const keys = [...url.searchParams.keys()];
  if (new Set(keys).size !== keys.length) return null;
  return jobsHref(parseJobQuery(url));
}

/** A panel returns only to that list. An unsupported context becomes /jobs. */
export function safeListReturn(raw: string | null): string {
  return jobsListContext(raw) ?? "/jobs";
}

/**
 * Sign-in destination for one job. The same list context is kept only when the
 * original assembled return still fits in 500 characters. Otherwise the job path is kept.
 * A recognized `layout=job` stays on that return. Any other layout is omitted.
 */
export function jobSignInReturn(path: string, from: string | null, layout: string | null = null): string {
  if (!SINGLE_JOB.test(path)) return "/jobs";
  const job = layout === "job" ? `${path}?layout=job` : path;
  const list = jobsListContext(from);
  if (list === null || from === null) return job;
  if (`${path}?from=${encodeURIComponent(from)}`.length > 500) return job;
  const destination = layout === "job"
    ? `${path}?layout=job&from=${encodeURIComponent(list)}`
    : `${path}?from=${encodeURIComponent(list)}`;
  return destination.length <= 500 ? destination : job;
}

function nextCookie(next: string, secure: boolean): string {
  return `naukri247_next=${encodeURIComponent(next)}; Path=/; Max-Age=1800; SameSite=Lax; HttpOnly${secure ? "; Secure" : ""}`;
}

function intendedJob(url: URL, cookies: Map<string, string>): string {
  const supplied = url.searchParams.get("next");
  if (supplied !== null) return safeJobNext(supplied);
  try { return safeJobNext(decodeURIComponent(cookies.get("naukri247_next") ?? "/jobs")); }
  catch { return "/jobs"; }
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
  if(location.pathname==="/jobs"||location.pathname.startsWith("/jobs/")){
    window.addEventListener("pagehide",function(){var content=document.getElementById("content");if(content){content.replaceChildren();content.setAttribute("aria-busy","true");}document.title="naukri24x7";});
    window.addEventListener("pageshow",function(event){if(event.persisted)location.reload();});
  }
  window.addEventListener("click",function(event){
    var link=event.target.closest && event.target.closest('.header a[href="/jobs"]');
    if(!link||!document.getElementById("header-signout")||location.pathname.startsWith("/jobs")||
       event.defaultPrevented||event.button!==0||event.ctrlKey||event.metaKey||event.shiftKey||event.altKey)return;
    window.naukri247Wait?.("LOADING JOBS");
  });
  var signout=document.getElementById("header-signout");
  if(signout)signout.addEventListener("click",async function(){signout.disabled=true;var status=document.getElementById("header-status");try{var me=await fetch("/api/auth/me",{cache:"no-store"});var data=await me.json();if(!me.ok)throw Error();var r=await fetch("/api/auth/signout",{method:"POST",headers:{"Content-Type":"application/json","X-CSRF-Token":data.csrf},body:"{}"});if(!r.ok)throw Error();if(typeof BroadcastChannel!=="undefined"){var c=new BroadcastChannel("naukri247-account");c.postMessage("signed-out");c.close();}window.dispatchEvent(new Event("naukri247-signout"));location.assign("/signin");}catch(e){signout.disabled=false;if(status)status.textContent="We couldn't sign out right now. Try again.";}});
  document.addEventListener("click",function(event){var mirror=event.target&&event.target.closest&&event.target.closest("[data-admin-signout]");if(mirror&&signout){event.preventDefault();if(!signout.disabled)signout.click();}});
  document.querySelectorAll(".account-menu").forEach(function(menu){menu.addEventListener("keydown",function(e){if(e.key==="Escape"&&menu.open){e.preventDefault();e.stopPropagation();menu.open=false;menu.querySelector("summary").focus();}});});
  var themeChain=Promise.resolve();
  document.addEventListener("submit",function(event){
    var form=event.target;
    if(!form||form.getAttribute("action")!=="/theme")return;
    var button=event.submitter;
    if(!button||(button.value!=="light"&&button.value!=="dark"))return;
    event.preventDefault();
    var theme=button.value;
    var nextTheme=theme==="dark"?"light":"dark";
    document.documentElement.setAttribute("data-theme",theme);
    var meta=document.querySelector('meta[name="theme-color"]');
    if(meta)meta.setAttribute("content",theme==="light"?"#f4f4f5":"#101012");
    document.querySelectorAll('form[action="/theme"] button[name="theme"]').forEach(function(toggle){
      toggle.value=nextTheme;
      toggle.textContent=nextTheme==="light"?"Light theme":"Dark theme";
    });
    var nextField=form.querySelector('input[name="next"]');
    var nextUrl=nextField&&nextField.value?nextField.value:"/";
    var body="theme="+encodeURIComponent(theme)+"&next="+encodeURIComponent(nextUrl);
    var status=document.getElementById("theme-status");
    if(status)status.textContent="";
    themeChain=themeChain.then(function(){
      return fetch("/theme",{method:"POST",credentials:"same-origin",cache:"no-store",redirect:"manual",keepalive:true,headers:{"content-type":"application/x-www-form-urlencoded","x-naukri247-theme":"1"},body:body}).then(function(response){
        if(!response||!response.ok)throw new Error("theme");
        var saved=document.getElementById("theme-status");
        if(saved)saved.textContent="";
      }).catch(function(){
        var note=document.getElementById("theme-status");
        if(note)note.textContent="This theme couldn't be saved. It will reset when you leave this page.";
      });
    });
  });
  var jobsPath=location.pathname;
  if((jobsPath==="/jobs"||/^\\/jobs\\/[A-Za-z0-9_-]{1,64}$/.test(jobsPath))&&document.getElementById("header-signout")){
    var jobsNav=performance.getEntriesByType&&performance.getEntriesByType("navigation")[0];
    var jobsKind=jobsNav&&jobsNav.type;
    if(jobsKind==="navigate"||jobsKind==="reload"||jobsKind==="back_forward"||jobsKind==="prerender"){
      var jobsSent=false;
      function recordJobsOpen(){
        if(jobsSent||document.prerendering||document.visibilityState==="hidden")return;
        jobsSent=true;
        fetch("/api/account/usage-activity",{cache:"no-store",credentials:"same-origin"}).then(function(pref){
          if(!pref.ok)return null;return pref.json();
        }).then(function(pref){
          if(!pref||pref.enabled!==true||pref.collectionEnabled!==true)return null;
          return fetch("/api/auth/me",{cache:"no-store",credentials:"same-origin"}).then(function(me){
            if(!me.ok)return null;return me.json();
          });
        }).then(function(data){
          if(!data||typeof data.csrf!=="string")return;
          return fetch("/api/account/usage-activity",{method:"POST",credentials:"same-origin",cache:"no-store",keepalive:true,headers:{"Content-Type":"application/json","X-CSRF-Token":data.csrf},body:"{}"});
        }).catch(function(){});
      }
      function armJobsOpen(){
        if(document.prerendering){document.addEventListener("prerenderingchange",armJobsOpen,{once:true});return;}
        if(document.visibilityState==="hidden"){
          document.addEventListener("visibilitychange",function shown(){
            if(document.visibilityState!=="visible")return;
            document.removeEventListener("visibilitychange",shown);
            recordJobsOpen();
          });
          return;
        }
        recordJobsOpen();
      }
      armJobsOpen();
    }
  }
})();`;

// Home is readable in flow before enhancement. One frame callback updates all scenes.
const LANDING_MOTION = `(function(){
  const home=document.querySelector(".landing-page");
  const header=home.querySelector(".header");
  const reduce=matchMedia("(prefers-reduced-motion: reduce)");
  const desktop=matchMedia("(min-width: 1051px) and (min-height: 760px)");
  const touch=matchMedia("(min-height: 650px)");
  const clamp=value=>Math.min(1,Math.max(0,value));
  const story=home.querySelector(".listing-story");
  const world=story.querySelector(".listing-world");
  const controls=story.querySelector(".listing-controls");
  const steps=Array.from(story.querySelectorAll(".listing-step"));
  const buttons=Array.from(controls.querySelectorAll("button"));
  const labels=["opening","collect","merge","match"];
  let listingProgress=-1;
  const scenes=Array.from(home.querySelectorAll(".pair-stage"),stage=>{
    const element=stage.closest(".pair");
    return {
      element,
      stage,
      copy:element.querySelector(".pair-copy"),
      visual:element.querySelector(".pair-visual"),
      art:element.querySelector(".scene-art"),
      controls:element.querySelector(".pair-steps"),
      buttons:Array.from(element.querySelectorAll("[data-phase]")),
      cards:Array.from(element.querySelectorAll(".pair-card")),
      progress:null,
      phase:-1
    };
  });
  let top=0;
  let frame=0;
  let needsLayout=true;
  let firstLayout=true;
  function configure(){
    top=header.offsetHeight;
    home.style.setProperty("--home-header",top+"px");
    const mode=reduce.matches?"":desktop.matches?"desktop":touch.matches?"touch":"";
    if(mode)story.dataset.listingMotion=mode;
    else {
      delete story.dataset.listingMotion;
      delete world.dataset.phaseState;
      world.removeAttribute("style");
      listingProgress=-1;
    }
    controls.hidden=mode!=="desktop";
    const anchor=location.hash.slice(1);
    const anchored=firstLayout&&scenes.find(scene=>
      scene.element.id===anchor&&Math.abs(scene.element.getBoundingClientRect().top-top)<90);
    firstLayout=false;
    const modes=scenes.map(scene=>{
      if(reduce.matches)return "";
      if(!desktop.matches)return "flow";
      const stageStyle=getComputedStyle(scene.stage);
      const padding=parseFloat(stageStyle.paddingTop)+parseFloat(stageStyle.paddingBottom);
      const controlsHeight=scene.controls.hidden?scene.buttons.length*48+20:0;
      const height=Math.max(scene.copy.offsetHeight+controlsHeight,scene.visual.offsetHeight)+padding+1;
      return height<=innerHeight-top?"pinned":"flow";
    });
    scenes.forEach((scene,index)=>{
      const mode=modes[index];
      if(mode)scene.element.dataset.motion=mode;
      else delete scene.element.dataset.motion;
      scene.controls.hidden=mode!=="pinned";
      if(!mode){
        scene.progress=null;
        scene.stage.style.removeProperty("--scene-progress");
        scene.cards.forEach(card=>card.style.removeProperty("--card-reveal"));
      }
    });
    if(anchored)anchored.element.scrollIntoView({behavior:"instant"});
  }
  function readingLine(){
    const available=innerHeight-top;
    return story.dataset.listingMotion==="desktop"
      ? top+available*0.36
      : top+Math.min(available*0.78,world.offsetHeight+48);
  }
  function readListing(){
    if(!story.dataset.listingMotion)return -1;
    const line=readingLine();
    const positions=steps.map(step=>step.getBoundingClientRect().top);
    // Arrive at each pose when its copy meets the reading line; use the
    // preceding part of the scroll for the transformation in either direction.
    return positions.reduce((progress,position,index)=>{
      const distance=index===0?Math.min(410,innerHeight*0.46):positions[index]-positions[index-1];
      return progress+clamp((line-position)/Math.max(1,distance)+1);
    },0);
  }
  function drawListing(value){
    const progress=Number(value.toFixed(3));
    if(progress<0||progress===listingProgress)return;
    listingProgress=progress;
    const ease=x=>x*x*(3-2*x);
    const gather=ease(clamp(progress));
    const merge=ease(clamp(progress-1));
    const rank=ease(clamp(progress-2));
    world.style.setProperty("--listing-progress",String(progress));
    world.style.setProperty("--gather",String(gather));
    world.style.setProperty("--merge",String(merge));
    world.style.setProperty("--rank",String(rank));
    world.style.setProperty("--copies",String((0.83+gather*0.17)*(1-clamp((merge-0.58)/0.42))));
    const phase=Math.min(3,Math.floor(progress+0.2));
    if(world.dataset.phaseState===labels[phase])return;
    world.dataset.phaseState=labels[phase];
    buttons.forEach((button,index)=>button.setAttribute("aria-pressed",String(index+1===phase)));
  }
  function update(){
    frame=0;
    if(needsLayout){
      needsLayout=false;
      configure();
    }
    if(reduce.matches)return;
    const listing=readListing();
    const progress=scenes.map(scene=>{
      if(scene.element.dataset.motion==="pinned"){
        const bounds=scene.element.getBoundingClientRect();
        return clamp((top-bounds.top)/Math.max(1,bounds.height-scene.stage.offsetHeight));
      }
      const art=scene.art.getBoundingClientRect();
      return clamp((innerHeight-art.top)/Math.max(1,innerHeight-top+art.height*0.24));
    });
    drawListing(listing);
    scenes.forEach((scene,index)=>{
      const value=progress[index];
      const p=Number(value.toFixed(3));
      if(p===scene.progress)return;
      scene.progress=p;
      scene.stage.style.setProperty("--scene-progress",String(p));
      const intervals=scene.cards.length-1;
      scene.cards.forEach((card,phase)=>{
        const reveal=phase===0?1:clamp((p*intervals-phase+0.88)/0.76);
        card.style.setProperty("--card-reveal",String(reveal));
      });
      const phase=Math.min(intervals,Math.floor(p*intervals+0.18));
      if(phase===scene.phase)return;
      scene.phase=phase;
      scene.buttons.forEach((button,i)=>button.setAttribute("aria-pressed",String(phase===i)));
    });
  }
  function schedule(){
    if(!frame)frame=requestAnimationFrame(update);
  }
  function resize(){
    needsLayout=true;
    schedule();
  }
  buttons.forEach((button,index)=>{
    button.addEventListener("click",()=>{
      if(story.dataset.listingMotion!=="desktop")return;
      const target=steps[index].getBoundingClientRect().top;
      window.scrollTo({top:scrollY+target-readingLine()+2,behavior:"smooth"});
    });
  });
  scenes.forEach(scene=>scene.buttons.forEach((button,index)=>{
    button.addEventListener("click",()=>{
      if(scene.element.dataset.motion!=="pinned")return;
      const bounds=scene.element.getBoundingClientRect();
      const travel=bounds.height-scene.stage.offsetHeight;
      const progress=0.025+0.945*index/(scene.buttons.length-1);
      window.scrollTo({top:scrollY+bounds.top-top+travel*progress,behavior:"smooth"});
    });
  }));
  scenes.forEach(scene=>scene.buttons.forEach((button,index)=>{
    button.addEventListener("click",()=>{
      if(scene.element.dataset.motion!=="pinned")return;
      const bounds=scene.element.getBoundingClientRect();
      const travel=bounds.height-scene.stage.offsetHeight;
      const progress=0.025+0.945*index/(scene.buttons.length-1);
      window.scrollTo({top:scrollY+bounds.top-top+travel*progress,behavior:"smooth"});
    });
  }));
  window.addEventListener("scroll",schedule,{passive:true});
  window.addEventListener("resize",resize,{passive:true});
  reduce.addEventListener("change",resize);
  desktop.addEventListener("change",resize);
  touch.addEventListener("change",resize);
  if("ResizeObserver" in window)new ResizeObserver(resize).observe(header);
  document.fonts?.ready.then(resize);
  requestAnimationFrame(schedule);
})();`;

function htmlResponse(body: string, status: number, cookies: string[] = [], fragment = false, nonce = htmlNonce()): Response {
  // The profile client is only needed where its root exists. A function replacer keeps "$" sequences in scripts literal.
  const profile = body.includes('id="profile-editor"') || body.includes('id="open-profile"') ? PROFILE_SCRIPT : "";
  const jobsPanel = body.includes('class="jobs-shell"') ? JOB_PANEL_SCRIPT : "";
  const tracker = jobsPanel ? TRACKER_SCRIPT : "";
  const catalog = body.includes("data-catalog-refresh") ? CATALOG_REFRESH_SCRIPT : "";
  const adminScript = body.includes("data-admin-suite") || body.includes("data-admin-invite") ? ADMIN_SCRIPT : "";
  const reportScript = body.includes("data-report-job") || body.includes('class="jobs-shell"') ? REPORT_SCRIPT : "";
  const announcement = body.includes('class="adm-page"') ? "" : ANNOUNCEMENT_SCRIPT;
  const scripts = (body.includes('class="landing-page"')
    ? PAGE_SCRIPT + LANDING_MOTION + catalog
    : WAIT_SCRIPT + PAGE_SCRIPT + jobsPanel + ACCOUNT_SCRIPT + profile + tracker + adminScript + reportScript) + announcement;
  const html = fragment ? body : body.replace("</body>", () => `<script nonce="${nonce}">${scripts}</script></body>`);
  return new Response(html, { status, headers: htmlHeaders(nonce, cookies) });
}

function htmlNonce(): string {
  return crypto.randomUUID().replaceAll("-", "");
}

function htmlHeaders(nonce: string, cookies: string[]): Headers {
  const headers = new Headers();
  headers.set("content-type", "text/html; charset=utf-8");
  headers.set("x-content-type-options", "nosniff");
  headers.set("referrer-policy", "strict-origin-when-cross-origin");
  headers.set("x-robots-tag", "noindex");
  headers.set(
    "content-security-policy",
    `default-src 'none'; connect-src 'self'; script-src 'nonce-${nonce}'; style-src 'unsafe-inline'; font-src 'self'; img-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'`,
  );
  headers.set("cache-control", "private, no-store");
  headers.set("vary", "Cookie");
  for (const cookie of cookies) headers.append("set-cookie", cookie);
  return headers;
}

const MAIN_OPEN = '<main id="content" class="wrap">';

function initialJobsStream(chrome: Chrome, cookies: string[], finish: (nonce: string) => Promise<Response>): Response {
  const nonce = htmlNonce();
  const waitingFrame = renderWaitingFrame(chrome);
  const prefix = waitingFrame.slice(0, waitingFrame.indexOf(MAIN_OPEN));
  const encoder = new TextEncoder();
  let cancelled = false;
  const body = new ReadableStream<Uint8Array>({
    start(controller) {
      controller.enqueue(encoder.encode(prefix + waitMarkup("LOADING JOBS", "data-initial-jobs")));
      void finish(nonce).then(async (response) => {
        if (cancelled) return;
        const redirect = response.headers.get("location");
        if (redirect) {
          const destination = safeJobNext(new URL(redirect, BASE).searchParams.get("next"));
          const auth = new URL(redirect, BASE);
          const next = auth.origin === BASE && (auth.pathname === "/signin" || auth.pathname === "/accounts/welcome")
            ? auth.pathname + auth.search
            : "/signin?next=" + encodeURIComponent(destination);
          const scriptValue = JSON.stringify(next).replaceAll("<", "\\u003c");
          controller.enqueue(encoder.encode(`${MAIN_OPEN}<a class="btn" href="${escapeHtml(next)}">Continue to sign-in</a></main><script nonce="${nonce}">location.replace(${scriptValue})</script></body></html>`));
        } else {
          const html = await response.text();
          if (cancelled) return;
          controller.enqueue(encoder.encode(html.slice(html.indexOf(MAIN_OPEN))));
        }
        controller.close();
      }).catch((error: unknown) => { if (!cancelled) controller.error(error); });
    },
    cancel() { cancelled = true; },
  });
  return new Response(body, { headers: htmlHeaders(nonce, cookies) });
}

async function beforeWait<T>(pending: Promise<T>, delay: number): Promise<T | null> {
  if (delay <= 0) return Promise.race([pending, Promise.resolve(null)]);
  let timer: ReturnType<typeof setTimeout> | undefined;
  try {
    return await Promise.race([pending, new Promise<null>((resolve) => { timer = setTimeout(() => resolve(null), delay); })]);
  } finally {
    clearTimeout(timer);
  }
}

function themeOf(cookies: Map<string, string>): "dark" | "light" {
  return cookies.get("naukri247_theme") === "light" ? "light" : "dark";
}

function chromeOf(cookies: Map<string, string>, returnTo: string): Chrome {
  return { theme: themeOf(cookies), returnTo };
}

function pageReturn(path: string, url: URL): string {
  if (SINGLE_JOB.test(path)) return jobSignInReturn(path, url.searchParams.get("from"), url.searchParams.get("layout"));
  return safeNext(path + url.search, path === "" ? "/" : path);
}

function sessionReturn(path: string, url: URL): string {
  if (SINGLE_JOB.test(path)) return jobSignInReturn(path, url.searchParams.get("from"), url.searchParams.get("layout"));
  return safeJobNext(url.pathname + url.search);
}

function ownerSeekerPage(path: string): boolean {
  return path === "/" || path === "/accounts/welcome" || path === "/jobs" || path === "/profile" || path === "/tracker" || path.startsWith("/jobs/");
}

function listQueryFrom(from: string): JobQuery {
  const parsed = new URL(from, BASE);
  if (parsed.pathname !== "/jobs") return parseJobQuery(new URL("/jobs", BASE));
  return parseJobQuery(parsed);
}

function publicOrigin(env: AccountEnv): string | null {
  try {
    const configured = env.NAUKRI247_PUBLIC_ORIGIN ?? "https://naukri247.tech";
    const canonical = new URL(configured);
    if (configured !== canonical.origin || canonical.username || canonical.password ||
      !(canonical.protocol === "https:" || (canonical.protocol === "http:" && canonical.hostname === "127.0.0.1"))) return null;
    return canonical.origin;
  } catch {
    return null;
  }
}

function liveView(query: JobQuery, list: LiveList): ListView {
  // The page number is for "Showing 21–40" only; the cursor decides what is shown.
  const cursor = query.after !== null || query.before !== null;
  const page = list.prev === null ? 1 : Math.max(2, cursor ? query.page : 2);
  return {
    live: true,
    jobs: list.jobs,
    matches: list.matches,
    total: list.total,
    page,
    pageCount: Math.max(1, Math.ceil(list.total / PAGE_SIZE)),
    problem: "none",
    prevHref: list.prev === null ? null : page <= 2 ? jobsHref(query, { page: 1 }) : jobsHref(query, { before: list.prev, after: null, page: page - 1 }),
    nextHref: list.next === null ? null : jobsHref(query, { after: list.next, before: null, page: page + 1 }),
    firstHref: jobsHref(query, { page: 1 }),
    lastHref: null,
    savedAt: null,
    typePaused: false,
  };
}

function savedView(query: JobQuery, snapshot: SavedCatalog, now: number, suppressed: Set<string>): ListView | null {
  const eligible = visibleSavedJobs(snapshot, now);
  if (eligible.length === 0) return null;
  // The saved catalog uses page numbers and pauses the type and fresher filters.
  const result = queryJobs(eligible.filter((job) => !suppressed.has(job.id)), query);
  const at = (page: number) => jobsHref(query, { page, after: null, before: null });
  return {
    live: false,
    jobs: result.jobs,
    total: result.total,
    page: result.page,
    pageCount: result.pageCount,
    problem: result.problem,
    prevHref: result.problem === "none" && query.page > 1 && query.page <= result.pageCount ? at(query.page - 1) : null,
    nextHref: result.problem === "none" && query.page < result.pageCount ? at(query.page + 1) : null,
    firstHref: at(1),
    lastHref: at(result.pageCount),
    savedAt: result.jobs.length > 0 ? snapshot.exportedAt : null,
    typePaused: query.jobType !== "all",
  };
}

function problemView(query: JobQuery): ListView {
  return {
    live: true, jobs: [], total: 0, page: 1, pageCount: 1, problem: query.yearsInvalid ? "years" : "order",
    prevHref: null, nextHref: null, firstHref: "/jobs", lastHref: null, savedAt: null, typePaused: false,
  };
}

export function renderFailure(): Response {
  const body = renderStatus(null, null, { theme: "dark", returnTo: "/" }, "This page didn't load", "Something went wrong while drawing this page. Try again in a moment.", `<a class="btn primary" href="/jobs">Browse jobs</a><a class="btn" href="/">Home</a>`);
  return htmlResponse(body, 500);
}

const defaultStatsStore: StatsStore = edgeStatsStore();
const defaultCoverageStore = edgeCoverageStore();

export interface WorkerEnv extends AccountEnv {
  NAUKRI247_WBA_PRIVATE_KEY?: string;
}

export async function handleRequest(request: Request, loaded: LoadedPreview, env: WorkerEnv = {}, accountFetch: typeof fetch = fetch, statsStore: StatsStore = defaultStatsStore, now: () => number = Date.now, coverageStore: CoverageStore = defaultCoverageStore): Promise<Response> {
  const canonical = canonicalOriginResponse(request, env);
  if (canonical) return canonical;
  const url = new URL(request.url);
  let path = url.pathname;
  if (path === KEY_DIRECTORY_PATH) return webBotKeyDirectory(url, request.method, env.NAUKRI247_WBA_PRIVATE_KEY, now);
  const requestStarted = Date.now();
  const documentRead = request.method === "GET" && request.headers.get("sec-fetch-mode") === "navigate";
  if (path === "/api/auth/google/callback" && request.method === "GET") {
    if (request.headers.get("x-naukri247-google-finish") === "1") {
      const callback = await forwardAccount(request, env, accountFetch);
      const headers = new Headers({ "cache-control": "private, no-store", "referrer-policy": "no-referrer" });
      headers.set("x-naukri247-next", callback.headers.get("location") ?? "/signin?notice=unavailable");
      for (const cookie of callback.headers.getSetCookie()) headers.append("set-cookie", cookie);
      return new Response(null, { status: 204, headers });
    }
    if (documentRead) {
      const response = htmlResponse(renderWaitingFrame(chromeOf(readCookies(request.headers.get("cookie")), "/signin"), true), 200);
      response.headers.set("referrer-policy", "no-referrer");
      return response;
    }
  }
  if (path.startsWith("/api/")) return forwardAccount(request, env, accountFetch);
  if (path.length > 1 && path.endsWith("/")) {
    path = path.slice(0, -1);
    return Response.redirect(new URL(path + url.search, url).toString(), 301);
  }
  if (path === "/profile" && url.search !== "" && url.search !== "?edit=1") {
    const edits = url.searchParams.getAll("edit");
    const location = edits.length === 1 && edits[0] === "1" ? "/profile?edit=1" : "/profile";
    return new Response(null, { status: 303, headers: { location, "cache-control": "private, no-store", "referrer-policy": "no-referrer" } });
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
  if ((path === "/check.svg" || path === "/check-light.svg") && request.method === "GET") {
    return new Response(path === "/check.svg" ? CHECK_SVG : CHECK_LIGHT_SVG, {
      status: 200,
      headers: {
        "content-type": "image/svg+xml; charset=utf-8",
        "cache-control": "public, max-age=86400",
        "x-content-type-options": "nosniff",
      },
    });
  }

  if (path === "/home/catalog") {
    if (request.method !== "GET" && request.method !== "HEAD") {
      return new Response(JSON.stringify({ unavailable: true }), {
        status: 405,
        headers: { "content-type": "application/json; charset=utf-8", "cache-control": "private, no-store", "x-robots-tag": "noindex" },
      });
    }
    return catalogResponse(request, env, accountFetch, statsStore, now());
  }

  const cookies = readCookies(request.headers.get("cookie"));
  const chrome = chromeOf(cookies, pageReturn(path, url));
  const secure = url.protocol === "https:";
  const intended = intendedJob(url, cookies);
  const sessionCookies: string[] = [];
  const respond = (body: string, status: number, extraCookies: string[] = []) => htmlResponse(body, status, [...sessionCookies, ...extraCookies]);

  // Theme is a cookie-only preference. The origin check and the response happen before any account lookup.
  if (request.method === "POST" && path === "/theme") {
    if (request.headers.get("origin") !== url.origin) {
      return respond(renderStatus(null, null, chrome, "Open the page again", "Open the site again before changing preferences.", `<a class="btn" href="/">Home</a>`), 403);
    }
    const form = await request.formData();
    const nextRaw = form.get("next");
    const next = safeNext(typeof nextRaw === "string" ? nextRaw : null, "/");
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
      return respond(body, 400);
    }
    const headers = new Headers({
      "set-cookie": cookieHeader("naukri247_theme", theme, secure),
      "cache-control": "no-store",
      "x-robots-tag": "noindex",
    });
    if (request.headers.get("x-naukri247-theme") === "1") return new Response(null, { status: 204, headers });
    headers.set("location", next);
    return new Response(null, { status: 303, headers });
  }

  const jobId = /^\/jobs\/([A-Za-z0-9_-]{1,64})$/.exec(path)?.[1] ?? "";
  const singleJob = jobId !== "";
  const panelOnly = singleJob && request.headers.get("x-naukri247-panel") === "1";
  const speculative = panelOnly && request.headers.get("x-naukri247-prefetch") === "1";
  const skipPrefetch = () => new Response(null, { status: 401, headers: { "cache-control": "private, no-store", vary: "Cookie" } });
  const hasSession = cookies.has("__Host-naukri247_session");
  const readable = request.method === "GET" || request.method === "HEAD";
  const adminInvite = path === "/admin/invite";
  const adminSection = /^\/admin\/sections\/([a-z0-9-]{1,40})$/.exec(path)?.[1] ?? "";
  if (path === "/admin" || adminInvite || adminSection !== "") {
    const redirect = (location: string, extra: string[] = []) => {
      const headers = new Headers({ location, "cache-control": "private, no-store", vary: "Cookie", "referrer-policy": "no-referrer" });
      for (const cookie of extra) headers.append("set-cookie", cookie);
      return new Response(null, { status: 303, headers });
    };
    const returnPath = safeAdminNext(adminInvite ? "/admin/invite" : adminSection ? `/admin/sections/${adminSection}` : "/admin");
    chrome.returnTo = returnPath;
    if (!readable) {
      const response = respond(renderStatus(null, null, chrome, "That action isn't available", "Use the buttons on the page.", `<a class="btn primary" href="/admin">Admin home</a>`), 405);
      response.headers.set("referrer-policy", "no-referrer");
      return response;
    }
    if (adminSection === "roles") return redirect("/admin/sections/staff");
    if ((path === "/admin" || adminInvite) && url.search !== "") return redirect(path);
    if (!hasSession) {
      return redirect(`/signin?next=${encodeURIComponent(returnPath)}`, [nextCookie(returnPath, secure)]);
    }
    const check = await forwardAccount(new Request(new URL("/api/auth/me", url), { headers: request.headers }), env, accountFetch);
    const sessionCookies = check.headers.getSetCookie();
    let identity: { authenticated?: boolean; onboarding?: boolean; username?: string; adminOnly?: boolean; totpEnabled?: boolean; email?: string } = {};
    try { if (check.ok) identity = await check.json(); } catch { /* fail closed */ }
    const valid = check.ok && identity.authenticated === true && identity.onboarding !== true
      && typeof identity.username === "string" && /^[a-z0-9._-]{3,30}$/.test(identity.username);
    if (!valid) {
      const notice = check.status === 401 ? "" : check.status === 403 ? "account_unavailable" : "unavailable";
      const query = new URLSearchParams({ next: returnPath });
      if (notice) query.set("notice", notice);
      return redirect("/signin?" + query.toString(), [...sessionCookies, nextCookie(returnPath, secure)]);
    }
    chrome.account = true;
    chrome.adminOnly = identity.adminOnly === true;
    const decision = await decideAdmin({
      section: adminInvite ? "invite" : adminSection,
      fragment: adminSection !== "" && request.headers.get("x-naukri247-admin-fragment") === "1",
      query: adminSection === "" || adminInvite ? new URLSearchParams() : url.searchParams,
      now: Date.now(),
      read: (pathAndQuery) => readApi(request, env, accountFetch, pathAndQuery),
      account: {
        email: typeof identity.email === "string" ? identity.email : "",
        totpEnabled: identity.totpEnabled === true,
        adminOnly: identity.adminOnly === true,
      },
    });
    if (decision.kind === "redirect") {
      const extra = decision.location.startsWith("/signin") ? [...sessionCookies, nextCookie(returnPath, secure)] : sessionCookies;
      return redirect(decision.location, extra);
    }
    if (decision.kind === "fragment") {
      const headers = new Headers({
        "content-type": "text/html; charset=utf-8",
        "cache-control": "private, no-store",
        "x-content-type-options": "nosniff",
        "referrer-policy": "no-referrer",
        "x-robots-tag": "noindex",
        vary: "Cookie",
      });
      for (const cookie of sessionCookies) headers.append("set-cookie", cookie);
      return new Response(decision.html, { status: decision.status, headers });
    }
    if (decision.kind === "page") {
      const response = htmlResponse(renderAdminSuite(chrome, decision.title, decision.main, decision.header), decision.status, sessionCookies);
      response.headers.set("referrer-policy", "no-referrer");
      return response;
    }
    const upstream = await readApi(request, env, accountFetch, "/api/admin/overview");
    let view: OwnerView = { kind: "unavailable" };
    let status = 503;
    if (upstream?.status === 401) {
      let code = "";
      try { code = ((await upstream.clone().json()) as { code?: unknown }).code === "admin_mode_required" ? "admin_mode_required" : ""; } catch { code = ""; }
      if (code === "admin_mode_required") {
        const lockedHeader: AdminHeaderMeta = { mode: "locked", owner: chrome.adminOnly === true, roles: [] };
        const locked = renderLocked({ mode: "locked", owner: chrome.adminOnly === true, roles: [], permissions: [], twoStepOn: true, idleExpiresAt: null, expiresAt: null, stepUpUntil: null });
        const response = htmlResponse(renderAdminSuite(chrome, "Unlock admin mode", locked, lockedHeader), 200, sessionCookies);
        response.headers.set("referrer-policy", "no-referrer");
        return response;
      }
      return redirect("/signin?next=%2Fadmin", [...sessionCookies, nextCookie("/admin", secure)]);
    }
    if (upstream?.status === 403) {
      let code = "";
      try { code = ((await upstream.json()) as { code?: unknown }).code === "account_unavailable" ? "account_unavailable" : ""; } catch { code = ""; }
      if (code === "account_unavailable") return redirect("/signin?next=%2Fadmin&notice=account_unavailable", [...sessionCookies, nextCookie("/admin", secure)]);
      view = { kind: "denied" };
      status = 403;
    } else if (upstream?.ok) {
      try {
        const text = await upstream.text();
        if (text.length <= 64_000) {
          const parsed = parseOwnerOverview(JSON.parse(text));
          if (parsed) { view = { kind: "ready", overview: parsed }; status = 200; }
        }
      } catch { /* a rejected, interrupted or malformed body is never rendered */ }
    }
    const response = htmlResponse(renderOwnerDashboard(chrome, view), status, sessionCookies);
    response.headers.set("referrer-policy", "no-referrer");
    return response;
  }
  const coverageRead = path === "/coverage" && readable
    ? publicCoverage(request, env, accountFetch, coverageStore, now())
    : null;
  // Detail and list reads start with the session check. Nothing from them is written until both succeed.
  const detailRead = jobId !== "" && hasSession && readable
    ? fetchLiveJob(request, env, accountFetch, jobId)
    : null;
  const jobsQuery = path === "/jobs" && readable ? parseJobQuery(url) : null;
  const listRead = jobsQuery !== null && hasSession && !jobsQuery.yearsInvalid && !jobsQuery.orderInvalid
    ? fetchLiveList(request, env, accountFetch, jobsQuery)
    : null;
  // List, profile and any non-canonical job path stay signed-in. A single job with no session
  // cookie is the public preview (D-064). A presented session is still validated first.
  const protectedPage = path === "/profile" || path === "/jobs" || (path.startsWith("/jobs/") && !singleJob);
  const sessionGate = protectedPage || (singleJob && hasSession);
  if (sessionGate || hasSession) {
    const check = await forwardAccount(new Request(new URL("/api/auth/me", url), { headers: request.headers }), env, accountFetch);
    const destination = sessionReturn(path, url);
    const headers = new Headers({ "cache-control": "private, no-store", "vary": "Cookie", "referrer-policy": "no-referrer" });
    for (const cookie of check.headers.getSetCookie()) headers.append("set-cookie", cookie);
    let identity: { authenticated?: boolean; onboarding?: boolean; username?: string; profilePrompt?: boolean; sessionId?: string; adminOnly?: boolean } = {};
    try { if (check.ok) identity = await check.json(); } catch { /* fail closed */ }
    const valid = check.ok && identity.authenticated === true && identity.onboarding !== true && typeof identity.username === "string" && /^[a-z0-9._-]{3,30}$/.test(identity.username);
    if (sessionGate && (!check.ok || identity.authenticated !== true || identity.onboarding === true || typeof identity.username !== "string" || !/^[a-z0-9._-]{3,30}$/.test(identity.username))) {
      if (speculative) return skipPrefetch();
      const notice = check.status === 401 ? "" : check.status === 403 ? "account_unavailable" : "unavailable";
      const query = new URLSearchParams({ next: destination });
      if (notice) query.set("notice", notice);
      headers.set("location", "/signin?" + query.toString());
      headers.append("set-cookie", nextCookie(destination, secure));
      return new Response(null, { status: 303, headers });
    }
    chrome.account = valid;
    chrome.adminOnly = valid && identity.adminOnly === true;
    if (chrome.adminOnly && ownerSeekerPage(path)) {
      if (speculative) return skipPrefetch();
      headers.set("location", "/admin");
      return new Response(null, { status: 303, headers });
    }
    if (sessionGate && path !== "/profile" && identity.profilePrompt !== false) {
      if (speculative) return skipPrefetch();
      headers.set("location", "/accounts/welcome?" + new URLSearchParams({ next: destination }).toString());
      headers.append("set-cookie", nextCookie(destination, secure));
      return new Response(null, { status: 303, headers });
    }
    if (sessionGate && valid && identity.profilePrompt === false && typeof identity.sessionId === "string"
      && /^[a-f0-9-]{36}$/.test(identity.sessionId)) chrome.jobsSession = identity.sessionId;
    if (!speculative) sessionCookies.push(...check.headers.getSetCookie());
  }

  if (path === "/privacy") return respond(renderPrivacy(chrome), 200);
  if (path === "/bot") return respond(renderBot(chrome), 200);
  if (coverageRead) return respond(renderCoverage(chrome, await coverageRead, url.searchParams.get("q") ?? ""), 200);
  if (path === "/" && chrome.account) return new Response(null, {status:303,headers:{location: chrome.adminOnly ? "/admin" : "/jobs","cache-control":"private, no-store"}});

  if (request.method !== "GET" && request.method !== "HEAD") {
    const body = renderStatus(
      loaded.ok ? loaded.snapshot : null,
      loaded.ok ? loaded.meta : null,
      chrome,
      "That action isn't available",
      "Use the buttons on the page.",
      `<a class="btn primary" href="/jobs">Browse jobs</a>`,
    );
    return respond(body, 405);
  }

  if (/^\/(?:accounts(?:\/welcome)?|signin(?:\/factor)?|signup(?:\/[a-z_]+)?|reset-password(?:\/[a-z_]+)?)$/.test(path)) {
    return respond(renderAccounts(loaded.ok ? loaded.snapshot : null, loaded.ok ? loaded.meta : null, chrome, intended), 200, url.searchParams.has("next") ? [nextCookie(intended, secure)] : []);
  }

  if (path === "/account-deleted") return respond(renderAccountDeleted(chrome), 200);

  if (path === "/profile") return respond(renderProfile(chrome, url.search === "?edit=1"), 200);

  // A jobs API answer that says the session is no longer valid fails closed like /api/auth/me.
  const closed = (live: Live<unknown>): Response | null => {
    if (live.kind !== "signed_out" && live.kind !== "account_unavailable" && live.kind !== "prompt") return null;
    if (speculative) return skipPrefetch();
    const destination = sessionReturn(path, url);
    const headers = new Headers({ "cache-control": "private, no-store", "vary": "Cookie", "referrer-policy": "no-referrer" });
    const query = new URLSearchParams({ next: destination });
    if (live.kind === "account_unavailable") query.set("notice", "account_unavailable");
    headers.set("location", (live.kind === "prompt" ? "/accounts/welcome?" : "/signin?") + query.toString());
    headers.append("set-cookie", nextCookie(destination, secure));
    return new Response(null, { status: 303, headers });
  };
  const limited = (retry = 60, nonce?: string) => {
    const response = htmlResponse(renderStatus(null, null, chrome, "Too many searches", "You're searching very quickly. Please wait a minute, then try again.", `<a class="btn" href="/jobs">Browse jobs</a>`), 429, sessionCookies, false, nonce);
    response.headers.set("retry-after", String(retry));
    return response;
  };

  if (path === "/tracker") {
    return new Response(null, { status: 303, headers: { location: "/jobs?pane=tracker", "cache-control": "private, no-store" } });
  }
  // Load at most one private copy per qualifying request. Both the session check above and
  // the origin's session check must pass before that copy can be rendered.
  let catalogRead: Promise<Live<SavedCatalog>> | undefined;
  const savedCatalog = () => catalogRead ??= fetchOutageCatalog(request, env, accountFetch, now);
  let suppressionsRead: Promise<Live<Set<string>>> | undefined;
  const savedSuppressions = () => suppressionsRead ??= fetchSavedSuppressions(request, env, accountFetch);
  async function savedBrowse(query: JobQuery): Promise<Live<ListView | null>> {
    const catalog = await savedCatalog();
    if (catalog.kind !== "ok") return catalog;
    const suppressed = await savedSuppressions();
    if (suppressed.kind !== "ok") return suppressed;
    return { kind: "ok", value: savedView(query, catalog.value, now(), suppressed.value) };
  }
  if (path === "/jobs") {
    const query = jobsQuery ?? parseJobQuery(url);
    const fragment = request.headers.get("x-naukri247-results") === "1";
    const listResponse = (view: ListView, nonce?: string) => htmlResponse(renderJobs(query, view, chrome, null, fragment), 200, sessionCookies, fragment, nonce);
    if (query.yearsInvalid || query.orderInvalid) return listResponse(problemView(query));
    const liveRead = listRead ?? fetchLiveList(request, env, accountFetch, query);
    const complete = async (live: Live<LiveList>, nonce?: string) => {
      if (live.kind === "ok") return listResponse(liveView(query, live.value), nonce);
      const denied = closed(live);
      if (denied) return denied;
      if (live.kind === "limited") return limited(live.retry, nonce);
      const saved = await savedBrowse(query);
      const savedDenied = closed(saved);
      if (savedDenied) return savedDenied;
      if (saved.kind === "limited") return limited(saved.retry, nonce);
      if (saved.kind === "ok" && saved.value) return listResponse(saved.value, nonce);
      const body = renderStatus(null, null, chrome, "Job list unavailable", "We can't reach our servers right now, and there's no saved list to show. Try again in a moment.", `<a class="btn" href="/">Home</a>`);
      return htmlResponse(body, 503, sessionCookies, false, nonce);
    };
    if (!documentRead || fragment) return complete(await liveRead);
    const ready = await beforeWait(liveRead, WAIT_DELAY_MS - (Date.now() - requestStarted));
    return ready === null
      ? initialJobsStream(chrome, sessionCookies, async (nonce) => complete(await liveRead, nonce))
      : complete(ready);
  }
  const jobMatch = /^\/jobs\/([A-Za-z0-9_-]{1,64})$/.exec(path);
  if (jobMatch) {
    const id = jobMatch[1] ?? "";
    if (!chrome.account) {
      if (speculative) return skipPrefetch();
      const destination = jobSignInReturn(path, url.searchParams.get("from"), url.searchParams.get("layout"));
      const signIn = "/signin?" + new URLSearchParams({ next: destination }).toString();
      if (panelOnly) return new Response(null, { status: 303, headers: { location: signIn, "cache-control": "private, no-store", vary: "Cookie" } });
      const signUp = "/signup?" + new URLSearchParams({ next: destination }).toString();
      const signInLink = `<a class="btn primary" href="${escapeHtml(signIn)}">Sign in to see the full job and apply</a>`;
      const preview = await fetchSharedPreview(request, env, accountFetch, id);
      if (preview.kind === "ok") {
        const origin = publicOrigin(env);
        return respond(renderSharedJob(preview.value, signIn, signUp, chrome, origin === null ? "" : `${origin}${path}`), 200);
      }
      if (preview.kind === "limited") {
        const response = respond(renderStatus(null, null, chrome, "Too many searches", "You're searching very quickly. Please wait a minute, then try again.", signInLink), 429);
        response.headers.set("retry-after", String(preview.retry));
        return response;
      }
      if (preview.kind === "not_found") {
        return respond(renderStatus(null, null, chrome, "Job not found", "This job isn't open any more, or the link is out of date.", signInLink), 404);
      }
      return respond(renderStatus(null, null, chrome, "Job unavailable right now", "We can't reach our servers right now. Try again in a moment.", signInLink), 503);
    }
    const from = safeListReturn(url.searchParams.get("from"));
    const live = detailRead ? await detailRead : await fetchLiveJob(request, env, accountFetch, id);
    const denied = closed(live);
    if (denied) return denied;
    if (live.kind === "limited") return limited(live.retry);
    if (live.kind === "not_found") {
      return respond(renderStatus(null, null, chrome, "Job not found", "This job isn't open any more, or the link is out of date.", `<a class="btn primary" href="/jobs">Browse jobs</a>`), 404);
    }
    let job: PreviewJob | LiveJob;
    let savedAt: string | null = null;
    const unavailable = () => respond(renderStatus(null, null, chrome, "Job unavailable right now", "We can't reach our servers right now, and this job isn't in the saved list. Try again in a moment.", `<a class="btn primary" href="/jobs">Browse jobs</a>`), 503);
    if (live.kind === "ok") job = live.value;
    else {
      const catalog = await savedCatalog();
      const catalogDenied = closed(catalog);
      if (catalogDenied) return catalogDenied;
      if (catalog.kind === "limited") return limited(catalog.retry);
      if (catalog.kind !== "ok") return unavailable();
      const suppressed = await savedSuppressions();
      const suppressedDenied = closed(suppressed);
      if (suppressedDenied) return suppressedDenied;
      if (suppressed.kind !== "ok") return unavailable();
      const saved = visibleSavedJobs(catalog.value, now()).find((item) => item.id === id);
      if (saved === undefined) return unavailable();
      job = saved;
      savedAt = catalog.value.exportedAt;
    }
    const panel = renderJobPanel(job, from, url.origin, savedAt);
    const title = jobDocumentTitle(job);
    if (panelOnly) return htmlResponse(`<!DOCTYPE html><html lang="en"><body>${panel}</body></html>`, 200, sessionCookies, true);
    if (url.searchParams.get("layout") === "job") return respond(renderJobFrame(panel, chrome, title, "", "job"), 200);
    const listQuery = listQueryFrom(from);
    const open = { panel, selectedId: job.id, documentTitle: title };
    if (listQuery.yearsInvalid || listQuery.orderInvalid) return respond(renderJobs(listQuery, problemView(listQuery), chrome, open), 200);
    const listLive = await fetchLiveList(request, env, accountFetch, listQuery);
    const listDenied = closed(listLive);
    if (listDenied) return listDenied;
    if (listLive.kind === "ok") return respond(renderJobs(listQuery, liveView(listQuery, listLive.value), chrome, open), 200);
    if (listLive.kind === "limited") {
      return respond(renderJobFrame(panel, chrome, title, "You're searching very quickly. Please wait a minute, then try again."), 200);
    }
    const saved = await savedBrowse(listQuery);
    const savedDenied = closed(saved);
    if (savedDenied) return savedDenied;
    if (saved.kind === "ok" && saved.value) return respond(renderJobs(listQuery, saved.value, chrome, open), 200);
    return respond(renderJobFrame(panel, chrome, title, "We can't reach our servers right now, and there's no saved list to show. Try again in a moment."), 200);
  }

  if (path === "/") {
    const stamp = now();
    const stats = await homeStats(request, env, accountFetch, statsStore, stamp);
    return respond(renderHome(loaded.ok ? loaded.snapshot : null, chrome, stats, stamp), 200);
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
    return respond(body, 503);
  }

  const { snapshot, meta } = loaded;
  const body = renderStatus(
    snapshot,
    meta,
    chrome,
    "Page not found",
    "That page isn't part of this preview.",
    `<a class="btn primary" href="/">Home</a><a class="btn" href="/jobs">Browse jobs</a>`,
  );
  return respond(body, 404);
}
