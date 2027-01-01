// Audit types
export interface AuditFinding {
  severity: 'CRITICAL' | 'HIGH' | 'MEDIUM' | 'LOW' | 'INFO';
  kind?: 'skill' | 'agent';
  pattern: string;
  message: string;
  file: string;
  line: number;
  snippet: string;
  ruleId?: string;
  analyzer?: string;
  category?: string;
  confidence?: number;
  fingerprint?: string;
  /** Why severity is below the rule's own; 'python-inert' lowers CRITICAL to HIGH. */
  severityContext?: string;
  relatedLocations?: {
    file: string;
    line: number;
    kind: 'membership-check' | 'comparison' | 'reference';
    snippet: string;
  }[];
  /** Accepted earlier; no longer blocks. */
  acknowledged?: boolean;
  /** Names the finding to acceptFinding; missing when it cannot be accepted. */
  acceptKey?: string;
  /** It quotes no text, so its acceptance still applies after the files change. */
  acceptAnyChange?: boolean;
}

export interface AuditResult {
  binaryFiles?: number;
  skippedFiles?: number;
  oversizedFiles?: number;
  skillName: string;
  kind?: 'skill' | 'agent';
  /** Left out when false. */
  isInRepo?: boolean;
  findings: AuditFinding[];
  riskScore: number;
  riskLabel: 'clean' | 'low' | 'medium' | 'high' | 'critical';
  threshold: string;
  isBlocked: boolean;
  scanTarget?: string;
}

export interface AuditSummary {
  binaryFiles?: number;
  skippedFiles?: number;
  oversizedFiles?: number;
  total: number;
  passed: number;
  warning: number;
  failed: number;
  critical: number;
  high: number;
  medium: number;
  low: number;
  info: number;
  /** Findings accepted earlier; left out of the severity counts. */
  accepted?: number;
  threshold: string;
  riskScore: number;
  /** unknown: something could not be scanned and nothing else set the risk. */
  riskLabel: 'clean' | 'low' | 'medium' | 'high' | 'critical' | 'unknown';
  byCategory?: Record<string, number>;
  scanErrors?: number;
  /** The built-in rules did not run, so this is not a full audit. */
  builtinRulesOff?: boolean;
}

export interface AuditAllResponse {
  results: AuditResult[];
  summary: AuditSummary;
  /** Source links the scan did not follow; incomplete when one could not be read. */
  warnings?: string[];
  incomplete?: boolean;
}

export interface AuditSkillResponse {
  result: AuditResult;
  summary: AuditSummary;
}

export interface AuditRulesResponse {
  exists: boolean;
  raw: string;
  path: string;
}

export interface CompiledRule {
  files?: string[];
  confidence: number;
  confidenceOverridden: boolean;
  id: string;
  severity: string;
  pattern: string;
  message: string;
  regex: string;
  exclude?: string;
  enabled: boolean;
  source: string;
  /** Context that lowers this rule's findings, such as 'python-inert'. */
  severityContext?: string;
  /** A built-in rule that is off because all built-in rules are off. */
  builtinOff?: boolean;
}

export interface PatternGroup {
  pattern: string;
  total: number;
  enabled: number;
  disabled: number;
  maxSeverity: string;
}

/** Whether the rules skillshare ships run, and which audit-rules.yaml decided it. */
export interface BuiltinRulesState {
  enabled: boolean;
  source: 'default' | 'global' | 'project';
  /** Number of built-in rules the switch turns off. */
  count: number;
}

export interface CompiledRulesResponse {
  rules: CompiledRule[];
  patterns: PatternGroup[];
  /** Preset the scan runs under: default, strict, or permissive. */
  profile: string;
  /** Severity at which install and update refuse a resource. */
  threshold: string;
  builtin: BuiltinRulesState;
}

export interface AuditPolicy {
  threshold: string;
  profile: string;
}
