import { createHmac } from "node:crypto";
import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { APIRequestContext, Page } from "@playwright/test";
import { expect, test } from "./ci-test.ts";
import { decideAdmin } from "../src/admin-suite.ts";
import { isolateFixtures } from "./fixture-control.ts";

const live = process.env.NAUKRI247_ACCOUNT_CI === "1";
const galleryEnabled = process.env.NAUKRI247_ADMIN_GALLERY === "1";
const SEED_URL = "http://127.0.0.1:8799/admin-gallery-seed";

interface SeedData {
  ownerToken: string;
  ownerSecret: string;
  ownerId: number;
  catalogToken: string;
  catalogSecret: string;
  catalogId: number;
  supportToken: string;
  supportSecret: string;
  supportId: number;
  inviteeToken: string;
  inviteeSecret: string;
  inviteeId: number;
  staffInviteToken: string;
  lookupUserId: number;
  sampleJobId: number;
  hiddenJobId: number;
  sampleBoardId: number;
  quarantinedBoardId: number;
  failedBoardId: number;
  sampleRunId: number;
  sampleApprovalId: string;
  erasureRequestId: string;
  clockEpoch: number;
}

interface GalleryEntry {
  file: string;
  screen: string;
  role: string;
  theme: "dark" | "light";
  width: number;
}

function totp(secret: string, epoch: number): string {
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  const bytes: number[] = [];
  let bits = 0;
  let buffer = 0;
  for (const char of secret.trim()) {
    const idx = alphabet.indexOf(char);
    if (idx < 0) continue;
    buffer = (buffer << 5) | idx;
    bits += 5;
    if (bits >= 8) {
      bits -= 8;
      bytes.push((buffer >> bits) & 255);
    }
  }
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(epoch / 30)));
  const hmac = createHmac("sha1", Buffer.from(bytes)).update(counter).digest();
  const offset = hmac[hmac.length - 1]! & 15;
  return ((hmac.readUInt32BE(offset) & 0x7fffffff) % 1_000_000).toString().padStart(6, "0");
}

function removeOutageCatalog(): void {
  const root = process.env.RUNNER_TEMP;
  if (!root) return;
  rmSync(`${root}/naukri247-outage-catalog/outage-catalog.v1`, { force: true });
  rmSync(`${root}/naukri247-outage-catalog/publication-fence`, { force: true });
}

async function clockEpoch(request: APIRequestContext): Promise<number> {
  const res = await request.get("http://127.0.0.1:8799/clock");
  expect(res.ok()).toBe(true);
  const body = (await res.json()) as { epoch: number };
  return body.epoch;
}

async function seedGallery(request: APIRequestContext, mode: "populated" | "empty" | "owner-no-totp" | "unrecorded-failures" | "cleanup"): Promise<SeedData> {
  const res = await request.get(`${SEED_URL}?mode=${mode}`);
  expect(res.status(), `seed mode=${mode}`).toBe(200);
  return (await res.json()) as SeedData;
}

async function setAuthSession(page: Page, token: string, theme: "dark" | "light" = "dark"): Promise<void> {
  await page.context().clearCookies();
  await page.context().addCookies([
    {
      name: "__Host-naukri247_session",
      value: token,
      domain: "127.0.0.1",
      path: "/",
      secure: true,
      httpOnly: true,
      sameSite: "Lax",
    },
    {
      name: "naukri247_theme",
      value: theme,
      domain: "127.0.0.1",
      path: "/",
    },
  ]);
}

async function switchTheme(page: Page, theme: "dark" | "light"): Promise<void> {
  const current = await page.locator("html").getAttribute("data-theme");
  if (current === theme) return;
  const focused = await page.evaluateHandle(() => {
    const active = document.activeElement;
    if (!(active instanceof HTMLElement)) return null;
    if (active === document.body || active === document.documentElement) return null;
    if (active.closest('form[action="/theme"]')) return null;
    return active;
  });
  const headerBtn = page.locator('header form[action="/theme"] button[name="theme"]');
  if (await headerBtn.isVisible()) {
    const stored = page.waitForResponse((r) => new URL(r.url()).pathname === "/theme" && r.request().method() === "POST");
    await headerBtn.click();
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
    expect((await stored).status()).toBe(204);
  } else {
    await page.context().addCookies([{ name: "naukri247_theme", value: theme, domain: "127.0.0.1", path: "/" }]);
    await page.evaluate((next) => {
      document.documentElement.setAttribute("data-theme", next);
      const meta = document.querySelector('meta[name="theme-color"]');
      if (meta) meta.setAttribute("content", next === "light" ? "#f4f4f5" : "#101012");
    }, theme);
    await expect(page.locator("html")).toHaveAttribute("data-theme", theme);
  }
  await focused.evaluate((el) => {
    if (el && el.isConnected) el.focus({ preventScroll: true });
  });
  await focused.dispose();
}

async function unlockAccount(page: Page, request: APIRequestContext, secret: string): Promise<void> {
  await page.goto("/admin");
  const codeField = page.locator("#unlock-code");
  await expect(codeField).toBeVisible({ timeout: 10_000 });
  const epoch = await clockEpoch(request);
  await codeField.fill(totp(secret, epoch));
  await page.getByRole("button", { name: "Unlock", exact: true }).click();
  await expect(page.locator('[data-admin-state="open"]:not([data-admin-locked="1"])')).toBeVisible({ timeout: 15_000 });
  await request.get("http://127.0.0.1:8799/advance?seconds=31");
}

async function screenQualityProblems(page: Page): Promise<string[]> {
  await page.evaluate(() => document.fonts.ready);
  return page.evaluate(() => {
    type RGB = [number, number, number];
    const problems: string[] = [];

    if (document.documentElement.scrollWidth > window.innerWidth + 1) {
      problems.push(`sideways page overflow: scrollWidth=${document.documentElement.scrollWidth} > innerWidth=${window.innerWidth}`);
    }

    const shown = (el: Element): boolean => {
      const st = getComputedStyle(el);
      if (st.display === "none" || st.visibility === "hidden" || st.opacity === "0") return false;
      if (el.closest("[hidden]")) return false;
      const box = el.getBoundingClientRect();
      return box.width >= 2 && box.height >= 2;
    };

    // Card containment and chip/button overflow checks.
    for (const card of document.querySelectorAll(".adm-card, .adm-subcard, .adm-list-item, .adm-alert, .adm-toast")) {
      if (!shown(card)) continue;
      if (!card.querySelector(".adm-table-wrap") && card.scrollWidth > card.clientWidth + 1.5) {
        problems.push(`card horizontal overflow (${card.className}): ${card.scrollWidth} > ${card.clientWidth}`);
      }
      const cardRect = card.getBoundingClientRect();
      for (const child of card.querySelectorAll("h1, h2, h3, p, span, a, label, button")) {
        if (!shown(child) || child.closest(".adm-table-wrap, .adm-sr")) continue;
        const rect = child.getBoundingClientRect();
        if (rect.width > 2 && rect.right > cardRect.right + 2) {
          const text = (child.textContent || "").trim().replace(/\s+/g, " ").slice(0, 40);
          problems.push(`text spills right edge of card: "${text}" (${Math.round(rect.right)} > ${Math.round(cardRect.right)})`);
        }
      }
    }
    for (const cell of document.querySelectorAll(".adm-table td, .adm-table th")) {
      if (!shown(cell)) continue;
      const text = (cell.textContent || "").trim().replace(/\s+/g, " ");
      if (text.length >= 12 && cell.clientWidth < 72) {
        problems.push(`narrow table cell (${Math.round(cell.clientWidth)}px): "${text.slice(0, 32)}"`);
      }
    }
    for (const pill of document.querySelectorAll(".adm-chip, .adm-btn")) {
      if (!shown(pill)) continue;
      if (pill.scrollWidth > pill.clientWidth + 2) {
        const text = (pill.textContent || "").trim().replace(/\s+/g, " ").slice(0, 32);
        problems.push(`control clips text "${text}": ${pill.scrollWidth} > ${pill.clientWidth}`);
      }
    }

    // Label check for every visible input/select/textarea.
    for (const el of Array.from(document.querySelectorAll("input:not([type='hidden']), select, textarea"))) {
      if (!shown(el)) continue;
      const id = el.getAttribute("id") || "";
      const wrapped = el.closest("label");
      const forLabel = id ? document.querySelector(`label[for="${CSS.escape(id)}"]`) : null;
      const labelText = ((wrapped?.textContent || "") + " " + (forLabel?.textContent || "")).trim();
      const aria = (el.getAttribute("aria-label") || "").trim();
      const labelledById = (el.getAttribute("aria-labelledby") || "").trim();
      const labelledByText = labelledById
        ? labelledById.split(/\s+/).map((lid) => (document.getElementById(lid)?.textContent || "").trim()).filter(Boolean).join(" ")
        : "";
      if (!labelText && !aria && !labelledByText) {
        problems.push(`unlabelled input name=${el.getAttribute("name") || id || el.tagName}`);
      }
    }

    // Palette tokens and computed WCAG contrast checks.
    const parse = (color: string): [number, number, number, number] | null => {
      const m = color.match(/rgba?\(\s*([\d.]+)[,\s]+([\d.]+)[,\s]+([\d.]+)(?:[,\s/]+([\d.]+))?\s*\)/);
      if (!m) return null;
      return [Number(m[1]), Number(m[2]), Number(m[3]), m[4] === undefined ? 1 : Number(m[4])];
    };
    const channel = (v: number): number => {
      const u = v / 255;
      return u <= 0.04045 ? u / 12.92 : ((u + 0.055) / 1.055) ** 2.4;
    };
    const lum = (rgb: RGB): number => 0.2126 * channel(rgb[0]) + 0.7152 * channel(rgb[1]) + 0.0722 * channel(rgb[2]);
    const ratio = (a: RGB, b: RGB): number => {
      const l1 = lum(a), l2 = lum(b);
      return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
    };
    const mix = (over: [number, number, number, number], under: RGB): RGB => {
      const a = over[3];
      if (a >= 1) return [over[0], over[1], over[2]];
      if (a <= 0) return under;
      return [over[0] * a + under[0] * (1 - a), over[1] * a + under[1] * (1 - a), over[2] * a + under[2] * (1 - a)];
    };
    const backdrop = (el: Element): RGB => {
      const chain: Element[] = [];
      let cur: Element | null = el;
      while (cur) { chain.push(cur); cur = cur.parentElement; }
      let rgb: RGB = [255, 255, 255];
      for (let i = chain.length - 1; i >= 0; i -= 1) {
        const bg = parse(getComputedStyle(chain[i]!).backgroundColor);
        if (bg) rgb = mix(bg, rgb);
      }
      return rgb;
    };

    const theme = document.documentElement.dataset.theme === "light" ? "light" : "dark";
    const expected = theme === "light"
      ? { bg: "#f4f4f5", surface: "#ffffff", raised: "#e4e4e7", accent: "#9a3412", control: "#ff7438" }
      : { bg: "#101012", surface: "#18181b", raised: "#202024", accent: "#ff7438", control: "#ff7438" };
    const rootStyle = getComputedStyle(document.documentElement);
    for (const [k, v] of [["--bg", expected.bg], ["--surface", expected.surface], ["--surface-2", expected.raised], ["--accent", expected.accent], ["--control", expected.control]] as const) {
      const actual = rootStyle.getPropertyValue(k).trim().toLowerCase();
      if (actual !== v) problems.push(`${k}=${actual} != ${v}`);
    }
    const metaTheme = document.querySelector('meta[name="theme-color"]')?.getAttribute("content")?.toLowerCase();
    if (metaTheme !== expected.bg) problems.push(`theme-color=${metaTheme} != ${expected.bg}`);

    const textSelectors = ".adm-h1, .adm-h2, .adm-h3, .adm-lbl, .adm-lead, .adm-eb, .adm-hint, .adm-fl, .adm-fl-sm, .adm-nav-link, .adm-nav-group-label, .adm-chip, .adm-btn:not(:disabled), .adm-alert, .adm-banner-preview, .adm-fld:not(:disabled), td, th";
    for (const el of document.querySelectorAll(textSelectors)) {
      if (!shown(el)) continue;
      if (el.closest(".adm-sr") || (el.classList.contains("adm-nav-link") && el.closest("[hidden]"))) continue;
      const sample = (el.textContent || "").trim().replace(/\s+/g, " ").slice(0, 36);
      const isFormControl = el.tagName === "INPUT" || el.tagName === "TEXTAREA" || el.tagName === "SELECT";
      if (!sample && !isFormControl) continue;
      const st = getComputedStyle(el);
      const fg = parse(st.color);
      if (!fg) continue;
      const bg = backdrop(el);
      const blended = mix(fg, bg);
      const size = parseFloat(st.fontSize) || 14;
      const weight = parseFloat(st.fontWeight) || 400;
      const minRatio = size >= 24 || (size >= 18.66 && weight >= 700) ? 3.0 : 4.5;
      const score = ratio(blended, bg);
      if (score < minRatio) {
        problems.push(`contrast ${score.toFixed(2)} < ${minRatio} on "${sample || el.tagName}"`);
      }
    }

    const active = document.activeElement;
    if (active && (active.tagName === "INPUT" || active.tagName === "TEXTAREA" || active.tagName === "SELECT") && shown(active)) {
      const st = getComputedStyle(active);
      const outlineWidth = parseFloat(st.outlineWidth) || 0;
      const outlineColor = parse(st.outlineColor);
      if (st.outlineStyle === "none" || outlineWidth < 2 || !outlineColor) {
        problems.push(`missing focus outline on active ${active.tagName.toLowerCase()}#${active.id || active.getAttribute("name") || ""}`);
      } else {
        const bg = active.parentElement ? backdrop(active.parentElement) : ([255, 255, 255] as RGB);
        const fg = mix(outlineColor, bg);
        const focusRatio = ratio(fg, bg);
        if (focusRatio < 3.0) {
          problems.push(`focus outline contrast ${focusRatio.toFixed(2)} < 3.0 on ${active.tagName.toLowerCase()}`);
        }
      }
    }

    return problems;
  });
}

function buildContactSheet(entries: readonly GalleryEntry[]): string {
  const byScreen = new Map<string, GalleryEntry[]>();
  for (const item of entries) {
    const list = byScreen.get(item.screen) ?? [];
    list.push(item);
    byScreen.set(item.screen, list);
  }
  const sections = [...byScreen.entries()].map(([screen, items]) => {
    const cards = items.map((item) => `<figure style="margin:0;border:1px solid #303035;border-radius:12px;padding:10px;background:#18181b">
      <a href="./${item.file}" style="display:block;color:#ff7438;font:500 12px/1.4 monospace;text-decoration:none;margin-bottom:8px">${item.file}</a>
      <a href="./${item.file}"><img src="./${item.file}" alt="${item.file}" loading="lazy" style="width:100%;height:auto;border-radius:8px;border:1px solid #303035;display:block"></a>
    </figure>`).join("");
    return `<section style="margin:32px 0">
      <h2 style="font:600 18px sans-serif;margin:0 0 12px">${screen} <span style="color:#8a8a96;font-size:13px">(${items.length})</span></h2>
      <div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(300px,1fr));gap:14px">${cards}</div>
    </section>`;
  }).join("");
  return `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>naukri247 Admin Gallery</title></head>
<body style="margin:0;padding:28px 36px;background:#101012;color:#f4f4f5;font-family:sans-serif">
  <h1 style="margin:0 0 8px">naukri247 Admin UI Rebuild Gallery</h1>
  <p style="color:#b4b4bc;margin:0 0 24px">${entries.length} captures across 1440x900, 390x844, and 360x844, dark and light themes.</p>
  ${sections}
</body>
</html>`;
}

test("AU-5 admin gallery captures every screen and state across roles, themes and viewports", async ({ page, request }, info) => {
  test.setTimeout(1_800_000);
  test.skip(!live || !galleryEnabled || info.project.name !== "desktop-1280", "Runs in connected production Worker gallery step");

  const galleryDir = join(process.cwd(), "test-results/admin-gallery/gallery");
  rmSync(galleryDir, { recursive: true, force: true });
  mkdirSync(galleryDir, { recursive: true });
  const entries: GalleryEntry[] = [];
  const qualityProblems: string[] = [];

  async function recordQuality(label: string): Promise<void> {
    const found = await screenQualityProblems(page);
    for (const problem of found) qualityProblems.push(`${label}: ${problem}`);
  }

  async function assertLockedHeaderFits(label: string, expectStaffJobs: boolean): Promise<void> {
    for (const width of [360, 390] as const) {
      await page.setViewportSize({ width, height: 844 });
      const problems = await page.evaluate((staffExpected) => {
        const out: string[] = [];
        if (document.documentElement.scrollWidth > window.innerWidth + 1) {
          out.push(`sideways overflow at ${window.innerWidth}px: ${document.documentElement.scrollWidth}`);
        }
        const header = document.querySelector(".adm-header");
        const strip = document.querySelector(".adm-mobile-strip");
        if (!header || !strip) return ["missing header or mobile strip"];
        const hRect = header.getBoundingClientRect();
        const sRect = strip.getBoundingClientRect();
        if (hRect.height > 72) out.push(`header wrapped too tall (${Math.round(hRect.height)}px)`);
        if (sRect.height > 60) out.push(`mobile strip wrapped too tall (${Math.round(sRect.height)}px)`);
        for (const sel of [".adm-wordmark", ".adm-pill", '.adm-theme-form button[name="theme"]', ".adm-mobile-strip .adm-strip-link"]) {
          for (const el of document.querySelectorAll(sel)) {
            const rect = el.getBoundingClientRect();
            if (rect.width < 2 || rect.height < 2) {
              out.push(`hidden control ${sel}`);
              continue;
            }
            if ((sel.includes("button") || sel.includes("strip-link")) && rect.height < 44) {
              out.push(`${sel} height ${Math.round(rect.height)} < 44`);
            }
            if (rect.height > 54) {
              out.push(`${sel} wrapped across lines (height=${Math.round(rect.height)})`);
            }
          }
        }
        if (staffExpected) {
          const staffBox = document.querySelector(".adm-unlock-staff");
          const jobsLink = document.querySelector('.adm-unlock-staff a[href="/jobs"]');
          if (!staffBox || staffBox.getBoundingClientRect().height < 2) out.push("missing staff role info on unlock");
          if (!jobsLink || jobsLink.getBoundingClientRect().height < 44) out.push("missing 44px Jobs site link on staff unlock");
        }
        return out;
      }, expectStaffJobs);
      for (const p of problems) qualityProblems.push(`${label} (${width}px): ${p}`);
    }
    await page.setViewportSize({ width: 1440, height: 900 });
  }

  async function captureAll(
    screen: string,
    role: string,
    preparePerVariant?: (width: number) => Promise<void>,
    widths: readonly number[] = [1440, 390],
  ): Promise<void> {
    const combos = (["dark", "light"] as const).flatMap((theme) =>
      widths.map((width) => ({ theme, width, height: width >= 1024 ? 900 : 844 })),
    );
    for (const combo of combos) {
      await page.setViewportSize({ width: combo.width, height: combo.height });
      await switchTheme(page, combo.theme);
      if (preparePerVariant) await preparePerVariant(combo.width);
      const file = `${screen}-${role}-${combo.theme}-${combo.width}.png`;
      await recordQuality(file);
      await page.screenshot({ path: join(galleryDir, file), fullPage: true, animations: "disabled" });
      entries.push({ file, screen, role, theme: combo.theme, width: combo.width });
    }
    await page.setViewportSize({ width: 1440, height: 900 });
    await switchTheme(page, "dark");
  }

  let galleryCompleted = false;
  try {
    // 1. Unlock with two-step OFF (owner).
    const noTotpSeed = await seedGallery(request, "owner-no-totp");
    await setAuthSession(page, noTotpSeed.ownerToken);
    await page.goto("/admin");
    await expect(page.getByText("Two-step verification is off")).toBeVisible();
    await assertLockedHeaderFits("unlock-totp-off-owner", false);
    await captureAll("unlock-totp-off", "owner");

    // 2. Staff invite acceptance screen via /admin/invite#<token> with URL fragment removal.
    const seed = await seedGallery(request, "populated");
    await setAuthSession(page, seed.inviteeToken);
    await page.goto(`/admin/invite#${seed.staffInviteToken}`);
    await expect(page.getByRole("heading", { name: "Join the naukri24x7 team" })).toBeVisible();
    expect(page.url()).not.toContain("#");
    await assertLockedHeaderFits("invite-catalog", false);
    await captureAll("invite", "catalog");

    // 3. Owner locked screen + full open suite screens + interactive states.
    await setAuthSession(page, seed.ownerToken);
    await page.goto("/admin");
    await expect(page.getByRole("heading", { name: "Unlock admin mode" })).toBeVisible();
    await expect(page.locator('a[href="/jobs"]')).toHaveCount(0);
    await expect(page.locator("[data-admin-suite]")).not.toContainText("invite");
    await assertLockedHeaderFits("unlock-owner", false);
    await captureAll("unlock", "owner");

    await unlockAccount(page, request, seed.ownerSecret);
    await expect(page.getByRole("heading", { name: "Dashboard", exact: true })).toBeVisible();
    const navGeometryProblems = await page.evaluate(() => {
      const problems: string[] = [];
      const links = document.querySelectorAll(".adm-shell > .adm-nav .adm-nav-link");
      if (links.length !== 23) problems.push(`expected 23 nav links, got ${links.length}`);
      for (const link of links) {
        const rect = link.getBoundingClientRect();
        if (rect.height < 43.5) problems.push(`nav link height ${rect.height} < 44`);
        const icon = link.querySelector("svg.adm-nav-icon");
        const label = link.querySelector(".adm-nav-label");
        if (!icon || !label) { problems.push("missing icon or label in nav link"); continue; }
        const iconRect = icon.getBoundingClientRect();
        const labelRect = label.getBoundingClientRect();
        if (Math.round(iconRect.width) !== 18 || Math.round(iconRect.height) !== 18) {
          problems.push(`icon size ${Math.round(iconRect.width)}x${Math.round(iconRect.height)} != 18x18`);
        }
        if (labelRect.height > 25) {
          problems.push(`nav label wrapped at 256px: "${label.textContent}" (${Math.round(labelRect.height)}px)`);
        }
        const badge = link.querySelector(".adm-nav-count");
        if (badge && badge.getBoundingClientRect().left < labelRect.right - 1) {
          problems.push(`badge not on right of "${label.textContent}"`);
        }
      }
      return problems;
    });
    for (const p of navGeometryProblems) qualityProblems.push(`nav-geometry-1440: ${p}`);
    await captureAll("dashboard", "owner");

    const ownerRoutes: Array<{ screen: string; url: string; checkText?: string | RegExp; prep?: () => Promise<void> }> = [
      { screen: "jobs", url: "/admin/sections/jobs", checkText: "Jobs" },
      { screen: "apply-link", url: `/admin/sections/jobs?job=${seed.sampleJobId}&panel=apply-link`, checkText: "Fix an apply link" },
      { screen: "boards", url: "/admin/sections/boards", checkText: "Boards" },
      { screen: "reports", url: "/admin/sections/reports", checkText: "Reports" },
      { screen: "quarantine", url: "/admin/sections/quarantine", checkText: "Quarantine" },
      { screen: "staged", url: "/admin/sections/staged", checkText: "Staged sources" },
      {
        screen: "bulk",
        url: "/admin/sections/bulk",
        checkText: "Bulk changes",
        prep: async () => {
          const box = page.locator("[data-bulk-input]");
          if (await box.count()) {
            await box.fill(`${seed.sampleJobId}\nhttps://naukri247.tech/jobs/${seed.hiddenJobId}\n${seed.sampleJobId}\ninvalid-row`);
            await expect(page.locator("[data-bulk-valid]")).toHaveText("2");
            await expect(page.locator("[data-bulk-dup]")).toHaveText("1");
            await expect(page.locator("[data-bulk-bad]")).toHaveText("1");
          }
        },
      },
      { screen: "runs", url: "/admin/sections/runs", checkText: "Progress and runs" },
      { screen: "run-detail", url: `/admin/sections/runs?run=${seed.sampleRunId}`, checkText: new RegExp(`^Run ${seed.sampleRunId}\\b`) },
      { screen: "failures", url: "/admin/sections/failures", checkText: "Board failures" },
      { screen: "changes", url: `/admin/sections/changes?run=${seed.sampleRunId}`, checkText: "Published changes" },
      { screen: "requests", url: "/admin/sections/requests", checkText: "Control requests" },
      { screen: "lookup", url: `/admin/sections/lookup?id=${seed.lookupUserId}`, checkText: "Account lookup" },
      { screen: "pilot", url: "/admin/sections/pilot", checkText: "Pilot invites" },
      { screen: "privacy", url: "/admin/sections/privacy", checkText: "Privacy requests" },
      { screen: "approvals", url: `/admin/sections/approvals?status=pending&id=${seed.sampleApprovalId}`, checkText: "Approvals" },
      {
        screen: "profiles-off",
        url: "/admin/sections/profiles",
        checkText: "User profiles",
        prep: async () => {
          await expect(page.getByText("Owner profile view is turned off.")).toBeVisible();
        },
      },
      { screen: "staff", url: "/admin/sections/staff", checkText: "Staff and roles" },
      { screen: "controls", url: "/admin/sections/controls", checkText: "Pause and resume" },
      { screen: "settings", url: "/admin/sections/settings", checkText: "Feature settings" },
      {
        screen: "announcements",
        url: "/admin/sections/announcements",
        checkText: "Announcements",
        prep: async () => {
          const input = page.locator("#an-text");
          if ((await input.count()) && (await input.inputValue()) === "") {
            await input.fill("Scheduled crawl maintenance completes at 22:30 IST tonight.");
          }
        },
      },
      { screen: "audit", url: "/admin/sections/audit", checkText: "Audit trail" },
      { screen: "sessions", url: "/admin/sections/sessions", checkText: "Admin sessions" },
      { screen: "backup-codes", url: "/admin/sections/backup-codes", checkText: "Backup codes" },
    ];

    for (const item of ownerRoutes) {
      await page.goto(item.url);
      if (item.checkText) {
        const name = item.checkText;
        const heading = page.getByRole("heading", typeof name === "string" ? { name, exact: true } : { name });
        try {
          await expect(heading).toBeVisible({ timeout: 8_000 });
        } catch {
          qualityProblems.push(`${item.screen}-owner: heading not visible (${String(name)})`);
        }
      }
      if (item.prep) await item.prep();
      await captureAll(item.screen, "owner");
    }

    // Render the real section fragments with deterministic status replies in the owner shell.
    const finishedAt = "2026-12-09T02:40:00Z";
    const trial = { running: true, paused: false, boardsDone: 5, boardsTotal: 3000,
      lastFinishedAt: finishedAt, updatedAt: finishedAt, activity: finishedAt };
    const states = {
      started: { ...trial, currentBoardsDone: 0 },
      progress: { ...trial, currentBoardsDone: 143 },
      overlap: { ...trial, currentBoardsDone: null },
      "first-run": { ...trial, currentBoardsDone: null, lastFinishedAt: null, updatedAt: null, boardsDone: 0 },
      "running-paused": { ...trial, paused: true, currentBoardsDone: 143 },
      finished: { ...trial, running: false, currentBoardsDone: null },
      paused: { ...trial, running: false, paused: true, currentBoardsDone: null },
      "no-schedule": { ...trial, running: false, currentBoardsDone: null },
      unavailable: null,
    };
    for (const section of ["runs", "dashboard"]) {
      await page.goto(section === "runs" ? "/admin/sections/runs" : "/admin");
      for (const [name, status] of Object.entries(states)) {
        const routes: Record<string, unknown> = {
          "/api/admin/session": { mode: "open", owner: true, roles: ["owner"], permissions: [], twoStepOn: true,
            idleExpiresAt: "2026-12-09T03:15:00Z", expiresAt: "2026-12-09T11:00:00Z", stepUpUntil: null },
          "/api/admin/summary": { crawlScheduleIst: name === "no-schedule" ? [] : ["05:30", "13:30", "21:30"] },
          "/api/admin/overview": {
            generatedAt: finishedAt, timezone: "Asia/Kolkata",
            windows: { days7: { start: "2026-12-03", end: "2026-12-09" }, days30: { start: "2026-11-10", end: "2026-12-09" } },
            accounts: { verified: 21, newVerified: { days7: 2, days30: 6 }, signInActivity: { days7: 3, days30: 9 }, signupsByDay: [] },
            catalog: { jobs: 12400, companies: 2200, freshness: finishedAt, boards: 3000, platforms: [] },
            usageActivity: null,
          },
          "/api/admin/audit": { items: [] },
          "/api/admin/crawl/status": status,
          "/api/admin/crawl/runs": { items: name === "first-run" ? [] : [{
            id: 42, startedAt: "2026-12-09T02:38:00Z", finishedAt, status: "ok", boardsOk: 5,
            boardsFailed: 0, published: { new: 3, updated: 1, closed: 0 },
          }], next: null },
        };
        const fragment = await decideAdmin({ section, fragment: true, query: new URLSearchParams(),
          now: Date.parse("2026-12-09T03:00:00Z"),
          read: async path => routes[path] ? Response.json(routes[path]) : null });
        if (fragment.kind !== "fragment" || fragment.status !== 200) throw Error(`${section} ${name}`);
        await captureAll(`crawl-${section}-${name}`, "owner", async (width) => {
          const panel = page.locator("#admin-panel");
          await panel.evaluate((node, html) => { node.innerHTML = html; }, fragment.html);
          if (section === "dashboard") {
            if (status?.running) {
              const count = status.currentBoardsDone;
              await expect(panel.locator(".adm-crawl-state")).toHaveText("Running");
              await expect(panel.getByText(/Running ·/)).toHaveCount(0);
              if (count === null) {
                await expect(panel.locator(".adm-crawl-count")).toHaveCount(0);
              } else {
                await expect(panel.locator(".adm-crawl-count")).toHaveText(`${count} of 3,000 boards`);
              }
            }
            if (status?.running || status === null) {
              const gapPx = await panel.locator(".adm-crawl-card").evaluate((card) => {
                const value = card.querySelector(".adm-crawl-count") ?? card.querySelector(".adm-crawl-state");
                const note = card.querySelector(":scope > p:last-child");
                if (!value || !note) return -1;
                return note.getBoundingClientRect().top - value.getBoundingClientRect().bottom;
              });
              if (gapPx < 5) qualityProblems.push(`crawl-dashboard-${name}-${width}: note gap ${Math.round(gapPx)}px < 5px`);
            }
            if (status === null) {
              const brokenWord = await panel.locator(".adm-crawl-state").evaluate((el) => {
                const text = el.firstChild;
                if (!text || text.nodeType !== Node.TEXT_NODE || !text.textContent) return "missing text";
                const raw = text.textContent;
                const re = /\S+/g;
                let match: RegExpExecArray | null;
                while ((match = re.exec(raw)) !== null) {
                  const range = document.createRange();
                  range.setStart(text, match.index);
                  range.setEnd(text, match.index + match[0].length);
                  const lines = new Set(Array.from(range.getClientRects()).map((r) => Math.round(r.top / 4)));
                  if (lines.size > 1) return `word "${match[0]}" wrapped across ${lines.size} lines`;
                }
                return null;
              });
              if (brokenWord) qualityProblems.push(`crawl-dashboard-unavailable-${width}: ${brokenWord}`);
            }
          } else {
            if (status?.running) {
              const count = status.currentBoardsDone;
              await expect(panel.getByText(count === null ? "Running" : `Running · ${count} of 3,000 boards`, { exact: true })).toBeVisible();
            }
            if (status === null) {
              const gapPx = await panel.evaluate(() => {
                const card = document.querySelector("[data-admin-degraded='1']");
                const heading = Array.from(document.querySelectorAll("h2")).find((el) => el.textContent?.trim() === "Recent runs");
                if (!card || !heading) return -1;
                return heading.getBoundingClientRect().top - card.getBoundingClientRect().bottom;
              });
              if (gapPx < 24) qualityProblems.push(`crawl-runs-unavailable-${width}: Recent runs gap ${Math.round(gapPx)}px < 24px`);
            }
            if (name !== "first-run") {
              for (const label of ["Took", "Failed", "New", "Updated", "Closed"]) {
                const cellLabel = panel.locator(".adm-cell-label", { hasText: new RegExp(`^${label}$`) });
                if (width <= 720) await expect(cellLabel).toBeVisible();
                else await expect(cellLabel).toBeHidden();
              }
            }
          }
        }, [1440, 390, 360]);
      }
    }

    // Mobile drawer menu open on 390px in both dark and light themes, plus 360px overflow check.
    await page.goto("/admin");
    await page.setViewportSize({ width: 360, height: 844 });
    await page.getByRole("button", { name: "Open admin menu" }).click();
    await expect(page.locator("#adm-drawer")).toBeVisible();
    const drawerOverflow360 = await page.evaluate(() => {
      const panel = document.querySelector(".adm-drawer-panel");
      return {
        doc: document.documentElement.scrollWidth > window.innerWidth + 1,
        panel: panel ? panel.scrollWidth > panel.clientWidth + 1 : true,
      };
    });
    if (drawerOverflow360.doc || drawerOverflow360.panel) {
      qualityProblems.push(`mobile-drawer-360: sideways overflow doc=${drawerOverflow360.doc} panel=${drawerOverflow360.panel}`);
    }
    await page.getByRole("button", { name: "Close admin menu" }).click();
    await expect(page.locator("#adm-drawer")).toBeHidden();
    for (const theme of ["dark", "light"] as const) {
      await page.setViewportSize({ width: 1440, height: 900 });
      await switchTheme(page, theme);
      await page.setViewportSize({ width: 390, height: 844 });
      await page.getByRole("button", { name: "Open admin menu" }).click();
      await expect(page.locator("#adm-drawer")).toBeVisible();
      const file = `mobile-drawer-owner-${theme}-390.png`;
      await recordQuality(file);
      await page.screenshot({ path: join(galleryDir, file), fullPage: false, animations: "disabled" });
      entries.push({ file, screen: "mobile-drawer", role: "owner", theme, width: 390 });
      await page.getByRole("button", { name: "Close admin menu" }).click();
      await expect(page.locator("#adm-drawer")).toBeHidden();
    }
    await page.setViewportSize({ width: 1440, height: 900 });
    await switchTheme(page, "dark");

    // Newly generated backup codes screen (owner).
    await page.goto("/admin/sections/backup-codes");
    await page.getByRole("button", { name: "Make 10 new codes" }).click();
    await page.locator("#admin-confirm-yes").click();
    const stepDialog = page.locator("#admin-step-up");
    if (await stepDialog.isVisible()) {
      await stepDialog.locator("#admin-step-up-code").fill(totp(seed.ownerSecret, await clockEpoch(request)));
      await stepDialog.getByRole("button", { name: "Continue" }).click();
    }
    await expect(page.locator("#admin-codes-list .adm-code-pill")).toHaveCount(10, { timeout: 10_000 });
    await captureAll("backup-codes-created", "owner");
    await request.get("http://127.0.0.1:8799/advance?seconds=31");

    // AS-10 Owner profile view: enable in Feature settings, then capture list, reason prompt, and detail.
    await page.goto("/admin/sections/settings");
    await expect(page.getByRole("heading", { name: "Feature settings", exact: true })).toBeVisible();
    await page.locator('[data-setting-pick="owner-profiles"]').click();
    await page.locator("#setting-toggle-form textarea[name='reason']").fill("Enable owner profile view for AS-10 gallery check.");
    await page.locator("#setting-toggle-form button[type='submit']").click();
    await page.locator("#admin-confirm-yes").click();
    if (await stepDialog.isVisible()) {
      await stepDialog.locator("#admin-step-up-code").fill(totp(seed.ownerSecret, await clockEpoch(request)));
      await stepDialog.getByRole("button", { name: "Continue" }).click();
    }
    await expect(page.locator("#admin-toast")).toBeVisible({ timeout: 10_000 });
    await request.get("http://127.0.0.1:8799/advance?seconds=31");

    await page.goto("/admin/sections/profiles");
    await expect(page.getByRole("heading", { name: "User profiles", exact: true })).toBeVisible();
    const aaravRowLink = page.locator(`a.adm-rowbtn[data-admin-section="profiles"][data-admin-query*="id=${seed.lookupUserId}"]`).first();
    await expect(aaravRowLink).toBeVisible({ timeout: 10_000 });
    await expect(page.locator("main")).toContainText("aa***@e***.test");
    await expect(page.locator("main")).not.toContainText("aarav.mehta@example.test");
    await captureAll("profiles", "owner");

    await aaravRowLink.click();
    await expect(page.getByRole("heading", { name: "Why are you viewing Aarav?" })).toBeVisible({ timeout: 10_000 });
    await captureAll("profiles-reason", "owner");

    await page.locator("#pf-reason-kind").selectOption("other");
    await page.locator("#pf-other-text").fill("Checking support request for profile skills.");
    await page.locator('[data-profile-reason-form] button[type="submit"]').click();
    await expect(page.locator("main")).toContainText("aarav.mehta@example.test", { timeout: 10_000 });
    await expect(page.locator("main")).toContainText("+91-9811100222");
    await expect(page.locator("main")).toContainText("Acme Payments");
    await captureAll("profiles-detail", "owner");

    // Phone (<1024px) pick scrolls reason box into view and focuses the reason select, then scrolls opened detail into view.
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto("/admin/sections/profiles");
    await expect(aaravRowLink).toBeVisible({ timeout: 10_000 });
    await aaravRowLink.click();
    await expect(page.locator("#pf-reason-kind")).toBeFocused({ timeout: 10_000 });
    const reasonInView = await page.locator("[data-profile-reason-form]").evaluate((el) => {
      const r = el.getBoundingClientRect();
      return r.top >= 0 && r.top < window.innerHeight;
    });
    if (!reasonInView) qualityProblems.push("profiles-reason-390: reason box not scrolled into view after picking profile");
    await page.locator("#pf-reason-kind").selectOption("other");
    await page.locator("#pf-other-text").fill("Checking support request for profile skills.");
    await page.locator('[data-profile-reason-form] button[type="submit"]').click();
    await expect(page.locator("[data-profile-detail]")).toBeVisible({ timeout: 10_000 });
    const detailInView = await page.locator("[data-profile-detail]").evaluate((el) => {
      const r = el.getBoundingClientRect();
      return r.top >= 0 && r.top < window.innerHeight;
    });
    if (!detailInView) qualityProblems.push("profiles-detail-390: opened profile detail not scrolled into view");
    await page.setViewportSize({ width: 1440, height: 900 });

    // State: Saved + Undo toast (hide a published job).
    await page.goto("/admin/sections/jobs?id=9001");
    await page.locator("#job-mod-form textarea[name='reason']").fill("Gallery test hiding job temporarily to show Undo toast.");
    await page.locator("#job-mod-form button[type='submit']").click();
    await page.locator("#admin-confirm-yes").click();
    await expect(page.locator("#admin-toast")).toBeVisible({ timeout: 10_000 });
    await captureAll("states-saved-undo", "owner");
    const undoBtn = page.locator("#admin-toast [data-toast-undo]");
    if (await undoBtn.isVisible()) await undoBtn.click();

    // State: Refused inline error keeping entered input.
    await page.goto(`/admin/sections/jobs?job=${seed.sampleJobId}&panel=apply-link`);
    await page.locator("#apply-override-form input[name='url']").fill("https://wrong-host.invalid/jobs/fixed");
    await page.locator("#apply-override-form input[name='evidenceUrl']").fill("https://cisco.example/careers");
    await page.locator("#apply-override-form textarea[name='reason']").fill("Gallery test triggering apply link host check refusal.");
    await page.locator("#apply-override-form button[type='submit']").click();
    await page.locator("#admin-confirm-yes").click();
    await expect(page.locator("#apply-override-form [data-form-alert]")).toBeVisible({ timeout: 10_000 });
    await captureAll("states-refused", "owner");

    // State: Slow loading skeleton (>300ms fragment delay) and Degraded (503 fragment).
    await page.goto("/admin");
    await page.route("**/admin/sections/reports*", async (route) => {
      const fragment = route.request().headers()["x-naukri247-admin-fragment"] === "1";
      if (fragment) await new Promise((r) => setTimeout(r, 900));
      try {
        await route.continue();
      } catch {
        // Unroute or an aborted document navigation can settle the route first.
      }
    });
    await page.getByRole("navigation", { name: "Admin sections" }).getByRole("link", { name: /Reports/ }).click();
    await expect(page.locator(".adm-skeleton-row").first()).toBeVisible({ timeout: 2_000 });
    const skFile = "states-loading-owner-dark-1440.png";
    await recordQuality(skFile);
    await page.screenshot({ path: join(galleryDir, skFile), fullPage: true, animations: "disabled" });
    entries.push({ file: skFile, screen: "states-loading", role: "owner", theme: "dark", width: 1440 });
    await expect(page.getByRole("heading", { name: "Reports", exact: true })).toBeVisible({ timeout: 10_000 });
    await page.unroute("**/admin/sections/reports*");

    await page.route("**/admin/sections/approvals*", async (route) => {
      if (route.request().headers()["x-naukri247-admin-fragment"] !== "1") {
        try { await route.continue(); } catch { /* aborted document navigation */ }
        return;
      }
      try {
        await route.fulfill({
          status: 503,
          contentType: "text/html; charset=utf-8",
          body: '<section class="adm-card"><div class="adm-alert warn" role="status"><span class="adm-chip warn">Delayed</span><span>We can\'t reach the database right now. Changes are paused until it is back; nothing you typed is lost.</span></div><p class="adm-actions"><a class="adm-btn" href="/admin/sections/approvals">Try again</a></p></section>',
        });
      } catch { /* route already settled */ }
    });
    await page.getByRole("navigation", { name: "Admin sections" }).getByRole("link", { name: /Approvals/ }).click();
    await expect(page.locator(".adm-alert.warn")).toBeVisible();
    await captureAll("states-degraded", "owner");
    await page.unroute("**/admin/sections/approvals*");

    // State: Idle lock after 15 minutes. A reload asks the API, which has already
    // dropped the session and shows the unlock screen. The in-place overlay dims
    // the open page behind it and updates the header status to locked.
    await page.goto("/admin/sections/jobs");
    await expect(page.getByRole("heading", { name: "Jobs", exact: true })).toBeVisible();
    await request.get("http://127.0.0.1:8799/advance?seconds=960");
    await page.evaluate(() => {
      const root = document.querySelector("[data-admin-suite]");
      if (root) root.setAttribute("data-idle", new Date(Date.now() - 1000).toISOString());
      window.dispatchEvent(new Event("focus"));
    });
    await expect(page.locator("#admin-lock-overlay").getByRole("heading", { name: "Admin mode locked" })).toBeVisible();
    await captureAll("states-idle-lock", "owner");

    // 4. Catalog-only staff role screens + StaffView banner + no-permission state.
    const freshCatalogSeed = await seedGallery(request, "populated");
    await setAuthSession(page, freshCatalogSeed.catalogToken);
    await page.goto("/admin");
    await expect(page.getByRole("heading", { name: "Unlock admin mode" })).toBeVisible();
    await assertLockedHeaderFits("unlock-catalog", true);
    await captureAll("unlock", "catalog");
    await unlockAccount(page, request, freshCatalogSeed.catalogSecret);
    await expect(page.getByRole("heading", { name: "Jobs", exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "What can I do?" })).toBeVisible();
    await captureAll("jobs", "catalog");
    await page.getByRole("button", { name: "What can I do?" }).click();
    await expect(page.locator("#adm-staff-perms")).toBeVisible();
    await captureAll("staff-view", "catalog");

    for (const [screen, url] of [
      ["apply-link", `/admin/sections/jobs?job=${freshCatalogSeed.sampleJobId}&panel=apply-link`],
      ["boards", "/admin/sections/boards"],
      ["reports", "/admin/sections/reports"],
      ["quarantine", "/admin/sections/quarantine"],
      ["staged", "/admin/sections/staged"],
      ["bulk", "/admin/sections/bulk"],
      ["states-no-permission", "/admin/sections/approvals"],
    ] as const) {
      await page.goto(url);
      await captureAll(screen, "catalog");
    }

    // 5. Support + Privacy staff role screens + no-permission state.
    const freshSupportSeed = await seedGallery(request, "populated");
    await setAuthSession(page, freshSupportSeed.supportToken);
    await page.goto("/admin");
    await expect(page.getByRole("heading", { name: "Unlock admin mode" })).toBeVisible();
    await assertLockedHeaderFits("unlock-support-privacy", true);
    await captureAll("unlock", "support-privacy");
    await unlockAccount(page, request, freshSupportSeed.supportSecret);
    await expect(page.getByRole("heading", { name: "Account lookup", exact: true })).toBeVisible();
    await page.goto(`/admin/sections/lookup?id=${freshSupportSeed.lookupUserId}`);
    await captureAll("lookup", "support-privacy");
    for (const [screen, url] of [
      ["pilot", "/admin/sections/pilot"],
      ["privacy", "/admin/sections/privacy"],
      ["announcements", "/admin/sections/announcements"],
      ["states-no-permission", "/admin/sections/jobs"],
      ["profiles-no-permission", "/admin/sections/profiles"],
    ] as const) {
      await page.goto(url);
      if (screen === "profiles-no-permission") {
        await expect(page.getByRole("heading", { name: "This needs Owner access" })).toBeVisible();
        await expect(page.locator("main")).not.toContainText("aarav.mehta");
      }
      await captureAll(screen, "support-privacy");
    }

    // 6. Empty queue states + Lockout after 5 wrong unlock codes.
    const emptySeed = await seedGallery(request, "empty");
    await setAuthSession(page, emptySeed.ownerToken);
    await unlockAccount(page, request, emptySeed.ownerSecret);
    await page.goto("/admin/sections/reports");
    await expect(page.getByText("Nothing to review")).toBeVisible();
    await captureAll("states-empty", "owner");
    for (const [screen, url] of [
      ["approvals-empty", "/admin/sections/approvals"],
      ["quarantine-empty", "/admin/sections/quarantine"],
    ] as const) {
      await page.goto(url);
      await captureAll(screen, "owner");
    }

    const unrecordedSeed = await seedGallery(request, "unrecorded-failures");
    await setAuthSession(page, unrecordedSeed.ownerToken);
    await unlockAccount(page, request, unrecordedSeed.ownerSecret);
    await expect(page.getByRole("heading", { name: "Dashboard", exact: true })).toBeVisible();
    await expect(page.locator("main")).toContainText("1062 boards OK, 1 failed.");
    await expect(page.locator("main")).toContainText("1 of 1063 boards");
    await page.goto("/admin/sections/failures");
    await expect(page.getByRole("heading", { name: "Board failures", exact: true })).toBeVisible();
    await expect(page.locator("main")).toContainText("had 1 failed board; this crawler version didn't record which one");
    await expect(page.locator("main")).not.toContainText("finished cleanly");
    await captureAll("failures-unrecorded", "owner");
    await page.goto(`/admin/sections/runs?run=${unrecordedSeed.sampleRunId}`);
    await expect(page.locator("main")).toContainText("1062");
    await expect(page.locator("main")).toContainText("had 1 failed board; this crawler version didn't record which one");

    const lockSeed = await seedGallery(request, "empty");
    await setAuthSession(page, lockSeed.ownerToken);
    await page.goto("/admin");
    for (let attempt = 0; attempt < 6; attempt += 1) {
      await page.locator("#unlock-code").fill("111111");
      await page.getByRole("button", { name: "Unlock", exact: true }).click();
      if (attempt < 5) await expect(page.locator("[data-admin-unlock-status]")).toContainText("doesn't match");
    }
    await expect(page.locator("[data-unlock-lockout]")).toBeVisible({ timeout: 10_000 });
    await assertLockedHeaderFits("unlock-lockout-owner", false);
    await captureAll("unlock-lockout", "owner");
    galleryCompleted = true;
  } finally {
    writeFileSync(join(galleryDir, "index.html"), buildContactSheet(entries));
    writeFileSync(join(galleryDir, "problems.txt"), qualityProblems.length ? `${qualityProblems.join("\n")}\n` : "");
    try {
      const cleanRes = await request.get(`${SEED_URL}?mode=cleanup`);
      if (galleryCompleted) expect(cleanRes.status(), "seed mode=cleanup").toBe(200);
      await request.get("http://127.0.0.1:8799/owner-catalog-freshness?state=unavailable");
      await isolateFixtures(request);
      removeOutageCatalog();
      await new Promise((resolve) => setTimeout(resolve, 1500));
      removeOutageCatalog();
    } catch (err) {
      if (galleryCompleted) throw err;
    }
  }
  expect(qualityProblems, `admin gallery quality\n${qualityProblems.join("\n")}`).toEqual([]);
});
