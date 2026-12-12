import { expect, test } from "./ci-test.ts";

test("username edits, suggestions and retries own their feedback", async ({ page }) => {
  const pending = new Map<string, () => void>();
  await page.route("**/api/auth/bootstrap", route => route.fulfill({ json: {} }));
  await page.route("**/api/auth/username?*", async route => {
    const name = new URL(route.request().url()).searchParams.get("name")!;
    await new Promise<void>(resolve => pending.set(name, resolve));
    const available = name === "free" || name === "retry";
    await route.fulfill({ json: { available, suggestions: available ? [] : ["free"] } });
  });
  let attempts = 0;
  await page.route("**/api/auth/signup/username", async route => {
    attempts++;
    await route.fulfill({ status: 409, json: { code: attempts === 1 ? "username_taken" : "invalid_username" } });
  });
  await page.goto("/signup");
  const field = page.locator("#account-username");
  const live = page.locator("#username-check");
  const chips = page.locator(".username-suggestions button");
  const submit = page.getByRole("button", { name: "Continue", exact: true });
  async function started(name: string) {
    await expect.poll(() => pending.has(name)).toBe(true);
  }
  async function finish(name: string) {
    await started(name);
    const received = page.waitForResponse(response => response.url().endsWith("username?name=" + name));
    pending.get(name)!();
    await (await received).finished();
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  }
  await field.fill("first");
  await started("first");
  await field.fill("");
  await finish("first");
  await expect(live).toHaveText("Choose a username to check availability.");
  await expect(chips).toHaveCount(0);
  await expect(field).not.toHaveAttribute("aria-invalid", "true");

  await field.fill("taken");
  await finish("taken");
  await expect(field).toHaveAttribute("aria-invalid", "true");
  await expect(chips).toHaveText(["free"]);
  await chips.click();
  await expect(field).toHaveValue("free");
  await expect(field).toBeFocused();
  await expect(chips).toHaveCount(0);
  await expect(live).toHaveText("Checking…");
  await expect(field).not.toHaveAttribute("aria-invalid", "true");
  await finish("free");
  await expect(live).toHaveText("Available ✓");

  await field.fill("late");
  await expect(live).toHaveText("Checking…");
  await started("late");
  await field.fill("retry");
  await finish("retry");
  await finish("late");
  await expect(chips).toHaveCount(0);
  await expect(live).toHaveText("Available ✓");

  await field.fill("pending");
  await started("pending");
  await submit.click();
  const error = page.locator("#auth-error");
  await expect(error).toContainText("That username is taken");
  await finish("pending");
  await expect(live).toBeEmpty();
  await expect(chips).toHaveCount(0);
  await expect(field).toHaveAttribute("aria-invalid", "true");
  await expect(field).toHaveAttribute("aria-describedby", "username-check auth-error");
  await expect(field).toHaveAccessibleDescription(/That username is taken/);
  await field.fill("another");
  await expect(error).toHaveCount(0);
  await expect(field).toHaveAttribute("aria-describedby", "username-check");
  await expect(field).toHaveAccessibleDescription("Checking…");
  await finish("another");
  await expect(chips).toHaveCount(1);
  await submit.click();
  await expect(error).toContainText("Use 3–30 lowercase");
  await expect(field).toHaveAttribute("aria-invalid", "true");
  await expect(field).toHaveAccessibleDescription(/Use 3–30 lowercase/);
  await field.clear();
  await expect(field).toHaveAccessibleDescription("Choose a username to check availability.");
  await expect(chips).toHaveCount(0);
  await expect(error).toHaveCount(0);
});

test("an old response cannot win during the replacement debounce", async ({ page }) => {
  await page.clock.install({ time: new Date("2026-12-12T10:00:00Z") });
  await page.route("**/api/auth/bootstrap", route => route.fulfill({ json: {} }));
  let release!: () => void;
  const held = new Promise<void>(resolve => { release = resolve; });
  await page.route("**/api/auth/username?*", async route => {
    if (route.request().url().endsWith("name=old")) {
      await held;
      return route.fulfill({ json: { available: false, suggestions: ["stale"] } });
    }
    return route.fulfill({ json: { available: true } });
  });
  await page.goto("/signup");
  const field = page.locator("#account-username");
  const requested = page.waitForRequest("**/api/auth/username?name=old");
  await field.fill("old");
  await requested;
  await page.clock.pauseAt(new Date("2026-12-12T10:01:00Z"));
  await field.fill("replacement");
  const response = page.waitForResponse("**/api/auth/username?name=old");
  release();
  await (await response).finished();
  await page.clock.runFor(200);
  await expect(field).toHaveAccessibleDescription("Checking…");
  await expect(page.locator(".username-suggestions button")).toHaveCount(0);
  await page.clock.runFor(51);
  await expect(field).toHaveAccessibleDescription("Available ✓");
});
