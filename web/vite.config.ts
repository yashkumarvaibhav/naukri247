import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { cloudflare } from "@cloudflare/vite-plugin";
import { defineConfig } from "vite";

const privateInputs: Record<string, string> = {
  "virtual:naukri247/snapshot": "data/preview-snapshot.json",
  "virtual:naukri247/meta": "data/snapshot-meta.json",
};
export default defineConfig({
  publicDir: false,
  server: { fs: { deny: ["**/.git/**", "**/.env", "**/.env.*", "**/.dev.vars*", "**/*.{crt,pem,key}", "**/data/**", "**/fixtures/**"] } },
  plugins: [
    {
      name: "naukri247-private-snapshot",
      resolveId(id) { return Object.hasOwn(privateInputs, id) ? "\0" + id : null; },
      async load(id) {
        const file = Object.hasOwn(privateInputs, id.slice(1)) ? privateInputs[id.slice(1)] : undefined;
        if (!id.startsWith("\0") || !file) return null;
        if (this.environment.name !== "ssr") throw new Error("Snapshot data is private to the Worker");
        const path = resolve(process.cwd(), file); this.addWatchFile(path);
        return "export default " + JSON.stringify(JSON.parse(await readFile(path, "utf8"))) + ";";
      },
    },
    cloudflare(),
  ],
  build: { sourcemap: false },
});
