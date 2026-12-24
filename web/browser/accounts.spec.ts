import { isolateFixtures } from "./fixture-control.ts";
import { expect, test } from "./ci-test.ts";
import type { APIRequestContext, Page, TestInfo } from "@playwright/test";
import { createHmac } from "node:crypto";
import { PROFILE, saveProfile } from "./profile-fixture.ts";
const connected = process.env.NAUKRI247_ACCOUNT_CI === "1";
test.skip(!connected, "Connected API job supplies ephemeral providers and Postgres");
const PASSWORD = "River lanterns in November 2026";
async function capture(page: Page, info: TestInfo, name: string): Promise<void> {
  await expect(page.locator("#account-panel")).toHaveAttribute("aria-busy", "false");
  if (await page.getByRole("heading", { name: "Account settings", exact: true }).isVisible()) {
    await expect(page.getByRole("button", { name: "Sign out this session", exact: true })).toBeVisible();
  }
  await page.locator("[data-sensitive]").evaluateAll((elements) => {
    for (const element of elements) {
      const filled = element instanceof HTMLInputElement ? element.value.length > 0
        : element.classList.contains("code-boxes") ? Array.from(element.querySelectorAll("input")).some((input) => input.value.length > 0) : true;
      element.toggleAttribute("data-qa-mask", filled);
    }
  });
  await page.evaluate(() => document.fonts.ready);
  await page.evaluate(() => window.scrollTo({ top: 0, behavior: "instant" }));
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1)).toBe(true);
  const path = info.outputPath(`${name}-${info.project.name}.png`);
  await page.screenshot({ path, fullPage: true, mask: [page.locator("[data-qa-mask]")], maskColor: "#59402e" });
  await info.attach(name, { path, contentType: "image/png" });
}
async function checkPasswordEyes(page: Page, labels: string[]): Promise<void> {
  let submissions = 0;
  const originalUrl = page.url();
  const observe = (request: import("@playwright/test").Request) => { if (request.method() === "POST" && /\/api\/auth\/(password|signup\/credentials|reset\/finish)$/.test(new URL(request.url()).pathname)) submissions++; };
  page.on("request", observe);
  const fields = labels.map((label) => page.getByLabel(label, { exact: true }));
  for (const field of fields) { await expect(field).toHaveAttribute("type", "password"); await field.fill(PASSWORD); }
  for (let index = 0; index < labels.length; index++) {
    const field = fields[index]!, label = labels[index]!.toLowerCase();
    const show = page.getByRole("button", { name: "Show " + label, exact: true });
    await expect(show).toHaveAttribute("type", "button"); await expect(show).toHaveAttribute("aria-pressed", "false");
    const size = await show.boundingBox(); expect(size!.width).toBeGreaterThanOrEqual(44); expect(size!.height).toBeGreaterThanOrEqual(44);
    await field.focus(); await field.evaluate((element) => (element as HTMLInputElement).setSelectionRange(2, 7, "forward"));
    await show.click(); await expect(field).toHaveAttribute("type", "text"); await expect(field).toHaveValue(PASSWORD); await expect(field).toBeFocused();
    expect(await field.evaluate((element) => [(element as HTMLInputElement).selectionStart, (element as HTMLInputElement).selectionEnd])).toEqual([2, 7]);
    for (let other = 0; other < fields.length; other++) if (other !== index) { await expect(fields[other]!).toHaveAttribute("type", "password"); await expect(fields[other]!).toHaveValue(PASSWORD); }
    const hide = page.getByRole("button", { name: "Hide " + label, exact: true }); await expect(hide).toHaveAttribute("aria-pressed", "true");
    await hide.click(); await expect(field).toHaveAttribute("type", "password"); await expect(field).toHaveValue(PASSWORD);
    await show.focus(); await show.press("Space"); await expect(field).toHaveAttribute("type", "text"); await expect(hide).toBeFocused();
    await hide.press("Enter"); await expect(field).toHaveAttribute("type", "password"); await expect(show).toHaveAttribute("aria-pressed", "false"); await expect(field).toHaveValue(PASSWORD);
  }
  expect(submissions).toBe(0); expect(page.url()).toBe(originalUrl); page.off("request", observe);
  expect((await page.evaluate(() => JSON.stringify({ local: { ...localStorage }, session: { ...sessionStorage } }))).includes(PASSWORD)).toBe(false);
  expect(JSON.stringify(await page.context().cookies()).includes(PASSWORD)).toBe(false);
  await fields[0]!.fill(PASSWORD); await page.getByRole("button", { name: "Show " + labels[0]!.toLowerCase(), exact: true }).click();
  await expect(fields[0]!).toHaveAttribute("type", "text"); await page.reload();
  for (const field of fields) { await expect(field).toHaveAttribute("type", "password"); await expect(field).toHaveValue(""); }
}
async function verify(page: Page, request: APIRequestContext, email: string): Promise<void> {
  await expect(page.getByRole("heading", { name: "Verify your email" })).toBeVisible();
  const response = await request.get(`http://127.0.0.1:8799/mail?email=${encodeURIComponent(email)}`);
  const { code } = await response.json() as { code: string };
  for (let i = 0; i < 6; i++) await page.getByLabel(`Digit ${i + 1}`, { exact: true }).fill(code[i]!);
  await page.getByRole("button", { name: "Verify email", exact: true }).click();
}
async function signup(page: Page, email: string, username: string): Promise<void> {
  await page.goto("/signup");
  await page.getByLabel("Username", { exact: true }).fill(username);
  await expect(page.getByText("Available ✓")).toBeVisible();
  await page.getByRole("button", { name: "Continue", exact: true }).click();
  await page.getByLabel("Full name", { exact: true }).fill("Test Person");
  await page.getByLabel("Email address", { exact: true }).fill(email);
  await page.getByLabel("Password", { exact: true }).fill(PASSWORD);
  await page.getByLabel("Confirm password", { exact: true }).fill(PASSWORD);
  await page.getByRole("checkbox", { name: /I'm 18 or older/ }).check(); await page.getByRole("button", { name: "Send verification code" }).click();
  await expect(page.getByRole("heading", { name: "Verify your email" })).toBeVisible();
}
async function signin(page: Page, identifier: string, password = PASSWORD): Promise<void> {
  await page.goto("/signin");
  await page.getByLabel("Username or email").fill(identifier);
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
}
function token(secret: string, epoch: number): string {
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"; const bytes: number[] = []; let bits = 0, buffer = 0;
  for (const c of secret.trim()) { buffer = (buffer << 5) | alphabet.indexOf(c); bits += 5; if (bits >= 8) { bits -= 8; bytes.push((buffer >> bits) & 255); } }
  const counter = Buffer.alloc(8); counter.writeBigUInt64BE(BigInt(Math.floor(epoch / 30)));
  const hmac = createHmac("sha1", Buffer.from(bytes)).update(counter).digest(); const offset = hmac[hmac.length - 1]! & 15;
  return ((hmac.readUInt32BE(offset) & 0x7fffffff) % 1000000).toString().padStart(6, "0");
}
test.beforeEach(async ({ request }) => { await isolateFixtures(request); });
test("ordered email signup, optional skip, automatic signin and persistent profile nudge", async ({ page, request }, info) => {
  await page.goto("/signin"); await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible(); await expect(page.locator('.nav a[href="/signin"]')).toHaveAttribute("aria-current", "page"); await checkPasswordEyes(page, ["Password"]); await capture(page, info, "01-signin");
  await expect(page.locator(".auth-tabs [aria-current]")).toHaveText("Sign in");
  await page.getByRole("link", { name: "Create account" }).click();
  await expect(page.getByRole("heading", { name: "Choose your username" })).toBeVisible(); await expect(page.locator('.nav a[href="/signup"]')).toHaveAttribute("aria-current", "page"); await capture(page, info, "02-signup-username");
  const username = info.project.name === "mobile-360" ? "member".repeat(5) : `member-${info.project.name}`;
  const email = `ordered-${info.project.name}@example.test`;
  await page.getByLabel("Username", { exact: true }).fill(username); await expect(page.getByText("Available ✓")).toBeVisible(); await page.getByRole("button", { name: "Continue", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Create your account" })).toBeVisible(); await checkPasswordEyes(page, ["Password", "Confirm password"]); await capture(page, info, "03-signup-credentials");
  await page.getByLabel("Full name", { exact: true }).fill("Test Person"); await page.getByLabel("Email address").fill(email);
  await page.getByLabel("Password", { exact: true }).fill(PASSWORD); await page.getByLabel("Confirm password", { exact: true }).fill(PASSWORD + " mismatch"); await page.getByRole("checkbox", { name: /I'm 18 or older/ }).check(); await page.getByRole("button", { name: "Send verification code" }).click();
  await expect(page.getByText("Those passwords don't match. Please enter them again.", { exact: true })).toBeVisible();
  await page.getByLabel("Password", { exact: true }).fill(PASSWORD); await page.getByLabel("Confirm password", { exact: true }).fill(PASSWORD); await page.getByRole("button", { name: "Send verification code" }).click();
  await expect(page.getByRole("heading", { name: "Verify your email" })).toBeVisible(); expect((await page.request.get("/api/auth/me")).status()).toBe(401); expect((await page.request.get("/jobs", { maxRedirects: 0 })).status()).toBe(303); await capture(page, info, "04-email-verification");
  await page.reload(); await expect(page.getByRole("heading", { name: "Verify your email" })).toBeVisible();
  await page.getByRole("button", { name: "Wrong email?" }).click();
  await expect(page.getByLabel("Full name", { exact: true })).toHaveValue("Test Person"); await expect(page.getByLabel("Email address")).toHaveValue(email);
  await expect(page.getByLabel("Password", { exact: true })).toHaveValue(""); await expect(page.getByLabel("Confirm password", { exact: true })).toHaveValue("");
  await request.get("http://127.0.0.1:8799/advance?seconds=61");
  await page.getByLabel("Password", { exact: true }).fill(PASSWORD); await page.getByLabel("Confirm password", { exact: true }).fill(PASSWORD); await page.getByRole("checkbox", { name: /I'm 18 or older/ }).check(); await page.getByRole("button", { name: "Send verification code" }).click();
  await verify(page, request, email); await expect(page.getByRole("heading", { name: "Add two-step security" })).toBeVisible(); expect((await page.request.get("/api/auth/me")).status()).toBe(401); expect((await page.request.get("/jobs", { maxRedirects: 0 })).status()).toBe(303); await capture(page, info, "05-optional-two-step");
  await page.getByRole("button", { name: "Skip for now", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Complete your profile for personalized job matching" })).toBeVisible(); await capture(page, info, "06-profile-nudge");
  await page.getByRole("button", { name: "Skip for now", exact: true }).click(); await expect(page).toHaveURL(/\/jobs$/);
  await page.goto("/accounts"); await expect(page.getByRole("heading", { name: "Account settings" })).toBeVisible(); await capture(page, info, "07-account-sessions");
  await page.getByRole("button", { name: "Sign out this session", exact: true }).click(); await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible(); await signin(page, username); await expect(page).toHaveURL(/\/jobs$/); await page.goto("/accounts"); await expect(page.getByRole("heading", { name: "Account settings" })).toBeVisible();
  await page.getByRole("button", { name: "Sign out this session", exact: true }).click(); await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible(); expect((await page.request.get("/api/auth/me")).status()).toBe(401);
});
test("real TOTP and recovery setup, factor signin and protected password recovery", async ({ page, request }, info) => {
  const email = `totp-${info.project.name}@example.test`, username = `totp-${info.project.name}`;
  await signup(page, email, username); await verify(page, request, email); await page.getByRole("button", { name: "Set up authenticator" }).click();
  await expect(page.locator("#totp-key")).toBeVisible(); const secret = (await page.locator("#totp-key").textContent())!; await capture(page, info, "08-totp-qr-manual");
  const { epoch } = await (await request.get("http://127.0.0.1:8799/clock")).json() as { epoch: number };
  await page.getByLabel("Authenticator code", { exact: true }).fill(token(secret, epoch)); await page.getByRole("button", { name: "Confirm authenticator" }).click();
  await expect(page.getByRole("heading", { name: "Save your recovery codes" })).toBeVisible(); const recovery = (await page.locator("#recovery-codes").textContent())!.split(/\s+/);
  expect(recovery).toHaveLength(10);
  const downloadEvent = page.waitForEvent("download"); await page.getByRole("button", { name: "Download codes" }).click();
  expect((await downloadEvent).suggestedFilename()).toBe("naukri247-recovery-codes.txt");
  await expect(page.getByRole("button", { name: "Finish signup" })).toBeDisabled(); await capture(page, info, "09-recovery-save");
  await page.getByLabel("I've saved my recovery codes").check(); await page.getByRole("button", { name: "Finish signup" }).click(); await page.getByRole("button", { name: "Skip for now", exact: true }).click(); await expect(page).toHaveURL(/\/jobs$/);
  await page.goto("/accounts"); await page.getByRole("button", { name: "Sign out this session", exact: true }).click(); await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible(); await signin(page, username);
  await expect(page.getByRole("heading", { name: "Two-step verification" })).toBeVisible(); expect((await page.request.get("/api/auth/me")).status()).toBe(401); expect((await page.request.get("/jobs", { maxRedirects: 0 })).status()).toBe(303); await capture(page, info, "10-signin-factor");
  await page.getByLabel("Authenticator or recovery code").fill(recovery[0]!); await page.getByRole("button", { name: "Verify and continue" }).click(); await expect(page).toHaveURL(/\/jobs$/); await page.goto("/accounts"); await expect(page.getByText("On. Password sign-in needs an authenticator or recovery code.", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Sign out this session", exact: true }).click(); await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible(); await page.getByRole("link", { name: "Forgot password?" }).click(); await capture(page, info, "11-reset-start");
  await request.get("http://127.0.0.1:8799/advance?seconds=61"); await page.getByLabel("Email address").fill(email); await page.getByRole("button", { name: "Send recovery code" }).click();
  await expect(page.getByRole("heading", { name: "Verify your email" })).toBeVisible(); await verify(page, request, email); await expect(page.getByRole("heading", { name: "Two-step verification" })).toBeVisible(); await capture(page, info, "12-reset-factor");
  await page.getByLabel("Authenticator or recovery code").fill(recovery[1]!); await page.getByRole("button", { name: "Verify and continue" }).click();
  await expect(page.getByRole("heading", { name: "Choose a new password" })).toBeVisible(); await checkPasswordEyes(page, ["New password", "Confirm new password"]); await capture(page, info, "13-reset-password");
  await page.getByLabel("New password", { exact: true }).fill(PASSWORD + " fresh"); await page.getByLabel("Confirm new password", { exact: true }).fill(PASSWORD + " fresh"); await page.getByRole("button", { name: "Reset password", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible(); expect((await page.request.get("/api/auth/me")).status()).toBe(401);
  await signin(page, email, PASSWORD + " fresh"); await page.getByLabel("Authenticator or recovery code").fill(recovery[2]!); await page.getByRole("button", { name: "Verify and continue" }).click(); await expect(page).toHaveURL(/\/jobs$/); await page.goto("/accounts"); await expect(page.getByRole("heading", { name: "Account settings" })).toBeVisible();
});
test("Google verified identity uses username and full name without password or redundant OTP", async ({ page, request }, info) => {
  await request.get(`http://127.0.0.1:8799/configure?email=google-${info.project.name}@example.test&sub=google-${info.project.name}`);
  await page.goto("/signin"); await page.getByRole("button", { name: "Continue with Google" }).click();
  await expect(page.getByRole("heading", { name: "Finish your Google signup" })).toBeVisible(); await capture(page, info, "14-google-onboarding");
  await page.getByLabel("Username", { exact: true }).fill(`google-${info.project.name}`); await page.getByLabel("Full name", { exact: true }).fill("Google Person"); await page.getByRole("checkbox", { name: /I'm 18 or older/ }).check(); await page.getByRole("button", { name: "Finish signup", exact: true }).click();
  await page.getByRole("button", { name: "Skip for now", exact: true }).click(); await expect(page.getByRole("heading", { name: "Complete your profile for personalized job matching" })).toBeVisible(); await page.getByRole("button", { name: "Skip for now", exact: true }).click(); await expect(page).toHaveURL(/\/jobs$/);
  await page.goto("/accounts"); await expect(page.getByText("Google linked", { exact: true })).toBeVisible(); await capture(page, info, "15-google-account");
  await page.getByRole("button", { name: "Sign out this session", exact: true }).click(); await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible(); await page.getByRole("button", { name: "Continue with Google" }).click(); await expect(page).toHaveURL(/\/jobs$/); await page.goto("/accounts"); await expect(page.getByRole("heading", { name: "Account settings" })).toBeVisible();
});

for (const pending of ["reset", "factor"] as const) {
  test(`switching pending ${pending} to signup cancels owned server flow before credentials`, async ({ page, request, browser }, info) => {
    const username = `switch-${pending}-${info.project.name}`, email = username + "@example.test";
    await signup(page, email, username); await verify(page, request, email);
    if (pending === "factor") {
      await page.getByRole("button", { name: "Set up authenticator" }).click();
      const secret = (await page.locator("#totp-key").textContent())!;
      const { epoch } = await (await request.get("http://127.0.0.1:8799/clock")).json() as { epoch: number };
      await page.getByLabel("Authenticator code", { exact: true }).fill(token(secret, epoch));
      await page.getByRole("button", { name: "Confirm authenticator" }).click();
      await page.getByLabel("I've saved my recovery codes").check(); await page.getByRole("button", { name: "Finish signup" }).click();
    } else await page.getByRole("button", { name: "Skip for now", exact: true }).click();
    await expect(page.getByRole("heading", { name: "Complete your profile for personalized job matching" })).toBeVisible();
    await page.getByRole("button", { name: "Skip for now", exact: true }).click(); await expect(page).toHaveURL(/\/jobs$/);
    await page.goto("/accounts"); await page.getByRole("button", { name: "Sign out this session", exact: true }).click(); await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible();
    const destination = "/jobs?q=paypal&field=software_it";
    await page.goto("/signin?next=" + encodeURIComponent(destination));
    if (pending === "reset") {
      await page.getByRole("link", { name: "Forgot password?" }).click();
      await request.get("http://127.0.0.1:8799/advance?seconds=61");
      await page.getByLabel("Email address", { exact: true }).fill(email); await page.getByRole("button", { name: "Send recovery code" }).click();
      await expect(page.getByRole("heading", { name: "Verify your email" })).toBeVisible();
    } else await signin(page, username);
    if (pending === "factor") await expect(page.getByRole("heading", { name: "Two-step verification" })).toBeVisible();
    const before = await (await page.request.get("/api/auth/bootstrap")).json() as { flowId: string; csrf: string; expiresAt: string };
    await page.reload();
    expect((await (await page.request.get("/api/auth/bootstrap")).json()).flowId).toBe(before.flowId);
    // Another browser cannot cancel the owned pending flow, even with its own valid CSRF.
    const other = await browser.newContext({ baseURL: "http://127.0.0.1:4173" });
    try {
      const otherBoot = await (await other.request.get("/api/auth/bootstrap")).json() as { csrf: string };
      const cross = await other.request.post("/api/auth/flow/cancel", { data: { flowId: before.flowId }, headers: { Origin: "http://127.0.0.1:4173", "X-CSRF-Token": otherBoot.csrf } });
      expect(cross.status()).toBe(409);
      if (pending === "factor") {
        // A stale tab submits an obsolete UUID to the real endpoint. Failure must retain
        // the pending flow and offer retry before username/credential state is shown.
        await page.route("**/api/auth/flow/cancel", (route) => route.continue({ postData: JSON.stringify({ flowId: "00000000-0000-0000-0000-000000000000" }) }));
        await page.locator('.nav a[href="/signup"]').click();
        await expect(page.getByRole("heading", { name: "Continue securely" })).toBeVisible();
        expect((await (await page.request.get("/api/auth/bootstrap")).json()).flowId).toBe(before.flowId);
        await expect(page.getByLabel("Username", { exact: true })).toHaveCount(0);
        await capture(page, info, "17-switch-factor-retry");
        await page.unroute("**/api/auth/flow/cancel");
        await page.getByRole("button", { name: "Try again", exact: true }).click();
      } else await page.locator('.nav a[href="/signup"]').click();
      await expect(page.getByRole("heading", { name: "Choose your username" })).toBeVisible();
      expect((await (await page.request.get("/api/auth/bootstrap")).json()).flowId).toBeUndefined();
      await page.getByLabel("Username", { exact: true }).fill(`new-${pending}-${info.project.name}`);
      await page.getByRole("button", { name: "Continue", exact: true }).click();
      await expect(page.getByRole("heading", { name: "Create your account" })).toBeVisible();
      const after = await (await page.request.get("/api/auth/bootstrap")).json() as { flowId: string; csrf: string; expiresAt: string };
      expect(after.flowId).not.toBe(before.flowId);
      const stale = await page.request.post("/api/auth/flow/cancel", { data: { flowId: before.flowId }, headers: { Origin: "http://127.0.0.1:4173", "X-CSRF-Token": after.csrf } });
      expect(stale.status()).toBe(409);
      expect((await (await page.request.get("/api/auth/bootstrap")).json()).flowId).toBe(after.flowId);
      expect((await page.request.get("/api/auth/me")).status()).toBe(401);
      await page.reload(); await expect(page.getByRole("heading", { name: "Create your account" })).toBeVisible();
      expect((await (await page.request.get("/api/auth/bootstrap")).json()).expiresAt).toBe(after.expiresAt);
      await capture(page, info, `16-switch-${pending}-credentials`);
      await page.getByLabel("Full name", { exact: true }).fill("Switched Person"); await page.getByLabel("Email address", { exact: true }).fill(`new-${email}`);
      await page.getByLabel("Password", { exact: true }).fill(PASSWORD); await page.getByLabel("Confirm password", { exact: true }).fill(PASSWORD);
      await page.getByRole("checkbox", { name: /I'm 18 or older/ }).check(); await page.getByRole("button", { name: "Send verification code" }).click();
      await expect(page.getByRole("heading", { name: "Verify your email" })).toBeVisible();
      await verify(page, request, `new-${email}`);
      await expect(page.getByRole("heading", { name: "Add two-step security" })).toBeVisible();
      await page.getByRole("button", { name: "Skip for now", exact: true }).click();
      await expect(page.getByRole("heading", { name: "Complete your profile for personalized job matching" })).toBeVisible();
      await page.getByRole("button", { name: "Skip for now", exact: true }).click();
      await expect(page).toHaveURL("http://127.0.0.1:4173" + destination);
    } finally { await other.close(); }
  });
}

test("account settings enrolls two-step and permanently deletes a throwaway account", async ({ page, request }, info) => {
  test.setTimeout(60_000);
  const width = info.project.name === "mobile-360" ? 360 : 1440;
  await page.setViewportSize({ width, height: 900 });
  const username = "settings-fixture-" + width, email = username + "@example.test";
  await signup(page, email, username);
  await verify(page, request, email);
  await page.getByRole("button", { name: "Skip for now", exact: true }).click();
  const sessionList = page.waitForResponse(response => new URL(response.url()).pathname === "/api/account/sessions");
  await page.getByRole("link", { name: "Account settings", exact: true }).last().click();
  await expect(page.getByRole("heading", { name: "Account settings", exact: true })).toBeVisible();
  await expect(page.getByText("Changing email comes later.")).toBeVisible();
  await expect(page.getByText("@" + username, { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Sign out everywhere else" })).toBeVisible();
  await expect(page.getByRole("region", { name: "Signed-in devices" }).getByRole("button", { name: "Sign out", exact: true })).toHaveCount(0);
  const { sessions } = await (await sessionList).json() as { sessions: { current: boolean; lastSeenAt: string }[] };
  const instant = sessions.find(session => session.current)!.lastSeenAt;
  const india = new Date(Date.parse(instant) + 330 * 60_000);
  const indiaDate = new Intl.DateTimeFormat("en-IN", { timeZone: "UTC", day: "numeric", month: "short", year: "numeric" }).format(india);
  const hour = india.getUTCHours();
  const lastActive = `${indiaDate}, ${hour % 12 || 12}:${String(india.getUTCMinutes()).padStart(2, "0")} ${hour < 12 ? "am" : "pm"}`;
  await expect(page.getByText("Last active: " + lastActive, { exact: true })).toBeVisible();

  await page.getByRole("button", { name: "Sign out this session", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible();
  await page.goto("/accounts?next=%2Faccounts");
  await page.getByLabel("Username or email").fill(username);
  await page.getByLabel("Password", { exact: true }).fill(PASSWORD);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/\/accounts$/);
  await expect(page.getByRole("heading", { name: "Account settings", exact: true })).toBeVisible();

  const { csrf } = await (await page.request.get("/api/auth/me")).json() as { csrf: string };
  const settingsPost = (path: string, data: object) => page.request.post(path, {
    data, headers: { Origin: "http://127.0.0.1:4173", "X-CSRF-Token": csrf },
  });
  const setupWithoutProof = await settingsPost("/api/account/totp/setup", {});
  expect(setupWithoutProof.status()).toBe(403);
  expect(await setupWithoutProof.json()).toEqual({ code: "step_up_required" });
  const captureSettings = async (name: string) => {
    await page.evaluate(() => document.fonts.ready);
    await page.evaluate(() => window.scrollTo({ top: 0, behavior: "instant" }));
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    const path = info.outputPath(`account-settings-${name}-${width}.png`);
    await page.screenshot({ path, fullPage: true, animations: "disabled",
      mask: [page.locator("[data-sensitive]")], maskColor: "#59402e" });
    await info.attach(name, { path, contentType: "image/png" });
  };
  if (width === 1440) {
    await page.setViewportSize({ width: 1920, height: 900 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    await page.setViewportSize({ width, height: 900 });
  }
  for (const theme of ["dark", "light"]) {
    if (await page.locator("html").getAttribute("data-theme") !== theme) {
      await page.getByRole("button", { name: /theme/i }).click();
    }
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    await captureSettings(theme);
  }
  const alerts = page.getByRole("region", { name: "Email alerts" });
  await expect(alerts.getByText("Email alerts are off.")).toBeVisible();
  await expect(alerts.getByRole("link", { name: "Complete your profile" })).toHaveAttribute("href", "/profile?edit=1");
  await expect(alerts.getByRole("button", { name: "Turn on email alerts" })).toBeHidden();
  await saveProfile(page, { ...PROFILE, preferences: { ...PROFILE.preferences, roles: ["backend"] } });
  await page.reload();
  await alerts.getByRole("button", { name: "Turn on email alerts" }).click();
  await expect(alerts.getByRole("status")).toHaveText("Email alerts turned on.");
  await expect(alerts.getByText("Email delivery is currently paused.")).toBeVisible();
  await captureSettings("alerts-on");
  await page.reload();
  await expect(alerts.getByText("Email alerts are on.")).toBeVisible();
  await page.route("**/api/account/email-alerts", async route => {
    await route.fulfill({ status: 503, json: { code: "alerts_unavailable" } });
  }, { times: 1 });
  await alerts.getByRole("button", { name: "Turn off email alerts" }).click();
  await expect(alerts.getByRole("status")).toHaveText("We couldn't save your email alerts. Try again.");
  await expect(alerts.getByText("Email alerts are on.")).toBeVisible();
  await captureSettings("alerts-save-failed");
  await alerts.getByRole("button", { name: "Turn off email alerts" }).click();
  await expect(alerts.getByRole("status")).toHaveText("Email alerts turned off.");
  await page.reload();
  await expect(alerts.getByText("Email alerts are off.")).toBeVisible();
  await page.getByRole("button", { name: "Turn on two-step verification" }).click();
  await expect(page.getByRole("heading", { name: "Verify it's you" })).toBeVisible();
  await expect(page.getByRole("img", { name: "Authenticator QR code" })).toHaveCount(0);
  await captureSettings("two-step-verify-first");
  await request.get("http://127.0.0.1:8799/advance?seconds=61");
  await page.getByRole("button", { name: "Send email code" }).click();
  await expect(page.getByText("We sent a 6-digit code to your verified email.", { exact: false })).toBeVisible();
  const mail = await (await request.get("http://127.0.0.1:8799/mail?email=" + encodeURIComponent(email))).json() as { code: string };
  await page.getByLabel("6-digit email code").fill(mail.code);
  await page.getByRole("button", { name: "Verify and continue" }).click();
  await expect(page.getByRole("img", { name: "Authenticator QR code" })).toBeVisible();
  const secret = (await page.locator("#totp-key").textContent())!;
  expect(secret).toMatch(/^[A-Z2-7]{32}$/);
  await captureSettings("two-step-setup");
  const { epoch } = await (await request.get("http://127.0.0.1:8799/clock")).json() as { epoch: number };
  await page.getByLabel("Authenticator code", { exact: true }).fill(token(secret, epoch));
  await page.getByRole("button", { name: "Confirm authenticator" }).click();
  await expect(page.getByRole("heading", { name: "Save your recovery codes" })).toBeVisible();
  const recovery = (await page.locator("#recovery-codes").textContent())!.split(/\s+/);
  expect(new Set(recovery).size).toBe(10);
  await expect(page.getByRole("button", { name: "Copy codes" })).toBeEnabled();
  const downloadEvent = page.waitForEvent("download");
  await page.getByRole("button", { name: "Download codes" }).click();
  expect((await downloadEvent).suggestedFilename()).toBe("naukri247-recovery-codes.txt");
  await expect(page.getByRole("button", { name: "Done", exact: true })).toBeDisabled();
  await captureSettings("two-step-recovery");
  await page.getByLabel("I've saved my recovery codes").check();
  await page.getByRole("button", { name: "Done", exact: true }).click();
  await expect(page.getByText("Two-step verification is on.")).toBeVisible();

  const blocked = await settingsPost("/api/account/step-up/verify", {
    purpose: "delete", method: "email", code: mail.code,
  });
  expect(blocked.status()).toBe(400);
  expect(await blocked.json()).toEqual({ code: "factor_required" });
  const blockedSend = await settingsPost("/api/account/step-up/email", { purpose: "delete" });
  expect(blockedSend.status()).toBe(400);
  expect(await blockedSend.json()).toEqual({ code: "factor_required" });

  await page.getByRole("button", { name: "Delete account", exact: true }).click();
  await expect(page.getByRole("button", { name: /email.*code/i })).toHaveCount(0);
  await expect(page.getByLabel("6-digit email code")).toHaveCount(0);
  await page.getByLabel("Authenticator or recovery code").fill(recovery[0]!);
  await page.getByRole("button", { name: "Verify and continue" }).click();
  await expect(page.getByRole("heading", { name: "Delete your account", exact: true })).toBeVisible();
  await expect(page).toHaveURL(/\/accounts$/);
  await captureSettings("delete-confirm");
  await page.getByLabel("Your username", { exact: true }).fill(username);
  await page.getByRole("button", { name: "Delete account permanently" }).click();
  await expect(page).toHaveURL(/\/account-deleted$/);
  await expect(page.getByRole("heading", { name: "Your account was deleted" })).toBeVisible();
  await expect(page.getByText("You've been signed out.", { exact: false })).toBeVisible();
  await expect(page.getByText("Copies in our encrypted backups expire within about 8 weeks.")).toBeVisible();
  const dimensions = await page.locator(".settings-step").evaluate(card => ({
    width: card.getBoundingClientRect().width,
    headingSize: parseFloat(getComputedStyle(card.querySelector("h1")!).fontSize),
  }));
  expect(dimensions.width).toBeLessThanOrEqual(560);
  expect(dimensions.headingSize).toBeLessThanOrEqual(38);
  expect((await page.request.get("/api/auth/me")).status()).toBe(401);
  await captureSettings("after-delete");
  await page.goto("/accounts");
  await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible();
  await expect(page.getByText(email, { exact: true })).toHaveCount(0);
});

test("settings password form uses a fresh email proof and independent password eyes", async ({ page, request }, info) => {
  const username = "settings-pw-" + info.project.name, email = username + "@example.test";
  await signup(page, email, username);
  await verify(page, request, email);
  await page.getByRole("button", { name: "Skip for now", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Complete your profile for personalized job matching" })).toBeVisible();
  await page.goto("/accounts");
  await page.getByRole("button", { name: "Change password", exact: true }).click();
  await request.get("http://127.0.0.1:8799/advance?seconds=61");
  await page.getByRole("button", { name: "Send email code" }).click();
  await expect(page.getByText("We sent a 6-digit code to your verified email.", { exact: false })).toBeVisible();
  const mail = await (await request.get("http://127.0.0.1:8799/mail?email=" + encodeURIComponent(email))).json() as { code: string };
  await page.getByLabel("6-digit email code").fill(mail.code);
  await page.getByRole("button", { name: "Verify and continue" }).click();
  const current = page.getByLabel("Current password", { exact: true });
  const next = page.getByLabel("New password", { exact: true });
  const confirm = page.getByLabel("Confirm new password", { exact: true });
  for (const field of [current, next, confirm]) await expect(field).toHaveAttribute("type", "password");
  await current.fill(PASSWORD);
  await page.getByRole("button", { name: "Show current password", exact: true }).click();
  await expect(current).toHaveAttribute("type", "text");
  await expect(current).toHaveValue(PASSWORD);
  await expect(next).toHaveAttribute("type", "password");
  await expect(confirm).toHaveAttribute("type", "password");
  await page.getByRole("button", { name: "Hide current password", exact: true }).click();
  await next.fill(PASSWORD + " changed");
  await confirm.fill(PASSWORD + " changed");
  await page.getByRole("button", { name: "Change password", exact: true }).click();
  await expect(page.getByText("Password changed. Your other sessions were signed out.")).toBeVisible();
  expect((await page.request.get("/api/auth/me")).status()).toBe(200);
  await page.locator(".account-menu summary").click();
  const signedOut = page.waitForURL(/\/signin(?:\?|$)/, { waitUntil: "commit" });
  await page.locator("#header-signout").click();
  await signedOut;
  await expect(page.getByRole("heading", { name: "Sign in", exact: true })).toBeVisible();
});

test("connected API reads see seeded job statistics and the live PostgreSQL JIT setting", async ({ request }) => {
  const ready = await request.get("http://127.0.0.1:8799/ready");
  expect(ready.status()).toBe(200);
  expect(ready.headers()["x-test-read-jit"]).toBe("off");
  expect(ready.headers()["x-test-analyzed-tables"]).toBe("2");
});
