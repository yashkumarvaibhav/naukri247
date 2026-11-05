import fonts from "virtual:naukri247/fonts";
import { fontResponse } from "./fonts.ts";
import metaJson from "virtual:naukri247/meta";
import snapshotJson from "virtual:naukri247/snapshot";
import { handleRequest, renderFailure } from "./http.ts";
import { loadPreview } from "./snapshot.ts";

const loaded = loadPreview(snapshotJson, metaJson);

export default {
  async fetch(request: Request, env: import("./accounts.ts").AccountEnv): Promise<Response> {
    const path = new URL(request.url).pathname;
    const started = Date.now();
    try {
      const response = fontResponse(request, fonts) ?? await handleRequest(request, loaded, env);
      console.log(JSON.stringify({
        event: "request",
        method: request.method,
        path: path.startsWith("/api/profile/resume") ? "/api/profile/resume" : path,
        status: response.status,
        ms: Date.now() - started,
      }));
      return response;
    } catch {
      console.error(JSON.stringify({
        event: "request_failed",
        method: request.method,
        path: path.startsWith("/api/profile/resume") ? "/api/profile/resume" : path,
        ms: Date.now() - started,
      }));
      return renderFailure();
    }
  },
} satisfies ExportedHandler<import("./accounts.ts").AccountEnv>;
