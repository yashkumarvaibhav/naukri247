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
