const dateTime = new Intl.DateTimeFormat("en-GB", {
  timeZone: "Asia/Kolkata",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

function part(parts: Intl.DateTimeFormatPart[], type: Intl.DateTimeFormatPartTypes): string {
  return parts.find((item) => item.type === type)?.value ?? "";
}

/** `YYYY-MM-DD HH:MM IST`, or null when the input is not a time. */
export function formatIst(iso: string): string | null {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return null;
  const parts = dateTime.formatToParts(date);
  const year = part(parts, "year");
  const month = part(parts, "month");
  const day = part(parts, "day");
  const hour = part(parts, "hour").replace(/\D/g, "").padStart(2, "0");
  const minute = part(parts, "minute").replace(/\D/g, "").padStart(2, "0");
  if (!/^\d{4}$/.test(year) || !/^\d{2}$/.test(month) || !/^\d{2}$/.test(day)) return null;
  if (!/^\d{2}$/.test(hour) || !/^\d{2}$/.test(minute)) return null;
  return `${year}-${month}-${day} ${hour}:${minute} IST`;
}

export function formatIstDate(iso: string): string | null {
  const full = formatIst(iso);
  return full === null ? null : full.slice(0, 10);
}

/** `HH:MM`, or null when the input is not a time. */
export function formatIstTime(iso: string): string | null {
  const full = formatIst(iso);
  return full === null ? null : full.slice(11, 16);
}

const shortDay = new Intl.DateTimeFormat("en-GB", {
  timeZone: "Asia/Kolkata",
  day: "numeric",
  month: "short",
});

const weekdayDay = new Intl.DateTimeFormat("en-GB", {
  timeZone: "Asia/Kolkata",
  weekday: "long",
  day: "numeric",
  month: "short",
});

const weekdayShortDay = new Intl.DateTimeFormat("en-GB", {
  timeZone: "Asia/Kolkata",
  weekday: "short",
  day: "numeric",
  month: "short",
});

/** `9 Dec`, or null when invalid. */
export function formatIstDay(iso: string): string | null {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return null;
  return shortDay.format(date);
}

/** `9 Dec, 21:30 IST`, or null when invalid. */
export function formatIstDayTime(iso: string): string | null {
  const day = formatIstDay(iso);
  const time = formatIstTime(iso);
  return day && time ? `${day}, ${time} IST` : null;
}

/** `THURSDAY 10 DEC`, or short `THU 10 DEC`. */
export function formatIstHeadingDate(now: number, compact = false): string {
  const date = new Date(now);
  if (Number.isNaN(date.getTime())) return "";
  return (compact ? weekdayShortDay : weekdayDay).format(date).toUpperCase();
}

/** "5 minutes ago", "3 hours ago", "2 days ago" for the saved-list notice (WE-1). */
export function agoLabel(iso: string, now: number = Date.now()): string {
  const then = Date.parse(iso);
  if (Number.isNaN(then)) return "a while ago";
  const minutes = Math.max(0, Math.floor((now - then) / 60_000));
  if (minutes < 1) return "just now";
  if (minutes < 60) return minutes === 1 ? "1 minute ago" : `${minutes} minutes ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return hours === 1 ? "1 hour ago" : `${hours} hours ago`;
  const days = Math.floor(hours / 24);
  return days === 1 ? "1 day ago" : `${days} days ago`;
}

/** Whole IST calendar days. India uses UTC+05:30 year-round. */
export function checkedAge(at: string | undefined, now: number = Date.now()): number {
  const then = at === undefined ? NaN : Date.parse(at);
  if (!Number.isFinite(then) || then > now) return Infinity;
  const istDay = (stamp: number) => Math.floor((stamp + 19_800_000) / 86_400_000);
  return istDay(now) - istDay(then);
}

/**
 * The API keeps a job only while a source is inside its window: seven IST days, or 14 for
 * Workday sources (D-100). Any job it returns from day four on carries the note.
 */
export function checkedLabel(days: number): string {
  return days > 3 && days <= 14 ? `Last checked ${days} days ago` : "";
}
