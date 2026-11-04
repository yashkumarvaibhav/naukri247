import { cloudflare } from "@cloudflare/vite-plugin";
import { defineConfig } from "vite";
// @ts-ignore
import fs from "node:fs";
// @ts-ignore
import path from "node:path";
// @ts-ignore
import { fileURLToPath } from "node:url";

// @ts-ignore
const dir = path.dirname(fileURLToPath(import.meta.url));
let resendKey = (typeof process !== "undefined" && process.env?.RESEND_API_KEY) || "";
if (!resendKey) {
  try {
    const envFile = path.resolve(dir, "../config/resend.env");
    if (fs.existsSync(envFile)) {
      const match = fs.readFileSync(envFile, "utf-8").match(/RESEND_API_KEY=([^\s]+)/);
      if (match) resendKey = match[1];
    }
  } catch {}
}

export default defineConfig({
  plugins: [cloudflare()],
  define: {
    "process.env.RESEND_API_KEY": JSON.stringify(resendKey),
    "__RESEND_KEY__": JSON.stringify(resendKey),
  },
  build: { sourcemap: false },
});
