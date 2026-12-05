import assert from "node:assert/strict";
import { createHash, createPublicKey, generateKeyPairSync, verify } from "node:crypto";
import { readFileSync } from "node:fs";
import { stripTypeScriptTypes } from "node:module";
import test from "node:test";
import { Miniflare } from "miniflare";
import { handleRequest } from "./http.ts";

const directory = "https://naukri247.tech/.well-known/http-message-signatures-directory";
const contentType = "application/http-message-signatures-directory+json";
const snapshot = { ok: false } as const;
const unixTime = 1735689600;
// Generated in memory for tests only.
const testKey = generateKeyPairSync("ed25519");
const pem = testKey.privateKey.export({ type: "pkcs8", format: "pem" }).toString();
const { x } = testKey.publicKey.export({ format: "jwk" });
const jwk = { crv: "Ed25519", kty: "OKP", x };
const keyId = createHash("sha256").update(JSON.stringify(jwk)).digest("base64url");

async function request(method: string, secret?: string) {
  return handleRequest(new Request(directory, {
    method,
    headers: { cookie: "__Host-naukri247_session=fixture" },
  }), snapshot, { NAUKRI247_WBA_PRIVATE_KEY: secret },
  async () => { assert.fail("public key directory must not call the API"); }, undefined, () => unixTime * 1000);
}

function verifyDirectorySignature(headers: Headers, body: string) {
  const digest = `sha-256=:${createHash("sha256").update(body).digest("base64")}:`;
  assert.equal(headers.get("Content-Digest"), digest);
  const params = `("@authority";req "content-digest");created=${unixTime};expires=${unixTime + 60};keyid="${keyId}";alg="ed25519";tag="http-message-signatures-directory"`;
  assert.equal(headers.get("Signature-Input"), `sig1=${params}`);
  const match = /^sig1=:([A-Za-z0-9+/=]+):$/.exec(headers.get("Signature") ?? "");
  assert.ok(match);
  const signature = Buffer.from(match[1]!, "base64");
  const publicKey = createPublicKey({ key: jwk, format: "jwk" });
  const base = Buffer.from(`"@authority";req: naukri247.tech\n"content-digest": ${digest}\n"@signature-params": ${params}`);
  assert.ok(verify(null, base, publicKey, signature));
  assert.ok(!verify(null, Buffer.from(base.toString().replace("naukri247.tech", "mirror.example")), publicKey, signature));
}

test("GET and HEAD serve the signed public directory without authenticating", async () => {
  for (const method of ["GET", "HEAD"]) {
    const response = await request(method, pem);
    assert.equal(response.status, 200);
    assert.equal(response.headers.get("content-type"), contentType);
    assert.equal(response.headers.get("cache-control"), "public, max-age=0, no-store, no-transform");
    assert.equal(response.headers.get("set-cookie"), null);
    const body = await response.text();
    verifyDirectorySignature(response.headers, body);
    if (method === "GET") assert.deepEqual(JSON.parse(body), { keys: [jwk] });
    else assert.equal(body, "");
  }
});

test("missing, malformed or wrong-algorithm keys leave a quiet 404", async () => {
  const wrongAlgorithm = generateKeyPairSync("x25519").privateKey.export({ type: "pkcs8", format: "pem" }).toString();
  for (const secret of [undefined, "", "invalid test key", wrongAlgorithm]) {
    for (const method of ["GET", "HEAD"]) {
      const response = await request(method, secret);
      assert.equal(response.status, 404);
      assert.equal(response.headers.get("cache-control"), "no-store");
      assert.equal(response.headers.get("signature"), null);
      assert.equal(await response.text(), "");
    }
  }
  assert.equal((await request("POST", pem)).status, 404);
});

test("workerd produces a directory signature an independent Node verifier accepts", async t => {
  // Use the Vite plugin's locked Miniflare and the real directory handler.
  const source = readFileSync(new URL("./web-bot-auth.ts", import.meta.url), "utf8");
  const entrypoint = `
    import { webBotKeyDirectory } from "./directory.mjs";
    export default {
      fetch(request, env) {
        return webBotKeyDirectory(new URL(request.url), request.method, env.TEST_KEY, () => ${unixTime * 1000});
      }
    };`;
  const worker = new Miniflare({
    cf: false,
    workers: [{
      config: {
        name: "naukri247-wba-test",
        compatibilityDate: "2026-11-04",
        manifest: {
          mainModule: "entrypoint.mjs",
          modules: {
            "entrypoint.mjs": { type: "esm", contents: entrypoint },
            "directory.mjs": { type: "esm", contents: stripTypeScriptTypes(source) },
          },
        },
        env: { TEST_KEY: { type: "text", value: pem } },
      },
    }],
  });
  t.after(() => worker.dispose());
  for (const method of ["GET", "HEAD"]) {
    const response = await worker.dispatchFetch(directory, { method });
    assert.equal(response.status, 200);
    assert.equal(response.headers.get("content-type"), contentType);
    const body = await response.text();
    if (method === "GET") assert.deepEqual(JSON.parse(body), { keys: [jwk] });
    else assert.equal(body, "");
    verifyDirectorySignature(new Headers([...response.headers]), body);
  }
});
