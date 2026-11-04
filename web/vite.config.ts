import { cloudflare } from "@cloudflare/vite-plugin";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [cloudflare()],
  define: {
    "process.env.RESEND_API_KEY": JSON.stringify(process.env.RESEND_API_KEY || ""),
  },
  build: { sourcemap: false },
});
