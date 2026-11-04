import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { fileURLToPath } from "node:url";

const repoRoot = fileURLToPath(new URL("../..", import.meta.url));
const webRoot = fileURLToPath(new URL("..", import.meta.url));
const script = fileURLToPath(new URL("../scripts/prepare-snapshot.ts", import.meta.url));
const fixturePath = fileURLToPath(new URL("../fixtures/preview-snapshot.json", import.meta.url));

function run(args: string[], env: NodeJS.ProcessEnv = process.env): ReturnType<typeof spawnSync> {
  return spawnSync(process.execPath, ["--experimental-strip-types", script, ...args], {
    cwd: webRoot,
    env,
    encoding: "utf8",
  });
}

test("fixture mode writes the small file and ignores the review override", () => {
  const wrote = run(["--fixture"], { ...process.env, NAUKRI247_SNAPSHOT: "/tmp/naukri247-missing-snapshot.json" });
  assert.equal(wrote.status, 0, wrote.stderr);
  const bytes = readFileSync(new URL("../data/preview-snapshot.json", import.meta.url));
  const digest = createHash("sha256").update(bytes).digest("hex");
  const meta = JSON.parse(readFileSync(new URL("../data/snapshot-meta.json", import.meta.url), "utf8")) as {
    sha256: string;
    jobCount: number;
    sourceName: string;
  };
  assert.equal(meta.sha256, digest);
  assert.equal(meta.jobCount, 14);
  assert.equal(meta.sourceName, "preview-snapshot.json");
  const rejected = run(["--review"], { ...process.env, NAUKRI247_SNAPSHOT: fixturePath });
  assert.notEqual(rejected.status, 0);
  const after = JSON.parse(readFileSync(new URL("../data/snapshot-meta.json", import.meta.url), "utf8")) as { jobCount: number };
  assert.equal(after.jobCount, 14);
});

test("generated snapshot data is not tracked", () => {
  const listed = spawnSync("git", ["ls-files"], { cwd: repoRoot, encoding: "utf8" });
  assert.equal(listed.status, 0, listed.stderr);
  assert.equal(listed.stdout.includes("naukri247-jobs-preview-2026-11-04.json"), false);
  assert.equal(listed.stdout.includes("web/data/preview-snapshot.json"), false);
  assert.equal(listed.stdout.includes("web/data/snapshot-meta.json"), false);
  const ignored = spawnSync("git", ["check-ignore", "web/data/preview-snapshot.json", "web/data/snapshot-meta.json"], {
    cwd: repoRoot,
    encoding: "utf8",
  });
  assert.equal(ignored.status, 0, ignored.stderr);
});
