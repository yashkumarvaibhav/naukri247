export const DOMAIN_IDS = ["software_it", "hardware_electronics"] as const;

export type Domain = (typeof DOMAIN_IDS)[number];
export type Field = "all" | Domain;

/** EX-4 job types the API reports; anything else is "not-stated". */
export const JOB_TYPES = ["full-time", "internship", "contract", "part-time", "apprenticeship", "not-stated"] as const;
export type JobType = (typeof JOB_TYPES)[number];
export type TypeFilter = "all" | JobType;

export const FRESHER_REASONS = [
  "low_experience_minimum", "internship", "early_career_title", "entry_level_eligibility",
  "freshers_can_apply", "graduate_eligibility", "eligible_batch", "apprenticeship",
  "no_experience_required",
] as const;
export type FresherReason = (typeof FRESHER_REASONS)[number];

export interface PreviewJob {
  id: string;
  title: string;
  company: string;
  domains: Domain[];
  applyUrl: string;
  careersPage?: boolean;
  postedAt: string | null;
  publication?: import("./publication.ts").Publication;
  locations: string[];
  placeLine?: string;
  experienceMin: number | null;
  experienceMax: number | null;
  lastCheckedAt?: string;
  group?: string;
  openingRank?: number;
  openingCount?: number;
  openingIds?: string[];
  openings?: Pick<PreviewJob, "id" | "applyUrl" | "careersPage" | "publication" | "postedAt">[];
  /** These fields come from the signed-in live API. */
  jobType?: JobType;
  fresherFriendly?: boolean;
  fresherReason?: FresherReason;
  fresherTier?: "fresher" | "early_career" | null;
}

export type PayUnit = "INR/year" | "INR/month";
export type PayBasis = "ctc" | "fixed";

/** Typed experience and pay from the private job detail. Absent fields stay null. */
export interface JobFacts {
  experienceMonthsMin: number | null;
  experienceMonthsMax: number | null;
  payMin: number | null;
  payMax: number | null;
  payUnit: PayUnit | null;
  payBasis: PayBasis | null;
  stipendMin: number | null;
  stipendMax: number | null;
  stipendUnit: "INR/month" | null;
  foreignPay: string | null;
  suggestedMin: number | null;
  suggestedMax: number | null;
  suggestedLabel: "Naukri24x7 suggested" | null;
}

/** The job page from the live API (D-068): plain-text description, escaped when rendered. */
export interface LiveJob extends PreviewJob {
  jobType: JobType;
  description: string;
  descriptionTruncated: boolean;
  workMode?: "remote" | "hybrid" | "onsite";
  workModeFromDescription?: boolean;
  facts: JobFacts;
}

export interface LastFullCrawl {
  finishedAt: string;
  boardsOk: number;
  boardsFailed: number;
  boardsNotModified: number;
}

export interface PreviewSnapshot {
  schemaVersion: 1;
  exportedAt: string;
  lastFullCrawl: LastFullCrawl;
  jobs: PreviewJob[];
}

export interface SnapshotMeta {
  sha256: string;
  jobCount: number;
  schemaVersion: 1;
  sourceName: string;
}

export interface JobQuery {
  text: string;
  field: Field;
  unrecognizedField: boolean;
  min: number | null;
  max: number | null;
  minRaw: string;
  maxRaw: string;
  includeUnknown: boolean;
  fresher: false | "1" | "early";
  jobType: TypeFilter;
  unrecognizedType: boolean;
  /** Opaque live-list cursors from the API (newest-first keyset paging). */
  after: string | null;
  before: string | null;
  page: number;
  yearsInvalid: boolean;
  orderInvalid: boolean;
}

export type QueryProblem = "none" | "years" | "order";

export interface QueryResult {
  total: number;
  openingTotal?: number;
  page: number;
  pageCount: number;
  jobs: PreviewJob[];
  problem: QueryProblem;
}
