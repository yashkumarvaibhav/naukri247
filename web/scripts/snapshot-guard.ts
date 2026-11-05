import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { REVIEW_SNAPSHOT_JOBS, REVIEW_SNAPSHOT_SCHEMA, REVIEW_SNAPSHOT_SHA256 } from "../src/review.ts";
import { parseMeta, parseSnapshot } from "../src/snapshot.ts";

/** Check the actual build input before handing control to an uploader. No policy overrides. */
export function releasePreview(dataDir: string, upload: () => void): void {
  const bytes = readFileSync(resolve(dataDir, "preview-snapshot.json"));
  const sha256 = createHash("sha256").update(bytes).digest("hex");
  const snapshot = parseSnapshot(JSON.parse(bytes.toString("utf8")));
  if (sha256 !== REVIEW_SNAPSHOT_SHA256 || snapshot.schemaVersion !== REVIEW_SNAPSHOT_SCHEMA ||
      snapshot.jobs.length !== REVIEW_SNAPSHOT_JOBS) {
    throw new Error("Release refused: packaged snapshot is not the approved 3,494-job review file");
  }
  const meta = parseMeta(JSON.parse(readFileSync(resolve(dataDir, "snapshot-meta.json"), "utf8")));
  if (meta.sha256 !== sha256 || meta.jobCount !== snapshot.jobs.length || meta.schemaVersion !== snapshot.schemaVersion) {
    throw new Error("Release refused: snapshot metadata does not match the packaged bytes");
  }
  upload();
}

