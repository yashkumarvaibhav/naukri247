import { test } from "node:test";
import assert from "node:assert/strict";
import { forwardAccount } from "./accounts.ts";

test("only profile PUT receives a 256 KiB body budget; auth stays at 8 KiB", async () => {
  const env={NAUKRI247_API_ORIGIN:"https://api.test"};let calls=0;
  const upstream:typeof fetch=async (_url,init)=>{calls++;assert.ok((init?.body as Uint8Array).length>8192);return Response.json({version:1});};
  const request=(path:string,bytes:number,method="PUT")=>new Request("https://naukri247.tech"+path,{method,body:"x".repeat(bytes)});
  assert.equal((await forwardAccount(request("/api/profile",12000),env,upstream)).status,200);
  assert.equal((await forwardAccount(request("/api/profile",262145),env,upstream)).status,413);
  assert.equal((await forwardAccount(request("/api/auth/signup/credentials",8193,"POST"),env,upstream)).status,413);
  assert.equal((await forwardAccount(request("/api/profile/catalog",12000),env,upstream)).status,404);assert.equal(calls,1);
});

import { handleRequest } from "./http.ts";
test("privacy is public without snapshot, account calls or individual job data",async()=>{
  let calls=0;
  const response=await handleRequest(new Request("https://naukri247.tech/privacy"),{ok:false,reason:"missing"} as Parameters<typeof handleRequest>[1],{},async()=>{calls++;throw new Error("offline");});
  const html=await response.text();assert.equal(response.status,200);assert.equal(calls,0);
  for(const value of ["Hong Kong","Resend","Google","privacy@naukri247.tech","do not sell","7 days","encrypted nightly backups","account and profile records","kept in Cloudflare R2 in Asia-Pacific","up to about 8 weeks (14 daily + 8 weekly copies)","A bucket rule deletes anything older than 70 days.","Removed records can remain in these encrypted backups until they age out."])assert.ok(html.includes(value));
  assert.doesNotMatch(html, /does not accept résumé|Separate R2 backups|backups are a later step|kept on the API server/);
  for (const value of ["in memory on the API server", "No imported profile is saved until you confirm it", "a private copy in Cloudflare R2 in Asia-Pacific only when private storage is configured", "off by default", "without extracted text", "delete a retained copy"]) assert.ok(html.includes(value));
  assert.ok(html.includes('href="/privacy"'));assert.ok(!html.includes("fonts.googleapis.com"));assert.ok(!html.includes("fonts.gstatic.com"));assert.ok(response.headers.get("content-security-policy")?.includes("font-src 'self'"));assert.ok(!html.includes("example.com/jobs/paypal"));
});

test("only the exact resume POST has the 2 MiB budget; neighboring routes retain their caps",async()=>{const env={NAUKRI247_API_ORIGIN:"https://api.test"};let calls=0;const upstream:typeof fetch=async()=>{calls++;return Response.json({});};const req=(path:string,size:number,method="POST")=>new Request("https://naukri247.tech"+path,{method,body:new Uint8Array(size)});assert.equal((await forwardAccount(req("/api/profile/resume",2097152),env,upstream)).status,200);assert.equal((await forwardAccount(req("/api/profile/resume?saveVersion=1",2097153),env,upstream)).status,413);assert.equal((await forwardAccount(req("/api/auth/password",8193),env,upstream)).status,413);assert.equal((await forwardAccount(req("/api/profile",262145,"PUT"),env,upstream)).status,413);assert.equal((await forwardAccount(req("/api/profile/resume/",20000),env,upstream)).status,404);assert.equal(calls,1);});

import { resumeReviewSummary } from "./profile.ts";

test("resume review with no empty sections asks for review without mentioning Empty", () => {
  const sections = {summary:"Found", education:"Check this", experience:"Check this", projects:"Check this", skills:"Found", achievements:"Check this", certifications:"Check this", publications:"Check this"};
  assert.equal(resumeReviewSummary(sections), "We filled all 8 sections. Check each one before saving.");
});

test("resume review names the empty section count, including singular", () => {
  const sections = {summary:"Found", education:"Check this", experience:"Check this", projects:"Check this", skills:"Found", achievements:"Empty", certifications:"Empty", publications:"Empty"};
  assert.equal(resumeReviewSummary(sections), "We filled 5 of 8 sections. 3 sections are marked Empty and need your help.");
  sections.achievements="Check this"; sections.certifications="Check this";
  assert.equal(resumeReviewSummary(sections), "We filled 7 of 8 sections. 1 section is marked Empty and needs your help.");
});
