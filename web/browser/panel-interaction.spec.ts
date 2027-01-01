import { expect, test } from "./ci-test.ts";
import { isolatedSession } from "./auth-fixture.ts";
import type { APIRequestContext, Page, TestInfo } from "@playwright/test";

test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Panel interaction needs the isolated API with seeded jobs");

async function capture(page: Page, info: TestInfo, name: string): Promise<void> {
  await page.evaluate(() => document.fonts.ready);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true);
  const path = info.outputPath(`${name}-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: false });
  await info.attach(name, { path, contentType: "image/png" });
}

function watchJobsPending(page: Page): Promise<unknown> {
  return page.evaluate(() => new Promise((resolve, reject) => {
    const ready = () => document.getElementById("jobs-pending")?.textContent === "Loading jobs";
    let observer = new MutationObserver(() => undefined);
    const timer = window.setTimeout(() => {
      observer.disconnect();
      reject(new Error("Loading jobs did not appear"));
    }, 8000);
    observer = new MutationObserver(() => {
      if (!ready()) return;
      window.clearTimeout(timer);
      observer.disconnect();
      resolve(true);
    });
    observer.observe(document.documentElement, { childList: true, subtree: true, characterData: true });
    if (ready()) {
      window.clearTimeout(timer);
      observer.disconnect();
      resolve(true);
    }
  }));
}

async function signedIn(page: Page, request: APIRequestContext, name: string): Promise<void> {
  await page.context().addCookies([{ name: "naukri247_intro", value: "1", domain: "127.0.0.1", path: "/" }]);
  await isolatedSession(page, request, name);
}

test("desktop results collapse in place and the phone sheet wraps Apply", async ({ page, request }, info) => {
  info.setTimeout(90_000);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await signedIn(page, request, "collapse-" + info.project.name);

  if (info.project.name === "mobile-360") {
    await page.goto("/jobs/9001");
    await expect(page.locator("#job-panel")).toBeFocused();
    await expect(page.getByRole("button", { name: "Hide results" })).toBeHidden();
    await expect(page.locator(".job-split")).toHaveCount(0);
    const title = await page.locator("#job-panel-title").boundingBox();
    const company = await page.locator("#job-panel .company").boundingBox();
    const apply = await page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" }).boundingBox();
    expect(title && company && apply).not.toBeNull();
    expect(company!.y).toBeLessThan(title!.y);
    expect(apply!.x).toBeGreaterThan(company!.x + 45);
    const headingSize = await page.locator("#about-job").evaluate((node) => parseFloat(getComputedStyle(node).fontSize));
    expect(headingSize).toBeLessThanOrEqual(18);
    await capture(page, info, "panel-phone-dark");
    await page.keyboard.press("Escape");
    const stored = page.waitForResponse((response) => new URL(response.url()).pathname === "/theme" && response.request().method() === "POST");
    await page.getByRole("button", { name: "Light theme" }).click();
    expect((await stored).status()).toBe(204);
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
    await page.goto("/jobs/9001");
    await capture(page, info, "panel-phone-light");
    expect(errors).toEqual([]);
    return;
  }

  await page.goto("/jobs");
  await page.locator('.cards > .card[href^="/jobs/9001"]').click();
  await expect(page.locator("#job-panel .company")).toBeVisible();
  await expect(page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" })).toBeVisible();
  const headingSize = await page.locator("#about-job").evaluate((node) => parseFloat(getComputedStyle(node).fontSize));
  expect(headingSize).toBeLessThanOrEqual(18);
  const title = await page.locator("#job-panel-title").boundingBox();
  const apply = await page.getByRole("link", { name: "Apply on the company site (opens in a new tab)" }).boundingBox();
  expect(title && apply && apply.x).toBeGreaterThan(title!.x + 24);
  const url = page.url();
  const selected = await page.locator('.cards a[aria-current="page"]').getAttribute("href");
  const handle = await page.getByRole("separator", { name: "Resize job detail" }).boundingBox();
  expect(handle).not.toBeNull();
  const hx = handle!.x + handle!.width / 2;
  const hy = handle!.y + Math.min(140, handle!.height / 2);
  await page.mouse.move(hx, hy);
  await page.mouse.down();
  await page.mouse.move(hx - 100, hy, { steps: 8 });
  await page.mouse.up();
  const widened = Math.round((await page.locator("#job-panel").boundingBox())!.width);
  const variable = await page.evaluate(() => (document.querySelector(".jobs-shell") as HTMLElement).style.getPropertyValue("--job-panel-width"));
  const toggle = page.getByRole("button", { name: "Hide results" });
  await toggle.focus();
  const scroll = await page.evaluate(() => {
    document.documentElement.style.scrollBehavior = "auto";
    window.scrollTo(0, 220);
    return window.scrollY;
  });
  expect(scroll).toBeGreaterThan(80);
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: "Show results" })).toBeFocused();
  await expect(page.locator("#job-results")).toBeHidden();
  await expect(page.locator(".job-split")).toBeHidden();
  await expect(page.locator(".cards > .card").first()).toBeAttached();
  await expect(page).toHaveURL(url);
  await expect(page.locator('.cards a[aria-current="page"]')).toHaveAttribute("href", selected ?? "");
  expect(await page.evaluate(() => (document.querySelector(".jobs-shell") as HTMLElement).style.getPropertyValue("--job-panel-width"))).toBe(variable);
  const collapsed = await page.evaluate(() => {
    const header = document.querySelector("header")!.getBoundingClientRect();
    const names = ["Show results", "Share", "Back to results"];
    const controls = names.map((name) => {
      const el = document.querySelector(`[aria-label="${name}"]`) as HTMLElement;
      const box = el.getBoundingClientRect();
      return box.top >= header.bottom - 0.5 && box.bottom <= window.innerHeight + 0.5 && box.left >= -0.5 && box.right <= window.innerWidth + 0.5 && box.height >= 20;
    });
    const bar = document.querySelector(".job-panel-bar")!.getBoundingClientRect();
    const scroller = document.querySelector(".job-panel-scroll") as HTMLElement;
    const before = scroller.scrollTop;
    scroller.scrollTop = scroller.scrollHeight;
    const barAfter = document.querySelector(".job-panel-bar")!.getBoundingClientRect();
    return {
      controls,
      belowHeader: bar.top >= header.bottom - 0.5,
      scrolled: scroller.scrollTop > before,
      toolbarStable: Math.abs(barAfter.top - bar.top) < 1,
    };
  });
  expect(collapsed.controls).toEqual([true, true, true]);
  expect(collapsed.belowHeader).toBe(true);
  expect(collapsed.scrolled).toBe(true);
  expect(collapsed.toolbarStable).toBe(true);
  await capture(page, info, "panel-collapsed-dark");
  await page.getByRole("button", { name: "Light theme" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await expect(page.locator("#job-results")).toBeHidden();
  await capture(page, info, "panel-collapsed-light");
  await page.getByRole("button", { name: "Show results" }).focus();
  await page.keyboard.press("Enter");
  await expect(page.locator("#job-results")).toBeVisible();
  await expect(page.locator(".job-split")).toBeVisible();
  expect(await page.evaluate(() => window.scrollY)).toBe(scroll);
  expect(Math.abs(Math.round((await page.locator("#job-panel").boundingBox())!.width) - widened)).toBeLessThanOrEqual(2);
  await page.getByRole("button", { name: "Dark theme" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await capture(page, info, "panel-desktop-dark");
  await page.getByRole("button", { name: "Light theme" }).click();
  await capture(page, info, "panel-desktop-light");

  await page.setViewportSize({ width: 899, height: 900 });
  await expect(page.getByRole("button", { name: /results/ })).toBeHidden();
  await expect(page.locator(".job-split")).toHaveCount(0);
  const sheet = await page.locator("#job-panel").boundingBox();
  expect(sheet!.x).toBeLessThanOrEqual(1);
  await page.setViewportSize({ width: 900, height: 900 });
  await expect(page.getByRole("button", { name: "Hide results" })).toBeVisible();
  await expect(page.locator(".job-split")).toBeVisible();
  expect(errors).toEqual([]);
});

test("a held detail request paints pending, ignores a stale reply, and retries in place", async ({ page, request }, info) => {
  info.setTimeout(90_000);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await signedIn(page, request, "pending-" + info.project.name);
  await page.goto("/jobs");
  const failed: string[] = [];
  page.on("requestfailed", (req) => {
    if (req.headers()["x-naukri247-panel"] === "1") failed.push(new URL(req.url()).pathname);
  });
  const queued: Array<{ path: string; done: () => void }> = [];
  let gate: "hold" | "live" | "fail" | "closed" | "limited" | "signin" = "hold";
  let phase = 0;
  let hits = 0;
  await page.route(/\/jobs\/[A-Za-z0-9_-]+(?:\?|$)/, async (route) => {
    if (route.request().headers()["x-naukri247-prefetch"] === "1") {
      await route.abort();
      return;
    }
    if (route.request().headers()["x-naukri247-panel"] !== "1") {
      await route.continue();
      return;
    }
    if (gate === "hold") {
      const mine = phase;
      await new Promise<void>((resolve) => queued.push({ path: new URL(route.request().url()).pathname, done: resolve }));
      if (mine !== phase) {
        try { await route.fallback(); } catch { /* the browser aborted this request */ }
        return;
      }
    }
    if (gate === "closed") {
      await route.fulfill({ status: 404, contentType: "text/html", body: "<p>closed</p>" });
      return;
    }
    if (gate === "limited") {
      await route.fulfill({ status: 429, contentType: "text/html", headers: { "retry-after": "60" }, body: "<p>limited</p>" });
      return;
    }
    if (gate === "signin") {
      await route.fulfill({ status: 303, headers: { location: "http://127.0.0.1:4173/signin?next=%2Fjobs%2F9001" } });
      return;
    }
    if (gate === "fail") {
      hits += 1;
      if (hits === 1) {
        await route.fulfill({ status: 500, contentType: "text/html", body: "<p>nope</p>" });
        return;
      }
    }
    try { await route.fallback(); } catch { /* the browser aborted this request */ }
  });
  const cards = page.locator(".cards > .card");
  const firstTitle = (await cards.nth(0).locator("h2").innerText()).trim();
  const secondTitle = (await cards.nth(1).locator("h2").innerText()).trim();
  const firstPath = new URL((await cards.nth(0).getAttribute("href")) ?? "", "http://127.0.0.1:4173").pathname;
  await cards.nth(0).click();
  await expect(page.getByText("Loading this job")).toBeVisible();
  await expect(page.locator("#job-panel")).toHaveAttribute("aria-busy", "true");
  await expect(page.getByRole("link", { name: "Close", exact: true })).toBeVisible();
  await expect(page.locator(".job-skeleton i")).toHaveCount(4);
  await expect(cards).toHaveCount(20);
  await expect(page.locator("#job-panel-title")).toHaveText(firstTitle);
  await expect(page.locator("#job-panel-title")).toBeFocused();
  const pendingHeading = await page.locator("#job-panel-title").boundingBox();
  await capture(page, info, "panel-pending");
  if (info.project.name === "mobile-360") {
    const pending = queued[queued.length - 1];
    expect(pending).toBeTruthy();
    pending!.done();
    await expect(page.locator("#job-panel[data-pending]")).toHaveCount(0);
    await expect(page.locator("#job-panel-title")).toHaveText(firstTitle);
    const loadedHeading = await page.locator("#job-panel-title").boundingBox();
    expect(loadedHeading?.x).toBe(pendingHeading?.x);
    expect(loadedHeading?.y).toBe(pendingHeading?.y);
    await expect(cards).toHaveCount(20);
    expect(errors).toEqual([]);
    return;
  } else {
    await cards.nth(1).click();
    await expect.poll(() => failed.includes(firstPath)).toBe(true);
    await expect(page.getByText("Loading this job")).toBeVisible();
    const latest = queued[queued.length - 1];
    expect(latest).toBeTruthy();
    latest!.done();
    await expect(page.locator("#job-panel[data-pending]")).toHaveCount(0);
    await expect(page.locator("#job-panel-title")).toHaveText(secondTitle);
    await expect(page.locator("#job-panel-title")).not.toHaveText(firstTitle);
    for (const item of queued) item.done();
    await page.waitForTimeout(250);
    await expect(page.locator("#job-panel-title")).toHaveText(secondTitle);
  }
  phase += 1;
  gate = "live";
  for (const item of queued) item.done();

  const documents: string[] = [];
  page.on("request", (req) => {
    if (req.resourceType() === "document" && /\/jobs\/[A-Za-z0-9_-]+/.test(new URL(req.url()).pathname)) documents.push(req.url());
  });
  gate = "fail";
  await page.goto("/jobs", { timeout: 20_000 });
  await page.locator(".cards > .card").first().click();
  await expect(page.getByRole("status").filter({ hasText: "This job didn't load. Try again." })).toBeVisible();
  await expect(page.locator(".cards > .card")).toHaveCount(20);
  expect(documents).toEqual([]);
  await page.getByRole("button", { name: "Try again" }).click();
  await expect(page.locator("#job-panel[data-pending]")).toHaveCount(0);
  await expect(page.locator("#job-panel-title")).toHaveText(firstTitle);
  expect(documents).toEqual([]);
  expect(hits).toBe(2);

  gate = "closed";
  await page.locator(".cards > .card").nth(1).click();
  await expect(page.getByRole("status").filter({ hasText: "This job isn't open any more, or the link is out of date." })).toBeVisible();
  await expect(page.getByRole("button", { name: "Try again" })).toHaveCount(0);
  await expect(page.locator(".cards > .card")).toHaveCount(20);
  expect(documents).toEqual([]);

  gate = "limited";
  await page.locator(".cards > .card").first().click();
  await expect(page.getByRole("status").filter({ hasText: "You're searching very quickly. Please wait a minute, then try again." })).toBeVisible();
  gate = "live";
  await page.getByRole("button", { name: "Try again" }).click();
  await expect(page.locator("#job-panel[data-pending]")).toHaveCount(0);
  await expect(page.locator("#job-panel-title")).toHaveText(firstTitle);
  expect(documents).toEqual([]);

  gate = "signin";
  await Promise.all([
    page.waitForRequest((req) => {
      const url = new URL(req.url());
      return req.isNavigationRequest() && url.pathname === "/signin" && url.searchParams.get("next") === "/jobs/9001";
    }),
    page.locator(".cards > .card").nth(2).click(),
  ]);
  await expect(page.getByText("SECRET")).toHaveCount(0);
  expect(errors).toEqual([]);
});

test("theme updates before its request returns and the last click is stored", async ({ page, request }, info) => {
  info.setTimeout(90_000);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await signedIn(page, request, "theme-" + info.project.name);
  await page.goto(info.project.name === "mobile-360" ? "/jobs" : "/jobs/9001");
  if (info.project.name !== "mobile-360") await expect(page.locator("#job-panel")).toBeVisible();
  const place = await page.evaluate(() => {
    document.documentElement.style.scrollBehavior = "auto";
    const scroller = document.querySelector(".job-panel-scroll") as HTMLElement | null;
    if (scroller) scroller.scrollTop = 80;
    else window.scrollTo(0, 180);
    const scrollerNow = document.querySelector(".job-panel-scroll") as HTMLElement | null;
    return {
      y: window.scrollY,
      top: scrollerNow ? scrollerNow.scrollTop : 0,
      id: document.getElementById("job-panel")?.getAttribute("data-job-id") ?? "",
      url: location.pathname + location.search,
    };
  });
  const bodies: string[] = [];
  const gates: Array<() => void> = [];
  let failSave = false;
  await page.route("**/theme", async (route) => {
    if (route.request().method() !== "POST") {
      await route.continue();
      return;
    }
    if (failSave) {
      await route.fulfill({ status: 500, body: "" });
      return;
    }
    bodies.push(route.request().postData() ?? "");
    await new Promise<void>((resolve) => gates.push(resolve));
    await route.continue();
  });
  await page.getByRole("button", { name: "Light theme" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await expect(page.locator('meta[name="theme-color"]')).toHaveAttribute("content", "#f4f4f5");
  const during = await page.evaluate(() => {
    const scroller = document.querySelector(".job-panel-scroll") as HTMLElement | null;
    return {
      y: window.scrollY,
      top: scroller ? scroller.scrollTop : 0,
      id: document.getElementById("job-panel")?.getAttribute("data-job-id") ?? "",
      url: location.pathname + location.search,
    };
  });
  expect(during).toEqual(place);
  expect(gates).toHaveLength(1);
  await page.getByRole("button", { name: "Dark theme" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  expect(gates).toHaveLength(1);
  gates[0]!();
  await expect.poll(() => gates.length).toBe(2);
  expect(bodies[0]).toContain("theme=light");
  expect(bodies[1]).toContain("theme=dark");
  const done = page.waitForResponse((response) => response.url().includes("/theme") && response.request().method() === "POST");
  gates[1]!();
  await done;
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await expect(page).toHaveURL(new RegExp(place.url.replace(/[.*+?^${}()|[\]\\]/g, "\\$&") + "$"));
  if (place.id !== "") await expect(page.locator("#job-panel")).toHaveAttribute("data-job-id", place.id);
  failSave = true;
  await page.getByRole("button", { name: "Light theme" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  await expect(page.locator("#theme-status")).toHaveText("This theme couldn't be saved. It will reset when you leave this page.");
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await expect(page.locator("#theme-status")).toHaveText("");
  expect(errors).toEqual([]);
});

test("share stays on the canonical link and a new tab skips the results list", async ({ page, browser, request }, info) => {
  info.setTimeout(90_000);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.addInitScript(() => {
    (navigator as Navigator & { share?: (data: { title?: string; url?: string }) => Promise<void> }).share = async () => {};
  });
  await signedIn(page, request, "share-" + info.project.name);
  await page.goto("/jobs/9001?from=" + encodeURIComponent("/jobs?q=paypal&page=2"));
  const share = page.getByRole("button", { name: "Share", exact: true });
  await share.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: "Copy link", exact: true })).toBeVisible();
  const labels = await page.locator(".share-menu[open] > div").locator("a, button").evaluateAll((nodes) =>
    nodes.filter((node) => !(node as HTMLElement).hidden).map((node) => (node as HTMLElement).innerText.trim()).filter((label) => label !== ""));
  expect(labels[0]).toBe("Copy link");
  expect(labels[1]).toBe("Phone share sheet");
  expect(labels.slice(2, 8)).toEqual(["WhatsApp", "LinkedIn", "X", "Facebook", "Telegram", "Email"]);
  const fitted = await page.locator(".share-menu[open] > div").locator("a, button").evaluateAll((nodes) =>
    nodes.filter((node) => !(node as HTMLElement).hidden).map((node) => {
      const box = (node as HTMLElement).getBoundingClientRect();
      const mark = (node as HTMLElement).querySelector(".share-mark");
      return box.height > 0 && box.top >= 0 && box.bottom <= window.innerHeight + 1 && box.left >= 0 && box.right <= window.innerWidth + 1 && mark !== null;
    }));
  expect(fitted).toHaveLength(8);
  expect(fitted.every(Boolean)).toBe(true);
  expect(await page.locator(".share-menu img").count()).toBe(0);
  await expect(page.locator("[data-copy-link]")).toHaveAttribute("data-copy-link", "http://127.0.0.1:4173/jobs/9001");
  const whatsapp = await page.getByRole("link", { name: "WhatsApp", exact: true }).getAttribute("href");
  expect(whatsapp ?? "").toContain(encodeURIComponent("http://127.0.0.1:4173/jobs/9001"));
  expect(whatsapp ?? "").not.toContain("from=");
  expect(whatsapp ?? "").not.toContain("layout");
  expect(whatsapp ?? "").not.toContain("example.com");
  await capture(page, info, "panel-share-dark");
  await page.keyboard.press("Escape");
  await expect(share).toBeFocused();
  await expect(page.locator(".share-menu[open]")).toHaveCount(0);
  await expect(page.locator("#job-panel")).toBeVisible();
  await share.click();
  const panelBox = await page.locator("#job-panel").boundingBox();
  expect(panelBox).not.toBeNull();
  await page.mouse.click(panelBox!.x + panelBox!.width / 2, panelBox!.y + panelBox!.height - 24);
  await expect(page.locator(".share-menu[open]")).toHaveCount(0);
  if (info.project.name === "mobile-360") {
    await page.keyboard.press("Escape");
    const stored = page.waitForResponse((response) => new URL(response.url()).pathname === "/theme" && response.request().method() === "POST");
    await page.getByRole("button", { name: "Light theme" }).click();
    expect((await stored).status()).toBe(204);
    await page.goto("/jobs/9001?from=" + encodeURIComponent("/jobs?q=paypal&page=2"));
  } else {
    await page.getByRole("button", { name: "Light theme" }).click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  }
  await share.click();
  await capture(page, info, "panel-share-light");
  await page.keyboard.press("Escape");

  const popupPromise = page.waitForEvent("popup");
  await page.getByRole("link", { name: "Open job in new tab" }).click();
  const popup = await popupPromise;
  await expect(popup.locator("#job-panel-title")).toHaveText("Sr Software Engineer");
  await expect(popup.locator(".jobs-shell")).toHaveAttribute("data-panel-standalone", "");
  await expect(popup.locator(".cards")).toHaveCount(0);
  await expect(popup.locator(".job-split")).toHaveCount(0);
  await expect(popup).toHaveURL(/\/jobs\/9001\?layout=job/);
  await popup.getByRole("button", { name: "Share", exact: true }).click();
  await expect(popup.locator("[data-copy-link]")).toHaveAttribute("data-copy-link", "http://127.0.0.1:4173/jobs/9001");
  await expect(popup.getByRole("link", { name: "Apply on the company site (opens in a new tab)" })).toHaveAttribute("href", "https://example.com/jobs/paypal");
  await popup.close();

  const anon = await browser.newContext({ baseURL: "http://127.0.0.1:4173" });
  const signedOut = await anon.newPage();
  await signedOut.goto("/jobs/9001?layout=job");
  await expect(signedOut.getByRole("heading", { level: 1 })).toHaveText("Sr Software Engineer");
  await expect(signedOut.getByText("PayPal")).toBeVisible();
  await expect(signedOut.getByRole("link", { name: "Sign in to see the full job and apply" })).toHaveAttribute("href", "/signin?next=%2Fjobs%2F9001%3Flayout%3Djob");
  await expect(signedOut.getByText("About the job")).toHaveCount(0);
  await expect(signedOut.locator(".cards")).toHaveCount(0);
  await expect(signedOut.getByRole("link", { name: "Apply on the company site (opens in a new tab)" })).toHaveCount(0);
  await anon.close();
  expect(errors).toEqual([]);
});

test("filters and paging show Loading jobs before the next list arrives", async ({ page, request }, info) => {
  info.setTimeout(90_000);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await signedIn(page, request, "pending-list-" + info.project.name);
  await page.goto("/jobs");
  await expect(page.locator(".cards > .card")).toHaveCount(20);
  const queued: Array<() => void> = [];
  const documents: string[] = [];
  page.on("request", (request) => { if (request.resourceType() === "document") documents.push(request.url()); });
  let hold = false;
  await page.route("**/jobs?*", async (route) => {
    const requestUrl = new URL(route.request().url());
    const listed = requestUrl.searchParams.has("after") || requestUrl.searchParams.get("type") === "internship";
    if (!hold || route.request().headers()["x-naukri247-results"] !== "1" || !listed) {
      await route.fallback();
      return;
    }
    await new Promise<void>((resolve) => queued.push(resolve));
    try { await route.fallback(); } catch { /* the browser moved on */ }
  });
  const releaseLatest = async (count: number) => {
    await expect.poll(() => queued.length).toBe(count);
    queued[count - 1]!();
  };
  hold = true;
  const paging = watchJobsPending(page);
  await page.getByRole("link", { name: "Next", exact: true }).click({ noWaitAfter: true });
  await paging;
  await releaseLatest(1);
  await expect(page).toHaveURL(/after=/);
  await expect(page).toHaveURL(/page=2/);
  await expect(page.locator(".cards > .card")).toHaveCount(4);

  if (info.project.name === "mobile-360") await page.locator(".filters-toggle-label").click();
  const filtering = watchJobsPending(page);
  await page.getByRole("radio", { name: "Internship", exact: true }).check({ noWaitAfter: true });
  await filtering;
  await releaseLatest(2);
  await expect(page).toHaveURL(/type=internship/);
  expect(page.url()).not.toContain("layout=");
  expect(documents).toEqual([]);
  expect(errors).toEqual([]);
});

test("prefetched neighbours open without a selected-job request and Close replaces history", async ({ page, request }, info) => {
  info.setTimeout(90_000);
  await signedIn(page, request, "neighbours-" + info.project.name);
  await page.goto("/jobs");
  const cards = page.locator(".cards > .card");
  const first = new URL((await cards.nth(0).getAttribute("href"))!, page.url()).pathname;
  const second = new URL((await cards.nth(1).getAttribute("href"))!, page.url()).pathname;
  const firstTitle = await cards.nth(0).locator("h2").innerText();
  const secondTitle = await cards.nth(1).locator("h2").innerText();
  const selectedRequests: string[] = [];
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === second) selectedRequests.push(req.url());
  });
  const prepared = page.waitForResponse((res) =>
    new URL(res.url()).pathname === second && res.request().headers()["x-naukri247-prefetch"] === "1",
  );
  await cards.nth(0).click();
  const response = await prepared;
  expect(response.status()).toBe(200);
  expect(response.headers()["cache-control"]).toBe("private, no-store");
  expect(await response.headerValue("set-cookie")).toBeNull();
  await response.finished();
  const historyAtFirst = await page.evaluate(() => history.length);
  const pager = page.getByRole("navigation", { name: "Jobs on this page" });
  await expect(pager).toContainText("1 of 20");
  await expect(pager.getByRole("button", { name: "Previous job" })).toBeDisabled();
  for (const theme of ["dark", "light"] as const) {
    await page.evaluate((mode) => { document.documentElement.dataset.theme = mode; }, theme);
    await capture(page, info, "panel-pager-" + theme);
  }
  await pager.getByRole("button", { name: "Next job" }).click();
  await expect(page.locator("#job-panel-title")).toHaveText(secondTitle);
  await expect(page.locator("#job-panel[data-pending]")).toHaveCount(0);
  await expect(cards.nth(1)).toHaveAttribute("aria-current", "page");
  await expect(pager).toContainText("2 of 20");
  expect(selectedRequests).toHaveLength(1);
  await page.goBack({ waitUntil: "commit" });
  await expect(page.locator("#job-panel-title")).toHaveText(firstTitle);
  await expect(page).toHaveURL(new RegExp(first + "\\?"));
  await page.keyboard.press("j");
  await expect(page.locator("#job-panel-title")).toHaveText(secondTitle);
  await page.getByRole("link", { name: "Back to results" }).click();
  await expect(page).toHaveURL(/\/jobs$/);
  await expect(page.locator("#job-panel")).toHaveCount(0);
  expect(await page.evaluate(() => history.length)).toBe(historyAtFirst + 1);
  await cards.nth(0).click();
  await page.keyboard.press("j");
  await expect(page.locator("#job-panel-title")).toHaveText(secondTitle);
  await page.keyboard.press("Escape");
  await expect(page).toHaveURL(/\/jobs$/);
  await expect(page.locator("#job-panel")).toHaveCount(0);
});

test("a rejected speculative job read pauses further prefetch", async ({ page, request }, info) => {
  await signedIn(page, request, "prefetch-backoff-" + info.project.name);
  await page.goto("/jobs");
  const calls: string[] = [];
  await page.route(/\/jobs\/[^/?]+\?/, async (route) => {
    if (route.request().headers()["x-naukri247-prefetch"] !== "1") { await route.fallback(); return; }
    calls.push(route.request().url());
    await route.fulfill({ status: 429, headers: { "retry-after": "60" }, body: "Try again later" });
  });
  const cards = page.locator(".cards > .card");
  const denied = page.waitForResponse((res) => res.status() === 429 && res.request().headers()["x-naukri247-prefetch"] === "1", { timeout: 8000 });
  await cards.nth(0).focus();
  await (await denied).finished();
  await cards.nth(2).focus();
  await cards.nth(2).hover();
  await page.evaluate(() => new Promise((settled) => setTimeout(settled, 120)));
  await cards.nth(0).click();
  await expect(page.locator("#job-panel[data-pending]")).toHaveCount(0);
  await expect(page.locator("#job-panel")).toBeVisible();
  expect(calls).toHaveLength(1);
});

test("the server-rendered list can filter, page and open a detail with scripts disabled", async ({ browser, page, request }, info) => {
  await signedIn(page, request, "ssr-" + info.project.name);
  const context = await browser.newContext({
    storageState: await page.context().storageState(),
    javaScriptEnabled: false,
    viewport: page.viewportSize(),
    baseURL: "http://127.0.0.1:4173",
  });
  try {
    const plain = await context.newPage();
    await plain.goto("/jobs");
    await plain.getByRole("link", { name: "Next", exact: true }).click();
    await expect(plain).toHaveURL(/page=2/);
    await expect(plain.locator(".cards > .card")).toHaveCount(4);
    if (info.project.name === "mobile-360") await plain.locator(".filters-toggle-label").click();
    await plain.getByRole("radio", { name: "Internship", exact: true }).check();
    await plain.getByRole("button", { name: "Show jobs" }).click();
    await expect(plain).toHaveURL(/type=internship/);
    await expect(plain.locator(".cards > .card")).toHaveCount(2);
    await plain.locator(".cards > .card").first().click();
    await expect(plain.locator("#job-panel-title")).toHaveText("Software Engineering Intern");
  } finally {
    await context.close();
  }
});

test("pending detail uses the card location and stays blank without a matching card", async ({ page, request }, info) => {
  await signedIn(page, request, "location-" + info.project.name);
  for (const known of [true, false]) {
    await page.goto("/jobs");
    // Read in the click task, before a network response can replace the pending panel.
    const pending = await page.locator(".cards > .card").first().evaluate((link, known) => {
      link.setAttribute("data-location", "Location not stated");
      if (!known) link.setAttribute("hidden", "");
      (link as HTMLAnchorElement).click();
      return document.querySelector("#job-panel[data-pending] [data-job-location]")?.textContent;
    }, known);
    expect(pending).toBe(known ? "Location not stated" : "");
    await expect(page.locator("#job-panel[data-pending]")).toHaveCount(0);
  }
});

test("wide place agrees on the card, pending panel, loaded panel and job page", async ({ page, request }, info) => {
  await signedIn(page, request, "wide-" + info.project.name);
  await page.goto("/jobs?q=phonepe");
  const card = page.locator('.cards > .card[href^="/jobs/9007"]');
  const label = "Remote, India";
  await expect(card.locator("h2 + .meta")).toContainText(label);
  await card.scrollIntoViewIfNeeded();
  await capture(page, info, "wide-card");
  const pending = await card.evaluate((link) => {
    (link as HTMLAnchorElement).click();
    return document.querySelector("#job-panel[data-pending] [data-job-location]")?.textContent;
  });
  expect(pending).toBe(label);
  await expect(page.locator("#job-panel:not([data-pending]) [data-job-location]")).toHaveText(label);
  await capture(page, info, "wide-panel");
  await page.goto("/jobs/9007?layout=job");
  await expect(page.locator("[data-job-location]").first()).toHaveText(label);
  await capture(page, info, "wide-page");
});
