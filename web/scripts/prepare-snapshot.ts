import { createHash } from "node:crypto";
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { basename, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { FIXTURE_MAX_JOBS, REVIEW_SNAPSHOT_JOBS, REVIEW_SNAPSHOT_SCHEMA, REVIEW_SNAPSHOT_SHA256 } from "../src/review.ts";
import { parseSnapshot } from "../src/snapshot.ts";

const webRoot = resolve(fileURLToPath(new URL(".", import.meta.url)), "..");
const repoRoot = resolve(webRoot, "..");
const fixturePath = resolve(webRoot, "fixtures/preview-snapshot.json");
const defaultReview = resolve(repoRoot, "../research/preview/naukri247-jobs-preview-2026-11-04.json");
const args = process.argv.slice(2);
const outputIndex = args.indexOf("--out-dir");
const output = outputIndex === -1 ? undefined : args[outputIndex + 1];
const modes = args.filter((arg, index) => outputIndex === -1 || (index !== outputIndex && index !== outputIndex + 1));
if ((outputIndex !== -1 && (!output || output.startsWith("--"))) ||
    modes.some((arg) => arg !== "--fixture" && arg !== "--review")) {
  console.error("Use --fixture or --review, with an optional --out-dir path");
  process.exit(1);
}
const outDir = output ? resolve(output) : resolve(webRoot, "data");
const outSnapshot = resolve(outDir, "preview-snapshot.json");
const outMeta = resolve(outDir, "snapshot-meta.json");

const fixture = modes.includes("--fixture");
const review = modes.includes("--review");
if (fixture === review) {
  console.error("Use exactly one of --fixture or --review");
  process.exit(1);
}

const override = process.env.NAUKRI247_SNAPSHOT;
const source = fixture ? fixturePath : override ? resolve(override) : defaultReview;
let bytes = readFileSync(source);
let parsed: ReturnType<typeof parseSnapshot>;
try {
  parsed = parseSnapshot(JSON.parse(bytes.toString("utf8")));
} catch (error) {
  const message = error instanceof Error ? error.message : "Snapshot file failed validation";
  console.error(message);
  process.exit(1);
}

if (fixture) {
  const lastCheckedAt = new Date().toISOString();
  bytes = Buffer.from(JSON.stringify({
    ...parsed, jobs: parsed.jobs.map((job) => ({ ...job, lastCheckedAt })),
  }) + "\n");
}
const sha256 = createHash("sha256").update(bytes).digest("hex");

if (review) {
  if (sha256 !== REVIEW_SNAPSHOT_SHA256 || parsed.jobs.length !== REVIEW_SNAPSHOT_JOBS || parsed.schemaVersion !== REVIEW_SNAPSHOT_SCHEMA) {
    console.error("Review snapshot does not match the allowlisted file");
    process.exit(1);
  }
} else if (parsed.jobs.length > FIXTURE_MAX_JOBS) {
  console.error("Fixture has too many jobs for CI");
  process.exit(1);
}

const sourceName = basename(source);
if (!/^[A-Za-z0-9._-]{1,120}$/.test(sourceName)) {
  console.error("Snapshot file name is not allowed");
  process.exit(1);
}

mkdirSync(outDir, { recursive: true });
writeFileSync(outSnapshot, bytes);
writeFileSync(
  outMeta,
  `${JSON.stringify({ sha256, jobCount: parsed.jobs.length, schemaVersion: parsed.schemaVersion, sourceName }, null, 2)}\n`,
);
console.log(`wrote ${parsed.jobs.length} jobs ${sha256}`);
