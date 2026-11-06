export const DOMAIN_IDS = ["software_it", "hardware_electronics"] as const;

export type Domain = (typeof DOMAIN_IDS)[number];
export type Field = "all" | Domain;

/** EX-4 job types the API reports; anything else is "not-stated". */
export const JOB_TYPES = ["full-time", "internship", "contract", "part-time", "apprenticeship", "not-stated"] as const;
export type JobType = (typeof JOB_TYPES)[number];
export type TypeFilter = "all" | JobType;

export interface PreviewJob {
  id: string;
  title: string;
  company: string;
  domains: Domain[];
  applyUrl: string;
  postedAt: string | null;
  locations: string[];
  experienceMin: number | null;
  experienceMax: number | null;
  /** Live jobs only; the packaged snapshot has no job type. */
  jobType?: JobType;
}

/** The job page from the live API (D-068): plain-text description, escaped when rendered. */
export interface LiveJob extends PreviewJob {
  jobType: JobType;
  description: string;
  descriptionTruncated: boolean;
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
  page: number;
  pageCount: number;
  jobs: PreviewJob[];
  problem: QueryProblem;
}
