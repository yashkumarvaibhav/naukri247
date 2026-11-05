import { createHash } from "node:crypto";
import { lstatSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { releasePreview } from "./snapshot-guard.ts";

export function buildFiles(root: string, relative = ""): Record<string,string> {
  const entries:Record<string,string>={};
  for(const name of readdirSync(join(root,relative)).sort()){
    const path=join(relative,name);const stat=lstatSync(join(root,path));
    if(stat.isSymbolicLink())throw new Error("Release refused: symbolic link in build output");
    if(stat.isDirectory())Object.assign(entries,buildFiles(root,path));
    else if(stat.isFile())entries[path]=createHash("sha256").update(readFileSync(join(root,path))).digest("hex");
    else throw new Error("Release refused: unexpected build entry");
  }
  return entries;
}
export function sealCandidate(dataDir:string,outputDir:string,sha:string):void{
  if(!/^[a-f0-9]{40}$/.test(sha))throw new Error("Release refused: full git SHA required");
  releasePreview(dataDir,()=>{});
  const files=buildFiles(outputDir);
  if(!files["config.json"]||!Object.keys(files).some(p=>p.startsWith("workers/")))throw new Error("Release refused: incomplete Worker build");
  writeFileSync(join(dataDir,"release-candidate.json"),JSON.stringify({sha,files},null,2)+"\n");
}
if(process.argv[1]&&pathToFileURL(resolve(process.argv[1])).href===import.meta.url){
  if(process.env.GITHUB_ACTIONS!=="true")throw new Error("Candidates are sealed only in GitHub Actions");
  sealCandidate("data",".cloudflare/output/v0",process.env.GITHUB_SHA||"");
}
