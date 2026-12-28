import { useState } from 'react';
import {
  AlertCircle,
  Archive,
  ChevronRight,
  CircleCheck,
  ListChecks,
  RefreshCw,
} from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { useQueryClient } from '@tanstack/react-query';
import type { MCPPlan } from '../../api/mcp';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import MCPNotices from './MCPNotices';
import Reveal from '../Reveal';
import { RailLine, SyncBox } from '../StatusRail';
import SyncResultList from '../SyncResultList';
import { MCP_CHANGED, mcpGroups, projectLabels, runSync } from '../sync/syncView';
import { useT, plural } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { groupByServer, offListFor, targetLabel, writes, type MCPChange } from './mcpView';
import { invalidate } from '../../lib/queryEvents';

/** Lines shown before the rest fold away, so the Sync button stays in view. */
const OPEN_LINES = 8;

/**
 * One line per server and action. Ten Agents in three projects would otherwise make thirty lines
 * per server; the line opens to name them. Without `roots` the changes are one project's, which
 * needs no naming.
 */
function ChangeGroups({ changes, roots }: { changes: MCPChange[]; roots?: string[] }) {
  const t = useT();
  const [open, setOpen] = useState('');
  const [all, setAll] = useState(false);
  const groups = groupByServer(changes, roots);
  // One folded line would take as much room as its button.
  const shown = all || groups.length <= OPEN_LINES + 1 ? groups : groups.slice(0, OPEN_LINES);
  const rest = groups.length - shown.length;
  const opens = (g: (typeof groups)[number]) => g.targets.length > 1 || g.places.length > 1;
  const labels = projectLabels(
    groups.flatMap((g) => g.places.flatMap((p) => p.root ?? [])),
    [],
  );
  const placeLabel = (root?: string) =>
    root ? (labels.get(root) ?? '') : t('resources.targets.global');
  /** Where a group lands: nothing for the global files alone, one project by name, more by count. */
  const where = (places: { root?: string }[]) => {
    const inProjects = places.filter((p) => p.root);
    if (inProjects.length === 0) return [];
    return [
      ...(inProjects.length < places.length ? [placeLabel()] : []),
      inProjects.length === 1
        ? placeLabel(inProjects[0].root)
        : t(plural('mcp.shared.badge', inProjects.length), { count: inProjects.length }),
    ];
  };
  return (
    <div className="flex flex-col gap-1.5">
      {shown.map((g) => {
        const key = g.key;
        const word = t(`mcp.status.${g.action}`);
        const named = where(g.places);
        if (!opens(g)) {
          return (
            // Clear of the arrow column, so the words line up.
            <div key={key} className={groups.some(opens) ? 'pe-5' : ''}>
              <RailLine
                name={g.name}
                agent={[targetLabel(g.targets[0]), ...named].join(' · ')}
                word={word}
              />
            </div>
          );
        }
        const expanded = open === key;
        return (
          <div key={key} className="flex flex-col gap-1.5">
            <button
              type="button"
              aria-expanded={expanded}
              className="flex items-baseline gap-1.5 text-left text-[13px] text-ink-2"
              onClick={() => setOpen(expanded ? '' : key)}
            >
              <span
                className="max-w-[45%] shrink-0 truncate font-mono text-[12.5px] font-semibold text-ink"
                title={g.name}
              >
                {g.name}
              </span>
              <span className="min-w-0 flex-1 truncate">
                →{' '}
                {[
                  t(plural('mcp.agents', g.targets.length), { count: g.targets.length }),
                  ...named,
                ].join(' · ')}
              </span>
              <span className="shrink-0 font-mono text-xs text-ink">{word}</span>
              <ChevronRight
                size={14}
                className={`shrink-0 self-center transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${expanded ? 'rotate-90' : ''}`}
              />
            </button>
            <Reveal open={expanded} className="-mt-1.5">
              <div className="mt-1.5 flex max-h-60 flex-col gap-2 overflow-y-auto pb-1">
                {g.places.map((p) => (
                  <div key={p.root ?? ''} className="flex flex-wrap gap-1.5">
                    {named.length > 0 && (
                      <span
                        className="w-full truncate text-xs font-semibold text-ink-2"
                        title={p.root && shortenHome(p.root)}
                      >
                        {placeLabel(p.root)}
                      </span>
                    )}
                    {p.targets.map((x) => (
                      <span key={x} className="ss-tag inline-flex items-center gap-1">
                        <AgentIcon target={x} size={12} />
                        {targetLabel(x)}
                      </span>
                    ))}
                  </div>
                ))}
              </div>
            </Reveal>
          </div>
        );
      })}
      {rest > 0 && (
        <button type="button" className="ss-more self-start" onClick={() => setAll(true)}>
          {t(plural('sync.more', rest), { count: rest })}
        </button>
      )}
    </div>
  );
}

/**
 * Confirm, then write the whole MCP plan, laid out like the Skills sync dialog: a row per Agent file.
 * The plan is global, so a project's box still syncs every project.
 */
export function MCPSyncDialog({
  plan,
  shown,
  onClose,
}: {
  plan: MCPPlan;
  shown: number;
  onClose: () => void;
}) {
  const t = useT();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [running, setRunning] = useState(false);
  const [error, setError] = useState('');
  const [done, setDone] = useState(false);
  const pending = plan.changes.filter(writes);
  // A file under an mcp.projects root is named by its project, as the Claude off list already is.
  // The plan's root says which, as projectOf reads it: the path alone is ambiguous under nested roots.
  const groups = mcpGroups({ ...plan, changes: pending }).map((g) => ({
    ...g,
    project: g.project ?? pending.find((c) => c.path === g.path && !offListFor(c))?.root,
  }));
  // Agents that get servers but have nothing to write fold into the closing line.
  const inSync = [...new Set(plan.changes.map((c) => c.target))]
    .filter((x) => plan.changes.every((c) => c.target !== x || c.action === 'unchanged'))
    .map(targetLabel);
  const outside = pending.length - shown;
  const title = t('mcp.syncButton');

  const sync = async () => {
    setRunning(true);
    setError('');
    try {
      await runSync({ resources: null, extras: false, mcp: plan, force: false });
      setDone(true);
    } catch (e) {
      const message = (e as Error).message;
      setError(message === MCP_CHANGED ? t('sync.mcpChanged') : message);
    } finally {
      setRunning(false);
      void invalidate(queryClient, 'mcpSynced');
    }
  };

  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      maxWidth="2xl"
      preventClose={running}
      ariaLabel={title}
    >
      <DialogHeader
        title={done ? t('syncPreview.titleComplete') : title}
        subtitle={!done ? t('mcp.syncDialog.subtitle') : null}
      />
      <div className="db">
        {done ? (
          <div className="ss-note inf">
            <CircleCheck size={16} />
            <span className="flex-1">{t('mcp.syncDialog.done')}</span>
          </div>
        ) : (
          <>
            <MCPNotices notices={plan.notices} />
            {/* One row per Agent file can outgrow the dialog; scroll the list so the buttons stay reachable. */}
            <SyncResultList
              groups={groups}
              inSync={inSync}
              className="max-h-[50vh] !overflow-y-auto"
            />
            {outside > 0 && (
              <p className="text-[13px] text-ink-2">
                {t(plural('mcp.syncDialog.outside', outside), { count: outside })}
              </p>
            )}
          </>
        )}
        {error && (
          <div className="ss-note bad">
            <AlertCircle size={16} />
            <span className="flex-1">{error}</span>
          </div>
        )}
      </div>
      <div className="df">
        {done ? (
          <Button variant="primary" onClick={onClose}>
            {t('syncPreview.closeButton')}
          </Button>
        ) : (
          <>
            <Button variant="secondary" onClick={onClose} disabled={running}>
              {t('syncPreview.cancelButton')}
            </Button>
            {/* A moved plan is stale: close and reopen from the refreshed box instead of retrying it. */}
            {!error && (
              <Button onClick={() => void sync()} loading={running}>
                {t('syncPreview.syncNowButton')}
              </Button>
            )}
          </>
        )}
        <button
          type="button"
          className="ss-more order-first mr-auto"
          onClick={() => {
            onClose();
            void navigate('/sync');
          }}
          disabled={running}
        >
          {t('syncPreview.openSyncPage')}
        </button>
      </div>
    </DialogShell>
  );
}

export interface MCPRailActionsProps {
  /** Offered only while there are servers to check. */
  check?: { running: boolean; run: () => unknown };
  /** Offered only when backups exist. */
  onBackups?: () => void;
}

/** The page's quiet upkeep actions, kept with the sync state rather than in the page header. */
export function MCPRailActions({ check, onBackups }: MCPRailActionsProps) {
  const t = useT();
  if (!check && !onBackups) return null;
  return (
    <div className="flex flex-col items-start gap-0.5">
      {check && (
        <Button
          className="flush"
          size="sm"
          variant="ghost"
          loading={check.running}
          onClick={() => void check.run()}
        >
          {!check.running && <ListChecks size={14} />}
          {t(check.running ? 'mcp.check.running' : 'mcp.check.button')}
        </Button>
      )}
      {onBackups && (
        <Button className="flush" size="sm" variant="ghost" onClick={onBackups}>
          <Archive size={14} />
          {t('mcp.backups')}
        </Button>
      )}
    </div>
  );
}

/** What Sync would write, a line per server. */
export default function MCPSyncBox({
  changes,
  roots,
  plan,
  check,
  onBackups,
}: {
  changes: MCPChange[];
  /** Every project's folder, to name where a change lands. Left out for one project's changes. */
  roots?: string[];
  plan: MCPPlan;
} & MCPRailActionsProps) {
  const t = useT();
  const navigate = useNavigate();
  // Held while the dialog is open, so the list it confirms stays put when the queries refresh.
  const [reviewing, setReviewing] = useState<{ plan: MCPPlan; shown: number } | null>(null);
  const pending = changes.filter(writes);
  return (
    <SyncBox
      tone={pending.length > 0 ? 'warn' : 'ok'}
      state={
        pending.length > 0
          ? t(plural('mcp.pending', pending.length), { count: pending.length })
          : t('targets.state.synced')
      }
    >
      {pending.length > 0 && (
        <>
          <ChangeGroups changes={pending} roots={roots} />
          {/* A blocked plan applies nothing; the Sync page shows why. */}
          {plan.blocked ? (
            <Button className="w-full justify-center" onClick={() => navigate('/sync')}>
              {t('mcp.reviewInSync')}
              <ChevronRight size={15} />
            </Button>
          ) : (
            <Button
              className="w-full justify-center"
              onClick={() => setReviewing({ plan, shown: pending.length })}
            >
              <RefreshCw size={15} />
              {t('mcp.syncButton')}
            </Button>
          )}
        </>
      )}
      {/* With changes pending, the state and the button already say what is left to write. */}
      {pending.length === 0 && (
        <>
          <p className="text-[13px] leading-normal text-ink-2">{t('mcp.syncHint')}</p>
          <button type="button" className="ss-more self-start" onClick={() => navigate('/sync')}>
            {t('mcp.reviewInSync')}
          </button>
        </>
      )}
      {(check || onBackups) && (
        <>
          <div className="[border-top:var(--sep)]" />
          <MCPRailActions check={check} onBackups={onBackups} />
        </>
      )}
      {reviewing && <MCPSyncDialog {...reviewing} onClose={() => setReviewing(null)} />}
    </SyncBox>
  );
}
