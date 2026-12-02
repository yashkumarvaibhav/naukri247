import { expect } from "./ci-test.ts";
import type { Page } from "@playwright/test";

const skill = (name: string, group = "languages") => ({ name, custom: false, group, level: "", years: null });
export const PROFILE = {
  basics: {
    name: "Layout Example",
    headline: "Firmware and backend student",
    city: "Delhi NCR",
    contactEmail: "layout@example.test",
    phone: "+91 90000 00000",
    links: [{ label: "GitHub", url: "https://github.com/layout-example" }, { label: "LeetCode", url: "https://leetcode.com/u/layout-example" }],
  },
  summary: "Synthetic profile for the saved view.",
  education: [{ institute: "Synthetic Institute of Technology", degree: "BTech", branch: "Electronics and Communication", start: "2023-08", end: "2027-06", expectedGraduation: true, grade: "8.7/10", coursework: ["Digital design", "Operating systems"] }],
  experience: [{ company: "Example Devices", role: "Firmware intern", type: "internship", start: "2026-05", end: "2026-07", location: "Bengaluru", workMode: "hybrid", skills: [skill("Python")], bullets: ["Built a sensor simulator"] }],
  projects: [{ title: "Sensor Sandbox", oneLiner: "Simulates connected sensors for testing.", role: "Developer", teamSize: 1, start: "2025-01", end: "2025-04", links: [{ label: "Code", url: "https://github.com/layout-example/sandbox" }], skills: [skill("Go")], bullets: ["Designed the device emulator"] }],
  skills: [skill("Python"), skill("Go"), skill("JavaScript"), skill("PostgreSQL", "databases"), skill("Kubernetes", "cloud_devops")],
  achievements: [{ title: "Synthetic hackathon winner", issuer: "Example Club", date: "2025-03-01", description: "Created for CI evidence only" }],
  preferences: { jobTypes: ["internship"], workModes: ["remote", "hybrid"], locations: ["Delhi NCR"], remoteIndia: true },
};

export async function saveProfile(page: Page, profile: object): Promise<void> {
  const boot = await (await page.request.get("/api/auth/me")).json();
  expect((await page.request.put("/api/profile", {
    headers: { Origin: "http://127.0.0.1:4173", "X-CSRF-Token": boot.csrf as string },
    data: { version: 0, profile },
  })).status()).toBe(200);
}
