import { readFile } from "node:fs/promises";
import { expectPalette } from "./palette.ts";
import { mkdir, rename } from "node:fs/promises";
import { dirname, join } from "node:path";
import { expect, onlyLoopback, test } from "./ci-test.ts";

const sizes: readonly [string, number, number][] = [
  ["390x844", 390, 844],
  ["820x1180", 820, 1180],
  ["1366x768", 1366, 768],
  ["1920x1080", 1920, 1080],
];

const gallery = process.env.NAUKRI247_LANDING_V2_GALLERY === "1";
const origin = "http://127.0.0.1:4173";
const GALLERY_DIR = join(process.cwd(), "test-results/landing-v2-gallery");

async function saveShot(page: import("@playwright/test").Page, relPath: string, fullPage = false): Promise<void> {
  const out = join(GALLERY_DIR, relPath);
  await mkdir(dirname(out), { recursive: true });
  await page.evaluate(() => document.fonts.ready);
  await page.screenshot({ path: out, fullPage, animations: "disabled" });
}

test.skip(!gallery, "Gallery capture runs in the landing-v2-gallery job.");

test("landing full pages at 390, 820, 1366 and 1920 in dark and light", async ({ browser }, info) => {
  test.skip(info.project.name !== "desktop-1280", "Single orchestrating project");
  test.setTimeout(420_000);
  for (const theme of ["dark", "light"] as const) {
    for (const [label, width, height] of sizes) {
      const mobile = width <= 880;
      const context = await browser.newContext({
        baseURL: origin,
        viewport: { width, height },
        isMobile: mobile,
        hasTouch: mobile,
      });
      await onlyLoopback(context);
      await context.addCookies([{ name: "naukri247_theme", value: theme, url: origin }]);
      try {
        const page = await context.newPage();
        await page.goto("/");
        await page.evaluate(() => document.fonts.ready);
        await page.waitForTimeout(350);
        const variants = theme === "dark" ? [theme, "mock"] : [theme];
        for (const variant of variants) {
          if (variant === "mock") {
            await reference(page, "index");
            await page.goto("/reference");
          }
          await page.evaluate(() => document.fonts.ready);
          await page.waitForTimeout(850);
          // Tall sections contain independent reveals. Visit them as a reader would.
          await page.evaluate(async () => {
            for (let y = 0; y < document.documentElement.scrollHeight; y += innerHeight * 0.65) {
              scrollTo({ top: y, behavior: "instant" });
              await new Promise(resolve => setTimeout(resolve, 75));
            }
            scrollTo({ top: 0, behavior: "instant" });
          });
          await page.waitForTimeout(950);
          const dir = `sections/${width}-${variant}`;
          await mkdir(join(GALLERY_DIR, dir), { recursive: true });
          for (const [name, selector] of Object.entries({
            hero: "#hero", ring: "#stage", numbers: ".proof", product: "#product",
            features: "#features", band: ".peach", roles: "#roles", faq: "#faq", close: ".end", footer: "#ft",
          })) {
            const section = page.locator(selector);
            if (name === "features") {
              for (const [i, phase] of ["collect", "merge", "match", "apply"].entries()) {
                await page.locator("#steps li").nth(i).locator(variant === "mock" ? "h3" : "button").click();
                await expect(page.locator("#steps li").nth(i)).toHaveClass(/on/);
                if (mobile) await page.locator("#hstage").evaluate(el => el.scrollIntoView({ block: "center", behavior: "instant" }));
                await page.waitForTimeout(600);
                await saveShot(page, dir + "/how-" + phase + ".png");
              }
            }
            await section.evaluate(el => el.scrollIntoView({ block: el.id === "hero" ? "start" : "center", behavior: "instant" }));
            await page.waitForTimeout(780);
            await section.screenshot({
              path: join(GALLERY_DIR, dir, name + ".png"), animations: "disabled",
              // A fixed header otherwise lands across the middle of tall element captures.
              style: name === "hero" ? "#hd{position:absolute!important}" : "#hd{visibility:hidden!important}",
            });
          }
          await page.evaluate(() => scrollTo({ top: 0, behavior: "instant" }));
          await saveShot(page, `landing/full-${label}-${variant}.png`, true);
        }
      } finally {
        await context.close();
      }
    }
  }
});

test("landing section shots, JS-off, reduced-motion, and how-it-works phases", async ({ browser }, info) => {
  test.skip(info.project.name !== "desktop-1280", "Single orchestrating project");
  test.setTimeout(180_000);

  // Desktop section shots at 1366x768 (dark + light hero/band check, plus all sections in dark)
  for (const theme of ["dark", "light"] as const) {
    const context = await browser.newContext({ baseURL: origin, viewport: { width: 1366, height: 768 } });
    await onlyLoopback(context);
    await context.addCookies([{ name: "naukri247_theme", value: theme, url: origin }]);
    try {
      const page = await context.newPage();
      await page.goto("/");
      await page.evaluate(() => document.fonts.ready);
      await page.waitForTimeout(350);
      await saveShot(page, `landing/sec-hero-${theme}.png`);
      await page.locator("#stage").scrollIntoViewIfNeeded();
      await page.waitForTimeout(150);
      await saveShot(page, `landing/sec-ring-${theme}.png`);
      if (theme === "dark") {
        await page.locator("#product").scrollIntoViewIfNeeded();
        await page.waitForTimeout(300);
        await saveShot(page, `landing/sec-product-${theme}.png`);

        for (const [idx, name] of [[0, "collect"], [1, "merge"], [2, "match"], [3, "apply"]] as const) {
          await page.locator(`#steps li[data-step="${idx}"] .step-btn`).click();
          await expect(page.locator("#hstage")).toHaveAttribute("data-how-phase", name);
          await page.waitForTimeout(350);
          await saveShot(page, `landing/sec-how-desktop-${name}.png`);
        }

        await page.locator("#features").scrollIntoViewIfNeeded();
        await page.waitForTimeout(300);
        await saveShot(page, `landing/sec-features-${theme}.png`);
      }
      await page.locator(".peach").scrollIntoViewIfNeeded();
      await page.waitForTimeout(300);
      await saveShot(page, `landing/sec-orange-band-${theme}.png`);

      if (theme === "dark") {
        await page.locator("#roles").scrollIntoViewIfNeeded();
        await page.waitForTimeout(300);
        await saveShot(page, `landing/sec-roles-${theme}.png`);

        await page.locator("#faq").scrollIntoViewIfNeeded();
        await page.locator("#faq details").nth(1).locator("summary").click();
        await page.waitForTimeout(350);
        await saveShot(page, `landing/sec-faq-open-${theme}.png`);

        await page.locator("#ft").scrollIntoViewIfNeeded();
        await page.waitForTimeout(200);
        await saveShot(page, `landing/sec-footer-${theme}.png`);
      }
    } finally {
      await context.close();
    }
  }

  // Phone how-it-works phases at 390x844
  {
    const context = await browser.newContext({ baseURL: origin, viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });
    await onlyLoopback(context);
    await context.addCookies([{ name: "naukri247_theme", value: "dark", url: origin }]);
    try {
      const page = await context.newPage();
      await page.goto("/");
      await page.evaluate(() => document.fonts.ready);
      await page.locator("#how").scrollIntoViewIfNeeded();
      for (const [idx, name] of [[0, "collect"], [1, "merge"], [2, "match"], [3, "apply"]] as const) {
        await page.locator(`#steps li[data-step="${idx}"] .step-btn`).click();
        await expect(page.locator("#hstage")).toHaveAttribute("data-how-phase", name);
        await page.locator("#hstage").evaluate(el => el.scrollIntoView({ block: "center", behavior: "instant" }));
        await page.waitForTimeout(350);
        await saveShot(page, `landing/sec-how-phone-${name}.png`);
      }
    } finally {
      await context.close();
    }
  }

  for (const [label, width, height] of sizes) {
    for (const theme of ["dark", "light"]) {
      for (const mode of ["jsoff", "reduced"]) {
        const context = await browser.newContext({
          baseURL: origin, viewport: { width, height }, javaScriptEnabled: mode !== "jsoff",
          reducedMotion: mode === "reduced" ? "reduce" : "no-preference",
        });
        try {
          await onlyLoopback(context);
          await context.addCookies([{ name: "naukri247_theme", value: theme, url: origin }]);
          const page = await context.newPage();
          await page.goto("/");
          await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
          if (mode === "reduced") await expect(page.locator("html")).toHaveClass(/js/);
          await expect(page.locator("#marq")).toHaveCSS("animation-name", "none");
          await expect(page.locator("#hero h1")).toBeInViewport();
          if (width === 390) await expect(page.locator("#hero h1")).toHaveCSS("font-size", "40px");
          await saveShot(page, `landing/hero-${mode}-${label}-${theme}.png`);
        } finally {
          await context.close();
        }
      }
    }
  }
});

test("landing scroll recordings at 1440 and 390", async ({ browser }, info) => {
  test.skip(info.project.name !== "desktop-1280", "Single orchestrating project");
  test.setTimeout(120_000);
  await mkdir(join(GALLERY_DIR, "recordings"), { recursive: true });
  for (const [label, width, height, mobile] of [["1440", 1440, 900, false], ["390", 390, 844, true]] as const) {
    const context = await browser.newContext({
      baseURL: origin,
      viewport: { width, height },
      isMobile: mobile,
      hasTouch: mobile,
      recordVideo: { dir: info.outputDir, size: { width, height } },
    });
    await onlyLoopback(context);
    const page = await context.newPage();
    const video = page.video()!;
    try {
      await page.goto("/");
      await page.evaluate(() => document.fonts.ready);
      await page.waitForTimeout(600);
      const maxY = await page.evaluate(() => document.documentElement.scrollHeight - innerHeight);
      const steps = 16;
      for (let i = 1; i <= steps; i++) {
        await page.evaluate((y) => window.scrollTo({ top: y, behavior: "smooth" }), Math.round((maxY * i) / steps));
        await page.waitForTimeout(320);
      }
      await page.waitForTimeout(500);
    } finally {
      await context.close();
    }
    await rename(await video.path(), join(GALLERY_DIR, "recordings", `landing-scroll-${label}.webm`));
  }
});

// Use the same hash views as sizes.html, served on loopback with our font files.
async function reference(page: import("@playwright/test").Page, file: "index" | "auth"): Promise<void> {
  const source = await readFile(join(process.cwd(), "../docs/design/landing-v2", file + ".html"), "utf8");
  const body = source.replace(/<link[^>]+>/g, "").replace("</head>", `<style>
    @font-face{font-family:"DM Sans";src:url(/fonts/dm-sans.woff2);font-weight:100 1000}
    @font-face{font-family:"Bricolage Grotesque";src:url(/fonts/bricolage-grotesque.woff2);font-weight:400 800}
    </style></head>`);
  await page.route("**/reference", route => route.fulfill({ contentType: "text/html", body }));
}

for (const width of [390, 1440]) {
  for (const theme of ["dark", "light"]) {
    test(`account views ${width} ${theme}`, async ({ page }) => {
      test.setTimeout(180_000);
      await page.setViewportSize({ width, height: width === 390 ? 844 : 900 });
      await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: origin }]);
      const dir = `accounts/${width}-${theme}`;
      let state: Record<string, unknown> = {};
      let allowCheck!: () => void;
      const checking = new Promise<void>(resolve => { allowCheck = resolve; });
      let release: (() => void) | undefined;
      await page.route("**/home/catalog", route => route.fulfill({ json: { jobs: 12347 } }));
      await page.route("**/api/auth/**", async route => {
        const path = new URL(route.request().url()).pathname;
        if (path.endsWith("/bootstrap")) return route.fulfill({ status: state.code ? 503 : 200, json: state });
        if (path.endsWith("/credentials")) {
          const code = route.request().postDataJSON().fullName === "X" ? "invalid_full_name" : "weak_password";
          return route.fulfill({ status: 400, json: { code } });
        }
        if (new URL(route.request().url()).searchParams.get("name") === "sample.dev") {
          await checking;
          return route.fulfill({ json: { available: true } });
        }
        if (path.endsWith("/username")) return route.fulfill({ json: { available: false, suggestions: ["sample.dev", "sample24"] } });
        if (path.endsWith("/setup")) return route.fulfill({ json: {
          secret: "SAMPLE-ONLY", qr: Array.from({ length: 37 }, (_, y) => Array.from({ length: 37 }, (_, x) => (x * y + y + x) % 7 < 3 ? "1" : "0").join("")),
        } });
        if (path.endsWith("/recovery")) return route.fulfill({ json: { recoveryCodes: Array.from({ length: 10 }, (_, i) => "DEMO-000" + i) } });
        if (path.endsWith("/password") || path.endsWith("/reset/start")) await new Promise<void>(resolve => { release = resolve; });
        const code = path.endsWith("/verify") ? "invalid_code" : path.endsWith("/password") ? "password_invalid" : "invalid_factor";
        return route.fulfill({ status: 400, json: { code, triesLeft: 3 } });
      });
      const panel = page.locator("#account-panel");
      async function shot(name: string): Promise<void> {
        await expect(panel).toHaveAttribute("aria-busy", "false");
        await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
        await saveShot(page, `${dir}/${name}.png`, true);
        await panel.evaluate(async el => { await Promise.all(el.getAnimations({ subtree: true }).filter(a => a.effect?.getTiming().iterations === 1).map(a => a.finished.catch(() => undefined))); });
        await expect.poll(() => panel.evaluate(el => {
          const bounds = el.getBoundingClientRect();
          return Array.from(el.querySelectorAll("h2, form, label, input, button, canvas, pre, p, a"))
            .filter(child => {
              const box = child.getBoundingClientRect();
              return box.width && (box.left < bounds.left - 1 || box.right > bounds.right + 1);
            }).map(child => child.id || child.className || child.tagName);
        }), { message: name }).toEqual([]);
        await expectPalette(page, name);
      }
      async function open(name: string, path: string, stage = "", kind = "signup"): Promise<void> {
        state = { stage, kind, username: stage ? "sample" : "", email: "sample@example.invalid", authenticated: name === "done", profilePrompt: name === "done" };
        await page.goto(path);
        await expect(panel.locator("h2")).toBeVisible();
        await expect(page.locator("#auth-count")).toContainText("12,347");
        if (stage === "google_username") await expect(panel.locator(".taken")).toBeVisible();
        await shot(name);
      }
      await open("signin", "/signin");
      await page.locator("#account-identifier").fill("sample");
      await page.locator("#account-password").fill("example");
      await panel.locator("[type=submit]").click();
      await expect.poll(() => !!release).toBe(true);
      await shot("signin-busy");
      release?.();
      release = undefined;
      await expect(panel.locator(".account-message")).toContainText("don't match");
      await shot("signin-error");
      await open("signin-2fa", "/signin/factor", "login_factor", "login");
      await page.locator("#account-factor").fill("000000");
      await panel.locator("[type=submit]").click();
      await expect(page.locator("#account-factor")).toHaveAccessibleDescription(/didn't work/);
      await shot("wrong-factor");
      await open("forgot", "/reset-password", "", "reset");
      await page.locator("#account-email").fill("sample@example.invalid");
      await panel.locator("[type=submit]").click();
      await expect.poll(() => !!release).toBe(true);
      await shot("forgot-busy");
      (release as (() => void) | undefined)?.();
      await expect(panel.locator(".account-message")).toBeVisible();
      await open("reset-code", "/reset-password/verify", "verify", "reset");
      await open("reset-password", "/reset-password/reset_password", "reset_password", "reset");
      await open("signup", "/signup");
      await page.locator("#account-username").fill("sample");
      await expect(panel.locator(".username-suggestions button")).toHaveCount(2);
      await shot("taken");
      await panel.getByRole("button", { name: "sample.dev", exact: true }).click();
      await expect(page.locator("#username-check")).toHaveText("Checking…");
      await shot("checking");
      allowCheck();
      await expect(page.locator("#username-check")).toHaveText("Available ✓");
      await shot("available");
      await open("google", "/signup/google_username", "google_username", "google");
      await open("details", "/signup/credentials", "credentials");
      await panel.getByRole("checkbox").check();
      for (const [index, value] of ["abc", "alongphrase", "alongphraseofwords", "AlongPhraseOfWords7"].entries()) {
        await page.locator("#account-password").fill(value);
        await expect(panel.locator("form .filled")).toHaveCount(index + 1);
        await shot("strength-" + (index + 1));
      }
      for (const [name, fullName, confirmation, invalid] of [
        ["details-mismatch", "Example Person", "different-value", "#account-confirmation"],
        ["details-name", "X", "sample-value", "#account-fullname"],
        ["details-weak", "Example Person", "sample-value", "#account-password"],
      ] as const) {
        await page.locator("#account-fullname").fill(fullName);
        await page.locator("#account-password").fill("sample-value");
        await page.locator("#account-confirmation").fill(confirmation);
        await panel.locator("[type=submit]").click();
        await expect(panel.locator(invalid)).toHaveAttribute("aria-invalid", "true");
        await expect(panel.locator(invalid)).toHaveAttribute("aria-describedby", "auth-error");
        await shot(name);
      }
      await open("code", "/signup/verify", "verify");
      await expect(panel.getByText(/Resend in/)).toBeVisible();
      for (let i = 1; i <= 6; i++) await page.getByLabel("Digit " + i).fill("0");
      await panel.locator("[type=submit]").click();
      await expect(panel.locator(".code-boxes [aria-invalid=true]")).toHaveCount(6);
      await shot("wrong-code");
      state.retryAfter = 0;
      await page.reload();
      await expect(panel.getByRole("button", { name: "Resend code" })).toBeEnabled();
      await shot("resend-enabled");
      await open("twostep", "/signup/totp", "totp");
      await panel.getByText("Set up authenticator").click();
      await expect(panel.locator("canvas")).toBeVisible();
      await shot("qr");
      await open("recovery-empty", "/signup/recovery", "recovery");
      await panel.getByText("Generate new recovery codes").click();
      const finish = panel.getByText("Finish signup");
      await expect(finish).toBeDisabled();
      await shot("recovery");
      await panel.locator("#recovery-saved").check();
      await expect(finish).toBeEnabled();
      await shot("saved");
      await open("done", "/accounts/welcome");
      for (const name of ["Upload résumé", "Start from scratch", "Skip for now"]) {
        await expect(panel.getByRole("button", { name, exact: true })).toBeVisible();
      }
      for (const code of ["account_unavailable", "unavailable"]) {
        state = { code };
        await page.goto("/signin");
        await expect(panel.getByRole("button", { name: "Try again" })).toBeVisible();
        await expect(panel.locator(".account-message")).toContainText(code === "unavailable" ? "can't reach" : "account is unavailable");
        await shot(code);
      }
      if (theme === "dark") {
        await reference(page, "auth");
        for (const view of ["signin", "signin-error", "signin-2fa", "forgot", "reset-code", "reset-password", "signup", "google", "details", "code", "twostep", "recovery", "done"]) {
          await page.goto("/reference#" + view);
          await page.waitForTimeout(450);
          await saveShot(page, `mock/${width}/${view}.png`, true);
        }
      }
    });
  }
}
