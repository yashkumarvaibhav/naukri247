import { expect, test } from "./ci-test.ts";

const live = process.env.NAUKRI247_ACCOUNT_CI === "1";

test("public coverage shows the active roster, allows name search and shares the crawler policy", async ({ page }) => {
  test.skip(!live, "Needs the connected API and its coverage fixture");
  await page.goto("/bot");
  await page.locator("footer").getByRole("link", { name: "Coverage" }).click();
  await expect(page).toHaveTitle("Coverage — naukri24x7");
  const main = page.locator("main");
  await expect(main.getByRole("heading", { name: "Coverage", exact: true })).toBeVisible();
  await expect(page.getByRole("region", { name: "Coverage totals" })).toContainText(/Companies tracked\s*7\s*Active jobs\s*24/);
  await expect(main.getByText(/Last updated/)).toBeVisible();
  const systems = page.getByRole("region", { name: "Active boards by hiring system" });
  await expect(systems).toContainText(/Greenhouse\s*4/);
  await expect(systems).not.toContainText("Workday");
  await expect(main.getByRole("link", { name: "Read our crawler policy" })).toHaveAttribute("href", "/bot");
  await expect(main).not.toContainText(/Sr Software Engineer|Unchecked Fixture Company/);
  await expect(main.locator('a[href^="/jobs"]')).toHaveCount(0);
  expect((await page.request.get("/api/coverage")).status()).toBe(404);

  const directory = page.getByRole("region", { name: "Companies A–Z" });
  const companies = directory.getByRole("listitem");
  await expect(companies.locator("strong")).toHaveText([
    "Atlas Labs", "BlackRock", "Cisco", "Fresh Co", "PayPal", "Quasar Systems", "Zenith Devices",
  ]);
  const search = directory.getByRole("searchbox", { name: "Search by company name" });
  await search.fill("  pAyPaL  ");
  await search.press("Enter");
  await expect(companies).toHaveCount(1);
  await expect(companies).toContainText("Greenhouse · Lever");
  await search.fill("company that does not exist");
  await directory.getByRole("button", { name: "Search", exact: true }).click();
  await expect(directory.getByText("No company names match that search.")).toBeVisible();
  await directory.getByRole("link", { name: "Clear" }).click();
  await expect(companies).toHaveCount(7);
});

test("both coverage themes fit the supported widths and capture mobile and desktop", async ({ page, context }, info) => {
  test.skip(!live, "Needs the connected API and its coverage fixture");
  const widths = info.project.name === "mobile-360" ? [360] : [701, 1440, 1920];
  for (const theme of ["dark", "light"]) {
    await context.addCookies([{ name: "naukri247_theme", value: theme, domain: "127.0.0.1", path: "/" }]);
    await page.goto("/coverage");
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    await expect(page.getByRole("heading", { name: "Companies A–Z" })).toBeVisible();
    for (const width of widths) {
      await page.setViewportSize({ width, height: 900 });
      await page.evaluate(() => document.fonts.ready);
      const overflow = await page.evaluate(() =>
        [document.documentElement, document.body, ...document.querySelectorAll<HTMLElement>(".coverage-page, .coverage-totals, .coverage-directory")]
          .filter((element) => element.scrollWidth > element.clientWidth).map((element) => element.className || element.tagName),
      );
      expect(overflow, `${theme} at ${width}px`).toEqual([]);
      if (width === 360 || width === 1440) {
        await page.screenshot({ path: info.outputPath(`coverage-${theme}-${width}.png`), fullPage: true });
      }
    }
  }
});

test("coverage can fall back to its public explanation with a cold edge cache and no API", async ({ page }) => {
  test.skip(live, "Runs without the connected API");
  expect((await page.goto("/coverage"))?.status()).toBe(200);
  await expect(page).toHaveTitle("Coverage — naukri24x7");
  await expect(page.getByRole("heading", { name: "Coverage data is temporarily unavailable" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "How we collect jobs" })).toBeVisible();
  await expect(page.locator(".coverage-method")).toContainText(
    "We follow robots.txt, identify ourselves as naukri247-bot on every request and keep requests slow. If a site answers with a bot challenge, we stop requesting it for the rest of that crawl. Companies can ask us to stop at any time.",
  );
  await expect(page.locator(".coverage-method")).toContainText(
    "Workday and Eightfold career sites are checked once a day. We hide listings once we confirm they are closed, or when more than seven days pass without confirmation (14 days for Workday listings).",
  );
  await expect(page.locator(".coverage-method")).not.toContainText("blocks us");
  await expect(page.locator(".coverage-method")).not.toContainText(/site terms/i);
  await expect(page.getByRole("link", { name: "Read our crawler policy" })).toBeVisible();
  await expect(page.getByRole("region", { name: "Coverage totals" })).toHaveCount(0);
});
