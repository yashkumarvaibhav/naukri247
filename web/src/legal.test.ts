import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { TERMS, TERMS_VERSION, PRIVACY_ADDITIONS, PRIVACY_VERSION } from "./legal.ts";

test("D-174 rendered text matches approved documents and server version dates", () => {
  const approved = (file: string) => readFileSync(new URL("../../docs/legal/" + file + ".md", import.meta.url), "utf8");
  const text = (html: string) => html.replace(/<[^>]*>/g, " ").replace(/\s+/g, " ").trim();
  const markdown = (value: string) => text(value.replaceAll("**", "").replace(/^- /gm, "").replace(/^\|---.*$/gm, "").replaceAll("|", " "));
  assert.equal(text(TERMS), markdown(approved("terms-of-use").split("\n---\n")[1]!.replace("[publish date]", TERMS_VERSION)));
  const additions = approved("privacy-additions");
  assert.equal(text(PRIVACY_ADDITIONS), markdown(additions.slice(additions.indexOf("**Who is responsible"))));
  const api = readFileSync(new URL("../../api/src/main/java/tech/naukri247/accounts/Consent.java", import.meta.url), "utf8");
  assert.ok(api.includes('TERMS = LocalDate.parse("' + TERMS_VERSION + '")'));
  assert.ok(api.includes('PRIVACY = LocalDate.parse("' + PRIVACY_VERSION + '")'));
});
