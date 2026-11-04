import metaJson from "../data/snapshot-meta.json";
import snapshotJson from "../data/preview-snapshot.json";
import { handleRequest, renderFailure } from "./http.ts";
import { loadPreview } from "./snapshot.ts";

const loaded = loadPreview(snapshotJson, metaJson);

export default {
  async fetch(request: Request, env: import("./accounts.ts").AccountEnv): Promise<Response> {
    const path = new URL(request.url).pathname;
    const started = Date.now();
    try {
      const response = await handleRequest(request, loaded, env);
      console.log(JSON.stringify({
        event: "request",
        method: request.method,
        path,
        status: response.status,
        ms: Date.now() - started,
      }));
      return response;
    } catch {
      console.error(JSON.stringify({
        event: "request_failed",
        method: request.method,
        path,
        ms: Date.now() - started,
      }));
      return renderFailure();
    }
  },
} satisfies ExportedHandler<import("./accounts.ts").AccountEnv>;
