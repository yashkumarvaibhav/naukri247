export const DOMAIN_IDS = ["software_it", "hardware_electronics"] as const;

export type Domain = (typeof DOMAIN_IDS)[number];
export type Field = "all" | Domain;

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
