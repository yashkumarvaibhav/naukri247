import assert from "node:assert/strict";
import test from "node:test";
import { COMMANDS, checkCommands, describe, missingFlags } from "../scripts/check-cf-flags.ts";

test("flag check covers exactly the subcommands and flags the approved runner passes",()=>{
  assert.deepEqual(COMMANDS,[
    {name:"release",command:["deploy"],flags:["--prebuilt","--mode","--no-provision","--secrets-file"]},
    {name:"rollback",command:["workers","deployments","create"],flags:["--worker","--strategy","--versions"]},
  ]);
  assert.throws(()=>describe("bad",["--only-flags"]),/no plain subcommand/);
});

test("missing flags are whole-option matches, not prefixes",()=>{
  const help="Usage: cf deploy [options]\n  --prebuilt        Upload prebuilt output\n  --model <m>\n  --mode=<mode>\n  --no-provision-x\n  -s, --secrets-file <path>";
  assert.deepEqual(missingFlags(help,["--prebuilt","--mode","--no-provision","--secrets-file"]),["--no-provision"]);
  assert.deepEqual(missingFlags("--modelling",["--mode"]),["--mode"]);
  assert.deepEqual(missingFlags("",["--worker"]),["--worker"]);
});

test("check fails on missing flags, failed help, empty help or top-level help fallback",()=>{
  const helps:Record<string,string>={
    "--help":"cf <command>\n  deploy\n  workers",
    "deploy --help":"cf deploy\n  --prebuilt --mode <m> --no-provision --secrets-file <f>",
    "workers deployments create --help":"cf workers deployments create\n  --worker <w> --strategy <s> --versions <json>",
  };
  const run=(overrides:Record<string,{status:number|null;stdout?:string}>={})=>(args:string[])=>overrides[args.join(" ")]??{status:0,stdout:helps[args.join(" ")]??""};
  assert.deepEqual(checkCommands(run()),[]);
  assert.match(checkCommands(run({"deploy --help":{status:0,stdout:"cf deploy --prebuilt --mode --secrets-file"}})).join("\n"),/release: .*lacks --no-provision/);
  assert.match(checkCommands(run({"workers deployments create --help":{status:0,stdout:"cf workers deployments create --worker --versions"}})).join("\n"),/rollback: .*lacks --strategy/);
  assert.match(checkCommands(run({"deploy --help":{status:1,stdout:"unknown command"}})).join("\n"),/release: .*failed \(status 1\)/);
  assert.match(checkCommands(run({"deploy --help":{status:0,stdout:"  "}})).join("\n"),/release: .*failed/);
  assert.match(checkCommands(run({"workers deployments create --help":{status:0,stdout:helps["--help"]!}})).join("\n"),/rollback: .*top-level help/);
  assert.match(checkCommands(()=>({status:null,error:new Error("ENOENT")})).join("\n"),/release: .*failed/);
});
