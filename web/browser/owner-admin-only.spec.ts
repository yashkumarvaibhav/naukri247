import { isolateFixtures } from "./fixture-control.ts";
import { isolatedSession } from "./auth-fixture.ts";
import { expect, test } from "./ci-test.ts";

const live = process.env.NAUKRI247_ACCOUNT_CI === "1";
// The Worker only routes. These checks follow the API adminOnly flag. Signed-out pages stay public.

async function ownerCookie(page: import("@playwright/test").Page, request: import("@playwright/test").APIRequestContext): Promise<void> {
  await isolateFixtures(request);
  const session = await request.get("http://127.0.0.1:8799/owner-session");
  expect(session.status()).toBe(200);
  const body = await session.json() as { token?: string };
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
}

test("the owner lands on admin and job-seeker pages redirect", async ({ page, request }) => {
  test.setTimeout(60_000);
  test.skip(!live, "Needs the connected API");
  await ownerCookie(page, request);
  try {
    for (const path of ["/", "/accounts/welcome", "/jobs", "/jobs/9001", "/profile", "/tracker"]) {
      const response = await page.request.get(path, { maxRedirects: 0 });
      expect(response.status(), path).toBe(303);
      expect(response.headers()["location"], path).toBe("/admin");
      expect(response.headers()["cache-control"], path).toBe("private, no-store");
      expect(await response.text(), path).toBe("");
    }
    const prefetch = await page.request.get("/jobs/9001", {
      maxRedirects: 0,
      headers: { "x-naukri247-panel": "1", "x-naukri247-prefetch": "1" },
    });
    expect(prefetch.status()).toBe(401);
    expect(prefetch.headers()["cache-control"]).toBe("private, no-store");
    expect(await prefetch.text()).toBe("");

    await page.goto("/signin?next=%2Fjobs");
    await page.waitForURL("**/admin");
    expect(new URL(page.url()).pathname).toBe("/admin");

    await page.goto("/signin?next=%2Fadmin");
    await page.waitForURL("**/admin");
    expect(new URL(page.url()).pathname).toBe("/admin");

    await page.goto("/signin?next=%2Fadmin%2Fsections%2Fapprovals");
    await page.waitForURL("**/admin/sections/approvals");
    expect(new URL(page.url()).pathname).toBe("/admin/sections/approvals");

    await page.goto("/accounts");
    const nav = page.getByRole("navigation", { name: "Primary" });
    await expect(nav.getByRole("link", { name: "Admin", exact: true })).toBeVisible();
    await expect(nav.getByRole("link", { name: "Account settings", exact: true })).toBeVisible();
    await expect(nav.getByRole("button", { name: "Sign out" })).toBeVisible();
    await expect(nav.getByRole("link", { name: "Jobs", exact: true })).toHaveCount(0);
    await expect(nav.getByRole("link", { name: "Profile", exact: true })).toHaveCount(0);
    await expect(nav.getByRole("link", { name: "Tracker", exact: true })).toHaveCount(0);
    await expect(page.getByRole("heading", { name: "Sign-in and security" })).toBeVisible();
    await expect(page.getByRole("heading", { name: "Signed-in devices" })).toBeVisible();
    await expect(page.getByRole("heading", { name: "Email alerts" })).toHaveCount(0);
    await expect(page.getByRole("heading", { name: "Jobs activity" })).toHaveCount(0);
    await expect(page.getByRole("link", { name: "Edit profile" })).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Delete account" })).toHaveCount(0);
    await expect(page.getByText("Ownership is moved on the server.")).toBeVisible();
  } finally {
    await isolateFixtures(request);
  }
});

test("an ordinary account still opens jobs and the public preview stays public", async ({ page, request }, info) => {
  test.skip(!live, "Needs the connected API");
  const signedOut = await request.get("/jobs/9001", { maxRedirects: 0 });
  expect(signedOut.status()).not.toBe(303);
  expect(signedOut.headers()["location"] ?? "").not.toBe("/admin");
  await isolatedSession(page, request, "owner-ordinary-" + info.project.name);
  const jobs = await page.request.get("/jobs", { maxRedirects: 0 });
  expect(jobs.status()).toBe(200);
  const nav = page.locator("nav");
  await page.goto("/jobs");
  await expect(nav.getByRole("link", { name: "Jobs", exact: true })).toBeVisible();
  await expect(nav.getByRole("link", { name: "Profile", exact: true })).toBeVisible();
});
