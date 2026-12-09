import { useState } from 'react';
import { ApiError } from '../../api/http';
import { mcpCheckApi } from '../../api/mcpCheck';
import type {
  MCPCheckFinding,
  MCPCheckReport,
  MCPCheckServer,
  MCPToolReview,
} from '../../api/mcpCheck';

/** The servers one page lists: global ones without `project`, else one mcp.projects root's. Names repeat across scopes, so each page counts only its own. */
export function serversFor(report?: MCPCheckReport, project?: string): MCPCheckServer[] {
  return (report?.servers ?? []).filter(
    (server) => (server.project || undefined) === (project || undefined),
  );
}

/** What the page shows of a check: errors and warnings. Info findings stay in the CLI. */
export function problemsByServer(
  report?: MCPCheckReport,
  project?: string,
): Record<string, MCPCheckFinding[]> {
  const out: Record<string, MCPCheckFinding[]> = {};
  for (const server of serversFor(report, project)) {
    const problems = server.findings.filter((f) => f.level !== 'info');
    if (problems.length > 0) out[server.name] = problems;
  }
  return out;
}

/** Each server's tools waiting for approval, after a live check. */
export function reviewsByServer(report?: MCPCheckReport, project?: string) {
  const out: Record<string, MCPToolReview> = {};
  for (const server of serversFor(report, project))
    if (server.live?.review) out[server.name] = server.live.review;
  return out;
}

const sameServer = (a: MCPCheckServer, b: MCPCheckServer) =>
  a.name === b.name && (a.project || '') === (b.project || '');

/** What a server row needs to show its review and accept it. */
export interface MCPToolReviews {
  byServer: Record<string, MCPToolReview>;
  accepting?: string;
  /** The last accept that failed: `stale` when the tools changed since the review, which is shown again. */
  failure?: { name: string; stale: boolean; message?: string };
  accept: (name: string, revision: string) => void;
}

/**
 * Runs the check on demand only, for one page's servers: `project` is '' on the global page and
 * the root on a project's. The result lives in memory, so a reload clears it.
 */
export function useMCPCheck(project = '') {
  const [result, setResult] = useState<{
    report?: MCPCheckReport;
    checkedAt?: number;
    error?: string;
    live?: boolean;
  }>({});
  const [running, setRunning] = useState<'static' | 'live'>();
  const [accepting, setAccepting] = useState<string>();
  const [failure, setFailure] = useState<MCPToolReviews['failure']>();
  /** `live` defaults to the last check's mode, so a rerun repeats it. */
  const run = async (live = result.live ?? false) => {
    if (running) return;
    setRunning(live ? 'live' : 'static');
    setFailure(undefined);
    try {
      const report = await (live ? mcpCheckApi.runLive(project) : mcpCheckApi.run(project));
      setResult({ report, checkedAt: Date.now(), live });
    } catch (e) {
      setResult({ error: (e as Error).message, live });
    } finally {
      setRunning(undefined);
    }
  };
  const accept = async (name: string, revision: string) => {
    setAccepting(name);
    setFailure(undefined);
    try {
      const fresh = await mcpCheckApi.acceptTools(name, project, revision);
      setResult((prev) =>
        prev.report
          ? {
              ...prev,
              report: {
                ...prev.report,
                servers: prev.report.servers.map(
                  (server) => fresh.servers.find((f) => sameServer(f, server)) ?? server,
                ),
              },
            }
          : prev,
      );
    } catch (e) {
      // The tools changed since they were shown: show what the server lists now.
      const stale = e instanceof ApiError && e.status === 409;
      if (stale) await run(true);
      setFailure({ name, stale, message: stale ? undefined : (e as Error).message });
    } finally {
      setAccepting(undefined);
    }
  };
  const reviews: MCPToolReviews = {
    byServer: reviewsByServer(result.report, project),
    accepting,
    failure,
    accept: (name, revision) => void accept(name, revision),
  };
  return { ...result, running: Boolean(running), runningLive: running === 'live', run, reviews };
}
