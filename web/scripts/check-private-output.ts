import { readdir, readFile } from "node:fs/promises";
import { join, relative } from "node:path";
import { verifyBuildInput } from "./build-snapshot.ts";

verifyBuildInput("data", process.argv.includes("--release"));

const root = ".cloudflare/output/v0";
async function files(path: string): Promise<string[]> {
  const entries = await readdir(path, { withFileTypes: true });
  const nested = await Promise.all(entries.map((entry) => entry.isDirectory() ? files(join(path, entry.name)) : [join(path, entry.name)]));
  return nested.flat();
}
const output = await files(root);
const publicFiles = output.map((path) => relative(root, path)).filter((path) => path !== "config.json" && !path.startsWith("workers/"));
if (publicFiles.length !== 0) throw new Error("Unexpected public build assets: review before exposing job data");
const config = await readFile(join(root, "config.json"), "utf8");
const snapshot = JSON.parse(await readFile("data/preview-snapshot.json", "utf8")) as { jobs: { id: string }[] };
if (snapshot.jobs.some((job) => config.includes(JSON.stringify(job.id)))) throw new Error("Individual job data leaked into public build metadata");
console.log(JSON.stringify({ check: "private-job-output", publicAssetFiles: publicFiles.length, workerFiles: output.length - 1 }));
