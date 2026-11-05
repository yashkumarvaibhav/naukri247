import { readFileSync, realpathSync, statSync } from "node:fs";
import { join, resolve } from "node:path";
import { spawnSync } from "node:child_process";
import { fileURLToPath, pathToFileURL } from "node:url";
import { releasePreview } from "./snapshot-guard.ts";
import { buildFiles } from "./release-candidate.ts";
export { releasePreview } from "./snapshot-guard.ts";

const webRoot = fileURLToPath(new URL("..", import.meta.url));
const repoRoot = resolve(webRoot,"..");
type ReleaseEnv={NAUKRI247_API_ORIGIN?:string;NAUKRI247_GATEWAY_KEY?:string;NAUKRI247_PUBLIC_ORIGIN?:string};
export async function apiReady(sha:string,env:ReleaseEnv,probe:typeof fetch=fetch):Promise<void>{
  if(!/^[a-f0-9]{40}$/.test(sha))throw new Error("Release refused: full audited SHA required");
  let origin:URL;
  try{origin=new URL(env.NAUKRI247_API_ORIGIN||"");}catch{throw new Error("Release refused: API origin required");}
  if(typeof env.NAUKRI247_GATEWAY_KEY!=="string"||origin.protocol!=="https:"||origin.origin!==env.NAUKRI247_API_ORIGIN||origin.username||origin.password||
      env.NAUKRI247_PUBLIC_ORIGIN!=="https://naukri247.tech"||(env.NAUKRI247_GATEWAY_KEY||"").length<32)
    throw new Error("Release refused: canonical HTTPS API and Worker secret configuration required");
  try{
    const response=await probe(new URL("/api/health",origin),{headers:{"X-Naukri247-Gateway":env.NAUKRI247_GATEWAY_KEY!},redirect:"error",cache:"no-store",signal:AbortSignal.timeout(5000)});
    const health=await response.json() as Record<string,unknown>;
    if(response.status!==200||health.sha!==sha||health.databaseReachable!==true||Object.keys(health).sort().join(",")!=="databaseReachable,sha")throw new Error();
  }catch{throw new Error("Release refused: API unavailable, unhealthy or different SHA");}
}
export function deployedVersion(output:string):string{
  const version=/(?:Current\s+)?Version ID:\s*([a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12})/i.exec(output)?.[1];
  if(!version)throw new Error("Upload finished but no Worker version ID was returned; inspect deployments before retrying");
  return version;
}
export async function releaseProduction(dataDir:string,outputDir:string,sha:string,env:ReleaseEnv,upload:()=>string,probe:typeof fetch=fetch):Promise<string>{
  releasePreview(dataDir,()=>{});
  const candidate=JSON.parse(readFileSync(join(dataDir,"release-candidate.json"),"utf8")) as {sha:string;files:Record<string,string>};
  if(candidate.sha!==sha||JSON.stringify(candidate.files)!==JSON.stringify(buildFiles(outputDir)))throw new Error("Release refused: SHA or prebuilt output differs from Actions candidate");
  await apiReady(sha,env,probe);
  const version=deployedVersion(upload());
  console.log(`Released SHA ${sha}; deployed Worker version ID: ${version}`);
  return version;
}
if(process.argv[1]&&pathToFileURL(resolve(process.argv[1])).href===import.meta.url){
  try{
    if(process.argv.length!==2)throw new Error("This release command does not accept override arguments");
    const requestedSecrets=process.env.NAUKRI247_WORKER_SECRETS_FILE;
    if(!requestedSecrets||!requestedSecrets.startsWith("/"))throw new Error("Use an absolute Worker secrets JSON file outside the repository");
    const secrets=realpathSync(requestedSecrets);
    if(secrets===repoRoot||secrets.startsWith(repoRoot+"/")||(statSync(secrets).mode&0o077)!==0)throw new Error("Worker secrets must be private (0600) and outside the repository");
    let env:ReleaseEnv;
    try{
      env=JSON.parse(readFileSync(secrets,"utf8")) as ReleaseEnv;
      if(Object.keys(env).sort().join(",")!=="NAUKRI247_API_ORIGIN,NAUKRI247_GATEWAY_KEY,NAUKRI247_PUBLIC_ORIGIN")throw new Error();
    }catch{throw new Error("Worker secrets file must be valid JSON containing exactly the three Worker binding names");}
    await releaseProduction(resolve(webRoot,"data"),resolve(webRoot,".cloudflare/output/v0"),process.env.NAUKRI247_RELEASE_SHA||"",env,()=>{
      const result=spawnSync("cf",["deploy","--prebuilt","--mode","production","--no-provision","--secrets-file",secrets],{cwd:webRoot,encoding:"utf8",maxBuffer:2*1024*1024});
      if(result.error||result.status!==0)throw new Error("Worker upload failed; inspect Cloudflare deployment state before retrying");
      return result.stdout+"\n"+result.stderr;
    });
  }catch(error){console.error(error instanceof Error?error.message:"Release refused");process.exitCode=1;}
}
