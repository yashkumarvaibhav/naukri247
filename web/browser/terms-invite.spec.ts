import { expect, test } from "./ci-test.ts";
import { ADMIN_SCRIPT } from "../src/admin-script.ts";
import { renderInvite } from "../src/admin-suite.ts";

const synthetic = "Demo_Invite-2026";
const invite = "/admin/invite";
const scenarios = [
  { name: "pickup", fragment: synthetic },
  { name: "retry", fragment: synthetic },
  { name: "sign out", fragment: synthetic },
  { name: "short", fragment: "short" },
  { name: "oversized", fragment: "x".repeat(201) },
  { name: "invalid character", fragment: synthetic + "%2F" },
  { name: "missing", fragment: "" },
  { name: "other destination", fragment: synthetic },
];

for (const { name, fragment } of scenarios) {
  test("pending Terms and staff invitation — " + name, async ({ page }) => {
    const next = name === "other destination" ? "/profile" : invite;
    let leaked = false;
    let signedOut = false;
    let saves = 0;
    let visits = 0;
    function inspect(text: string) {
      if (fragment && text.includes(fragment)) leaked = true;
    }
    page.on("console", message => inspect(message.text()));
    page.on("request", request => {
      inspect(request.url());
      inspect(request.postData() ?? "");
      inspect(JSON.stringify(request.headers()));
    });
    async function checkPrivate() {
      inspect(JSON.stringify(await page.context().cookies()));
      inspect(await page.evaluate(() => JSON.stringify([history.state, localStorage, sessionStorage])));
      expect(leaked).toBe(false);
    }
    await page.route("**/api/auth/bootstrap", route => route.fulfill({ json: {
      authenticated: !signedOut, acceptanceRequired: !signedOut, profilePrompt: false,
    } }));
    await page.route("**/api/auth/accept", route => {
      expect(route.request().postDataJSON()).toEqual({ accepted: true });
      saves++;
      if (name === "retry" && saves === 1) return route.fulfill({ status: 503, json: {} });
      return route.fulfill({ json: { ok: true } });
    });
    await page.route("**/api/auth/signout", route => {
      signedOut = true;
      return route.fulfill({ json: { ok: true } });
    });
    await page.route("**/profile", route => route.fulfill({ contentType: "text/html", body: "Profile" }));
    // Run the actual AU-4 fragment consumer without accepting an invitation or creating staff.
    await page.route("**/admin/invite", route => {
      visits++;
      const body = renderInvite({ email: "example@example.invalid", twoStepOn: true });
      return route.fulfill({ contentType: "text/html", body: body + "<script>" + ADMIN_SCRIPT + "</script>" });
    });
    const path = "/accept?next=" + encodeURIComponent(next);
    await page.goto(path + (fragment ? "#" + fragment : ""));
    const panel = page.locator("#account-panel");
    await expect(panel.getByRole("heading")).toHaveText("We've added Terms of Use");
    await expect(page).toHaveURL(path);
    await expect(panel).toHaveAttribute("data-next", next);
    await checkPrivate();
    if (name === "sign out") {
      await panel.getByRole("button", { name: "Sign out" }).click();
      await expect(page.locator(".auth-tabs")).toBeVisible();
      expect(new URL(page.url()).pathname).toBe("/signin");
      expect(new URL(page.url()).hash).toBe("");
      expect(signedOut).toBe(true);
      expect(visits).toBe(0);
      expect(saves).toBe(0);
      await checkPrivate();
      return;
    }
    await panel.getByRole("checkbox").check();
    const submit = panel.getByRole("button", { name: "Continue", exact: true });
    await submit.click();
    if (name === "retry") {
      await expect(panel.getByText(/couldn't save your agreement/)).toBeVisible();
      await expect(page).toHaveURL(path);
      expect(visits).toBe(0);
      await checkPrivate();
      await submit.click();
    }
    await expect(page).toHaveURL(next);
    expect(saves).toBe(name === "retry" ? 2 : 1);
    if (next === invite) {
      const paste = page.locator("[data-invite-token-wrap]");
      await expect(paste).toHaveCount(1);
      if (fragment === synthetic) await expect(paste).toBeHidden();
      else await expect(paste).toBeVisible();
      await expect(page.locator("#iv-token")).toHaveValue("");
      expect(visits).toBe(1);
    } else expect(visits).toBe(0);
    await checkPrivate();
  });
}
