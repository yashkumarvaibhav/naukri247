import { test as base, expect } from "@playwright/test";
// CI uses only the Worker, API and fake providers on loopback. No real Google, mail or font requests.
export const test = base.extend({
  context: async ({ context }, use) => {
    await context.route("**/*", async (route) => {
      const url = new URL(route.request().url());
      if (url.hostname === "127.0.0.1" || url.hostname === "localhost") await route.continue();
      else await route.abort("blockedbyclient");
    });
    await use(context);
  },
});
export { expect };
