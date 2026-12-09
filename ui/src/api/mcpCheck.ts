import { http } from './http';
import type { MCPMutation } from './mcp';

/** One result of `skillshare mcp check`. `subject` names the variable, command, package, image, or host; never a value. */
export interface MCPCheckFinding {
  level: 'error' | 'warning' | 'info';
  check: string;
  target: string;
  message: string;
  subject?: string;
}
/** `project` is the mcp.projects root a server belongs to; absent for a global server. */
/** An audit rule that matched a tool's text. */
export interface MCPToolAuditFinding {
  severity: string;
  pattern: string;
  ruleId?: string;
  message: string;
}
/** One tool that differs from the reviewed baseline. `fields` names what changed; `definition` is the redacted JSON the server sent. */
export interface MCPToolChange {
  tool: string;
  change: 'new' | 'changed' | 'removed';
  fields?: string[];
  definition?: string;
  auditFindings?: MCPToolAuditFinding[];
}
/** Tools waiting for approval. Accepting sends `revision` back; the server refuses it if anything changed since. */
export interface MCPToolReview {
  status: 'unreviewed' | 'changed' | 'connection';
  revision: string;
  changes: MCPToolChange[];
}
/** `live`: what the server reported when probed, only with `?live=1`. `review` is absent when nothing waits for approval. */
export interface MCPCheckServer {
  name: string;
  project?: string;
  ok: boolean;
  findings: MCPCheckFinding[];
  live?: { tools: number; toolNames?: string[]; toolTokens?: number; review?: MCPToolReview };
}
export interface MCPCheckReport {
  servers: MCPCheckServer[];
  summary: { errors: number; warnings: number };
}
/** Why a probe failed, for the dashboard to phrase; `error` is the raw detail. */
export type MCPProbeErrorKind = 'connect' | 'timeout' | 'auth' | 'protocol' | 'command' | 'unknown';
export interface MCPProbe {
  live?: { tools: number; toolNames?: string[] };
  errorKind?: MCPProbeErrorKind;
  error?: string;
}

/** One server a target loads. `checked` is when a live check last counted it; absent means never, and `tokens` is then 0 only for lack of a count. */
export interface MCPToolCostServer {
  name: string;
  project?: string;
  tools: number;
  tokens: number;
  checked?: string;
}
/** What one MCP target loads in one place: the global list, or the mcp.projects `root`. `tokens` adds up only the `measured` servers. */
export interface MCPToolCostGroup {
  root?: string;
  target: string;
  agent: string;
  tokens: number;
  measured: number;
  servers: MCPToolCostServer[];
}
export interface MCPToolCosts {
  budget: number;
  groups: MCPToolCostGroup[];
}

/** `project` limits a check to one list: '' the global one, a root that project's; absent checks every list. */
const checkQuery = (live: boolean, project?: string) => {
  const query = new URLSearchParams();
  if (live) query.set('live', '1');
  if (project !== undefined) query.set('project', project);
  const text = query.toString();
  return text ? `/mcp/check?${text}` : '/mcp/check';
};

export const mcpCheckApi = {
  /** Read-only. Findings that are errors still resolve; only a check that cannot run rejects. */
  run: (project?: string) => http.get<MCPCheckReport>(checkQuery(false, project)),
  /** Starts the servers and counts their tools; records the counts `costs` reads, never approves tools. */
  runLive: (project?: string) => http.get<MCPCheckReport>(checkQuery(true, project)),
  /** Approves the tools one server's review showed; rejects with 409 when they changed since. */
  acceptTools: (name: string, project: string, revision: string) =>
    http.post<MCPCheckReport>('/mcp/check/accept', { name, project, revision }),
  /** Per MCP target, the tool definitions the synced servers cost, as the last live check counted them. */
  costs: () => http.get<MCPToolCosts>('/mcp/costs'),
  /** Starts the server as the form describes it, saved or not, and asks for its tools. Saves nothing. */
  probe: (mutation: MCPMutation) => http.post<MCPProbe>('/mcp/probe', { mutation }),
};
