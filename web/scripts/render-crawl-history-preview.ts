import { execFileSync } from "node:child_process";
import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { renderCrawlHistoryDocument } from "../src/crawl-history-panel.ts";

const root = fileURLToPath(new URL("../..", import.meta.url));
const directory = fileURLToPath(new URL("../fixtures/crawl-history/", import.meta.url));
const stdout = execFileSync("python3", [
  "ops/crawl_operations.py",
  "--reports",
  "ops/tests/fixtures/crawl-operations/example",
  "--limit",
  "24",
], { cwd: root, encoding: "utf8" });
mkdirSync(directory, { recursive: true });
writeFileSync(join(directory, "example-summary.json"), stdout);
writeFileSync(join(directory, "example-preview.html"), renderCrawlHistoryDocument(JSON.parse(stdout)));
console.log("wrote web/fixtures/crawl-history/example-summary.json and example-preview.html");
