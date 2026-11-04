import { cloudflare } from "@cloudflare/vite-plugin";
import { defineConfig } from "vite";

export default defineConfig({
  publicDir: false,
  server: { fs: { deny: ["**/.git/**", "**/.env", "**/.env.*", "**/.dev.vars*", "**/*.{crt,pem,key}", "**/data/**", "**/fixtures/**"] } },
  plugins: [cloudflare()],
  build: { sourcemap: false },
});
