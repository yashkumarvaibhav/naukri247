import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { releasePreview } from "../scripts/release-preview.ts";
import { REVIEW_SNAPSHOT_JOBS, REVIEW_SNAPSHOT_SHA256 } from "./review.ts";

const fixture = readFileSync(new URL("../fixtures/preview-snapshot.json", import.meta.url));

for (const scenario of ["missing", "fixture", "tampered", "bad-schema"] as const) {
  test(`release refuses ${scenario} data before calling the uploader`, (t) => {
    const dataDir = mkdtempSync(join(tmpdir(), "naukri247-release-"));
    t.after(() => rmSync(dataDir, { recursive: true, force: true }));
    if (scenario !== "missing") {
      let bytes = fixture;
      if (scenario === "tampered") bytes = Buffer.concat([fixture, Buffer.from("\n")]);
      if (scenario === "bad-schema") bytes = Buffer.from(fixture.toString().replace('"schemaVersion": 1', '"schemaVersion": 2'));
      writeFileSync(join(dataDir, "preview-snapshot.json"), bytes);
    }
    // A forged sidecar must not make fixture/tampered bytes eligible for release.
    writeFileSync(join(dataDir, "snapshot-meta.json"), JSON.stringify({
      sha256: REVIEW_SNAPSHOT_SHA256,
      schemaVersion: 1,
      jobCount: REVIEW_SNAPSHOT_JOBS,
      sourceName: "review.json",
    }));
    let uploads = 0;
    const reason = scenario === "missing" ? /ENOENT/ : scenario === "bad-schema" ? /schemaVersion/ : /Release refused: packaged snapshot/;
    assert.throws(() => releasePreview(dataDir, () => { uploads += 1; }), reason);
    assert.equal(uploads, 0);
  });
}
