import assert from "node:assert/strict";
import test from "node:test";
import { canonicalJobUrl, shareDestinations } from "./share.ts";

const job = "https://preview.local/jobs/soft-paypal";

test("canonical job links drop filters, apply links and non-public origins", () => {
  assert.equal(canonicalJobUrl("https://preview.local", "soft-paypal"), job);
  assert.equal(canonicalJobUrl("https://naukri247.tech", "9001"), "https://naukri247.tech/jobs/9001");
  assert.equal(canonicalJobUrl("http://127.0.0.1:4173", "9015"), "http://127.0.0.1:4173/jobs/9015");
  assert.equal(canonicalJobUrl("https://preview.local/jobs", "9001"), null);
  assert.equal(canonicalJobUrl("https://preview.local?next=/jobs", "9001"), null);
  assert.equal(canonicalJobUrl("http://preview.local", "9001"), null);
  assert.equal(canonicalJobUrl("https://user:pass@preview.local", "9001"), null);
  assert.equal(canonicalJobUrl("https://preview.local", "../admin"), null);
  assert.equal(canonicalJobUrl("https://preview.local", "bad id"), null);
});

test("share destinations carry only the canonical job URL", () => {
  const title = "Sr Software Engineer — PayPal";
  const links = shareDestinations(job, title);
  assert.deepEqual(links.map((link) => link.label), ["WhatsApp", "LinkedIn", "X", "Facebook", "Telegram", "Email"]);
  const encoded = encodeURIComponent(job);
  for (const link of links) {
    assert.equal(link.href.includes(encoded), true, link.label);
    assert.equal(link.href.includes("example.com"), false, link.label);
    assert.equal(link.href.includes("from="), false, link.label);
    assert.equal(link.href.includes("?from"), false, link.label);
    assert.equal(link.href.split(encoded).length, 2, link.label);
  }
  assert.match(links[0]?.href ?? "", /^https:\/\/wa\.me\/\?text=/);
  assert.match(links[1]?.href ?? "", /^https:\/\/www\.linkedin\.com\/sharing\/share-offsite\/\?url=/);
  assert.match(links[2]?.href ?? "", /^https:\/\/x\.com\/intent\/tweet\?url=/);
  assert.match(links[3]?.href ?? "", /^https:\/\/www\.facebook\.com\/sharer\/sharer\.php\?u=/);
  assert.match(links[4]?.href ?? "", /^https:\/\/t\.me\/share\/url\?url=/);
  assert.match(links[5]?.href ?? "", /^mailto:\?subject=/);
});
