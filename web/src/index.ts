import fonts from "virtual:naukri247/fonts";
import { fontResponse } from "./fonts.ts";
import metaJson from "virtual:naukri247/meta";
import snapshotJson from "virtual:naukri247/snapshot";
import { handleRequest, renderFailure, type WorkerEnv } from "./http.ts";
import { loadPreview } from "./snapshot.ts";

const loaded = loadPreview(snapshotJson, metaJson);

export default {
  async fetch(request: Request, env: WorkerEnv): Promise<Response> {
    const path = new URL(request.url).pathname;
    const logPath = path.startsWith("/jobs/") ? "/jobs/:id"
      : path.startsWith("/api/tracker") ? "/api/tracker"
      : path.startsWith("/api/profile/resume") ? "/api/profile/resume" : path;
    const started = Date.now();
    try {
      const response = fontResponse(request, fonts) ?? await handleRequest(request, loaded, env);
      console.log(JSON.stringify({
        event: "request",
        method: request.method,
        path: logPath,
        status: response.status,
        ms: Date.now() - started,
      }));
      return response;
    } catch {
      console.error(JSON.stringify({
        event: "request_failed",
        method: request.method,
        path: logPath,
        ms: Date.now() - started,
      }));
      return renderFailure();
    }
  },
} satisfies ExportedHandler<WorkerEnv>;
