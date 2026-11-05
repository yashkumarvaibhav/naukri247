import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, readFileSync, rmSync, readdirSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createHash } from "node:crypto";
import { gunzipSync } from "node:zlib";
import test from "node:test";
import { approvedOperation } from "../scripts/approved-release.ts";
import { sealCandidate } from "../scripts/release-candidate.ts";
const SHA="a".repeat(40),VERSION="71644a0a-8c91-4663-ac65-3d1c795976fd";
const context={GITHUB_ACTIONS:"true",GITHUB_EVENT_NAME:"workflow_dispatch",GITHUB_REF:"refs/heads/main",GITHUB_REPOSITORY:"yashkumarvaibhav/naukri247",CLOUDFLARE_API_TOKEN:"synthetic-test-token"};

test("manual runner preserves the sealed artifact, probes API, uploads prebuilt with only three private bindings, then scrubs them",async t=>{
  const dir=mkdtempSync(join(tmpdir(),"naukri247-approved-"));t.after(()=>rmSync(dir,{recursive:true,force:true}));
  const cwd=join(dir,"checkout","web"),temp=join(dir,"temp"),data=join(cwd,"data"),output=join(cwd,".cloudflare/output/v0");
  mkdirSync(data,{recursive:true});mkdirSync(join(output,"workers/default"),{recursive:true});mkdirSync(temp);
  const bytes=gunzipSync(readFileSync(new URL("../release/approved-snapshot.json.gz",import.meta.url)));
  writeFileSync(join(data,"preview-snapshot.json"),bytes);
  writeFileSync(join(data,"snapshot-meta.json"),JSON.stringify({sha256:createHash("sha256").update(bytes).digest("hex"),jobCount:3494,schemaVersion:1,sourceName:"approved.json"}));
  writeFileSync(join(output,"config.json"),JSON.stringify({accountId:"606d0096e033a770d2bf92ce8e4501b4",buildContext:{isPreview:false,mode:"production"}}));
  writeFileSync(join(output,"workers/default/worker.config.json"),JSON.stringify({name:"naukri247-preview"}));
  sealCandidate(data,output,SHA);
  const env={...context,NAUKRI247_RELEASE_SHA:SHA,NAUKRI247_PUBLIC_ORIGIN:"https://naukri247.tech",NAUKRI247_API_ORIGIN:"https://api.example.test",NAUKRI247_GATEWAY_KEY:"synthetic-gateway-for-tests-000000000",RUNNER_TEMP:temp,GITHUB_WORKSPACE:join(dir,"checkout")};
  let calls=0,probes=0;
  const call:NonNullable<Parameters<typeof approvedOperation>[2]>=(command,args,options)=>{
    calls++;assert.equal(probes,1);assert.ok(command.endsWith("node_modules/.bin/cf"));assert.deepEqual(args.slice(0,6),["deploy","--prebuilt","--mode","production","--no-provision","--secrets-file"]);
    const file=args[6]!;assert.ok(file.startsWith(temp));assert.equal(statSync(file).mode&0o077,0);
    const values=JSON.parse(readFileSync(file,"utf8"));assert.deepEqual(Object.keys(values).sort(),["NAUKRI247_API_ORIGIN","NAUKRI247_GATEWAY_KEY","NAUKRI247_PUBLIC_ORIGIN"]);
    assert.ok(!readFileSync(file,"utf8").includes(env.CLOUDFLARE_API_TOKEN));assert.equal(options.env.CLOUDFLARE_ACCOUNT_ID,"606d0096e033a770d2bf92ce8e4501b4");
    return {status:0,stdout:"Current Version ID: "+VERSION};
  };
  assert.equal(await approvedOperation(env,cwd,call,async()=>{probes++;return Response.json({sha:SHA,databaseReachable:true});}),VERSION);
  assert.equal(calls,1);assert.deepEqual(readdirSync(temp),[]);
  await assert.rejects(approvedOperation(env,cwd,()=>{throw new Error("must not upload");},async()=>Response.json({sha:"b".repeat(40),databaseReachable:true})),/API unavailable/);
  assert.deepEqual(readdirSync(temp),[]);
  writeFileSync(join(output,"workers/default/worker.config.json"),JSON.stringify({name:"other-worker"}));
  await assert.rejects(approvedOperation(env,cwd,call),/different account, Worker or mode/);assert.equal(calls,1);
});

test("manual runner refuses nonmanual contexts, missing secrets and injection inputs before subprocess or network",async()=>{
  const mutations=[{GITHUB_EVENT_NAME:"push"},{GITHUB_REF:"refs/heads/other"},{CLOUDFLARE_API_TOKEN:""},{NAUKRI247_RELEASE_SHA:"main"},{NAUKRI247_ROLLBACK_VERSION:"bad; command"},{NAUKRI247_RELEASE_SHA:SHA,NAUKRI247_ROLLBACK_VERSION:VERSION}];
  for(const values of mutations)await assert.rejects(approvedOperation({...context,...values},"/not-a-checkout",()=>{assert.fail("must not invoke");},async()=>{assert.fail("must not probe");}));
  await assert.rejects(approvedOperation({...context,NAUKRI247_RELEASE_SHA:SHA},"/not-a-checkout"),/binding secrets/);
});

test("manual rollback pins account, Worker and approved UUID, uses no bindings or health gate",async()=>{
  let calls=0;
  assert.equal(await approvedOperation({...context,NAUKRI247_ROLLBACK_VERSION:VERSION},"/checkout/web",(_command,args,options)=>{
    calls++;assert.deepEqual(args,["workers","deployments","create","--worker","naukri247-preview","--strategy","percentage","--versions",JSON.stringify([{version_id:VERSION,percentage:100}])]);
    assert.equal(options.env.CLOUDFLARE_ACCOUNT_ID,"606d0096e033a770d2bf92ce8e4501b4");return {status:0};
  },async()=>{assert.fail("rollback must not require health at the newer SHA");}),VERSION);assert.equal(calls,1);
});
