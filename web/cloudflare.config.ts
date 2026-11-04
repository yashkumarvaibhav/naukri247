import { bindings, defineConfig } from "cf/config";

// Live preview on naukri247.tech. Email Routing MX/TXT and Resend records stay as they are.
export default defineConfig({
  accountId: "606d0096e033a770d2bf92ce8e4501b4",
  worker: {
    name: "naukri247-preview",
    compatibilityDate: "2026-11-04",
    compatibilityFlags: ["nodejs_compat"],
    entrypoint: "./src/index.ts",
    env: {
      NAUKRI247_PUBLIC_ORIGIN: bindings.secret(),
      NAUKRI247_API_ORIGIN: bindings.secret(),
      NAUKRI247_GATEWAY_KEY: bindings.secret(),
    },
    workersDev: true,
    previewUrls: true,
    domains: ["naukri247.tech", "www.naukri247.tech"],
    observability: {
      enabled: true,
      headSamplingRate: 1,
      redactQueryString: true,
      logs: { enabled: true, headSamplingRate: 1 },
      traces: { enabled: true, headSamplingRate: 1 },
    },
  },
});
