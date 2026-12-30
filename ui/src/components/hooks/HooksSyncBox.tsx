import { Fragment, useState } from 'react';
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { AlertCircle, ChevronRight, CircleCheck, RefreshCw, ShieldCheck } from 'lucide-react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  hooksApi,
  type HookChange,
  type HookEntry,
  type HookMutation,
  type HookPlan,
} from '../../api/hooks';
import { useTheme } from '../../context/ThemeContext';
import { useT, plural } from '../../i18n';
import { relativeTo, shortenHome } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import Reveal from '../Reveal';
import Spinner from '../Spinner';
import { RailLine, SyncBox } from '../StatusRail';
import { projectLabels } from '../sync/syncView';
import { useAppContext } from '../../context/AppContext';
import CodexTrustDialog from './CodexTrustDialog';
import HooksPreview from './HooksPreview';
import {
  actionLabel,
  agentOfKey,
  fileName,
  groupChanges,
  hookLabel,
  needsTakeover,
  rootPlan,
  writes,
} from './hooksView';
import { invalidate } from '../../lib/queryEvents';

/**
 * Confirm, then write. The dialog previews afresh and applies exactly that plan, so a source or native
 * file that changed since the page loaded is refused, not overwritten.
 */
export function HooksSyncDialog({
  project,
  takeover,
  canTakeOver,
  onClose,
}: {
  project?: string;
  /** Replace this hook's conflicting native outputs. That plan applies as a whole, since `replace` is not kept in the source. */
  takeover?: { name: string; entry: HookEntry };
  /** Offered on the conflicts of a sync: stages take-over for that hook in this preview. */
  canTakeOver?: (c: HookChange) => boolean;
  onClose: () => void;
}) {
  const t = useT();
  const cache = useQueryClient();
  const [replacing, setReplacing] = useState<string[]>(() => (takeover ? [takeover.name] : []));
  const mutation: HookMutation =
    replacing.length === 1 && takeover && replacing[0] === takeover.name
      ? { ...(project && { project }), name: takeover.name, entry: takeover.entry, replace: true }
      : replacing.length > 0
        ? { ...(project && { project }), replaceNames: replacing }
        : {};
  const {
    data: plan,
    error: previewError,
    isPending,
  } = useQuery({
    queryKey: queryKeys.hooksSyncPreview(project ?? '', replacing),
    queryFn: () => hooksApi.preview(mutation),
    gcTime: 0,
    retry: false,
  });
  // A project sees and is blocked by only its own root, takeover included; the revision is still the whole plan's.
  const view = plan && rootPlan(plan, project);
  const [running, setRunning] = useState(false);
  const [error, setError] = useState('');
  const [done, setDone] = useState(false);
  const canStage = canTakeOver
    ? (c: HookChange) => !replacing.includes(c.name) && canTakeOver(c)
    : undefined;
  const remainingTakeovers = canStage
    ? [...new Set((view?.changes ?? []).filter(canStage).map((c) => c.name))]
    : [];
  const stageTakeover = canStage
    ? (name: string) => setReplacing((prev) => (prev.includes(name) ? prev : [...prev, name]))
    : undefined;

  const sync = async () => {
    if (!plan) return;
    setRunning(true);
    setError('');
    try {
      // A project writes only its own root; the global scope writes the whole plan, as the MCP box does.
      if (project && replacing.length === 0) await hooksApi.syncProject(project, plan.revision);
      else await hooksApi.configure(mutation, plan.revision, true);
      setDone(true);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setRunning(false);
      void invalidate(cache, 'hooksSynced');
    }
  };
  const title =
    replacing.length === 1
      ? t('hooks.takeoverTitle', { name: replacing[0] })
      : replacing.length > 1
        ? t('hooks.takeover')
        : t('hooks.syncButton');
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
        subtitle={
          !done
            ? replacing.length > 0
              ? t('hooks.takeoverMessage')
              : t(project ? 'hooks.syncDialog.subtitle' : 'hooks.syncDialog.globalSubtitle')
            : null
        }
      />
      <div className="db">
        {done ? (
          <div className="ss-note inf">
            <CircleCheck size={16} />
            <span className="flex-1">{t('hooks.syncDialog.done')}</span>
          </div>
        ) : isPending ? (
          <Spinner size="sm" />
        ) : (
          view && <HooksPreview plan={view} canTakeOver={canStage} onTakeover={stageTakeover} />
        )}
        {(previewError || error) && (
          <div className="ss-note bad" role="alert">
            <AlertCircle size={16} />
            <span className="flex-1 whitespace-pre-wrap">{previewError?.message ?? error}</span>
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
            {/* A refused write means the plan moved: close and reopen for a fresh one rather than retry it. */}
            {!error && remainingTakeovers.length > 0 && (
              <Button
                variant="secondary"
                disabled={running}
                onClick={() =>
                  setReplacing((prev) => [...new Set([...prev, ...remainingTakeovers])])
                }
              >
                {t('hooks.takeover')}
              </Button>
            )}
            {!error && (
              <Button
                onClick={() => void sync()}
                loading={running}
                disabled={!view || view.blocked}
              >
                {t('syncPreview.syncNowButton')}
              </Button>
            )}
          </>
        )}
      </div>
    </DialogShell>
  );
}

/** Lines shown before the rest fold away, so the button stays in view. */
const OPEN_LINES = 8;

/** The first lines of a long list, with a button for the rest. */
function Folded<T>({
  items,
  children,
}: {
  items: T[];
  children: (item: T, i: number) => ReactNode;
}) {
  const t = useT();
  const [all, setAll] = useState(false);
  // One folded line would take as much room as its button.
  const shown = all || items.length <= OPEN_LINES + 1 ? items : items.slice(0, OPEN_LINES);
  const rest = items.length - shown.length;
  return (
    <>
      {shown.map(children)}
      {rest > 0 && (
        <button type="button" className="ss-more self-start" onClick={() => setAll(true)}>
          {t(plural('sync.more', rest), { count: rest })}
        </button>
      )}
    </>
  );
}

/** Pending changes, a line per hook and action; one with several targets opens to their files. `named`: put a project's lines under its name. */
function PendingGroups({ changes, named }: { changes: HookChange[]; named: boolean }) {
  const t = useT();
  const [open, setOpen] = useState('');
  const all = groupChanges(changes);
  // A project's lines together, after the global ones.
  const roots = [...new Set(all.map((g) => g.root ?? ''))].sort();
  const groups = roots.flatMap((root) => all.filter((g) => (g.root ?? '') === root));
  const labels = projectLabels(roots.filter(Boolean), []);
  const opens = groups.some((g) => g.changes.length > 1);
  return (
    <div className="flex flex-col gap-1.5">
      <Folded items={groups}>
        {(g, i) => {
          const heading = named && g.root && g.root !== groups[i - 1]?.root && (
            <span
              className="truncate pt-1 text-xs font-semibold text-ink-2"
              title={shortenHome(g.root)}
            >
              {labels.get(g.root) ?? shortenHome(g.root)}
            </span>
          );
          const word = actionLabel(t, g.action);
          if (g.changes.length === 1) {
            return (
              <Fragment key={g.key}>
                {heading}
                {/* Clear of the arrow column, so the words line up. */}
                <div className={opens ? 'pe-5' : ''}>
                  <RailLine name={g.name} agent={hookLabel(g.changes[0].target)} word={word} />
                </div>
              </Fragment>
            );
          }
          const expanded = open === g.key;
          const targets = new Set(g.changes.map((c) => c.target)).size;
          return (
            <div key={g.key} className="flex flex-col gap-1.5">
              {heading}
              <button
                type="button"
                aria-expanded={expanded}
                className="flex items-baseline gap-1.5 text-left text-[13px] text-ink-2"
                onClick={() => setOpen(expanded ? '' : g.key)}
              >
                <span
                  className="max-w-[45%] shrink-0 truncate font-mono text-[12.5px] font-semibold text-ink"
                  title={g.name}
                >
                  {g.name}
                </span>
                <span className="min-w-0 flex-1 truncate">
                  → {t(plural('hooks.targetCount', targets), { count: targets })}
                </span>
                <span className="shrink-0 font-mono text-xs text-ink">{word}</span>
                <ChevronRight
                  size={14}
                  className={`shrink-0 self-center transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${expanded ? 'rotate-90' : ''}`}
                />
              </button>
              <Reveal open={expanded} className="-mt-1.5">
                <div className="mt-1.5 flex flex-col gap-0.5 pb-1 text-xs text-ink-2">
                  {g.changes.map((c) => (
                    <span key={`${c.path}:${c.target}`} className="break-all">
                      {hookLabel(c.target)} ·{' '}
                      {c.root ? relativeTo(c.root, c.path) : fileName(c.path)}
                    </span>
                  ))}
                </div>
              </Reveal>
            </div>
          );
        }}
      </Folded>
    </div>
  );
}

/** What Sync would write. This is Skillshare's side only: whether an Agent trusts and loads it is that Agent's call. */
export default function HooksSyncBox({
  plan,
  project,
  accounts = {},
  canTakeOver,
  onTakeover,
}: {
  plan: HookPlan;
  project?: string;
  /** Account target name → Agent, so `codex-2` counts as Codex. */ accounts?: Record<
    string,
    string
  >;
  canTakeOver?: (c: HookChange) => boolean;
  onTakeover?: (name: string) => void;
}) {
  const t = useT();
  const { baseStyle: style } = useTheme();
  const [reviewing, setReviewing] = useState(false);
  const { isProjectMode } = useAppContext();
  const [trusting, setTrusting] = useState(false);
  const pending = plan.changes.filter(writes);
  // A project prop denotes a global hooks.projects block, not a project-mode dashboard.
  // Trust covers the hooks on disk, so it waits until pending changes are synced.
  const hasCodex =
    !project &&
    (!isProjectMode || !plan.blocked) &&
    pending.length === 0 &&
    plan.changes.some((c) => !c.root && agentOfKey(accounts, c.target) === 'codex');
  const conflicts = plan.changes.filter((c) => c.action === 'conflict');
  const inactive = plan.changes.filter((c) => c.action === 'inactive' || c.inactiveReason);
  const inactiveReasons = [
    ...new Set(inactive.map((c) => c.inactiveReason || c.message).filter(Boolean)),
  ];
  // A project counts hooks, as its list groups each hook's targets into one line.
  const pendingHooks = new Set(pending.map((c) => c.name)).size;
  const state =
    pending.length > 0
      ? project
        ? t(plural('projects.hooks.pending', pendingHooks), { count: pendingHooks })
        : t(plural('mcp.pending', pending.length), { count: pending.length })
      : conflicts.length > 0
        ? t(conflicts.every(needsTakeover) ? 'hooks.status.unmanaged' : 'mcp.status.conflict')
        : inactive.length > 0
          ? t('hooks.status.inactive')
          : t('targets.state.synced');
  return (
    // The clean theme is black and white only; playful keeps its tint.
    <SyncBox
      tone={
        pending.length > 0 || conflicts.length > 0 || inactive.length > 0
          ? style === 'clean'
            ? 'plain'
            : 'warn'
          : style === 'clean'
            ? 'plain'
            : 'ok'
      }
      state={state}
    >
      {pending.length > 0 && <PendingGroups changes={pending} named={!project && !isProjectMode} />}
      {conflicts.length > 0 && (
        <div className="flex flex-col gap-2">
          <Folded items={groupChanges(conflicts)}>
            {({ key, name, root, changes }) => {
              const targets = [...new Set(changes.map((c) => hookLabel(c.target)))].join(', ');
              return (
                <div key={key} className="flex flex-col gap-0.5 text-xs">
                  <span className="flex items-center gap-1.5">
                    <AlertCircle size={13} className="shrink-0 text-warn" />
                    <span
                      className="max-w-[45%] shrink-0 truncate font-mono font-semibold"
                      title={name}
                    >
                      {name}
                    </span>
                    <span className="min-w-0 truncate text-ink-2" title={targets}>
                      {targets}
                    </span>
                  </span>
                  {changes.length === 1 && (
                    <span className="truncate font-mono text-ink-3" title={changes[0].path}>
                      {shortenHome(changes[0].path)}
                    </span>
                  )}
                  {root && !project && (
                    <Link
                      to={`/projects/${encodeURIComponent(root)}?tab=hooks`}
                      className="w-fit font-semibold text-ink-2 hover:text-ink"
                    >
                      {shortenHome(root)}
                    </Link>
                  )}
                  {onTakeover && canTakeOver?.(changes[0]) && (
                    <button
                      type="button"
                      className="w-fit font-semibold text-ink-2 hover:text-ink"
                      aria-label={`${t('hooks.takeoverMenu')} · ${name}`}
                      onClick={() => onTakeover(name)}
                    >
                      {t('hooks.takeoverMenu')}
                    </button>
                  )}
                </div>
              );
            }}
          </Folded>
        </div>
      )}
      {(pending.length > 0 || conflicts.length > 0) && (
        // A blocked plan stays reviewable; the dialog is what refuses to write it.
        <Button
          className="w-full justify-center"
          variant={plan.blocked ? 'secondary' : undefined}
          onClick={() => setReviewing(true)}
        >
          {plan.blocked ? <AlertCircle size={15} /> : <RefreshCw size={15} />}
          {t(plan.blocked ? 'hooks.viewConflicts' : 'hooks.syncButton')}
        </Button>
      )}
      {hasCodex && (
        <Button
          className="w-full justify-center"
          variant="secondary"
          onClick={() => setTrusting(true)}
        >
          <ShieldCheck size={15} />
          {t('hooks.codexTrust.button')}
        </Button>
      )}
      {inactiveReasons.map((reason) => (
        <p key={reason} className="text-xs leading-normal text-ink-2">
          {reason}
        </p>
      ))}
      {/* With changes pending, the state and the button already say what is left to write. */}
      {pending.length === 0 && conflicts.length === 0 && (
        <p className="text-xs leading-normal text-ink-2">{t('hooks.syncHint')}</p>
      )}
      {trusting && <CodexTrustDialog onClose={() => setTrusting(false)} />}
      {reviewing && (
        <HooksSyncDialog
          project={project}
          canTakeOver={canTakeOver}
          onClose={() => setReviewing(false)}
        />
      )}
    </SyncBox>
  );
}
