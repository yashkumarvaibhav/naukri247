import cases from "../../crawler/internal/filter/description_cases.json" with { type: "json" };
import assert from "node:assert/strict";
import test from "node:test";
import { emptyQuery } from "./filter.ts";
import { informationLine } from "./for-you.ts";
import { SUGGESTED_EXPERIENCE_LABEL, experienceLabel, fresherLabel, groupInr, moneyInterval, postedLabel, yearInterval } from "./labels.ts";
import { parseJobFacts, parseLiveCard, parseLiveJob, parseLiveList, parseSharedPreview } from "./live.ts";
import { renderJobPanel, renderJobs, renderSharedJob, type ListView } from "./render.ts";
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

test("fresher labels require both the true flag and a recognized reason", () => {
  const labels = {
    low_experience_minimum: "No minimum experience",
    internship: "Internship",
    early_career_title: "Entry-level role",
    entry_level_eligibility: "Entry-level role",
    freshers_can_apply: "Freshers can apply",
    graduate_eligibility: "Graduate role",
    eligible_batch: "Eligible batch",
    apprenticeship: "Apprenticeship",
    no_experience_required: "No minimum experience",
  };
  for (const [fresherReason, label] of Object.entries(labels)) {
    const job = parseLiveJob({ ...base, fresherFriendly: true, fresherTier: "fresher", fresherReason });
    assert.ok(job);
    assert.equal(fresherLabel(job), label, fresherReason);
    assert.ok(panel(job).includes(`<dt>Experience level</dt><dd>Fresher<span class="fact-note">${label}`), fresherReason);
  }
  for (const override of [
    { fresherFriendly: false, fresherReason: "internship" },
    { fresherFriendly: "true", fresherReason: "internship" },
    { fresherFriendly: true, fresherReason: "constructor" },
    { fresherFriendly: true, fresherReason: null },
  ]) {
    const job = parseLiveJob({ ...base, ...override });
    assert.ok(job);
    assert.equal(fresherLabel(job), null);
    assert.doesNotMatch(panel(job), /class="fresher-fact"/);
  }
  const numeric = parseLiveJob({
    ...base, experienceMin: 0, experienceMax: 2, fresherFriendly: true, fresherTier: "fresher", fresherReason: "low_experience_minimum",
  });
  assert.match(panel(numeric!), /<dt>Experience<\/dt><dd>0–2 years<\/dd>/);
  assert.match(panel(numeric!), /<dd>Fresher<span class="fact-note">No minimum experience/);
  const preview = { title: "Graduate Engineer", company: "Acme" };
  assert.deepEqual(parseSharedPreview(preview), preview);
  assert.equal(parseSharedPreview({ ...preview, fresherFriendly: true, fresherReason: "internship" }), null);
});

function panel(job: LiveJob | PreviewJob): string {
  return renderJobPanel(job, "/jobs", "https://preview.local");
}

function legacyFact(value: string) {
  return { kind: "posted", source: "legacy.posted_at", precision: "unknown", approximate: false, value } as const;
}

test("old live responses keep the job and its raw clock without claiming a posting", t => {
  t.mock.timers.enable({ apis: ["Date"], now: Date.parse("2026-12-29T00:00Z") });
  const postedAt = "2026-12-05T18:30:00.123456Z";
  const job = parseLiveJob({ ...base, postedAt, lastCheckedAt: "2026-12-24T12:00:00Z" });
  assert.ok(job);
  assert.equal(job.postedAt, postedAt);
  assert.equal(job.publication, undefined);
  assert.match(panel(job), /Last checked 5 days ago/);
  assert.match(panel(job), /<dt>Date<\/dt><dd>unavailable<\/dd>/);
  assert.doesNotMatch(panel(job), /publication-age|publication-date|<dt>Posted/);
  assert.equal(postedLabel(job), "Date unavailable");
  const publication = legacyFact("2026-12-06");
  assert.equal(postedLabel({ postedAt, publication }), "Posted 2026-12-06 · 23 days ago");
  for (const rejected of [{ ...publication, source: "updated_at" }, legacyFact("2026-12-05")]) {
    assert.equal(postedLabel({ postedAt, publication: rejected }), "Date unavailable");
    const parsed = parseLiveJob({ ...base, postedAt, publication: rejected });
    assert.ok(parsed);
    assert.equal(postedLabel(parsed), "Date unavailable");
  }
});

test("a recovered Ashby publication instant uses the IST day, and an absent date stays unstated", t => {
  t.mock.timers.enable({ apis: ["Date"], now: Date.parse("2026-12-29T00:00Z") });
  const postedAt = "2026-12-05T19:00:00.393Z";
  const dated = parseLiveJob({ ...base, postedAt, publication: {
    kind: "posted", source: "ashby.publishedAt", precision: "instant", value: "2026-12-06", approximate: false,
  } });
  assert.ok(dated);
  assert.equal(postedLabel(dated), "Posted 2026-12-06 · 23 days ago");
  assert.match(panel(dated), /<dt>Posted<\/dt><dd>.*<span class="publication-date">2026-12-06<\/span>.* · 23 days ago.*<\/dd>/);
  assert.ok(panel(dated).replace(/<[^>]*>/g, "").includes("Posted2026-12-06 · 23 days ago"));
  const undated = parseLiveJob({ ...base, postedAt: null, lastCheckedAt: postedAt });
  assert.ok(undated);
  assert.equal(postedLabel(undated), "Date unavailable");
  assert.doesNotMatch(panel(undated), /<dt>Posted<\/dt>/);
});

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

test("early-career reasons use the stated minimum in months before rounded years", () => {
  for (const [months, reason] of [
    [1, "Asks for up to 1 year"],
    [6, "Asks for up to 1 year"],
    [11, "Asks for up to 1 year"],
    [12, "Asks for at least 1 year"],
    [null, "Asks for at least 1 year"],
  ] as const) {
    const job = parseLiveJob({
      ...base, experienceMin: months !== null && months < 12 ? 0 : 1, experienceMax: 1,
      experienceMonthsMin: months, fresherFriendly: true, fresherTier: "early_career",
      fresherReason: "low_experience_minimum",
    });
    assert.ok(job);
    assert.equal(fresherLabel(job), reason);
    assert.ok(panel(job).includes(reason));
  }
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

test("marked roles without employer years omit years uncertainty and keep skills notes", () => {
  const fresherJob = parseLiveJob({
    ...base, slug: "9901", title: "Software Engineering Intern", jobType: "internship",
    fresherFriendly: true, fresherTier: "fresher", fresherReason: "internship",
    suggestedMin: 5, suggestedMax: 7, suggestedLabel: SUGGESTED_EXPERIENCE_LABEL,
  })!;
  const earlyJob = parseLiveJob({
    ...base, slug: "9902", title: "Junior Backend Engineer",
    fresherFriendly: true, fresherTier: "early_career", fresherReason: "early_career_title",
  })!;
  const unmarked = parseLiveCard({ ...base, slug: "9903", title: "Backend Engineer" })!;
  const list = (jobs: PreviewJob[], matches: ListView["matches"]): string =>
    renderJobs(emptyQuery(), {
      live: true, jobs, page: 1, total: jobs.length, pageCount: 1, problem: "none",
      savedAt: null, firstHref: "/jobs", prevHref: null, nextHref: null, lastHref: null,
      typePaused: false, matches,
    }, { theme: "dark", returnTo: "/jobs", account: true, jobsSession: "fixture" });

  const scored = list([fresherJob, earlyJob], new Map([
    ["9901", { percent: 85, band: "Strong match", experience: "Fresher role.",
      experienceUnverified: false, experienceOutsideRange: false, cardInformation: "complete" }],
    ["9902", { percent: 60, band: "Good match", experience: "Early career role.",
      experienceUnverified: false, experienceOutsideRange: false, cardInformation: "no_skills" }],
  ]));
  const scoredCards = scored.split('<a class="card"');
  const firstScored = scoredCards[1]!.split("</a>")[0]!;
  const secondScored = scoredCards[2]!.split("</a>")[0]!;
  assert.match(firstScored, /class="chip fresher-badge peach">Fresher<\/span>/);
  assert.match(firstScored, /85% · Strong match/);
  assert.equal(firstScored.includes("Not enough information:"), false);
  assert.equal(firstScored.includes("0–1 years"), false);
  assert.equal(firstScored.includes("Experience not stated"), false);
  assert.equal(firstScored.includes('data-years=""'), true);
  assert.match(secondScored, /class="chip fresher-badge">Early career · ≤1 yr<\/span>/);
  assert.match(secondScored, /Not enough information: the post names no skills/);
  assert.equal(secondScored.includes("0–1 years"), false);
  assert.equal(secondScored.includes("Experience not stated"), false);
  assert.equal(secondScored.includes("no years"), false);

  const withoutMatch = list([fresherJob, unmarked], new Map());
  const cards = withoutMatch.split('<a class="card"');
  const firstCard = cards[1]!.split("</a>")[0]!;
  const secondCard = cards[2]!.split("</a>")[0]!;
  assert.equal(firstCard.includes("Experience not stated"), false);
  assert.equal(firstCard.includes("0–1 years"), false);
  assert.equal(secondCard.includes("Experience not stated"), true);

  const detail = panel(fresherJob);
  assert.match(detail, /<dt>Experience level<\/dt><dd>Fresher<span class="fact-note">Internship/);
  assert.equal(detail.includes("<dt>Experience</dt>"), false);
  assert.equal(detail.includes("0–1 years"), false);
  assert.equal(detail.includes("Experience not stated"), false);
  assert.equal(detail.includes(SUGGESTED_EXPERIENCE_LABEL), false);
});

test("older scores without cardInformation never imply missing skills", () => {
  assert.equal(informationLine(undefined, false), "");
  assert.equal(informationLine(undefined, undefined), "");
  assert.equal(informationLine(undefined, true, "Naukri24x7 suggested 5–7 years"),
    "Not enough information: the post gives no years of experience");
  assert.equal(informationLine(undefined, true, "Experience range isn't usable."),
    "Not enough information: the years in the post aren't clear");
});

test("only a personal true flag carries a judge explanation through Browse", () => {
  const match = { percent: 86, band: "Good match", experience: "Employer asks for two years.",
    experienceUnverified: false, experienceOutsideRange: false };
  for (const judgeMoved of [true, false, "true", undefined, null]) {
    const page = parseLiveList({ jobs: [{ ...base, match: { ...match, judgeMoved } }], total: 1 });
    const personal = page?.matches.get(base.slug);
    assert.equal(personal?.percent, 86);
    assert.equal(personal?.judgeMoved, judgeMoved === true ? true : undefined);
    assert.ok(page && !("judgeMoved" in page.jobs[0]!));
  }
});

test("a relative period survives the wire without an invented day or posting instant", () => {
  const job = parseLiveJob({ ...base, postedAt: null, publication: {
    kind: "posted", source: "relative", value: "2023", precision: "year", approximate: true,
  } });
  assert.ok(job);
  assert.match(JSON.stringify(job), /"value":"2023"/);
  assert.doesNotMatch(JSON.stringify(job), /2023-01/);
});

test("publication evidence keeps its precision, provenance and calendar across reads", t => {
  t.mock.timers.enable({ apis: ["Date"], now: Date.parse("2026-12-29T00:00Z") });
  for (const [kind, source, precision, value, approximate, label] of [
    ["posted", "metadata", "day", "2026-12-05", false, "Posted 2026-12-05 · 24 days ago"],
    ["posted", "heading", "instant", "2026-12-06", false, "Posted 2026-12-06 · 23 days ago"],
    ["posted", "lever.createdAt", "instant", "2026-12-06", false, "Posted 2026-12-06 · 23 days ago"],
    ["posted", "career.createdAt", "instant", "2026-12-06", false, "Posted 2026-12-06 · 23 days ago"],
    ["first_seen", "first_seen_at", "instant", "2026-12-06", false, "First seen by us 2026-12-06 · 23 days ago"],
    ["online_since", "createdAt", "instant", "2026-12-05", false, "Online since at least 2026-12-05 · at least 24 days ago"],
    ["posted", "age", "week", "2026-11-21", true, "Posted week of 2026-11-21 (approximate) · about 5 weeks ago"],
    ["posted", "datePosted", "month", "2026-11", false, "Posted 2026-11 · 1 month ago"],
    ["posted", "datePosted", "year", "2023", false, "Posted 2023 · 3 years ago"],
    ["posted", "age", "month", "2026-11", true, "Posted 2026-11 (approximate) · about 1 month ago"],
    ["online_since", "age", "year", "2023", true, "Online since at least 2023 (approximate) · at least about 3 years ago"],
  ] as const) {
    const publication = { kind, source, value, precision, approximate };
    const postedAt = kind === "posted" && !approximate && value.length === 10 ? "2026-12-05T19:00:00Z" : null;
    for (const lastCheckedAt of ["2026-12-09T00:00:00Z", "2026-12-26T00:00:00Z"]) {
      const job = parseLiveJob({ ...base, publication, postedAt, lastCheckedAt });
      assert.ok(job);
      assert.deepEqual(job.publication, publication);
      assert.equal(postedLabel(job), label);
      assert.equal((panel(job).match(/<dt>(Posted|Online since at least|First seen by us)<\/dt>/g) ?? []).length, 1);
    }
  }
});

test("malformed and conflicting evidence cannot promote an edit or raw stamp", () => {
  for (const value of ["03/04/2026", "2026-02-29", "2023", "2026-11-03"]) {
    const job = parseLiveCard({ ...base, updatedAt: base.postedAt, publication: {
      kind: "online_since", source: "cluster", value, precision: "day", approximate: false,
    } });
    assert.ok(job);
    assert.equal(job.postedAt, null);
    assert.equal(postedLabel(job), "Date unavailable");
  }
});

test("a legacy date requires a real zoned instant", () => {
  for (const postedAt of ["03/04/2026", "2026-02-29T00:00:00Z", "2026-12-26T19:30:00"]) {
    assert.equal(parseLiveCard({ ...base, postedAt })?.postedAt, null);
  }
});

test("a period survives an omitted legacy timestamp but a conflicting clock cannot be promoted", t => {
  t.mock.timers.enable({ apis: ["Date"], now: Date.parse("2026-12-29T00:00Z") });
  const publication = { kind: "posted", source: "datePosted", precision: "month", value: "2026-11", approximate: false };
  const partial = parseLiveCard({ ...base, postedAt: undefined, publication });
  assert.ok(partial);
  assert.equal(partial.postedAt, null);
  assert.equal(postedLabel(partial), "Posted 2026-11 · 1 month ago");
  for (const postedAt of ["2026-11-01T00:00:00Z", "2026-11", "invalid"]) {
    const conflict = parseLiveCard({ ...base, postedAt, publication });
    assert.ok(conflict);
    assert.equal(conflict.postedAt, null);
    assert.equal(postedLabel(conflict), "Date unavailable");
  }
});

test("India midnight applies to explicit instant and legacy facts only", t => {
  t.mock.timers.enable({ apis: ["Date"], now: Date.parse("2026-12-01T01:00Z") });
  for (const [postedAt, value] of [
    ["2026-11-30T18:29:59Z", "2026-11-30"],
    ["2026-11-30T18:30:00Z", "2026-12-01"],
    ["2026-12-01T00:00:00+05:30", "2026-12-01"],
  ] as const) {
    const legacy = parseLiveCard({ ...base, postedAt });
    assert.ok(legacy);
    assert.equal(legacy.postedAt, postedAt);
    assert.equal(postedLabel(legacy), "Date unavailable");
    for (const precision of ["instant", "unknown"]) {
      const publication = { kind: "posted", source: precision === "instant" ? "publishedAt" : "legacy.posted_at",
        precision, value, approximate: false };
      const current = parseLiveCard({ ...base, postedAt, publication });
      assert.ok(current);
      assert.deepEqual(current.publication, publication);
      assert.equal(postedLabel(current), "Posted " + value + (value === "2026-11-30" ? " · 1 day ago" : " · today"));
      const wrong = parseLiveCard({ ...base, postedAt, publication: { ...publication, value: "2026-12-02" } });
      assert.ok(wrong);
      assert.equal(wrong.postedAt, null);
      assert.equal(postedLabel(wrong), "Date unavailable");
    }
  }
});

test("elapsed India calendar days advance at midnight without changing the underlying evidence", t => {
  t.mock.timers.enable({ apis: ["Date"], now: Date.parse("2026-12-28T18:29:59.999Z") });
  const dated = parseLiveJob({ ...base, postedAt: "2026-12-24T00:00:00Z",
    publication: { kind: "posted", source: "heading", precision: "day", value: "2026-12-24", approximate: false },
    lastCheckedAt: "2026-12-28T13:00:00Z" })!;
  const discovery = parseLiveJob({ ...base, postedAt: null, publication: {
    kind: "first_seen", source: "first_seen_at", precision: "instant", value: "2026-12-28", approximate: false,
  } })!;
  assert.equal(postedLabel(dated), "Posted 2026-12-24 · 4 days ago");
  assert.equal(postedLabel(discovery), "First seen by us 2026-12-28 · today");
  t.mock.timers.tick(1);
  assert.equal(postedLabel(dated), "Posted 2026-12-24 · 5 days ago");
  assert.equal(postedLabel(discovery), "First seen by us 2026-12-28 · 1 day ago");
  t.mock.timers.setTime(Date.parse("2028-03-01T00:00Z"));
  assert.equal(postedLabel({ postedAt: "2028-02-28T18:29:59Z", publication: legacyFact("2028-02-28") }), "Posted 2028-02-28 · 2 days ago");
  assert.equal(postedLabel({ postedAt: "2028-02-28T18:30:00Z", publication: legacyFact("2028-02-29") }), "Posted 2028-02-29 · 1 day ago");
});

test("age never adds precision, drops a bound or counts backwards", t => {
  t.mock.timers.enable({ apis: ["Date"], now: Date.parse("2026-12-31T18:30:00Z") });
  for (const [precision, value, approximate, bound, expected] of [
    ["day", "2026-12-31", true, false, "Posted 2026-12-31 (approximate) · about 1 day ago"],
    ["day", "2026-12-31", true, true, "Online since at least 2026-12-31 (approximate) · at least about 1 day ago"],
    ["day", "2027-01-01", false, true, "Online since at least 2027-01-01 · today or earlier"],
    ["week", "2026-12-26", true, false, "Posted week of 2026-12-26 (approximate) · within the past week"],
    ["week", "2026-12-25", true, true, "Online since at least week of 2026-12-25 (approximate) · at least about 1 week ago"],
    ["month", "2026-12", false, false, "Posted 2026-12 · 1 month ago"],
    ["month", "2027-01", false, false, "Posted 2027-01 · this month"],
    ["year", "2026", false, false, "Posted 2026 · 1 year ago"],
    ["year", "2027", true, false, "Posted 2027 (approximate) · about this year"],
    ["month", "2027-02", false, false, "Posted 2027-02"],
    ["year", "2028", true, false, "Posted 2028 (approximate)"],
    ["day", "2027-01-02", true, false, "Posted 2027-01-02 (approximate)"],
  ] as const) {
    assert.equal(postedLabel({ postedAt: null, publication: {
      kind: bound ? "online_since" : "posted", source: "heading", precision, value, approximate,
    } }), expected);
  }
  assert.equal(postedLabel({ postedAt: "2027-01-02T00:00:00Z", publication: legacyFact("2027-01-02") }), "Posted 2027-01-02");
});

test("sibling links keep individual evidence, URL safety and the exact direct job", () => {
  const job = parseLiveJob({ ...base, openingCount: 2, openings: [
    { id: "43", postedAt: base.postedAt, applyUrl: "https://example.com/jobs/43",
      publication: { kind: "posted", source: "datePosted", precision: "instant", approximate: false, value: "2026-11-03" } },
    { id: "42", postedAt: null, applyUrl: "javascript:alert(99)",
      publication: { kind: "first_seen", source: "first_seen_at", precision: "instant", approximate: false, value: "2026-11-02" } },
  ] });
  assert.ok(job);
  const html = panel(job);
  assert.match(html, /data-job-id="42"/);
  assert.match(html, /href="https:\/\/example.com\/jobs\/42"/);
  assert.match(html, /2 identical openings/);
  assert.match(html, /href="https:\/\/example.com\/jobs\/43"/);
  assert.match(html, /Posted <span class="publication-date">2026-11-03/);
  assert.match(html, /First seen by us <span class="publication-date">2026-11-02/);
  assert.match(html, /Link unavailable/);
  assert.doesNotMatch(html, /javascript:alert|data-more-openings/);
  assert.equal(parseSharedPreview({ title: base.title, company: base.company, openingCount: 2 }), null);
});

test("only confirmed general links describe Apply, with exactly one place", () => {
  const panel = (fields: object) => renderJobPanel(parseLiveJob({ ...base, ...fields })!, "/jobs", "https://example.test");
  const job = { careersPage: true, title: "Java Developer", company: "IDBI Intech" };
  const html = panel({ ...job, locations: ["Mumbai"] });
  assert.match(html, /href="https:\/\/example.com\/jobs\/42"[^>]*aria-describedby="apply-hint"[^>]*>Apply<\/a>/);
  assert.ok(html.includes('Opens the careers page of IDBI Intech. Look there for "Java Developer" in Mumbai.'));
  for (const locations of [[], ["Mumbai", "Pune"]]) {
    assert.ok(panel({ ...job, locations }).includes('Look there for "Java Developer".'));
  }
  for (const careersPage of [false, undefined, "true", 1]) {
    assert.doesNotMatch(panel({ careersPage }), /apply-hint/);
  }
  assert.doesNotMatch(panel({ ...job, applyUrl: "javascript:alert(1)" }), /apply-hint/);
  assert.doesNotMatch(renderJobPanel(parseLiveJob(base)!, "/jobs", "", "2026-12-20T00:00:00Z"), /apply-hint/);
  const escaped = panel({ careersPage: true, title: "T".repeat(290) + '"<x>', company: "A".repeat(190) + "&B", locations: ["<City>"] });
  assert.ok(escaped.includes('of ' + "A".repeat(190) + '&amp;B. Look there for "' + "T".repeat(290) + '&quot;&lt;x&gt;" in &lt;City&gt;.'));
});

test("mixed openings mark only the general links, once each", () => {
  const job = parseLiveJob({ ...base, careersPage: true, openingCount: 3, openings: [
    { id: "42", applyUrl: base.applyUrl, careersPage: true },
    { id: "43", applyUrl: "https://example.test/direct" },
    { id: "44", applyUrl: "https://example.test/list", careersPage: true },
  ] })!;
  const html = renderJobPanel(job, "/jobs", "");
  assert.equal(html.split("Look there for").length, 2);
  assert.equal(html.match(/>Opening \d+ · Careers page ↗/g)?.length, 2);
  assert.match(html, /aria-label="Apply for opening 1 · Careers page /);
  assert.match(html, /Opening 2 ↗<\/a>/);
  assert.match(html, /Opening 3 · Careers page/);
  const direct = renderJobPanel({ ...job, careersPage: false }, "/jobs", "");
  assert.doesNotMatch(direct, /apply-hint/);
  assert.match(direct, /Opening 3 · Careers page/);
});

test("About the job follows the crawler's empty description cases", () => {
  const about = (description: string, fields = {}) => panel(parseLiveJob({
    ...base, title: "Automation engineer", description, ...fields,
  })!).split('id="about-job">About the job</h2>')[1]!.split("</section>")[0]!;
  for (const text of cases.empty) {
    const html = about(text);
    assert.equal(html.replace(/<[^>]+>/g, ""), "The employer gives no description here. Open the job on the employer's site to read more.", text);
    assert.ok(html.includes('href="https://example.com/jobs/42" target="_blank" rel="noopener noreferrer"'));
  }
  for (const text of cases.real) assert.equal(about(text), "<p>" + text + "</p>");
  for (const fields of [{ careersPage: true }, { applyUrl: "javascript:alert(1)" }]) {
    assert.equal(about("Job description", fields), "<p>The employer gives no description here.</p>");
  }
});
