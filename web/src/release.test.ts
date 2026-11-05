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

// Release-level tests use the exact approved public input, fake build files and a stub uploader.
// No Cloudflare/API/provider calls occur in these tests.
import { mkdirSync } from "node:fs";
import { gunzipSync } from "node:zlib";
import { createHash } from "node:crypto";
import { apiReady, deployedVersion, releaseProduction } from "../scripts/release-preview.ts";
import { sealCandidate } from "../scripts/release-candidate.ts";
const SHA="0123456789012345678901234567890123456789";
const VERSION="01234567-0123-4567-89ab-012345678901";
const ENV={NAUKRI247_PUBLIC_ORIGIN:"https://naukri247.tech",NAUKRI247_API_ORIGIN:"https://api.example.test",NAUKRI247_GATEWAY_KEY:"synthetic-gateway-key-for-tests-000000"};
const good:typeof fetch=async(_url,init)=>{
  assert.equal(new Headers(init?.headers).get("X-Naukri247-Gateway"),ENV.NAUKRI247_GATEWAY_KEY);
  assert.equal(init?.redirect,"error");
  return Response.json({sha:SHA,databaseReachable:true});
};
test("approved candidate uploads only after same-SHA health and returns deployed version",async t=>{
  const dir=mkdtempSync(join(tmpdir(),"naukri247-release-positive-"));t.after(()=>rmSync(dir,{recursive:true,force:true}));
  const data=join(dir,"data"),out=join(dir,"output");mkdirSync(data);mkdirSync(join(out,"workers"),{recursive:true});
  const bytes=gunzipSync(readFileSync(new URL("../release/approved-snapshot.json.gz",import.meta.url)));
  writeFileSync(join(data,"preview-snapshot.json"),bytes);
  writeFileSync(join(data,"snapshot-meta.json"),JSON.stringify({sha256:createHash("sha256").update(bytes).digest("hex"),jobCount:3494,schemaVersion:1,sourceName:"approved.json"}));
  writeFileSync(join(out,"config.json"),"{}");writeFileSync(join(out,"workers","index.js"),"export default {}");
  sealCandidate(data,out,SHA);
  let uploads=0,probes=0;
  const upload=()=>{uploads++;assert.ok(probes>0);return `Current Version ID: ${VERSION}`;};
  const probe:typeof fetch=async(...args)=>{probes++;return good(...args);};
  assert.equal(await releaseProduction(data,out,SHA,ENV,upload,probe),VERSION);assert.equal(uploads,1);
  for(const response of [()=>Response.json({sha:"0".repeat(40),databaseReachable:true}),()=>Response.json({sha:SHA,databaseReachable:false}),()=>Response.json({sha:SHA,databaseReachable:true},{status:503}),()=>new Response("broken"),()=>{throw new Error("offline");}]){
    await assert.rejects(releaseProduction(data,out,SHA,ENV,upload,async()=>response()),/Release refused: API/);
    assert.equal(uploads,1);
  }
  writeFileSync(join(out,"workers","index.js"),"tampered");
  await assert.rejects(releaseProduction(data,out,SHA,ENV,upload,probe),/prebuilt output differs/);assert.equal(uploads,1);
  writeFileSync(join(out,"workers","index.js"),"export default {}");
  await assert.rejects(releaseProduction(data,out,"1".repeat(40),ENV,upload,probe),/prebuilt output differs/);assert.equal(uploads,1);
  writeFileSync(join(data,"preview-snapshot.json"),fixture);
  await assert.rejects(releaseProduction(data,out,SHA,ENV,upload,probe),/packaged snapshot/);assert.equal(uploads,1);
});
for(const [label,env]of Object.entries({missing:{},http:{...ENV,NAUKRI247_API_ORIGIN:"http://api.example.test"},path:{...ENV,NAUKRI247_API_ORIGIN:"https://api.example.test/health"},key:{...ENV,NAUKRI247_GATEWAY_KEY:""},canonical:{...ENV,NAUKRI247_PUBLIC_ORIGIN:"https://www.naukri247.tech"}})){
  test(`health gate refuses ${label} configuration without contacting API`,async()=>{
    let probes=0;await assert.rejects(apiReady(SHA,env,async()=>{probes++;return good("https://example.test");}),/Release refused/);assert.equal(probes,0);
  });
}
test("version capture requires the actual deployment UUID",()=>{
  assert.equal(deployedVersion(`Current Version ID: ${VERSION}`),VERSION);
  assert.throws(()=>deployedVersion("deployment complete"),/no Worker version ID/);
});

import { spawnSync } from "node:child_process";
import { chmodSync } from "node:fs";
import { fileURLToPath } from "node:url";
test("release CLI rejects malformed/extra Worker secrets without printing their contents",t=>{
  const dir=mkdtempSync(join(tmpdir(),"naukri247-release-secrets-"));t.after(()=>rmSync(dir,{recursive:true,force:true}));
  const path=join(dir,"worker.json");const sentinel="synthetic-private-marker-must-not-appear";
  for(const content of ['{"NAUKRI247_GATEWAY_KEY":"'+sentinel+'",broken}',JSON.stringify({...ENV,UNRELATED_SECRET:sentinel})]){
    writeFileSync(path,content,{mode:0o600});chmodSync(path,0o600);
    const result=spawnSync(process.execPath,["--experimental-strip-types",fileURLToPath(new URL("../scripts/release-preview.ts",import.meta.url))],{encoding:"utf8",env:{...process.env,NAUKRI247_WORKER_SECRETS_FILE:path}});
    assert.equal(result.status,1);assert.ok(result.stderr.includes("valid JSON containing exactly the three Worker binding names"));
    assert.ok(!result.stderr.includes(sentinel));assert.ok(!result.stdout.includes(sentinel));
  }
});
