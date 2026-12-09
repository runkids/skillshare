import { useState } from 'react';
import { CircleX, TriangleAlert } from 'lucide-react';
import type { MCPCheckFinding, MCPToolChange } from '../../api/mcpCheck';
import AgentTile from '../AgentTile';
import Button from '../Button';
import type { MCPToolReviews } from './useMCPCheck';
import { useT } from '../../i18n';
import {
  describeMessage,
  parseToolChange,
  parseToolNotice,
  pinFindingKey,
  toolGapKey,
} from './mcpView';

const notSynced = 'not synced yet; run skillshare sync mcp';

/** The finding in plain words. Checks without a sentence of their own keep the server's message. */
function useFindingText() {
  const t = useT();
  return (f: MCPCheckFinding) => {
    if (f.check === 'pin' && f.subject) return t(pinFindingKey(f), { subject: f.subject });
    const changed = f.check === 'tool-change' ? parseToolChange(f.message) : undefined;
    if (changed) return t(changed.key, { tools: changed.tools || t('mcp.check.noTools') });
    if (f.subject && (f.check === 'env' || f.check === 'command' || f.check === 'dns'))
      return t(`mcp.check.finding.${f.check}`, { subject: f.subject });
    if (f.check === 'sync' && f.message === notSynced) return t('mcp.check.finding.notSynced');
    const tools = f.check === 'tools' ? parseToolNotice(f.message) : undefined;
    if (tools)
      return t('mcp.tools.notAppliedHere', {
        parts: tools.gaps.map((gap) => t(toolGapKey(gap))).join(t('mcp.tools.partSeparator')),
      });
    return describeMessage(t, f.message);
  };
}

/** Beside the server name: its error count, or its warning count when it has no error. */
export function MCPCheckTag({ findings }: { findings: MCPCheckFinding[] }) {
  const t = useT();
  const errors = findings.filter((f) => f.level === 'error').length;
  if (errors > 0)
    return <span className="ss-tag bad">{t('mcp.check.tag.error', { count: errors })}</span>;
  return (
    <span className="ss-tag warn">{t('mcp.check.tag.warning', { count: findings.length })}</span>
  );
}

/** A tool the review lists: what changed, the audit rules its text matched, and its definition on request. */
function ToolChangeLine({ change }: { change: MCPToolChange }) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const what =
    change.change === 'new'
      ? t('mcp.check.toolNew')
      : change.change === 'removed'
        ? t('mcp.check.toolRemoved')
        : (change.fields ?? []).join(', ');
  return (
    <div className="flex flex-col gap-1">
      <div className="flex flex-wrap items-baseline gap-x-2">
        <span className="font-mono text-ink">{change.tool}</span>
        <span className="text-ink-3">{what}</span>
        {change.definition && (
          <button
            type="button"
            className="ss-more !text-[12.5px]"
            aria-expanded={open}
            onClick={() => setOpen(!open)}
          >
            {t('mcp.check.definition')}
          </button>
        )}
      </div>
      {change.auditFindings?.map((f, i) => (
        <div key={i} className="flex items-center gap-1.5 text-ink-2">
          <TriangleAlert size={13} className="shrink-0 text-warn" />
          <span className="min-w-0">
            {f.severity}: {f.message}
          </span>
        </div>
      ))}
      {open && (
        <pre className="mb-2 max-h-60 overflow-auto whitespace-pre-wrap rounded-md border border-line bg-surface p-2 font-mono text-xs">
          {change.definition}
        </pre>
      )}
    </div>
  );
}

/**
 * One line per finding under the server's row, with the Agent it is about. After a live check,
 * the tools waiting for approval follow, with the button that accepts that exact review.
 */
export default function MCPCheckFindings({
  findings,
  name,
  reviews,
}: {
  findings: MCPCheckFinding[];
  name?: string;
  reviews?: MCPToolReviews;
}) {
  const t = useT();
  const text = useFindingText();
  const review = name ? reviews?.byServer[name] : undefined;
  const failure = reviews?.failure?.name === name ? reviews?.failure : undefined;
  return (
    <div className="ss-r fold !min-h-0 flex-col !items-stretch !gap-1 !py-2.5 !pl-[54px]">
      {findings.map((f, i) => (
        <div key={i} className="flex min-h-[26px] items-center gap-[9px]">
          {f.level === 'error' ? (
            <CircleX size={15} className="shrink-0 text-bad" />
          ) : (
            <TriangleAlert size={15} className="shrink-0 text-warn" />
          )}
          {f.target && (
            <AgentTile
              target={f.target}
              className="!h-[22px] !w-[22px] !rounded-md"
              iconSize={13}
            />
          )}
          <span className="min-w-0">{text(f)}</span>
        </div>
      ))}
      {review && reviews && name && (
        <>
          {failure?.stale && (
            <div className="flex min-h-[26px] items-center gap-[9px]">
              <CircleX size={15} className="shrink-0 text-bad" />
              <span className="min-w-0">{t('mcp.check.changedSince')}</span>
            </div>
          )}
          <div className="flex flex-col gap-1 pl-6 text-[12.5px]">
            {review.changes.map((change) => (
              <ToolChangeLine key={`${change.tool}:${change.change}`} change={change} />
            ))}
          </div>
          <div className="mt-1 flex flex-wrap items-center gap-2.5 pl-6">
            <Button
              size="sm"
              variant="secondary"
              className="self-start"
              loading={reviews.accepting === name}
              disabled={reviews.accepting !== undefined}
              onClick={() => reviews.accept(name, review.revision)}
            >
              {t('mcp.check.acceptTools')}
            </Button>
            {failure && !failure.stale && (
              <span className="min-w-0 text-bad">{failure.message}</span>
            )}
          </div>
        </>
      )}
    </div>
  );
}
