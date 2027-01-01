import type { Domain, FresherReason, JobType, LiveJob, PreviewJob } from "./types.ts";
import { displayPublication } from "./publication.ts";

export function domainLabel(domain: Domain): string {
  return domain === "software_it" ? "Software & IT" : "Chips & Electronics";
}

export function fieldLabel(field: "all" | Domain): string {
  if (field === "all") return "All jobs";
  if (field === "software_it") return "Software & IT (CSE/IT)";
  return "Chips & Electronics (ECE)";
}

/** Exact visible text for a title-derived range (D-077). It is not an employer statement. */
export const SUGGESTED_EXPERIENCE_LABEL = "Naukri24x7 suggested";

export function experienceInterval(min: number | null, max: number | null, unit: "year" | "month"): string {
  if (min === null && max === null) return "Experience not stated";
  if (min !== null && max !== null && min > max) return "Experience range unclear";
  if (min !== null && max !== null) {
    if (min === max) return min === 1 ? `1 ${unit}` : `${min} ${unit}s`;
    return `${min}–${max} ${unit}s`;
  }
  if (min !== null) return `${min}+ ${unit}s`;
  if (max !== null) return max === 1 ? `Up to 1 ${unit}` : `Up to ${max} ${unit}s`;
  return "Experience not stated";
}

export function yearInterval(min: number | null, max: number | null): string {
  return experienceInterval(min, max, "year");
}

export function experienceLabel(job: PreviewJob): string {
  return yearInterval(job.experienceMin, job.experienceMax);
}

export const FRESHER_LABELS: Record<FresherReason, string> = {
  low_experience_minimum: "No minimum experience",
  internship: "Internship",
  early_career_title: "Entry-level role",
  entry_level_eligibility: "Entry-level role",
  freshers_can_apply: "Freshers can apply",
  graduate_eligibility: "Graduate role",
  eligible_batch: "Eligible batch",
  apprenticeship: "Apprenticeship",
  no_experience_required: "No minimum experience",
};

export function fresherLabel(job: PreviewJob | LiveJob): string | null {
  if (!job.fresherFriendly || !job.fresherReason || !job.fresherTier) return null;
  if (job.fresherReason === "early_career_title") {
    if (job.fresherTier === "early_career") return "Junior role";
    if (/\bgrad(?:uate)?s?\b/i.test(job.title)) return "Graduate role";
  }
  if (job.fresherReason === "low_experience_minimum" && job.fresherTier === "early_career") {
    const months = "facts" in job ? job.facts.experienceMonthsMin : null;
    return months !== null && months < 12 ? "Asks for up to 1 year" : "Asks for at least 1 year";
  }
  return FRESHER_LABELS[job.fresherReason] ?? null;
}

/** Indian digit grouping for a rupee amount. 2400000 → 24,00,000. */
export function groupInr(value: number): string {
  const digits = String(value);
  if (digits.length <= 3) return digits;
  const tail = digits.slice(-3);
  let lead = digits.slice(0, -3);
  const groups: string[] = [];
  while (lead.length > 2) {
    groups.unshift(lead.slice(-2));
    lead = lead.slice(0, -2);
  }
  if (lead.length > 0) groups.unshift(lead);
  return `${groups.join(",")},${tail}`;
}

export function rupee(value: number): string {
  return `₹${groupInr(value)}`;
}

/** Closed, open, or single-bound amount in rupees. */
export function moneyAmount(min: number | null, max: number | null): string | null {
  if (min === null && max === null) return null;
  if (min !== null && max !== null && min > max) return null;
  return min !== null && max !== null
    ? (min === max ? rupee(min) : `${rupee(min)}–${rupee(max)}`)
    : min !== null
      ? `From ${rupee(min)}`
      : `Up to ${rupee(max as number)}`;
}

/** Money with an explicit period phrase such as "a year". */
export function moneyInterval(min: number | null, max: number | null, period: string): string | null {
  const amount = moneyAmount(min, max);
  return amount === null ? null : `${amount} ${period}`;
}

export const LOCATION_NOT_STATED = "Location not stated";

export function locationLabel(job: PreviewJob): string {
  if (job.locations.length === 0) return job.placeLine || LOCATION_NOT_STATED;
  return job.locations.join(", ");
}

export function postedLabel(job: Pick<PreviewJob, "postedAt" | "publication">): string {
  const { label, prefix, date, qualifier, age } = displayPublication(job);
  return label + " " + prefix + date + qualifier + age;
}

export function domainList(job: PreviewJob): string {
  return job.domains.map((domain) => domainLabel(domain)).join(", ");
}

export function jobTypeLabel(type: JobType): string {
  switch (type) {
    case "full-time": return "Full-time";
    case "internship": return "Internship";
    case "contract": return "Contract";
    case "part-time": return "Part-time";
    case "apprenticeship": return "Apprenticeship";
    default: return "Not stated";
  }
}
