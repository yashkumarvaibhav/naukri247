const BLOCKED_HOSTS = new Set(["localhost", "localhost.localdomain", "0.0.0.0", "127.0.0.1", "[::1]", "::1"]);

/** https employer link with a public host and no embedded username or password. */
export function employerApplyUrl(raw: string): string | null {
  let url: URL;
  try {
    url = new URL(raw);
  } catch {
    return null;
  }
  if (url.protocol !== "https:") return null;
  if (url.username !== "" || url.password !== "") return null;
  const host = url.hostname.toLowerCase();
  if (host === "" || !host.includes(".") || BLOCKED_HOSTS.has(host)) return null;
  if (host.endsWith(".local") || host.endsWith(".localhost")) return null;
  return url.toString();
}
