import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { parseSnapshot } from "../src/snapshot.ts";

export const SNAPSHOT_FILE = "preview-snapshot.json";
export const SNAPSHOT_META = "snapshot-meta.json";

const fixture = parseSnapshot(JSON.parse(readFileSync(new URL("../fixtures/preview-snapshot.json", import.meta.url), "utf8")));

function buildInput(jobs: typeof fixture.jobs, sourceName: string) {
  const bytes = Buffer.from(JSON.stringify({ ...fixture, jobs }) + "\n");
  const sha256 = createHash("sha256").update(bytes).digest("hex");
  const meta = Buffer.from(JSON.stringify({ sha256, jobCount: jobs.length, schemaVersion: 1, sourceName }, null, 2) + "\n");
  return { bytes, meta };
}

// The production build has no packaged jobs. Browser CI can only use the authored fixture.
export function emptyInput() {
  return buildInput([], "empty-release.json");
}

export function fixtureInput(lastCheckedAt: string) {
  return buildInput(fixture.jobs.map((job) => ({ ...job, lastCheckedAt })), SNAPSHOT_FILE);
}

export function verifyBuildInput(dataDir: string, releaseOnly: boolean): ReturnType<typeof buildInput> {
  const bytes = readFileSync(join(dataDir, SNAPSHOT_FILE));
  const meta = readFileSync(join(dataDir, SNAPSHOT_META));
  const matches = (input: ReturnType<typeof buildInput>) => bytes.equals(input.bytes) && meta.equals(input.meta);
  if (matches(emptyInput())) return { bytes, meta };
  if (!releaseOnly && bytes.length <= 64 * 1024) {
    try {
      const at = parseSnapshot(JSON.parse(bytes.toString("utf8"))).jobs[0]?.lastCheckedAt;
      if (at && new Date(at).toISOString() === at && matches(fixtureInput(at))) return { bytes, meta };
    } catch { /* report only the generic refusal below */ }
  }
  const allowed = releaseOnly ? "the approved empty input" : "the approved empty input or the authored CI fixture";
  throw new Error("Build refused: packaged snapshot must match " + allowed);
}
