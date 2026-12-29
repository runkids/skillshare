import { useEffect, useState } from 'react';
import { Check, RefreshCw, TriangleAlert } from 'lucide-react';
import type { MCPCheckReport } from '../../api/mcpCheck';
import Button from '../Button';
import { formatRelativeTime, useI18n, plural } from '../../i18n';
import { describeError } from './mcpView';
import { InfoTip } from './ProjectSectionHead';
import { problemsByServer, serversFor } from './useMCPCheck';

interface Props {
  report?: MCPCheckReport;
  checkedAt?: number;
  error?: string;
  running: boolean;
  /** The mcp.projects root the page shows; absent on the global MCP page. */
  project?: string;
  onRun: () => void;
}

/** The last check's summary. Hidden until the first check runs. */
export default function MCPCheckNote({ report, checkedAt, error, running, onRun, project }: Props) {
  const { t, locale } = useI18n();
  const [now, setNow] = useState(() => Date.now());
  // Keeps "checked just now" true as the page stays open.
  useEffect(() => {
    if (!checkedAt) return;
    const id = setInterval(() => setNow(Date.now()), 30_000);
    return () => clearInterval(id);
  }, [checkedAt]);

  if (error)
    return (
      <div className="ss-note bad">
        <TriangleAlert size={16} />
        <span className="flex-1">{describeError(t, error)}</span>
      </div>
    );
  if (!report || !checkedAt) return null;
  const count = Object.keys(problemsByServer(report, project)).length;
  // Counts only what the page lists; each project's servers belong to that project's page.
  const servers = serversFor(report, project);
  const total = servers.length;
  const levels = servers.flatMap((server) => server.findings.map((f) => f.level));
  const errors = levels.filter((level) => level === 'error').length;
  const warnings = levels.filter((level) => level === 'warning').length;
  const checked =
    now - checkedAt < 60_000
      ? t('mcp.check.justNow')
      : t('mcp.check.checkedAt', { time: formatRelativeTime(checkedAt, locale) });
  const details = [
    errors > 0 && t('mcp.check.tag.error', { count: errors }),
    warnings > 0 && t('mcp.check.tag.warning', { count: warnings }),
    checked,
  ].filter(Boolean);
  // Red is for errors; warnings alone leave every server usable.
  const tone = errors > 0 ? 'bad' : count > 0 ? 'warn' : 'inf';
  return (
    <div className={`ss-note ${tone} !items-center !py-2`}>
      {count > 0 ? (
        <TriangleAlert size={16} className="!mt-0" />
      ) : (
        <Check size={16} className="!mt-0" />
      )}
      <div className="flex min-w-0 flex-1 items-center gap-1">
        <span className="min-w-0">
          <b>
            {count > 0
              ? t(plural('mcp.check.problems', count), { count })
              : t(plural('mcp.check.allGood', total), { count: total })}
          </b>
          <span className="opacity-70"> · {details.join(' · ')}</span>
        </span>
        {/* Playful's dark note is a light fill, so the icon takes the note's own text colour. */}
        <span className="flex shrink-0 opacity-70 [&_button]:!text-inherit [&_svg]:!text-inherit">
          <InfoTip hint={t('mcp.check.envNote')} />
        </span>
      </div>
      <Button size="sm" variant="secondary" disabled={running} onClick={onRun}>
        <RefreshCw size={14} />
        {t('mcp.check.rerun')}
      </Button>
    </div>
  );
}
