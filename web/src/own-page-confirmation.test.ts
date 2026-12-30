import assert from "node:assert/strict";
import test from "node:test";
import { postedLabel } from "./labels.ts";
import { parseLiveCard } from "./live.ts";

test("confirming an unchanged own-page job preserves its place and proven posting day", t => {
  t.mock.timers.enable({ apis: ["Date"], now: Date.parse("2024-07-26T12:00:00Z") });
  const publication = {
    kind: "posted", source: "jsonld.datePosted", precision: "day", value: "2024-07-21", approximate: false,
  };
  const row = {
    slug: "fable-1", title: "Backend Engineer", company: "Fable", domains: ["software_it"],
    locations: ["Pune"], postedAt: "2024-07-21T00:00:00Z", publication,
  };
  for (const lastCheckedAt of ["2024-07-22T12:00:00Z", "2024-07-26T11:00:00Z"]) {
    const card = parseLiveCard({ ...row, lastCheckedAt });
    assert.ok(card);
    assert.equal(card.lastCheckedAt, lastCheckedAt);
    assert.deepEqual(card.locations, ["Pune"]);
    assert.equal(card.postedAt, row.postedAt);
    assert.deepEqual(card.publication, publication);
    assert.equal(postedLabel(card), "Posted 2024-07-21 · 5 days ago");
  }
});
