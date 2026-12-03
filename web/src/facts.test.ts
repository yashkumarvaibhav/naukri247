import assert from "node:assert/strict";
import test from "node:test";
import { SUGGESTED_EXPERIENCE_LABEL, experienceLabel, groupInr, moneyInterval, yearInterval } from "./labels.ts";
import { parseJobFacts, parseLiveCard, parseLiveJob } from "./live.ts";
import { renderJobPanel, renderSharedJob } from "./render.ts";
import type { LiveJob, PreviewJob } from "./types.ts";

const base = {
  slug: "42",
  title: "Senior Engineer ₹50 LPA",
  company: "Acme",
  domains: ["software_it"],
  locations: ["Bengaluru"],
  experienceMin: null,
  experienceMax: null,
  jobType: "full-time",
  postedAt: "2026-11-03T02:38:08.440Z",
  applyUrl: "https://example.com/jobs/42",
  description: "Build tools.",
  descriptionTruncated: false,
};

function panel(job: LiveJob | PreviewJob): string {
  return renderJobPanel(job, "/jobs", "https://preview.local");
}

test("money intervals keep the unit on every bound", () => {
  assert.equal(groupInr(2400000), "24,00,000");
  assert.equal(groupInr(25000), "25,000");
  assert.equal(groupInr(80000), "80,000");
  assert.equal(moneyInterval(2400000, 3600000, "a year"), "₹24,00,000–₹36,00,000 a year");
  assert.equal(moneyInterval(1800000, null, "a year"), "From ₹18,00,000 a year");
  assert.equal(moneyInterval(null, 900000, "a year"), "Up to ₹9,00,000 a year");
  assert.equal(moneyInterval(25000, 25000, "a month"), "₹25,000 a month");
  assert.equal(moneyInterval(8, 3, "a year"), null);
  assert.equal(yearInterval(5, 7), "5–7 years");
  assert.equal(yearInterval(7, null), "7+ years");
  assert.equal(yearInterval(null, 2), "Up to 2 years");
  assert.equal(SUGGESTED_EXPERIENCE_LABEL, "Naukri24x7 suggested");
});

test("a title does not become pay, and a suggestion needs the exact label and no employer years", () => {
  const titled = parseLiveJob(base);
  assert.equal(titled?.facts.payMin, null);
  assert.equal(titled?.facts.suggestedLabel, null);
  assert.doesNotMatch(panel(titled!), /<dt>Pay<\/dt>/);
  assert.equal(panel(titled!).includes("<dd>₹"), false);
  assert.equal(panel(titled!).includes(SUGGESTED_EXPERIENCE_LABEL), false);

  const bareNumbers = parseJobFacts({ payMin: 5000000, payMax: 5000000, stipendMin: 25000, stipendMax: 25000, foreignPay: "50 LPA" }, null, null);
  assert.equal(bareNumbers.payUnit, null);
  assert.equal(bareNumbers.payMin, null);
  assert.equal(bareNumbers.stipendUnit, null);
  assert.equal(bareNumbers.foreignPay, null);

  const annual = parseLiveJob({ ...base, title: "Backend Engineer", payMin: 2400000, payMax: 3600000, payUnit: "INR/year", payBasis: "ctc" });
  assert.equal(annual?.facts.payBasis, "ctc");
  assert.match(panel(annual!), /<dt>Pay<\/dt><dd>₹24,00,000–₹36,00,000 <span class="fact-pay-terms">a year, CTC<\/span><\/dd>/);
  assert.equal(panel(annual!).includes(SUGGESTED_EXPERIENCE_LABEL), false);

  const monthly = parseLiveJob({ ...base, title: "Support Engineer", payMin: 80000, payMax: 80000, payUnit: "INR/month" });
  assert.match(panel(monthly!), /<dt>Pay<\/dt><dd>₹80,000 a month<\/dd>/);
  assert.equal(panel(monthly!).includes("<dt>Stipend"), false);

  const suggested = parseLiveJob({
    ...base,
    title: "Senior Software Engineer",
    suggestedMin: 5,
    suggestedMax: 7,
    suggestedLabel: SUGGESTED_EXPERIENCE_LABEL,
  });
  const html = panel(suggested!);
  assert.match(html, /class="suggested-experience"/);
  assert.match(html, /<span class="fact-note">Naukri24x7 suggested<\/span>/);
  assert.match(html, /5–7 years/);
  assert.equal(html.includes("Experience not stated"), false);

  const stated = parseLiveJob({ ...base, title: "Designer", experienceMin: 0, experienceMax: 1, suggestedMin: 5, suggestedMax: 7, suggestedLabel: SUGGESTED_EXPERIENCE_LABEL });
  assert.equal(stated?.facts.suggestedLabel, null);
  assert.match(panel(stated!), /0–1 years/);
  assert.equal(panel(stated!).includes(SUGGESTED_EXPERIENCE_LABEL), false);

  const wrong = parseJobFacts({ suggestedMin: 5, suggestedMax: 7, suggestedLabel: "suggested" }, null, null);
  assert.equal(wrong.suggestedLabel, null);
  const card = parseLiveCard({ ...base, payMin: 2400000, payUnit: "INR/year", suggestedLabel: SUGGESTED_EXPERIENCE_LABEL });
  assert.equal(card?.experienceMin, null);
  assert.equal("facts" in (card ?? {}), false);
  assert.equal(experienceLabel(card!), "Experience not stated");
});

test("the signed-out preview and the saved job do not render pay or a suggestion", () => {
  const shared = renderSharedJob(
    { title: "Senior Engineer", company: "Acme" },
    "/signin",
    "/signup",
    { theme: "dark", returnTo: "/" },
    "https://preview.local/jobs/42",
  );
  assert.equal(shared.includes(SUGGESTED_EXPERIENCE_LABEL), false);
  assert.equal(shared.includes("<dt>Pay"), false);
  assert.equal(shared.includes("₹"), false);
  const saved: PreviewJob = {
    id: "soft-paypal",
    title: "Sr Software Engineer",
    company: "PayPal",
    domains: ["software_it"],
    applyUrl: "https://example.com/jobs/paypal",
    postedAt: null,
    locations: ["Bengaluru"],
    experienceMin: 4,
    experienceMax: 7,
  };
  const html = panel(saved);
  assert.match(html, /4–7 years/);
  assert.equal(html.includes("<dt>Pay"), false);
  assert.equal(html.includes(SUGGESTED_EXPERIENCE_LABEL), false);
});

test("private detail prefers original months and keeps open bounds and explicit zero", () => {
  const monthCases = [
    [6, 6, "6 months"],
    [6, 18, "6–18 months"],
    [18, null, "18+ months"],
    [null, 6, "Up to 6 months"],
    [0, 0, "0 months"],
    [1, 1, "1 month"],
  ] as const;
  for (const [experienceMonthsMin, experienceMonthsMax, label] of monthCases) {
    const job = parseLiveJob({
      ...base,
      experienceMin: 0,
      experienceMax: 1,
      experienceMonthsMin,
      experienceMonthsMax,
    });
    assert.equal(experienceLabel(job!), "0–1 years");
    assert.ok(panel(job!).includes(`<dt>Experience</dt><dd>${label}</dd>`));
  }
  const facts = parseJobFacts({
    experienceMonthsMin: 0,
    experienceMonthsMax: 0,
    suggestedMin: 5,
    suggestedMax: 7,
    suggestedLabel: SUGGESTED_EXPERIENCE_LABEL,
  }, null, null);
  assert.equal(facts.suggestedLabel, null);
});
