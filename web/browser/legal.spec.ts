import { expect, test } from "./ci-test.ts";
import { mkdir } from "node:fs/promises";

test("all footer destinations resolve and both notices fit", async ({ page }) => {
  for (const path of ["/", "/terms", "/privacy", "/signin"]) {
    const response = await page.goto(path);
    expect(response?.status()).toBe(200);
    if (path === "/terms") {
      await expect(page.locator("article h2")).toHaveCount(16);
      await expect(page.locator("article")).toContainText("Last updated: 2026-12-13");
    }
    if (path === "/privacy") await expect(page.locator(".purposes tbody tr")).toHaveCount(10);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
    const footer = page.locator(path === "/signin" ? ".auth-links" : "footer");
    await expect(footer.locator('a[href="/terms"]')).toHaveText(path === "/" ? "Terms" : "Terms of Use");
    await expect(footer.locator('a[href="/privacy"]')).toHaveText(path === "/" ? "Privacy" : "Privacy notice");
    for (const href of await footer.locator("a").evaluateAll(nodes => nodes.map(a => (a as HTMLAnchorElement).href))) {
      if (href.startsWith("mailto:")) continue;
      const target = await page.request.get(href);
      expect(target.status(), href).toBe(200);
    }
  }
});

for (const width of [390, 1440]) for (const theme of ["dark", "light"]) {
  test(`legal pages and consent ${width} ${theme}`, async ({ page }, info) => {
    test.skip(info.project.name !== "desktop-1280");
    test.setTimeout(90000);
    const dir = "test-results/naukri247-legal-pages-gallery-" + process.env.GITHUB_SHA;
    await mkdir(dir, { recursive: true });
    await page.setViewportSize({ width, height: width === 390 ? 844 : 900 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.context().addCookies([{ name: "naukri247_theme", value: theme, url: "http://127.0.0.1:4173" }]);
    let state: Record<string, unknown> = {};
    let down = false;
    let accepted = false;
    let saveDown = true;
    await page.route("**/profile", route => route.fulfill({ contentType: "text/html", body: "Profile destination" }));
    await page.route("**/api/auth/**", async route => {
      const path = new URL(route.request().url()).pathname;
      if (path.endsWith("/username")) return route.fulfill({ json: { available: true } });
      if (path.endsWith("/accept")) {
        expect(route.request().postDataJSON()).toEqual({ accepted: true });
        if (saveDown) return route.fulfill({ status: 503, json: { code: "unavailable" } });
        accepted = true;
        return route.fulfill({ json: { ok: true } });
      }
      if (path.endsWith("/signout")) {
        state = {};
        return route.fulfill({ json: { ok: true } });
      }
      return route.fulfill({ status: down ? 503 : 200, json: down ? { code: "unavailable" } : state });
    });
    async function shot(name: string, fullPage = false) {
      await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
      await page.evaluate(() => document.fonts.ready);
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
      await page.screenshot({ path: dir + "/" + name + "-" + width + "-" + theme + ".png", fullPage, animations: "disabled" });
    }
    await page.goto("/terms");
    await shot("terms");
    await page.goto("/privacy");
    await shot("privacy");
    // Include the entire stacked table and clear the sticky header.
    const height = await page.locator(".purposes").evaluate(node => node.clientHeight + 420);
    await page.setViewportSize({ width, height });
    await page.locator(".purposes").evaluate(node => node.scrollIntoView({ block: "center" }));
    await shot("purposes");
    await page.setViewportSize({ width, height: width === 390 ? 844 : 900 });
    await page.locator("footer").scrollIntoViewIfNeeded();
    await shot("app-footer");
    await page.goto("/");
    await page.locator("#ft").evaluate(node => node.scrollIntoView());
    await shot("landing-footer");
    const panel = page.locator("#account-panel");
    const box = panel.getByRole("checkbox");
    const submit = panel.locator('[type="submit"]');
    async function unticked() {
      await expect(box).not.toBeChecked();
      await expect(box).toHaveAccessibleName("I'm 18 or older and I agree to the Terms of Use and the Privacy notice.");
      for (const path of ["terms", "privacy"]) await expect(panel.locator('.legal-consent a[href="/' + path + '"]')).toHaveAttribute("target", "_blank");
      await submit.click();
      await expect(panel.getByText("Tick the box to continue.")).toBeVisible();
      await expect(submit).toBeEnabled();
    }
    state = { stage: "credentials", kind: "signup", username: "sample", fullName: "Example Person", email: "sample@example.invalid" };
    await page.goto("/signup/credentials");
    await page.locator("#account-password").fill("ExamplePass123");
    await page.locator("#account-confirmation").fill("ExamplePass123");
    await unticked();
    await shot("details-error", true);
    await box.check();
    await expect(panel.getByText("Tick the box to continue.")).toHaveCount(0);
    await shot("details-ticked", true);
    state = { ...state, stage: "google_username", kind: "google" };
    await page.goto("/signup/google_username");
    await expect(submit).toHaveText("Finish signup");
    await expect(page.locator("#username-check")).toContainText("Available");
    await shot("google", true);
    await unticked();
    state = { authenticated: true, acceptanceRequired: true, profilePrompt: false };
    await page.goto("/accept?next=%2Fprofile");
    await expect(panel.getByRole("heading")).toHaveText("We've added Terms of Use");
    await shot("accept", true);
    await unticked();
    await box.check();
    await submit.click();
    await expect(panel.getByText(/couldn't save your agreement/)).toBeVisible();
    await expect(page).toHaveURL(/\/accept\?/);
    saveDown = false;
    await submit.click();
    await expect(page).toHaveURL(/\/profile$/);
    expect(accepted).toBe(true);
    down = true;
    await page.goto("/accept");
    await expect(panel.getByText(/couldn't check your agreement/)).toBeVisible();
    await shot("accept-down", true);
    down = false;
    await panel.getByRole("button", { name: "Try again", exact: true }).click();
    await panel.getByRole("button", { name: "Sign out" }).click();
    await expect(page.locator(".auth-tabs")).toBeVisible();
    await page.locator(".auth-links").scrollIntoViewIfNeeded();
    await shot("account-footer");
  });
}
