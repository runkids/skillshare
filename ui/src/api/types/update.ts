export interface UpdateResultItem {
  name: string;
  kind?: 'skill' | 'agent';
  action: string; // "updated", "up-to-date", "skipped", "error", "blocked"
  message?: string;
  isRepo: boolean;
  auditRiskScore?: number;
  auditRiskLabel?: string;
  /** `command.failed`, `.missing`, `.timeout`, `.no_skill` or `.not_approved`, for a skill a CLI's command updates. */
  code?: string;
  /** The end of what the command printed. */
  output?: string;
}

export interface UpdateStreamSummary {
  updated: number;
  upToDate: number;
  blocked: number;
  errors: number;
  skipped: number;
}
