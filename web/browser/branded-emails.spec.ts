import { existsSync, readdirSync, readFileSync } from "node:fs";
import { expect, test } from "@playwright/test";

// The API tests write every mail here before this suite runs.
const folder = new URL("../../api/target/mails/", import.meta.url);
test.skip(process.env.NAUKRI247_ACCOUNT_CI !== "1", "Requires the mails written by the API tests");

test("every mail reads well on a phone and wider, light and dark, and loads nothing", async ({ page }, info) => {
  const width = info.project.name === "mobile-360" ? 360 : 640;
  await page.setViewportSize({ width, height: 800 });
  test.setTimeout(180_000);
  const mails = existsSync(folder) ? readdirSync(folder).filter((name) => name.endsWith(".html")).sort() : [];
  expect(mails).toHaveLength(16);
  const requests: string[] = [];
  page.on("request", (request) => requests.push(request.url()));
  for (const file of mails) {
    const html = readFileSync(new URL(file, folder), "utf8");
    for (const colorScheme of ["light", "dark"] as const) {
      await page.emulateMedia({ colorScheme });
      await page.setContent(html);
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), file).toBe(true);
      expect(await page.evaluate(() => getComputedStyle(document.body).backgroundColor), file)
        .toBe(colorScheme === "light" ? "rgb(244, 244, 245)" : "rgb(16, 16, 18)");
      await page.screenshot({ path: info.outputPath(`branded-mail-${file.replace(".html", "")}-${width}-${colorScheme}.png`), fullPage: true });
    }
  }
  expect(requests).toEqual([]);
});
