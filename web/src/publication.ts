export interface Publication {
  kind: "posted" | "online_since" | "first_seen";
  source: string;
  value: string;
  precision: "instant" | "day" | "week" | "month" | "year" | "unknown";
  approximate: boolean;
}

export function validPostingTime(value: unknown): value is string {
  if (typeof value !== "string" || value.length > 40 ||
      !/^\d{4}-\d{2}-\d{2}T(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d{1,9})?(?:Z|[+-]\d\d:\d\d)$/.test(value) ||
      !Number.isFinite(Date.parse(value))) return false;
  const day = value.slice(0, 10);
  return !day.startsWith("0000") && Number.isFinite(Date.parse(day)) &&
    new Date(day).toISOString().slice(0, 10) === day;
}

// Self-contained for the inline ranked and tracker clients. Validate calendar components
// directly so a period never passes through a timestamp parser.
export function validPublication(raw: unknown, posted?: string | null): raw is Publication {
  if (!raw || typeof raw !== "object" || Object.keys(raw).length !== 5) return false;
  const { kind, value, source, precision, approximate } = raw as Publication;
  if (typeof source !== "string" || !source.trim() || source.length > 256 ||
      /(^|[._:/ -])(last[_ -]?)?(date[_ -]?)?(updated|modified|edit|edited)([_ -]?(at|on|date|time|gmt))?($|[.+:/ -])/i.test(source) ||
      typeof approximate !== "boolean" || typeof value !== "string" || value.startsWith("0000") ||
      !["posted", "online_since", "first_seen"].includes(kind) ||
      !["instant", "day", "week", "month", "year", "unknown"].includes(precision) ||
      (kind === "first_seen") !== (source === "first_seen_at") ||
      (kind === "first_seen" && (approximate || precision !== "instant")) ||
      (kind === "online_since" && !approximate && precision !== "instant" && precision !== "day") ||
      (approximate && (precision === "instant" || precision === "unknown")) ||
      (precision === "week" && !approximate)) return false;

  // Tracker entries carry the display fact only. A live or saved card also supplies
  // the nullable compatibility timestamp, which must agree with the evidence.
  if (posted !== undefined) {
    const period = precision === "year" || precision === "month";
    if ((posted !== null) !== (kind === "posted" && !approximate && !period)) return false;
    if (posted !== null) {
      if (typeof posted !== "string" || !Number.isFinite(Date.parse(posted))) return false;
      // Literal employer days retain their UTC encoding. India has used UTC+05:30
      // throughout the supported publication range. This also handles offset inputs.
      const offset = precision === "day" ? 0 : 330 * 60_000;
      if (new Date(Date.parse(posted) + offset).toISOString().slice(0, 10) !== value) return false;
    }
  }
  if (precision === "year") return /^\d{4}$/.test(value);
  if (precision === "month") return /^\d{4}-(0[1-9]|1[0-2])$/.test(value);
  return /^\d{4}-\d{2}-\d{2}$/.test(value) && Number.isFinite(Date.parse(value)) &&
    new Date(value).toISOString().slice(0, 10) === value;
}

// Shared by the Worker and the inline clients. Compare period indexes directly.
// A date-only string represents a calendar day, never the time the job went live.
export function publicationAge(date: string, unit: string, approximate: boolean, bound: boolean, now = Date.now()): string {
  const india = new Date(now + 330 * 60_000);
  const years = india.getUTCFullYear() - Number(date.slice(0, 4));
  let count: number;
  if (unit === "year") count = years;
  else if (unit === "month") count = years * 12 + india.getUTCMonth() + 1 - Number(date.slice(5));
  else {
    const days = Math.floor(india.getTime() / 86_400_000) - Date.parse(date) / 86_400_000;
    count = unit === "week" ? Math.floor(days / 7) : days;
  }
  if (!Number.isFinite(count) || count < 0) return "";
  if (count === 0) {
    const current = unit === "day" ? "today" : unit === "week" ? "within the past week" : "this " + unit;
    return " · " + (approximate && unit !== "week" ? "about " : "") + current + (bound ? " or earlier" : "");
  }
  return " · " + (bound ? "at least " : "") + (approximate ? "about " : "") +
    count + " " + unit + (count === 1 ? "" : "s") + " ago";
}

export function publicationParts(job: { publication?: Publication; postedAt?: string | null },
                                 validate: typeof validPublication, validTime: typeof validPostingTime,
                                 elapsed: typeof publicationAge) {
  let fact = job.publication;
  // Only pre-048 responses may have a timestamp alone. Never repair a rejected fact.
  if (fact === undefined && validTime(job.postedAt)) {
    const value = new Date(Date.parse(job.postedAt) + 330 * 60_000).toISOString().slice(0, 10);
    fact = { kind: "posted", source: "legacy.posted_at", value, precision: "unknown", approximate: false };
  }
  if ((job.postedAt != null && !validTime(job.postedAt)) || !validate(fact, job.postedAt)) {
    return { label: "Date", prefix: "", date: "", qualifier: "unavailable", age: "", unit: "", approximate: false, bound: false };
  }
  const { precision, approximate, value: date } = fact;
  const bound = fact.kind === "online_since";
  const label = bound ? "Online since at least" : fact.kind === "first_seen" ? "First seen by us" : "Posted";
  const unit = precision === "instant" || precision === "unknown" ? "day" : precision;
  const prefix = unit === "week" ? "week of " : "";
  const qualifier = approximate ? " (approximate)" : "";
  return { label, prefix, date, qualifier, unit, approximate, bound, age: elapsed(date, unit, approximate, bound) };
}

export function displayPublication(job: Parameters<typeof publicationParts>[0]) {
  return publicationParts(job, validPublication, validPostingTime, publicationAge);
}

/** Keep only the calendar token together. The surrounding label and qualifier may wrap. */
export function appendPublication(parent: HTMLElement, parts: ReturnType<typeof publicationParts>): void {
  const line = document.createElement("span");
  line.className = "publication";
  line.append(parts.label + " " + parts.prefix);
  if (parts.date) {
    const date = document.createElement("span");
    date.className = "publication-date";
    date.textContent = parts.date;
    const age = document.createElement("span");
    age.className = "publication-age";
    age.dataset.unit = parts.unit;
    age.toggleAttribute("data-approximate", parts.approximate);
    age.toggleAttribute("data-bound", parts.bound);
    age.textContent = parts.age;
    line.appendChild(date);
    line.append(parts.qualifier);
    line.appendChild(age);
  } else line.append(parts.qualifier);
  parent.appendChild(line);
}

// One timer per jobs workspace. Re-read only the displayed calendar facts, including
// hidden lanes. Do not replace the card, change focus or make an announcement.
export function watchPublicationAges(root: HTMLElement, elapsed: typeof publicationAge) {
  function refresh(scope: HTMLElement, now = Date.now()) {
    scope.querySelectorAll<HTMLElement>(".publication-age").forEach(age => {
      const date = age.previousElementSibling?.textContent;
      if (!date || !age.dataset.unit) return;
      const text = elapsed(date, age.dataset.unit, age.hasAttribute("data-approximate"), age.hasAttribute("data-bound"), now);
      if (text !== age.textContent) age.textContent = text;
    });
  }
  let timer: number;
  function tick() {
    window.clearTimeout(timer);
    const now = Date.now();
    refresh(root, now);
    timer = window.setTimeout(tick, 86_400_000 - (now + 330 * 60_000) % 86_400_000);
  }
  tick();
  window.addEventListener("pageshow", tick);
  document.addEventListener("visibilitychange", () => { if (!document.hidden) tick(); });
  return refresh;
}
