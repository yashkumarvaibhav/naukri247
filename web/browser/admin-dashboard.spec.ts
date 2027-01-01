import { createHmac } from "node:crypto";
import { rmSync } from "node:fs";
import type { APIRequestContext, Page } from "@playwright/test";
import { isolateFixtures } from "./fixture-control.ts";
import { isolatedSession } from "./auth-fixture.ts";
import { expect, test } from "./ci-test.ts";

function removeOutageCatalog(): void {
  const root = process.env.RUNNER_TEMP;
  if (!root) return;
  rmSync(`${root}/naukri247-outage-catalog/outage-catalog.v1`, { force: true });
}

async function clearDashboardFixture(request: APIRequestContext): Promise<void> {
  await request.get("http://127.0.0.1:8799/owner-catalog-freshness?state=unavailable");
  // A populated freshness row is a qualifying catalog time, so the CI outage publisher may
  // write its file. Remove the row first, then the file, including a write already in flight.
  removeOutageCatalog();
  await new Promise((resolve) => setTimeout(resolve, 2000));
  removeOutageCatalog();
}

const live = process.env.NAUKRI247_ACCOUNT_CI === "1";
const OWNER_EMAIL = "owner-ci@example.test";

function totp(secret: string, epoch: number): string {
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  const bytes: number[] = [];
  let bits = 0;
  let buffer = 0;
  for (const char of secret.trim()) {
    buffer = (buffer << 5) | alphabet.indexOf(char);
    bits += 5;
    if (bits >= 8) {
      bits -= 8;
      bytes.push((buffer >> bits) & 255);
    }
  }
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(epoch / 30)));
  const hmac = createHmac("sha1", Buffer.from(bytes)).update(counter).digest();
  const offset = hmac[hmac.length - 1]! & 15;
  return ((hmac.readUInt32BE(offset) & 0x7fffffff) % 1_000_000).toString().padStart(6, "0");
}

async function clock(request: APIRequestContext): Promise<number> {
  const body = await (await request.get("http://127.0.0.1:8799/clock")).json() as { epoch: number };
  return body.epoch;
}

async function enrollOwnerTotp(page: Page, request: APIRequestContext): Promise<string> {
  const me = await page.request.get("/api/auth/me");
  expect(me.ok()).toBe(true);
  const { csrf } = await me.json() as { csrf: string };
  const post = (path: string, data: object) => page.request.post(path, {
    data,
    headers: { Origin: "http://127.0.0.1:4173", "X-CSRF-Token": csrf },
  });
  await request.get("http://127.0.0.1:8799/advance?seconds=61");
  const sent = await post("/api/account/step-up/email", { purpose: "two_step_on" });
  expect(sent.ok(), await sent.text()).toBe(true);
  const mail = await (await request.get("http://127.0.0.1:8799/mail?email=" + encodeURIComponent(OWNER_EMAIL))).json() as { code: string };
  const verified = await post("/api/account/step-up/verify", { purpose: "two_step_on", method: "email", code: mail.code });
  expect(verified.ok(), await verified.text()).toBe(true);
  const setup = await post("/api/account/totp/setup", {});
  expect(setup.ok(), await setup.text()).toBe(true);
  const { secret } = await setup.json() as { secret: string };
  const confirmed = await post("/api/account/totp/confirm", { code: totp(secret, await clock(request)) });
  expect(confirmed.ok(), await confirmed.text()).toBe(true);
  const finished = await post("/api/account/totp/finish", { saved: true });
  expect(finished.ok(), await finished.text()).toBe(true);
  await request.get("http://127.0.0.1:8799/advance?seconds=31");
  return secret;
}

async function unlockOwner(page: Page, request: APIRequestContext): Promise<string> {
  const response = await page.goto("/admin");
  expect(response?.status()).toBe(200);
  expect(response?.headers()["cache-control"]).toBe("private, no-store");
  expect(response?.headers()["referrer-policy"]).toBe("no-referrer");
  const heading = (await page.getByRole("heading", { level: 1 }).first().textContent())?.trim();
  if (heading === "Dashboard") return "Dashboard — naukri24x7";
  expect(heading).toBe("Unlock admin mode");
  let secret = "";
  if (await page.getByRole("link", { name: "Open Account settings" }).count()) {
    secret = await enrollOwnerTotp(page, request);
  }
  expect(secret).toMatch(/^[A-Z2-7]{16,64}$/);
  await page.goto("/admin");
  await expect(page.getByLabel("Authenticator code")).toBeVisible();
  // Settle the mobile layout before interacting. Observe the real session
  // POST and the new document separately so a stale locked page cannot pass.
  await page.evaluate(() => document.fonts.ready);
  await page.getByLabel("Authenticator code").fill(totp(secret, await clock(request)));
  const [unlock] = await Promise.all([
    page.waitForResponse((response) => response.request().method() === "POST"
      && new URL(response.url()).pathname === "/api/admin/session", { timeout: 15_000 }),
    page.getByRole("button", { name: "Unlock", exact: true }).click(),
  ]);
  expect(unlock.ok(), `Admin unlock returned HTTP ${unlock.status()}`).toBe(true);
  const dashboard = page.locator('[data-admin-state="open"]:not([data-admin-locked="1"])');
  await expect(dashboard.getByRole("heading", { level: 1 }).first()).toHaveText("Dashboard", { timeout: 15_000 });
  return "Dashboard — naukri24x7";
}

test("signed-out admin uses the existing sign-in and drops a query", async ({ request }) => {
  const signedOut = await request.get("/admin", { maxRedirects: 0 });
  expect(signedOut.status()).toBe(303);
  expect(signedOut.headers()["cache-control"]).toBe("private, no-store");
  expect(signedOut.headers()["referrer-policy"]).toBe("no-referrer");
  expect(signedOut.headers()["location"]).toBe("/signin?next=%2Fadmin");
  const query = await request.get("/admin?owner=1", { maxRedirects: 0 });
  expect(query.status()).toBe(303);
  expect(query.headers()["location"]).toBe("/admin");
  expect(query.headers()["cache-control"]).toBe("private, no-store");
});

test("an ordinary account sees the locked or denied suite, not owner metrics", async ({ page, request }, info) => {
  test.skip(!live, "Needs the connected API");
  await isolatedSession(page, request, "admin-ordinary-" + info.project.name);
  const response = await page.goto("/admin");
  expect(response?.headers()["cache-control"]).toBe("private, no-store");
  expect(response?.headers()["referrer-policy"]).toBe("no-referrer");
  expect([200, 403]).toContain(response?.status());
  expect(page.url()).not.toContain("/signin");
  const heading = (await page.getByRole("heading", { level: 1 }).first().textContent())?.trim();
  expect(["Unlock admin mode", "This page isn't available"]).toContain(heading);
  if (heading === "Unlock admin mode") expect(response?.status()).toBe(200);
  if (heading === "This page isn't available") expect(response?.status()).toBe(403);
  await expect(page.locator("main")).not.toContainText("Sign-in activity");
  await expect(page.locator("main")).not.toContainText("Published jobs");
  await expect(page.locator("main")).not.toContainText("Daily active accounts");
  await expect(page.locator("main")).not.toContainText("Approvals waiting");
  await expect(page.locator("main")).not.toContainText("invite");
});

test("the owner dashboard fits both themes at the project width", async ({ page, request }, info) => {
  test.setTimeout(180_000);
  test.skip(!live, "Needs the connected API and its published fixtures");
  await isolateFixtures(request);
  const session = await request.get("http://127.0.0.1:8799/owner-session");
  expect(session.status()).toBe(200);
  const body = await session.json() as { token?: string };
  expect(typeof body.token).toBe("string");
  expect((body.token ?? "").length).toBeGreaterThan(20);
  await page.context().addCookies([{
    name: "__Host-naukri247_session",
    value: body.token ?? "",
    domain: "127.0.0.1",
    path: "/",
    secure: true,
    httpOnly: true,
    sameSite: "Lax",
  }]);
  try {
    const title = await unlockOwner(page, request);
    for (const freshness of ["unavailable", "populated"]) {
      const fixture = await request.get(`http://127.0.0.1:8799/owner-catalog-freshness?state=${freshness}`);
      expect(fixture.status()).toBe(200);
      for (const theme of ["dark", "light"]) {
        await page.context().addCookies([{ name: "naukri247_theme", value: theme, domain: "127.0.0.1", path: "/" }]);
        const response = await page.goto("/admin");
        expect(response?.status()).toBe(200);
        expect(response?.headers()["cache-control"]).toBe("private, no-store");
        expect(response?.headers()["referrer-policy"]).toBe("no-referrer");
        await expect(page).toHaveTitle(title);
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
        await expect(page.getByRole("heading", { name: "Dashboard", exact: true })).toBeVisible();
        await expect(page.getByRole("heading", { name: "Needs you", exact: true })).toBeVisible();
        await expect(page.getByRole("heading", { name: "Site", exact: true })).toBeVisible();
        await expect(page.locator("main")).toContainText("Published jobs");
        await expect(page.locator("main")).toContainText("24");
        await expect(page.locator("main")).toContainText("Verified accounts");
        await expect(page.locator("main")).toContainText("owner not counted");
        await expect(page.locator("main")).not.toContainText("PayPal");
        await expect(page.locator("main")).not.toContainText("@");
        await expect(page.locator(".adm-brand a[href='/jobs']")).toHaveCount(0);
        await page.evaluate(() => document.fonts.ready);
        const overflow = await page.evaluate(() =>
          [document.documentElement, document.body, ...document.querySelectorAll<HTMLElement>(".adm-shell, .adm-main, .adm-grid-4, .adm-grid-3")]
            .filter((element) => element.scrollWidth > element.clientWidth + 1)
            .map((element) => element.className || element.tagName));
        expect(overflow, `${theme} ${info.project.name} ${freshness}`).toEqual([]);
        await page.screenshot({ path: info.outputPath(`admin-dashboard-${theme}-${info.project.name}-${freshness}.png`), fullPage: true, animations: "disabled" });
      }
    }
    const lock = page.getByRole("button", { name: "Lock now", exact: true });
    const sessionPath = "/api/admin/session";
    for (const failure of ["415", "204", "network"]) {
      await test.step("Lock now keeps admin open on " + failure + " failure", async () => {
        await page.route(sessionPath, route => failure === "415"
          ? route.fulfill({ status: 415, json: { code: "json_required" } })
          : failure === "204" ? route.fulfill({ status: 204 }) : route.abort(), { times: 1 });
        await lock.click();
        await expect(page.locator("[data-lock-error]")).toHaveText("Admin mode is still open. Try again, or sign out.");
        await expect(page.locator("[data-lock-error]")).toBeVisible();
        await expect(lock).toBeEnabled();
        await expect(page.getByRole("heading", { name: "Dashboard", exact: true })).toBeVisible();
        await page.reload();
      });
    }
    await test.step("Lock now revokes the unlocked session on the server", async () => {
      const original = (await page.context().cookies()).filter(cookie => cookie.name === "__Host-n247_admin");
      expect(original).toHaveLength(1);
      const mode = async () => (await (await page.request.get(sessionPath)).json()).mode;
      expect(await mode()).toBe("open");
      const [answer] = await Promise.all([
        page.waitForResponse(response => response.request().method() === "DELETE"
          && new URL(response.url()).pathname === sessionPath),
        lock.click(),
      ]);
      expect(answer.request().headers()["content-type"]).toBe("application/json");
      expect(answer.status()).toBe(200);
      await expect(page.getByRole("heading", { level: 1 })).toHaveText("Unlock admin mode");
      // Replay the original cookie to distinguish revocation from browser-only deletion.
      await page.context().addCookies(original);
      expect(await mode()).toBe("locked");
    });
  } finally {
    await clearDashboardFixture(request);
    await isolateFixtures(request);
  }
});
