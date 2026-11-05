/**
 * CI-only, credential-free check that every flag approved-release.ts / release-preview.ts pass (via cf-args.ts) to the locked cf CLI exists in that
 * CLI's own help for the exact subcommand. Run after `npm ci --ignore-scripts`; never needs a Cloudflare login.
 */
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { deployArgs, rollbackArgs } from "./cf-args.ts";

export type CfCommand={name:string;command:string[];flags:string[]};

/** Splits an argument list into its leading subcommand words and its `--flags` (values dropped). */
export function describe(name:string,args:string[]):CfCommand{
  const first=args.findIndex(arg=>arg.startsWith("-"));
  const command=first<0?args:args.slice(0,first);
  if(command.length===0||command.some(word=>!/^[a-z][a-z-]*$/.test(word)))throw new Error(`${name}: no plain subcommand`);
  return {name,command,flags:args.filter(arg=>arg.startsWith("--"))};
}

const escape=(text:string)=>text.replace(/[.*+?^${}()|[\]\\]/g,"\\$&");
/** Flags absent from help text as whole options (`--mode` does not match `--model` or `--mode-x`). */
export function missingFlags(help:string,flags:string[]):string[]{
  return flags.filter(flag=>!new RegExp(`(^|[^A-Za-z0-9-])${escape(flag)}(?![A-Za-z0-9-])`,"m").test(help));
}

export const COMMANDS:CfCommand[]=[
  describe("release",deployArgs("/runner-temp/worker.json")),
  describe("rollback",rollbackArgs("00000000-0000-0000-0000-000000000000")),
];

type Run=(args:string[])=>{status:number|null;stdout?:string;stderr?:string;error?:unknown};

/** Returns failure messages; empty means every flag was found in the matching subcommand's help. */
export function checkCommands(run:Run,commands:CfCommand[]=COMMANDS):string[]{
  const failures:string[]=[];
  const top=run(["--help"]);
  const topHelp=(top.stdout||"")+(top.stderr||"");
  for(const {name,command,flags} of commands){
    const result=run([...command,"--help"]);
    const help=(result.stdout||"")+(result.stderr||"");
    if(result.error||result.status!==0||!help.trim()){failures.push(`${name}: cf ${command.join(" ")} --help failed (status ${result.status})`);continue;}
    if(help.trim()===topHelp.trim()){failures.push(`${name}: cf ${command.join(" ")} --help printed the top-level help, not the subcommand's`);continue;}
    const missing=missingFlags(help,flags);
    if(missing.length)failures.push(`${name}: cf ${command.join(" ")} lacks ${missing.join(", ")}`);
    else console.log(`ok ${name}: cf ${command.join(" ")} accepts ${flags.join(" ")}`);
  }
  return failures;
}

if(process.argv[1]&&pathToFileURL(resolve(process.argv[1])).href===import.meta.url){
  if(Object.keys(process.env).some(key=>key.startsWith("CLOUDFLARE_")))throw new Error("Run without Cloudflare credentials or account settings");
  const cf=resolve(process.cwd(),"node_modules/.bin/cf");
  const home=mkdtempSync(join(tmpdir(),"naukri247-cf-help-"));
  try{
    // Empty HOME/config and working directory: help must come from the locked CLI alone, with no login or project.
    const env={PATH:process.env.PATH??"",HOME:home,XDG_CONFIG_HOME:home,CI:"true",NO_COLOR:"1"};
    const failures=checkCommands(args=>spawnSync(cf,args,{cwd:home,env,encoding:"utf8",timeout:60_000,maxBuffer:1024*1024}));
    for(const failure of failures)console.error(failure);
    if(failures.length){
      for(const {command} of COMMANDS){const r=spawnSync(cf,[...command,"--help"],{cwd:home,env,encoding:"utf8",timeout:60_000});console.error(`--- cf ${command.join(" ")} --help ---\n`+((r.stdout||"")+(r.stderr||"")).split("\n").slice(0,60).join("\n"));}
      process.exitCode=1;
    }
  }finally{rmSync(home,{recursive:true,force:true});}
}
