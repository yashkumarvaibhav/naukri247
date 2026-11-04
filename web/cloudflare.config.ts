import { defineConfig } from "cf/config";

// Preview worker only. No route on naukri247.tech — DNS stays for a later review.
export default defineConfig({
  accountId: "606d0096e033a770d2bf92ce8e4501b4",
  worker: {
    name: "naukri247-preview",
    compatibilityDate: "2026-11-04",
    compatibilityFlags: ["nodejs_compat"],
    entrypoint: "./src/index.ts",
    workersDev: true,
    previewUrls: true,
    observability: {
      enabled: true,
      headSamplingRate: 1,
      redactQueryString: true,
      logs: { enabled: true, headSamplingRate: 1 },
      traces: { enabled: true, headSamplingRate: 1 },
    },
  },
});
