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

export function publicationParts(job: { publication?: Publication; postedAt?: string | null },
                                 validate: typeof validPublication): [string, string] {
  const fact = job.publication;
  if (validate(fact, job.postedAt)) {
    const label = fact.kind === "online_since" ? "Online since at least" :
      fact.kind === "first_seen" ? "First seen by us" : "Posted";
    const value = fact.precision === "week" ? "week of " + fact.value : fact.value;
    return [label, fact.approximate ? value + " (approximate)" : value];
  }
  // Only pre-048 responses may have a timestamp alone. Never repair a rejected fact.
  if (fact === undefined && job.postedAt && Number.isFinite(Date.parse(job.postedAt))) {
    const day = new Intl.DateTimeFormat("en-CA", {
      timeZone: "Asia/Kolkata", year: "numeric", month: "2-digit", day: "2-digit",
    }).format(new Date(job.postedAt));
    return ["Posted", day];
  }
  return ["Date", "unavailable"];
}

/** Keep only the calendar token together. The surrounding label and qualifier may wrap. */
export function appendPublication(parent: HTMLElement, label: string): void {
  const match = /\b\d{4}(?:-\d{2}){0,2}\b/.exec(label);
  if (!match) {
    parent.append(label);
    return;
  }
  const date = document.createElement("span");
  date.className = "publication-date";
  date.textContent = match[0];
  parent.append(label.slice(0, match.index));
  parent.appendChild(date);
  parent.append(label.slice(match.index + match[0].length));
}
