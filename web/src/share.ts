/** Canonical site URL for one job. No filters, cursor, apply link, or account state. */
export function canonicalJobUrl(origin: string, id: string): string | null {
  if (!/^[A-Za-z0-9_-]{1,64}$/.test(id)) return null;
  let url: URL;
  try {
    url = new URL(origin);
  } catch {
    return null;
  }
  if (url.username !== "" || url.password !== "" || url.pathname !== "/" || url.search !== "" || url.hash !== "") return null;
  if (url.protocol !== "https:" && !(url.protocol === "http:" && url.hostname === "127.0.0.1")) return null;
  return `${url.origin}/jobs/${id}`;
}

export interface ShareDestination {
  label: "WhatsApp" | "LinkedIn" | "X" | "Facebook" | "Telegram" | "Email";
  href: string;
}

/** The six named share destinations. Each href carries the public title and the canonical job URL only. */
export function shareDestinations(jobUrl: string, title: string): ShareDestination[] {
  const link = encodeURIComponent(jobUrl);
  const text = encodeURIComponent(title);
  const withLink = encodeURIComponent(`${title}\n${jobUrl}`);
  return [
    { label: "WhatsApp", href: `https://wa.me/?text=${withLink}` },
    { label: "LinkedIn", href: `https://www.linkedin.com/sharing/share-offsite/?url=${link}` },
    { label: "X", href: `https://x.com/intent/tweet?url=${link}&text=${text}` },
    { label: "Facebook", href: `https://www.facebook.com/sharer/sharer.php?u=${link}` },
    { label: "Telegram", href: `https://t.me/share/url?url=${link}&text=${text}` },
    { label: "Email", href: `mailto:?subject=${text}&body=${link}` },
  ];
}
