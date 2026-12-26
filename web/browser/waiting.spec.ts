import type { Page, Route, TestInfo } from "@playwright/test";
import { expect, test } from "./ci-test.ts";
import { FIXTURE_PASSWORD, isolatedSession } from "./auth-fixture.ts";

test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1" || process.env.NAUKRI247_JOBS_DOWN === "1", "Waiting flows use the connected fixtures");

const wait = (page: Page) => page.locator(".brand-wait:visible");

async function freeze(page: Page): Promise<void> {
  const now = Date.now();
  await page.clock.install({ time: new Date(now) });
  await page.clock.pauseAt(new Date(now + 1000));
}

async function hold(page: Page, path: string, accept: (route: Route) => boolean, answer?: (route: Route) => Promise<void>) {
  let release!: () => void;
  let seen!: () => void;
  const pending = new Promise<void>((resolve) => { release = resolve; });
  const arrived = new Promise<void>((resolve) => { seen = resolve; });
  const matches = (url: URL) => url.pathname === path;
  const handler = async (route: Route) => {
    if (!accept(route)) { await route.fallback(); return; }
    seen();
    await pending;
    if (answer) await answer(route);
    else await route.fallback();
  };
  // Keep the loopback interceptor installed when a hold ends. Removing the last
  // page route can dispatch in-flight requests to the context a second time.
  const context = page.context();
  await context.route(matches, handler);
  return { arrived, release, async stop() { release(); await context.unroute(matches, handler); } };
}

async function capture(page: Page, info: TestInfo, label: string): Promise<void> {
  const width = page.viewportSize()!.width;
  const path = info.outputPath(`panel-03g-wait-${label}-${width}.png`);
  await page.screenshot({ path, animations: "disabled" });
  await info.attach(label, { path, contentType: "image/png" });
}

async function themeCookie(page: Page, theme: "light" | "dark"): Promise<void> {
  await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: "http://127.0.0.1:4173/" }]);
}

async function checkDelay(page: Page, status: string): Promise<void> {
  await expect(wait(page)).toHaveCount(0);
  await page.clock.runFor(299);
  await expect(wait(page)).toHaveCount(0);
  await page.clock.runFor(1);
  await expect(wait(page).getByRole("status")).toHaveText(status);
}

test("a slow first Profile read paints the mark at 300 ms with no content movement", async ({ page, request }, info) => {
  await isolatedSession(page, request, "wait-profile-" + info.project.name);
  await freeze(page);
  for (const theme of ["dark", "light"] as const) {
    await themeCookie(page, theme);
    const profile = await hold(page, "/api/profile", (route) => route.request().method() === "GET");
    try {
      await page.goto("/profile");
      await profile.arrived;
      const heading = page.locator("#profile-identity-name");
      await expect(heading).toHaveText("Your profile");
      await expect(page.locator(".profile-identity .kicker")).toHaveCount(0);
      const position = await heading.boundingBox();
      await checkDelay(page, "LOADING PROFILE");
      expect(await heading.boundingBox()).toEqual(position);
      expect(await wait(page).locator("path").first().evaluate((path) => getComputedStyle(path).animationName)).toBe("brand-mark-draw");
      await page.clock.runFor(900);
      await capture(page, info, "profile-" + theme);
      profile.release();
      await expect(heading).toHaveText("Browse Fixture");
      await expect(wait(page)).toHaveCount(0);
    } finally {
      await profile.stop();
    }
  }
});

test("a quick first read skips the waiting screen and reduced motion keeps a slow mark static", async ({ page, request }, info) => {
  await isolatedSession(page, request, "wait-static-" + info.project.name);
  await page.emulateMedia({ reducedMotion: "reduce" });
  await freeze(page);
  await page.goto("/profile");
  await expect(page.locator("#profile-identity-name")).toHaveText("Browse Fixture");
  await page.clock.runFor(500);
  await expect(wait(page)).toHaveCount(0);

  const delayed = await hold(page, "/api/profile", (route) => route.request().method() === "GET");
  try {
    await page.reload();
    await delayed.arrived;
    await checkDelay(page, "LOADING PROFILE");
    const mark = wait(page).locator("path").first();
    const styles = await mark.evaluate((path) => {
      const style = getComputedStyle(path);
      return { animation: style.animationName, stroke: style.strokeDasharray };
    });
    expect(styles).toEqual({ animation: "none", stroke: "none" });
    await capture(page, info, "profile-reduced-motion");
    delayed.release();
    await expect(wait(page)).toHaveCount(0);
  } finally {
    await delayed.stop();
  }
});

test("a held API read streams the Jobs mark and then renders the same document", async ({ page, request }, info) => {
  await isolatedSession(page, request, "wait-jobs-" + info.project.name);
  const gate = "http://127.0.0.1:8799/hold-jobs";
  for (const theme of ["dark", "light"] as const) {
    await themeCookie(page, theme);
    expect((await request.post(gate + "?hold=1")).ok()).toBe(true);
    try {
      const initial = await page.goto("/jobs", { waitUntil: "commit" });
      expect(initial?.status()).toBe(200);
      await expect(page.locator("[data-initial-jobs]").getByRole("status")).toHaveText("LOADING JOBS");
      await expect(page.locator(".cards a.card")).toHaveCount(0);
      await capture(page, info, "jobs-" + theme);
      expect((await request.post(gate)).ok()).toBe(true);
      await expect(page.locator(".cards a.card")).toHaveCount(20);
      await expect(wait(page)).toHaveCount(0);
    } finally {
      await request.post(gate);
    }
  }
});

test("password sign-in and the Google callback show signing in while the existing requests run", async ({ page, request }, info) => {
  const identity = await isolatedSession(page, request, "wait-auth-" + info.project.name);
  const me = await (await page.request.get("/api/auth/me")).json();
  await page.request.post("/api/auth/signout", { data: {}, headers: { origin: "http://127.0.0.1:4173", "x-csrf-token": me.csrf } });
  await freeze(page);
  await themeCookie(page, "dark");
  await page.goto("/signin");
  const password = await hold(page, "/api/auth/password", (route) => route.request().method() === "POST");
  try {
    await page.getByLabel("Username or email").fill(identity.username);
    await page.getByLabel("Password", { exact: true }).fill(FIXTURE_PASSWORD);
    await page.getByRole("button", { name: "Sign in", exact: true }).click();
    await password.arrived;
    await checkDelay(page, "SIGNING YOU IN");
    await page.clock.runFor(900);
    await capture(page, info, "signin-dark");
    password.release();
    await expect(page).toHaveURL(/\/jobs$/);
  } finally {
    await password.stop();
  }
  await themeCookie(page, "light");
  const callback = await hold(page, "/api/auth/google/callback",
    (route) => route.request().headers()["x-naukri247-google-finish"] === "1",
    (route) => route.fulfill({ status: 204, headers: { "x-naukri247-next": "/accounts" } }),
  );
  try {
    await page.goto("/api/auth/google/callback?code=only-in-callback&state=fixture");
    await callback.arrived;
    expect(page.url()).not.toContain("code=");
    await checkDelay(page, "SIGNING YOU IN");
    await page.clock.runFor(900);
    await capture(page, info, "google-light");
    callback.release();
    await expect(page).toHaveURL(/\/accounts$/);
  } finally {
    await callback.stop();
  }
});

test("resume upload shows the branded wait, then returns to the editor on a parse error", async ({ page, request }, info) => {
  await isolatedSession(page, request, "wait-resume-" + info.project.name);
  await freeze(page);
  for (const theme of ["dark", "light"] as const) {
    await themeCookie(page, theme);
    await page.goto("/profile?edit=1");
    await expect(page.getByLabel("Full name", { exact: true })).toBeVisible();
    const parsing = await hold(page, "/api/profile/resume",
      (route) => route.request().method() === "POST",
      (route) => route.fulfill({ status: 422, json: { code: "resume_timeout" } }),
    );
    try {
      await page.locator("#resume-file").setInputFiles({ name: "fixture.pdf", mimeType: "application/pdf", buffer: Buffer.from("%PDF-1.4 fixture") });
      await parsing.arrived;
      await checkDelay(page, "READING YOUR RESUME");
      await page.clock.runFor(900);
      await capture(page, info, "resume-" + theme);
      parsing.release();
      await expect(page.getByRole("alert")).toHaveText("Reading this file took too long. Try a simpler PDF, or fill your profile by hand.");
      await expect(wait(page)).toHaveCount(0);
    } finally {
      await parsing.stop();
    }
  }
});
