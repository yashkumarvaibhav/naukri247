// Only static test locations go into Actions annotations. Never copy response bodies.
import { basename } from "node:path";

export default async function* locations(events) {
  for await (const { type, data } of events) {
    if (type !== "test:fail") continue;
    const file = basename(data.file ?? "");
    if (!/^[\w.-]+\.test\.ts$/.test(file)) continue;
    const cause = data.details?.error?.cause;
    const line = cause?.stack?.split("\n").find(s => s.includes("/" + file + ":"))?.match(/:(\d+):\d+\)?$/)?.[1];
    const failure = String(cause?.code ?? cause?.name ?? "failure").replace(/[^a-z0-9_]/gi, "");
    yield "::error file=web/src/" + file + ",line=" + (line ?? data.line ?? 1) +
      "::Unit " + failure + " in test at line " + (data.line ?? 1) + "\n";
  }
}
