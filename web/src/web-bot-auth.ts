export const BOT_ORIGIN = "https://naukri247.tech";
export const BOT_SIGNATURE_AGENT = `"${BOT_ORIGIN}"`;
export const KEY_DIRECTORY_PATH = "/.well-known/http-message-signatures-directory";
export const KEY_DIRECTORY_URL = BOT_ORIGIN + KEY_DIRECTORY_PATH;

const encoder = new TextEncoder();
const signatureLifetime = 60;

function base64(bytes: ArrayBuffer): string {
  return btoa(String.fromCharCode(...new Uint8Array(bytes)));
}

async function signedDirectory(url: URL, pem: string, method: string, now: () => number): Promise<Response> {
  const match = /^-----BEGIN PRIVATE KEY-----\r?\n([A-Za-z0-9+/=\r\n]+)\r?\n-----END PRIVATE KEY-----$/.exec(pem.trim());
  if (!match) throw new Error("Invalid key format");
  const der = Uint8Array.from(atob(match[1]!.replace(/[\r\n]/g, "")), char => char.charCodeAt(0));
  const key = await crypto.subtle.importKey("pkcs8", der, "Ed25519", true, ["sign"]);
  const { x } = await crypto.subtle.exportKey("jwk", key);
  if (!x || !/^[A-Za-z0-9_-]{43}$/.test(x)) throw new Error("Invalid public key");

  // The member order is part of the RFC 7638 thumbprint serialization.
  const jwk = { crv: "Ed25519", kty: "OKP", x };
  const thumbprint = await crypto.subtle.digest("SHA-256", encoder.encode(JSON.stringify(jwk)));
  const keyId = base64(thumbprint).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
  const body = method === "HEAD" ? null : JSON.stringify({ keys: [jwk] });
  const digest = await crypto.subtle.digest("SHA-256", encoder.encode(body ?? ""));
  const contentDigest = `sha-256=:${base64(digest)}:`;
  const created = Math.floor(now() / 1000);
  const component = '"@authority";req';
  const params = `(${component} "content-digest");created=${created};expires=${created + signatureLifetime};keyid="${keyId}";alg="ed25519";tag="http-message-signatures-directory"`;
  const signatureBase = `${component}: ${url.host}\n"content-digest": ${contentDigest}\n"@signature-params": ${params}`;
  const signature = await crypto.subtle.sign("Ed25519", key, encoder.encode(signatureBase));

  return new Response(body, {
    headers: {
      "Content-Type": "application/http-message-signatures-directory+json",
      // GET and HEAD have different content digests. Avoid cache reuse across methods or beyond expiry.
      "Cache-Control": "public, max-age=0, no-store, no-transform",
      "Content-Digest": contentDigest,
      "X-Content-Type-Options": "nosniff",
      "Signature-Input": `sig1=${params}`,
      "Signature": `sig1=:${base64(signature)}:`,
    },
  });
}

export async function webBotKeyDirectory(url: URL, method: string, pem: string | undefined, now: () => number): Promise<Response> {
  if (pem && (method === "GET" || method === "HEAD")) {
    try {
      return await signedDirectory(url, pem, method, now);
    } catch {
      // A missing or malformed binding leaves the directory unpublished.
    }
  }
  return new Response(null, { status: 404, headers: { "Cache-Control": "no-store" } });
}
