import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { verifyBuildInput } from "../scripts/build-snapshot.ts";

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

test("fixture preparation and refused historical import only touch their isolated output", (t) => {
  const outDir = mkdtempSync(join(tmpdir(), "naukri247-prepare-"));
  t.after(() => rmSync(outDir, { recursive: true, force: true }));
  const liveSnapshot = new URL("../data/preview-snapshot.json", import.meta.url);
  const liveMeta = new URL("../data/snapshot-meta.json", import.meta.url);
  const readExisting = (path: URL) => existsSync(path) ? readFileSync(path) : null;
  const beforeSnapshot = readExisting(liveSnapshot);
  const beforeMeta = readExisting(liveMeta);
  const wrote = run(["--fixture", "--out-dir", outDir], { ...process.env, NAUKRI247_SNAPSHOT: "/tmp/naukri247-missing-snapshot.json" });
  assert.equal(wrote.status, 0, wrote.stderr);
  assert.doesNotThrow(() => verifyBuildInput(outDir, false));
  assert.throws(() => verifyBuildInput(outDir, true), /packaged snapshot/);
  const bytes = readFileSync(join(outDir, "preview-snapshot.json"));
  const digest = createHash("sha256").update(bytes).digest("hex");
  const meta = JSON.parse(readFileSync(join(outDir, "snapshot-meta.json"), "utf8")) as {
    sha256: string;
    jobCount: number;
    sourceName: string;
  };
  assert.equal(meta.sha256, digest);
  assert.equal(meta.jobCount, 14);
  assert.equal(meta.sourceName, "preview-snapshot.json");
  // Failure must preserve existing output, even when it is not the fixture we just prepared.
  const sentinel = Buffer.from("private-snapshot-marker\n");
  writeFileSync(join(outDir, "preview-snapshot.json"), sentinel);
  const rejected = run(["--review", "--out-dir", outDir], { ...process.env, NAUKRI247_SNAPSHOT: fixturePath });
  assert.notEqual(rejected.status, 0);
  assert.deepEqual(readFileSync(join(outDir, "preview-snapshot.json")), sentinel);
  assert.deepEqual(readFileSync(join(outDir, "snapshot-meta.json"), "utf8"), JSON.stringify(meta, null, 2) + "\n");
  assert.throws(() => verifyBuildInput(outDir, false), (error: unknown) => {
    return error instanceof Error && /packaged snapshot/.test(error.message) && !error.message.includes("private-snapshot-marker");
  });
  assert.equal(run(["--empty", "--out-dir", outDir]).status, 0);
  assert.doesNotThrow(() => verifyBuildInput(outDir, true));
  assert.deepEqual(readExisting(liveSnapshot), beforeSnapshot);
  assert.deepEqual(readExisting(liveMeta), beforeMeta);
});

test("generated snapshot data is not tracked", () => {
  const listed = spawnSync("git", ["ls-files"], { cwd: repoRoot, encoding: "utf8" });
  assert.equal(listed.status, 0, listed.stderr);
  assert.doesNotMatch(listed.stdout, /naukri247-jobs-preview-2026-11-04\.json|web\/release\/approved-snapshot\.json\.gz/);
  assert.doesNotMatch(listed.stdout, /(?:^|\/)outage-catalog\.v1$/m);
  assert.equal(listed.stdout.includes("web/data/preview-snapshot.json"), false);
  assert.equal(listed.stdout.includes("web/data/snapshot-meta.json"), false);
  const ignored = spawnSync("git", ["check-ignore", "web/data/preview-snapshot.json", "web/data/snapshot-meta.json", "web/data/outage-catalog.v1"], {
    cwd: repoRoot,
    encoding: "utf8",
  });
  assert.equal(ignored.status, 0, ignored.stderr);
});
