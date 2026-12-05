import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { SNAPSHOT_FILE, verifyBuildInput } from "./scripts/build-snapshot.ts";
import { FONT_SOURCES } from "./src/fonts.ts";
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
      resolveId(id) { return id === "virtual:naukri247/fonts" || Object.hasOwn(privateInputs, id) ? "\0" + id : null; },
      async load(id) {
        if (id === "\0virtual:naukri247/fonts") {
          if (this.environment.name !== "ssr") throw new Error("Font assets are served by the Worker");
          const assets:Record<string,{body:string;type:string}>={};
          for(const [url,source]of Object.entries(FONT_SOURCES)){
            const path=resolve(process.cwd(),"node_modules",source);this.addWatchFile(path);
            assets[url]={body:(await readFile(path)).toString("base64"),type:"font/woff2"};
          }
          let licenses="Self-hosted brand fonts; SIL Open Font License. Distributed by Fontsource.\n\n";
          for(const name of ["@fontsource-variable/bricolage-grotesque","@fontsource-variable/dm-sans","@fontsource/dm-mono","@fontsource/instrument-serif"]){
            const path=resolve(process.cwd(),"node_modules",name,"LICENSE");this.addWatchFile(path);
            licenses+=name+"\n"+await readFile(path,"utf8")+"\n\n";
          }
          assets["/fonts/licenses.txt"]={body:Buffer.from(licenses).toString("base64"),type:"text/plain; charset=utf-8"};
          return "export default "+JSON.stringify(assets)+";";
        }
        const file = Object.hasOwn(privateInputs, id.slice(1)) ? privateInputs[id.slice(1)] : undefined;
        if (!id.startsWith("\0") || !file) return null;
        if (this.environment.name !== "ssr") throw new Error("Snapshot data is private to the Worker");
        const input = verifyBuildInput(resolve(process.cwd(), "data"), false);
        for (const path of Object.values(privateInputs)) this.addWatchFile(resolve(process.cwd(), path));
        const bytes = file.endsWith(SNAPSHOT_FILE) ? input.bytes : input.meta;
        return "export default " + JSON.stringify(JSON.parse(bytes.toString("utf8"))) + ";";
      },
    },
    cloudflare(),
  ],
  build: { sourcemap: false },
});
