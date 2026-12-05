import { mkdirSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { emptyInput, fixtureInput, SNAPSHOT_FILE, SNAPSHOT_META } from "./build-snapshot.ts";

const webRoot = fileURLToPath(new URL("..", import.meta.url));
const [mode, flag, path, ...extra] = process.argv.slice(2);
if ((mode !== "--empty" && mode !== "--fixture") ||
    (flag !== undefined && (flag !== "--out-dir" || !path || path.startsWith("--"))) || extra.length) {
  console.error("Use --empty or --fixture, with an optional --out-dir path");
  process.exit(1);
}
const outDir = path ? resolve(path) : resolve(webRoot, "data");
const { bytes, meta } = mode === "--empty" ? emptyInput() : fixtureInput(new Date().toISOString());
mkdirSync(outDir, { recursive: true });
writeFileSync(resolve(outDir, SNAPSHOT_FILE), bytes);
writeFileSync(resolve(outDir, SNAPSHOT_META), meta);
