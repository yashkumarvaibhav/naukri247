/** Manual Actions entry point only. CI injects fake transport/process functions in its tests. */
import { mkdtempSync, readFileSync, rmSync, writeFileSync, realpathSync } from "node:fs";
import { isAbsolute, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { spawnSync } from "node:child_process";
import { releaseProduction } from "./release-preview.ts";

const ACCOUNT="606d0096e033a770d2bf92ce8e4501b4";
const WORKER="naukri247-preview";
const REPOSITORY="yashkumarvaibhav/naukri247";
const OWNER="yashkumarvaibhav";
/** Exact cf CLI argument lists. CI checks every flag here against the locked CLI's own help (check-cf-flags.ts). */
export const deployArgs=(secretsFile:string)=>["deploy","--prebuilt","--mode","production","--no-provision","--secrets-file",secretsFile];
export const rollbackArgs=(version:string)=>["workers","deployments","create","--worker",WORKER,"--strategy","percentage","--versions",JSON.stringify([{version_id:version,percentage:100}])];
/** Same owner-only gate as ops/release_policy.py, repeated here before any secret is read. */
export function requireOwnerManualRun(env:NodeJS.ProcessEnv):void{
  if(env.GITHUB_ACTIONS!=="true"||env.GITHUB_REPOSITORY!==REPOSITORY||env.GITHUB_EVENT_NAME!=="workflow_dispatch"||env.GITHUB_REF!=="refs/heads/main")throw new Error("Production requires a manual main-branch Actions run");
  if(env.GITHUB_ACTOR!==OWNER||env.GITHUB_TRIGGERING_ACTOR!==OWNER)throw new Error("Only the owner may start or re-run a production run");
}
type Invocation=(command:string,args:string[],options:{cwd:string;env:NodeJS.ProcessEnv;encoding:"utf8";maxBuffer:number})=>{status:number|null;stdout?:string;stderr?:string;error?:unknown};
const invoke:Invocation=(command,args,options)=>spawnSync(command,args,options);

export async function approvedOperation(env:NodeJS.ProcessEnv,cwd:string,call:Invocation=invoke,probe:typeof fetch=fetch):Promise<string>{
  requireOwnerManualRun(env);
  if(!env.CLOUDFLARE_API_TOKEN?.trim())throw new Error("Repository Cloudflare token secret missing");
  const sha=env.NAUKRI247_RELEASE_SHA,version=env.NAUKRI247_ROLLBACK_VERSION;
  if((!!sha)===(!!version))throw new Error("Exactly one release SHA or rollback version is required");
  const options={cwd,env:{...env,CLOUDFLARE_ACCOUNT_ID:ACCOUNT},encoding:"utf8" as const,maxBuffer:2*1024*1024};
  const cf=resolve(cwd,"node_modules/.bin/cf");
  if(version){
    if(!/^[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}$/.test(version))throw new Error("Rollback requires a version UUID");
    const result=call(cf,rollbackArgs(version),options);
    if(result.error||result.status!==0)throw new Error("Worker rollback failed; inspect deployment state before retrying");
    console.log(`Rolled back ${WORKER}; deployed Worker version ID: ${version}`);
    return version;
  }
  if(!sha||!/^[a-f0-9]{40}$/.test(sha))throw new Error("Release requires the full audited SHA");
  const bindings={NAUKRI247_PUBLIC_ORIGIN:env.NAUKRI247_PUBLIC_ORIGIN,NAUKRI247_API_ORIGIN:env.NAUKRI247_API_ORIGIN,NAUKRI247_GATEWAY_KEY:env.NAUKRI247_GATEWAY_KEY};
  if(Object.values(bindings).some(value=>!value?.trim()))throw new Error("Three repository Worker binding secrets are required");
  const outputDir=join(cwd,".cloudflare/output/v0");
  // The CLI version pinned in package-lock uses worker.config.json. The artifact remains unmodified.
  const root=JSON.parse(readFileSync(join(outputDir,"config.json"),"utf8")) as {accountId:string;buildContext:{mode:string;isPreview:boolean}};
  const worker=JSON.parse(readFileSync(join(outputDir,"workers/default/worker.config.json"),"utf8")) as {name:string};
  if(root.accountId!==ACCOUNT||root.buildContext.mode!=="production"||root.buildContext.isPreview!==false||worker.name!==WORKER)throw new Error("Release artifact targets a different account, Worker or mode");
  if(!env.RUNNER_TEMP||!isAbsolute(env.RUNNER_TEMP)||!env.GITHUB_WORKSPACE)throw new Error("Actions temporary directory required");
  const temp=realpathSync(env.RUNNER_TEMP),workspace=realpathSync(env.GITHUB_WORKSPACE);
  if(temp===workspace||temp.startsWith(workspace+"/"))throw new Error("Secret file must stay outside the checkout");
  const privateDir=mkdtempSync(join(temp,"naukri247-worker-secrets-"));
  const secrets=join(privateDir,"worker.json");
  try{
    writeFileSync(secrets,JSON.stringify(bindings),{mode:0o600});
    return await releaseProduction(join(cwd,"data"),outputDir,sha,bindings,()=>{
      const result=call(cf,deployArgs(secrets),options);
      if(result.error||result.status!==0)throw new Error("Worker upload failed; inspect deployment state before retrying");
      return (result.stdout||"")+"\n"+(result.stderr||"");
    },probe);
  }finally{rmSync(privateDir,{recursive:true,force:true});}
}

if(process.argv[1]&&pathToFileURL(resolve(process.argv[1])).href===import.meta.url){
  try{await approvedOperation(process.env,process.cwd());}
  catch{console.error("Production operation refused or failed; inspect the public preflight result and deployment state. No credentials logged.");process.exitCode=1;}
}
