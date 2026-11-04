import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { spawnSync } from "node:child_process";
import { fileURLToPath, pathToFileURL } from "node:url";
import { REVIEW_SNAPSHOT_JOBS, REVIEW_SNAPSHOT_SCHEMA, REVIEW_SNAPSHOT_SHA256 } from "../src/review.ts";
import { parseMeta, parseSnapshot } from "../src/snapshot.ts";

const webRoot = fileURLToPath(new URL("..", import.meta.url));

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

function upload(): void {
  // npm run places the project-local cf executable on PATH. cf deploy builds this checked input.
  const result = spawnSync("cf", ["deploy"], { cwd: webRoot, stdio: "inherit" });
  if (result.error) throw result.error;
  if (result.status !== 0) throw new Error(`Preview deployment failed (${result.status ?? result.signal})`);
}

if (process.argv[1] && pathToFileURL(resolve(process.argv[1])).href === import.meta.url) {
  try {
    if (process.argv.length !== 2) throw new Error("This release command does not accept override arguments");
    releasePreview(resolve(webRoot, "data"), upload);
  } catch (error) {
    console.error(error instanceof Error ? error.message : "Preview release refused");
    process.exitCode = 1;
  }
}
