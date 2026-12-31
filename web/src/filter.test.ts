import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { compareJobs, emptyQuery, jobsHref, PAGE_SIZE, parseJobQuery, queryJobs } from "./filter.ts";
import { experienceLabel } from "./labels.ts";
import { parseSnapshot } from "./snapshot.ts";
import type { PreviewJob } from "./types.ts";

const fixture = parseSnapshot(
  JSON.parse(readFileSync(new URL("../fixtures/preview-snapshot.json", import.meta.url), "utf8")),
);

function ids(query: Parameters<typeof queryJobs>[1]): string[] {
  return queryJobs(fixture.jobs, query).jobs.map((job) => job.id);
}

test("role groups keep a dual-domain job in both lists once", () => {
  const all = queryJobs(fixture.jobs, emptyQuery()).total;
  const software = queryJobs(fixture.jobs, emptyQuery({ field: "software_it" })).total;
  const hardware = queryJobs(fixture.jobs, emptyQuery({ field: "hardware_electronics" })).total;
  const dual = fixture.jobs.filter((job) => job.domains.length > 1).length;
  assert.equal(dual, 1);
  assert.equal(software + hardware, all + dual);
  assert.ok(ids(emptyQuery({ field: "software_it" })).includes("dual-unknown"));
  assert.ok(ids(emptyQuery({ field: "hardware_electronics" })).includes("dual-unknown"));
  assert.equal(ids(emptyQuery({ field: "software_it" })).filter((id) => id === "dual-unknown").length, 1);
});

test("field aliases and an unknown field", () => {
  const cse = parseJobQuery(new URL("https://preview.local/jobs?field=cse-it"));
  const ece = parseJobQuery(new URL("https://preview.local/jobs?field=ECE"));
  assert.equal(cse.field, "software_it");
  assert.equal(cse.unrecognizedField, false);
  assert.equal(ece.field, "hardware_electronics");
  const unknown = parseJobQuery(new URL("https://preview.local/jobs?field=design"));
  assert.equal(unknown.field, "all");
  assert.equal(unknown.unrecognizedField, true);
});

test("keywords match title, company, and city, and ignore the apply URL", () => {
  assert.deepEqual(ids(emptyQuery({ text: "paypal" })), ["soft-paypal"]);
  assert.deepEqual(ids(emptyQuery({ text: "RTL Hyderabad" })), ["hard-closed"]);
  assert.deepEqual(ids(emptyQuery({ text: "zz-token-only-in-url" })), []);
  assert.deepEqual(ids(emptyQuery({ text: "software paypal" })), ["soft-paypal"]);
});

test("closed, open-ended, and unknown experience", () => {
  const low = emptyQuery({ min: 0, max: 2, minRaw: "0", maxRaw: "2" });
  const lowIds = ids(low);
  assert.ok(lowIds.includes("soft-upto"));
  assert.ok(lowIds.includes("soft-html"));
  assert.ok(lowIds.includes("soft-unknown"));
  assert.ok(!lowIds.includes("soft-paypal"));
  assert.ok(!lowIds.includes("soft-open"));
  assert.ok(!lowIds.includes("hard-open"));

  const high = emptyQuery({ min: 8, max: 12, minRaw: "8", maxRaw: "12" });
  const highIds = ids(high);
  assert.ok(highIds.includes("soft-open"));
  assert.ok(highIds.includes("hard-open"));
  assert.ok(!highIds.includes("soft-paypal"));
  assert.ok(!highIds.includes("soft-unclear"));
  assert.ok(highIds.includes("soft-unknown"));

  const touch = ids(emptyQuery({ min: 7, max: 7, minRaw: "7", maxRaw: "7" }));
  assert.ok(touch.includes("soft-open"));
  assert.ok(touch.includes("soft-paypal"));

  const upTo = ids(emptyQuery({ max: 2, maxRaw: "2" }));
  assert.ok(upTo.includes("soft-upto"));
  assert.ok(!upTo.includes("soft-open"));

  const hiddenUnknown = ids(emptyQuery({ min: 0, max: 2, minRaw: "0", maxRaw: "2", includeUnknown: false }));
  assert.ok(!hiddenUnknown.includes("soft-unknown"));
  assert.ok(!hiddenUnknown.includes("dual-unknown"));
  assert.ok(!hiddenUnknown.includes("soft-unclear"));

  const statedOnly = ids(emptyQuery({ includeUnknown: false }));
  assert.ok(!statedOnly.includes("soft-unknown"));
  assert.ok(statedOnly.includes("soft-unclear"));
  assert.ok(statedOnly.includes("soft-open"));

  const zeroIsABound = ids(emptyQuery({ min: 0, minRaw: "0" }));
  assert.ok(zeroIsABound.includes("soft-open"));
  assert.ok(zeroIsABound.includes("soft-upto"));
  assert.equal(experienceLabel(fixture.jobs.find((job) => job.id === "soft-unknown") as PreviewJob), "Experience not stated");
  assert.equal(experienceLabel(fixture.jobs.find((job) => job.id === "soft-open") as PreviewJob), "7+ years");
  assert.equal(experienceLabel(fixture.jobs.find((job) => job.id === "soft-upto") as PreviewJob), "Up to 2 years");
  assert.equal(experienceLabel(fixture.jobs.find((job) => job.id === "soft-unclear") as PreviewJob), "Experience range unclear");
});

test("invalid experience input does not filter as if it were empty", () => {
  const years = parseJobQuery(new URL("https://preview.local/jobs?ymin=1.5"));
  assert.equal(years.yearsInvalid, true);
  assert.equal(queryJobs(fixture.jobs, years).problem, "years");
  const order = parseJobQuery(new URL("https://preview.local/jobs?ymin=5&ymax=1"));
  assert.equal(order.orderInvalid, true);
  assert.equal(queryJobs(fixture.jobs, order).problem, "order");
  const zero = parseJobQuery(new URL("https://preview.local/jobs?ymin=0"));
  assert.equal(zero.min, 0);
  assert.equal(zero.yearsInvalid, false);
});

test("the full list is filtered before paging", () => {
  const jobs: PreviewJob[] = [];
  for (let index = 0; index < 25; index += 1) {
    jobs.push({
      id: `n${String(index).padStart(2, "0")}`,
      title: index === 24 ? "Zebra keeper" : "Other role",
      company: "Herd",
      domains: ["software_it"],
      applyUrl: "https://example.com/jobs/herd",
      postedAt: "2026-11-01T00:00:00Z",
      locations: ["Bengaluru"],
      experienceMin: 1,
      experienceMax: 2,
    });
  }
  const result = queryJobs(jobs, emptyQuery({ text: "zebra" }), PAGE_SIZE);
  assert.equal(result.total, 1);
  assert.equal(result.page, 1);
  assert.deepEqual(result.jobs.map((job) => job.id), ["n24"]);

  const all = queryJobs(jobs, emptyQuery(), PAGE_SIZE);
  assert.equal(all.jobs.length, 20);
  assert.equal(all.pageCount, 2);
  const pageTwo = queryJobs(jobs, emptyQuery({ page: 2 }), PAGE_SIZE);
  assert.equal(pageTwo.jobs.length, 5);
  assert.ok(!all.jobs.some((job) => pageTwo.jobs.some((later) => later.id === job.id)));
});

test("querying does not mutate the snapshot", () => {
  const frozen = Object.freeze(fixture.jobs.map((job) => Object.freeze({ ...job })));
  assert.doesNotThrow(() => queryJobs(frozen, emptyQuery({ text: "paypal", field: "software_it", min: 4, max: 7, minRaw: "4", maxRaw: "7" })));
});

test("missing and null posted times sort after confirmed jobs, then by id", () => {
  const jobs = fixture.jobs.map((job): PreviewJob => job.postedAt === null ? job : ({
    ...job, publication: { kind: "posted", source: "datePosted", precision: "instant",
      approximate: false, value: job.postedAt.slice(0, 10) },
  }));
  const result = queryJobs(jobs, emptyQuery());
  const posted = result.jobs.map((job) => job.postedAt);
  const firstEmpty = posted.findIndex((value) => value === null);
  assert.ok(firstEmpty > 0);
  assert.ok(posted.slice(0, firstEmpty).every((value) => value !== null));
  assert.ok(posted.slice(firstEmpty).every((value) => value === null));
  // The original preview has no facts at all, including on rows with clocks.
  assert.deepEqual(ids(emptyQuery()), fixture.jobs.map(job => job.id).sort());
});

test("job type and live cursors parse safely and reset on filter links", () => {
  const intern = parseJobQuery(new URL("https://preview.local/jobs?type=Internship&after=1730000000000000_9001&page=2"));
  assert.equal(intern.jobType, "internship");
  assert.equal(intern.unrecognizedType, false);
  assert.equal(intern.after, "1730000000000000_9001");
  assert.equal(jobsHref(intern), "/jobs?type=internship&after=1730000000000000_9001&page=2");
  assert.equal(jobsHref(intern, { page: 1 }), "/jobs?type=internship");
  assert.equal(jobsHref(intern, { jobType: "all", page: 1 }), "/jobs");
  for (const [raw, type] of [["full-time", "full-time"], ["fulltime", "full-time"], ["not-stated", "not-stated"], ["all", "all"], ["", "all"]] as const) {
    assert.equal(parseJobQuery(new URL("https://preview.local/jobs?type=" + raw)).jobType, type, raw);
  }
  const odd = parseJobQuery(new URL("https://preview.local/jobs?type=remote&after=1_2;drop&before=x"));
  assert.equal(odd.jobType, "all");
  assert.equal(odd.unrecognizedType, true);
  assert.equal(odd.after, null);
  assert.equal(odd.before, null);
  const both = parseJobQuery(new URL("https://preview.local/jobs?after=1_2&before=3_4"));
  assert.equal(both.after, "1_2");
  assert.equal(both.before, null);
  // The saved list ignores job type: the snapshot has none.
  assert.equal(queryJobs(fixture.jobs, emptyQuery({ jobType: "internship" })).total, fixture.jobs.length);
});

test("offline order keeps microseconds, partial periods and descending numeric IDs", () => {
  const base = fixture.jobs[0]!;
  const stamp = "2020-12-01T00:00:00";
  const period = (id: string, value: string, precision: "year" | "month"): PreviewJob => ({
    ...base, id, postedAt: null, publication: { kind: "posted", source: "age", approximate: true, value, precision },
  });
  const instant = (id: string, postedAt: string): PreviewJob => ({
    ...base, id, postedAt, publication: { kind: "posted", source: "datePosted", approximate: false,
      value: "2020-12-01", precision: "instant" },
  });
  const jobs = [
    period("19", "2026", "year"), period("2", "2026-02", "month"), period("10", "2026-02", "month"),
    instant("900", stamp + "Z"), instant("13", stamp + ".000001Z"),
    instant("12", "2020-12-01T05:30:00.000002+05:30"),
    instant("901", stamp + ".000Z"), { ...base, id: "999", postedAt: null },
  ];
  assert.deepEqual(queryJobs(jobs, emptyQuery()).jobs.map(j => j.id), ["12", "13", "901", "900", "10", "2", "19", "999"]);
});

test("only matching evidence can rank a clock or supply a secondary date", () => {
  const base = fixture.jobs[0]!;
  const postedAt = "2026-12-14T18:30:00Z";
  const legacy = { kind: "posted", source: "legacy.posted_at", precision: "unknown",
    value: "2026-12-15", approximate: false } as const;
  const discovery = { kind: "first_seen", source: "first_seen_at", precision: "instant",
    value: "2026-12-27", approximate: false } as const;
  // Exercise the comparator directly too. Strict file parsing rejects contradictions.
  const jobs: PreviewJob[] = [
    { ...base, id: "1", postedAt },
    { ...base, id: "2", postedAt, publication: { ...legacy, value: "2026-12-14" } },
    { ...base, id: "3", postedAt, publication: { ...legacy, source: "greenhouse.updated_at" } },
    { ...base, id: "4", postedAt: null, publication: { ...discovery, value: "2026-12-32" } },
    { ...base, id: "5", postedAt: null, publication: legacy },
    { ...base, id: "6", postedAt: "2026-12-15", publication: legacy },
    { ...base, id: "7", postedAt, publication: discovery },
    { ...base, id: "10", postedAt: null },
    { ...base, id: "8", postedAt: null, publication: discovery },
    { ...base, id: "9", postedAt, publication: legacy },
  ];
  const expected = ["9", "8", "10", "7", "6", "5", "4", "3", "2", "1"];
  assert.deepEqual([...jobs].sort(compareJobs).map(j => j.id), expected);
  assert.deepEqual(queryJobs(jobs, emptyQuery()).jobs.map(j => j.id), expected);
});

test("secondary facts share calendar order across pages, including literal prefixes and bounds", () => {
  const row = (id: string, publication: NonNullable<PreviewJob["publication"]>): PreviewJob =>
    ({ ...fixture.jobs[0]!, id, postedAt: null, publication });
  const literal = { kind: "posted", source: "datePosted", approximate: false } as const;
  const jobs = [
    row("91", { ...literal, precision: "year", value: "2026" }),
    row("92", { ...literal, precision: "month", value: "2026-11" }),
    row("3", { ...literal, kind: "online_since", precision: "day", value: "2026-11-02" }),
    row("4", { ...literal, precision: "week", value: "2026-11-01", approximate: true }),
    row("10", { kind: "first_seen", source: "first_seen_at", precision: "instant", approximate: false, value: "2026-11-02" }),
    row("2", { ...literal, kind: "online_since", precision: "day", value: "2026-12-01", approximate: true }),
    { ...fixture.jobs[0]!, id: "99" },
  ];
  for (const input of [jobs, [...jobs].reverse()]) {
    const pages = [1, 2, 3, 4].map(page => queryJobs(input, emptyQuery({ page }), 2).jobs.map(j => j.id));
    assert.deepEqual(pages, [["2", "10"], ["3", "4"], ["92", "91"], ["99"]]);
  }
});

test("city search accepts new locations from the feed", () => {
  const job = { ...fixture.jobs[0]!, company: "Fablequartz", locations: ["Thrissur", "Pimpri-Chinchwad"] };
  for (const text of ["thrissur", "Pimpri-Chinchwad"]) {
    assert.equal(queryJobs([{ ...job, locations: [] }], emptyQuery({ text })).total, 0);
    assert.equal(queryJobs([job], emptyQuery({ text })).total, 1);
  }
});

test("saved copies group after filtering and before the page boundary", () => {
  const job = fixture.jobs[0]!;
  const rows = [1, 2, 3].map(i => ({ ...job, id: String(i), experienceMin: i, experienceMax: i,
    group: "1", openingRank: i }));
  rows.push({ ...rows[0]!, id: "4", group: "4" });
  const first = queryJobs(rows, emptyQuery(), 1);
  const second = queryJobs(rows, emptyQuery({ page: 2 }), 1);
  assert.equal(first.total, 2);
  assert.equal(first.openingTotal, 4);
  assert.equal(second.jobs[0]!.id, "1");
  assert.equal(second.jobs[0]!.openingCount, 3);
  assert.equal(queryJobs(rows, emptyQuery({ min: 2 })).jobs[0]!.id, "2");
  assert.equal(queryJobs(rows, emptyQuery(), 2, new Set(["3"])).jobs[1]!.id, "3");
  assert.equal(queryJobs(rows.slice(2), emptyQuery()).jobs[1]!.openingCount, undefined);
});
