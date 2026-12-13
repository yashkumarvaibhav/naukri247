import { expect, onlyLoopback, test } from "./ci-test.ts";
import type { Page } from "@playwright/test";

const origin = "http://127.0.0.1:4173";

async function expectLandingSections(page: Page): Promise<void> {
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Tech jobs, straight from the source.");
  await expect(page.locator("#hero .lede")).toContainText(/company career sites.*merge the duplicates.*rank every opening.*employer’s own site/);
  await expect(page.locator("#ring .jc")).toHaveCount(18);
  await expect(page.locator(".proof .stats strong")).toHaveCount(3);
  const systems = (await page.locator("#marq > span").allTextContents()).map(name => name.trim());
  const half = systems.length / 2;
  expect(half).toBeGreaterThanOrEqual(1);
  expect(systems).not.toContain("");
  expect(new Set(systems).size).toBe(half);
  expect(systems.slice(half)).toEqual(systems.slice(0, half));
  await expect(page.locator("#product-title")).toHaveText("Your list, ranked. With reasons.");
  await expect(page.locator("#list .fy")).toHaveCount(5);
  await expect(page.locator("#how-title")).toHaveText("From career page to your list.");
  await expect(page.locator("#steps li")).toHaveCount(4);
  await expect(page.locator("#features-title")).toHaveText("Small things that save you hours.");
  await expect(page.locator("#features .bx")).toHaveCount(6);
  await expect(page.locator("#peach-title")).toHaveText("Software, and chips.");
  await expect(page.locator("#roles-title")).toHaveText("Search by role, skill or city.");
  await expect(page.locator("#car .rc")).toHaveCount(12);
  await expect(page.locator("#faq-title")).toHaveText("Questions, answered.");
  await expect(page.locator("#faq details")).toHaveCount(6);
  await expect(page.locator("#landing-close")).toHaveText("Your next role is already posted.");
  await expect(page.locator(".intro, main a.card, main .cards")).toHaveCount(0);
  await expect(page.locator("main")).not.toContainText(/PayPal|Cisco|BlackRock|Sr Software Engineer|Platform Engineer|Firmware Engineer|Site Reliability Engineer|every tech job|every career page|all tech jobs/i);
}

test("home explains the product and entry paths in the first viewport", async ({ page }, info) => {
  if (info.project.name === "mobile-360") await page.setViewportSize({ width: 360, height: 640 });
  await page.goto("/");
  await expectLandingSections(page);
  const desktop = info.project.name === "desktop-1280";
  const signUpHero = page.locator("#hero").getByRole("link", { name: "Get my matches" });
  const seeHow = page.locator("#hero").getByRole("link", { name: "See how it works" });
  for (const pill of [signUpHero, seeHow]) {
    await expect(pill).toHaveCSS("border-top-left-radius", "999px");
  }
  for (const control of [signUpHero, seeHow, page.locator("#hero .lede")]) {
    await expect(control).toBeInViewport({ ratio: 1 });
  }
  if (desktop) {
    await expect(page.locator("#hd").getByRole("link", { name: "Coverage" })).toBeInViewport({ ratio: 1 });
    await page.locator("#hd").getByRole("link", { name: "How it works" }).click();
  } else {
    await page.locator("#menuB").click();
    await expect(page.locator("#sheet")).toBeVisible();
    await page.locator("#sheet").getByRole("link", { name: "How it works" }).click();
    await expect(page.locator("#sheet")).toBeHidden();
  }
  await expect(page.locator("#how-title")).toBeInViewport();

  await page.goto("/");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("link", { name: "Skip to content" })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("main")).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(signUpHero).toBeFocused();
  const connected = process.env.NAUKRI247_ACCOUNT_CI === "1";
  await page.keyboard.press("Enter");
  await expect(page.getByRole("heading", { name: connected ? "Choose your username" : "Sign-in is taking a break", exact: true })).toBeVisible();
  await expect(page).toHaveURL(connected ? /\/signup\/username\?next=%2Fjobs$/ : /\/signup$/);

  await page.goto("/");
  if (desktop) {
    await page.locator("#hd").getByRole("link", { name: "Sign in" }).click();
  } else {
    await page.locator("#menuB").click();
    await page.locator("#sheet").getByRole("link", { name: "Sign in" }).click();
  }
  await expect(page.getByRole("heading", { name: connected ? "Sign in" : "Sign-in is taking a break", exact: true })).toBeVisible();
  await expect(page).toHaveURL(connected ? /\/signin\?next=%2Fjobs$/ : /\/signin$/);

  await page.goto("/");
  if (desktop) {
    await page.locator("#hd").getByRole("link", { name: "Coverage" }).click();
  } else {
    await page.locator("#menuB").click();
    await page.locator("#sheet").getByRole("link", { name: "Coverage" }).click();
  }
  await expect(page).toHaveURL(/\/coverage$/);
});

for (const theme of ["dark", "light"] as const) {
  for (const motion of ["no-preference", "reduce"] as const) {
    test(`home at ${theme} with motion ${motion}`, async ({ page, context }, info) => {
      await context.addCookies([{ name: "naukri247_theme", value: theme, url: origin }]);
      await page.emulateMedia({ reducedMotion: motion });
      const external: string[] = [];
      page.on("request", (request) => {
        if (new URL(request.url()).origin !== origin) external.push(request.url());
      });
      await page.goto("/");
      await expectLandingSections(page);
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      await page.evaluate(() => document.fonts.ready);
      const desktop = info.project.name === "desktop-1280";
      expect(await page.evaluate(() => ({
        headline: document.fonts.check('600 44px "Bricolage Grotesque"'),
        body: document.fonts.check('400 18px "DM Sans"'),
        overflow: [
          ...Array.from(document.querySelectorAll<HTMLElement>("html, body, header, .proof, .how, .feat, .peach, .roles, .faq, .end, footer"))
            .filter((el) => el.scrollWidth > el.clientWidth + 1).map((el) => el.className || el.tagName),
          ...Array.from(document.querySelectorAll<HTMLElement>(".hero, .show"))
            .filter((el) => el.getBoundingClientRect().width > window.innerWidth + 1 || getComputedStyle(el).overflowX === "visible")
            .map((el) => el.className || el.tagName),
        ],
      }))).toEqual({ headline: true, body: true, overflow: [] });
      const heroSize = await page.locator("#hero h1").evaluate((el) => parseFloat(getComputedStyle(el).fontSize));
      const sectionSize = await page.locator("#how-title").evaluate((el) => parseFloat(getComputedStyle(el).fontSize));
      if (desktop) {
        expect(heroSize).toBeGreaterThanOrEqual(60);
        expect(heroSize).toBeLessThanOrEqual(72);
        expect(sectionSize).toBeGreaterThanOrEqual(40);
        expect(sectionSize).toBeLessThanOrEqual(52);
      } else {
        expect(heroSize).toBeGreaterThanOrEqual(40);
        expect(heroSize).toBeLessThanOrEqual(72);
        expect(sectionSize).toBeGreaterThanOrEqual(34);
        expect(sectionSize).toBeLessThanOrEqual(52);
      }
      if (motion === "reduce") {
        await expectStaticHow(page);
        await expect(page.locator("#marq")).toHaveCSS("animation-name", "none");
      } else {
        await expect(page.locator(".how-pin")).toHaveCSS("position", desktop ? "sticky" : "relative");
      }
      expect(external).toEqual([]);
      await page.screenshot({
        path: info.outputPath(`landing-${theme}-${motion === "reduce" ? "reduced" : "standard"}-${info.project.name}.png`),
        fullPage: motion === "reduce",
        animations: "disabled",
      });
    });
  }
}

async function expectStaticHow(page: Page): Promise<void> {
  await expect(page.locator(".how-pin")).toHaveCSS("position", "relative");
  await expect(page.locator("#hstage")).toHaveAttribute("data-how-phase", "match");
  await expect(page.locator("#hc1")).toHaveCSS("opacity", "1");
  await expect(page.locator("#hlist")).toHaveCSS("opacity", "1");
  for (const step of await page.locator("#steps li").all()) {
    await expect(step).toBeVisible();
    await expect(step).toHaveCSS("opacity", "1");
  }
}

test("home is static and keeps native navigation, FAQ, and theme with JavaScript disabled", async ({ browser }, info) => {
  const mobile = info.project.name === "mobile-360";
  const context = await browser.newContext({
    baseURL: origin, javaScriptEnabled: false, reducedMotion: "no-preference",
    viewport: { width: mobile ? 360 : 1280, height: 900 }, hasTouch: mobile, isMobile: mobile,
  });
  try {
    await onlyLoopback(context);
    const page = await context.newPage();
    await page.goto("/");
    await expectLandingSections(page);
    await expectStaticHow(page);
    await expect(page.locator("#marq")).toHaveCSS("animation-name", "none");
    await expect(page.locator("#pane")).toContainText("Firmware Developer");
    if (mobile) {
      await page.locator("#menuB").tap();
      const light = page.locator("#sheet").getByRole("button", { name: "Light theme" });
      await light.tap();
    } else {
      await page.locator(".hd-act > form").getByRole("button", { name: "Light theme" }).click();
    }
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
    await page.locator("#faq summary").nth(1).click();
    await expect(page.locator("#faq details").nth(1)).toHaveAttribute("open", "");
    const signUp = page.locator("#hero").getByRole("link", { name: "Get my matches" });
    if (mobile) await signUp.tap();
    else await signUp.click();
    await expect(page).toHaveURL(/\/signup$/);
    await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
  } finally {
    await context.close();
  }
});

test("product window, how-it-works stage, feature demos and role carousel respond to input", async ({ page }, info) => {
  const desktop = info.project.name === "desktop-1280";
  await page.goto("/");
  await page.evaluate(() => document.fonts.ready);

  // Product window card selection + narrow container hiding detail pane
  await page.locator('#list .fy[data-i="1"]').click();
  await expect(page.locator("#pane h4")).toHaveText("Embedded Software Engineer");
  if (!desktop) {
    await expect(page.locator("#pane")).toBeHidden();
  } else {
    await expect(page.locator("#pane")).toBeVisible();
  }

  // How it works: desktop scroll pinning + step buttons; mobile tap
  const stage = page.locator("#hstage");
  if (desktop) {
    await page.locator("#how").evaluate((el) => el.scrollIntoView({ behavior: "instant" }));
    await expect(stage).toHaveAttribute("data-how-phase", "collect");
    await page.locator('#steps li[data-step="1"] .step-btn').click();
    await expect(stage).toHaveAttribute("data-how-phase", "merge");
    await page.locator('#steps li[data-step="2"] .step-btn').focus();
    await page.keyboard.press("Enter");
    await expect(stage).toHaveAttribute("data-how-phase", "match");
    await page.locator('#steps li[data-step="3"] .step-btn').click();
    await expect(stage).toHaveAttribute("data-how-phase", "apply");
  } else {
    await page.locator('#steps li[data-step="1"] .step-btn').click();
    await expect(stage).toHaveAttribute("data-how-phase", "merge");
    await page.locator('#steps li[data-step="3"] .step-btn').click();
    await expect(stage).toHaveAttribute("data-how-phase", "apply");
  }

  // Features: fresher switch + two-thumb range overlap
  const sw = page.locator("#sw");
  await sw.scrollIntoViewIfNeeded();
  const initial = await sw.getAttribute("aria-checked");
  await sw.click();
  await expect(sw).toHaveAttribute("aria-checked", initial === "true" ? "false" : "true");
  await page.locator("#y1").fill("8");
  await page.locator("#y2").fill("9");
  await expect(page.locator("#yo")).toContainText("doesn’t overlap 4–7");

  // Roles carousel: arrow buttons/keys and /jobs?q= return path
  const car = page.locator("#car");
  await car.scrollIntoViewIfNeeded();
  if (desktop) {
    await page.locator("#next").click();
    await expect.poll(() => car.evaluate((el) => el.scrollLeft)).toBeGreaterThan(0);
  }
  await car.focus();
  await page.keyboard.press("ArrowRight");
  await page.locator('#car a[href="/jobs?q=backend"]').click();
  await expect(page).toHaveURL(/\/signin\?next=%2Fjobs%3Fq%3Dbackend/);
});

test("the same example merges, ranks, applies and reverses on both layouts", async ({ page }) => {
  await page.goto("/");
  const ring = page.locator("#ring");
  await page.locator("#stage").scrollIntoViewIfNeeded();
  const angle = await ring.evaluate(el => el.style.transform);
  await expect.poll(() => ring.evaluate(el => el.style.transform)).not.toBe(angle);
  const subject = await page.locator("#hc1").elementHandle();
  const steps = page.locator("#steps button");
  for (const index of [0, 1, 2, 3, 2, 1, 0]) {
    const step = steps.nth(index);
    await step.click();
    await expect(step).toHaveAttribute("aria-pressed", "true");
    await expect(page.locator("#hc1")).toHaveCSS("opacity", "1");
    expect(await subject.evaluate(el => el === document.querySelector("#hc1"))).toBe(true);
    if (index === 0) {
      await expect(page.locator("#hsrc1")).toHaveText("Workday");
      await expect(page.locator("#hc2")).toHaveCSS("opacity", "1");
    } else if (index === 1) {
      await expect(page.locator("#hc2")).toHaveCSS("opacity", "0");
      await expect(page.locator("#hbadge")).toHaveText("1 listing · 2 sources");
      await expect(page.locator("#hbadge")).toHaveCSS("opacity", "1");
      await expect(page.locator(".hc-why")).toHaveCSS("opacity", "0");
    } else if (index === 2) {
      await expect(page.locator(".hc-why")).toHaveText("C++ matches a skill on your profile");
      await expect(page.locator(".hc-why")).toHaveCSS("opacity", "1");
    } else {
      await expect(page.locator("#hemp")).toContainText("Employer careers page");
      await expect(page.locator("#happ")).toHaveCSS("opacity", "1");
    }
  }
});

for (const activation of ["Enter", "tap", "click"] as const) {
  test(`carousel drag cancels only its own click before ${activation}`, async ({ browser }, info) => {
    const context = await browser.newContext({
      baseURL: origin, hasTouch: true, viewport: info.project.use.viewport!,
    });
    await onlyLoopback(context);
    try {
      const page = await context.newPage();
      await page.goto("/");
      const card = page.locator('#car a[href="/jobs?q=backend"]');
      await card.evaluate(el => el.scrollIntoView({ block: "center", behavior: "instant" }));
      const car = page.locator("#car");
      await expect(car).toHaveCSS("cursor", "grab");
      const box = (await card.boundingBox())!;
      const x = box.x + box.width * 0.7, y = box.y + box.height / 2;
      await page.mouse.move(x, y);
      await page.mouse.down();
      await page.mouse.move(x - 75, y, { steps: 10 });
      await expect(car).toHaveClass(/drag/);
      expect(await car.evaluate(el => el.scrollLeft)).toBeGreaterThan(5);
      await page.mouse.up();
      await expect(car).not.toHaveClass(/drag/);
      await expect(page).toHaveURL(origin + "/");
      if (activation === "Enter") await card.press("Enter");
      else if (activation === "tap") await card.tap();
      else await card.click();
      const connected = process.env.NAUKRI247_ACCOUNT_CI === "1";
      const notice = connected ? "" : "&notice=unavailable";
      await expect(page).toHaveURL(origin + "/signin?next=%2Fjobs%3Fq%3Dbackend" + notice);
      await expect(page.locator("#account-panel")).toHaveAttribute("data-next", "/jobs?q=backend");
    } finally {
      await context.close();
    }
  });
}

test("landing footer links the privacy notice and Terms of Use", async ({ page }) => {
  await page.goto("/");
  const footer = page.locator("#ft");
  await expect(footer.getByRole("link", { name: "Terms" })).toHaveAttribute("href", "/terms");
  await expect(footer.locator('a[href="/privacy#terms"]')).toHaveCount(0);
  const links = footer.getByRole("navigation").getByRole("link");
  await expect(links).toHaveText(["Jobs", "Coverage", "Crawler policy", "Privacy", "Terms"]);
  expect(await links.evaluateAll(nodes => nodes.map(node => node.getAttribute("href"))))
    .toEqual(["/jobs", "/coverage", "/bot", "/privacy", "/terms"]);
  await expect(footer.locator(".footer-note")).toHaveText(
    "naukri24x7 is not affiliated with the companies listed. Company names belong to their owners. All applications happen on the employers' own sites.",
  );
  await footer.getByRole("link", { name: "Privacy", exact: true }).click();
  await expect(page).toHaveURL(origin + "/privacy");
  await expect(page.getByRole("heading", { level: 1, name: "Privacy notice", exact: true })).toBeVisible();
});
