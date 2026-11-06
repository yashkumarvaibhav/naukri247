import type { Domain, JobType, PreviewJob } from "./types.ts";
import { formatIstDate } from "./time.ts";

export function domainLabel(domain: Domain): string {
  return domain === "software_it" ? "Software & IT" : "Chips & Electronics";
}

export function fieldLabel(field: "all" | Domain): string {
  if (field === "all") return "All jobs";
  if (field === "software_it") return "Software & IT (CSE/IT)";
  return "Chips & Electronics (ECE)";
}

export function experienceLabel(job: PreviewJob): string {
  const min = job.experienceMin;
  const max = job.experienceMax;
  if (min === null && max === null) return "Experience not stated";
  if (min !== null && max !== null && min > max) return "Experience range unclear";
  if (min !== null && max !== null) {
    if (min === max) return min === 1 ? "1 year" : `${min} years`;
    return `${min}–${max} years`;
  }
  if (min !== null) return `${min}+ years`;
  if (max !== null) return max === 1 ? "Up to 1 year" : `Up to ${max} years`;
  return "Experience not stated";
}

export function locationLabel(job: PreviewJob): string {
  if (job.locations.length === 0) return "Location not stated";
  return job.locations.join(", ");
}

export function postedLabel(iso: string | null): string {
  if (iso === null) return "Posted date not stated";
  const day = formatIstDate(iso);
  return day === null ? "Posted date not stated" : `Posted ${day}`;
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
