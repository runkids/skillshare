import { Fragment, useLayoutEffect, useMemo, useRef, useState } from 'react';
import {
  AlertCircle,
  Ban,
  Download,
  Eye,
  EyeOff,
  Folder,
  Maximize2,
  Pencil,
  SquareTerminal,
  Trash2,
  Webhook,
} from 'lucide-react';
import { hookMessage } from './hooksView';
import type { HookRunStats, HookRuns } from '../../api/hooks';
import { formatDateTime, formatNumber, plural, useI18n, useT } from '../../i18n';
import { highlightLines } from '../../lib/highlight';
import AgentTile from '../AgentTile';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import Switch from '../Switch';
import Tooltip from '../Tooltip';
import HookCode, { HookCopy } from './HookCode';
import { adoptable, ICON, removableIds } from './hooksBoardData';
import type { Slot } from './hookMoments';
import { formatCommand } from './hooksImport';
import type { HookOwner } from './hooksModel';

/** The mark a card has on the canvas, again wherever the panel speaks of it. */
export function Mark({ owner, slot, agent }: { owner?: HookOwner; slot?: Slot; agent?: string }) {
  if (agent && !agent.startsWith('p:')) return <AgentTile target={agent} size="lg" />;
  const Icon = agent ? Folder : slot ? ICON[slot] : owner?.mine ? Webhook : SquareTerminal;
  return (
    <span className={`ss-cat ${owner?.mine ? 'hooks' : 'plain'}`} aria-hidden="true">
      <Icon size={16} data-mo={agent ? undefined : slot} />
    </span>
  );
}

/** A whole command, one statement per line; the button copies it as it was written. */
export const CommandCode = ({ text }: { text: string }) => (
  <HookCode text={text.includes('\n') ? text : formatCommand(text)} copy={text} lang="sh" />
);

/** Up to six lines at once; a longer command opens over the page, where it has the room to be read. */
export function HookCommand({ text }: { text: string }) {
  const t = useT();
  const code = useRef<HTMLElement>(null);
  const [long, setLong] = useState(false);
  const [all, setAll] = useState(false);
  useLayoutEffect(() => {
    const el = code.current;
    if (el) setLong(el.scrollHeight > el.clientHeight + 2);
  }, [text]);
  const lines = useMemo(() => highlightLines(text, 'sh'), [text]);
  return (
    <div className="flex flex-col rounded-[var(--r-inner)] bg-sunken">
      <div className="flex items-start gap-1 py-2 pl-3 pr-3">
        <code
          ref={code}
          dir="ltr"
          className="ss-tok max-h-[calc(6*1.6*12px)] min-w-0 flex-1 overflow-hidden whitespace-pre-wrap font-mono text-[12px] leading-[1.6] [overflow-wrap:anywhere]"
        >
          {lines.map((line, i) => (
            <Fragment key={i}>
              {i > 0 && '\n'}
              {line}
            </Fragment>
          ))}
        </code>
        <HookCopy value={text} title={t('hooks.board.copyCommand')} />
      </div>
      {long && (
        <button
          type="button"
          aria-haspopup="dialog"
          className="flex min-h-8 items-center gap-1 px-3 text-xs font-medium text-ink-2 [border-top:var(--sep)] hover:text-ink"
          onClick={() => setAll(true)}
        >
          <Maximize2 size={12} />
          {t('hooks.board.fullCommand')}
        </button>
      )}
      <DialogShell
        open={all}
        onClose={() => setAll(false)}
        padding="none"
        maxWidth="4xl"
        ariaLabel={t('hooks.board.command')}
      >
        <DialogHeader title={t('hooks.board.command')} onClose={() => setAll(false)} />
        <div className="db">
          <CommandCode text={text} />
        </div>
      </DialogShell>
    </div>
  );
}

/** The run log as it stands: asked for, failed, or here. Only Claude keeps one. */
export interface RunLog {
  runs?: HookRuns;
  loading: boolean;
  error?: string;
}

/** The last seven days of one hook or program; `why` stands in when there is nothing to count. */
export function RunsChart({ log, run, why }: { log: RunLog; run?: HookRunStats; why?: string }) {
  const t = useT();
  const { locale } = useI18n();
  if (log.loading && !why)
    return (
      <p className="text-[13px] text-ink-3" role="status">
        {t('hooks.board.runs.loading')}
      </p>
    );
  if (log.error && !why)
    return (
      <p className="text-[13px] text-bad">{t('hooks.board.runs.failed', { error: log.error })}</p>
    );
  if (!run || why)
    return <p className="text-[13px] text-ink-2">{why ?? t('hooks.board.runs.none')}</p>;
  const dates = log.runs?.dates ?? [];
  // A day is a date, not a moment: without the time it would read as UTC midnight.
  const day = (i: number) =>
    formatDateTime(`${dates[i]}T12:00:00`, locale, { month: 'numeric', day: 'numeric' });
  const max = Math.max(...run.days);
  const total = run.days.reduce((a, b) => a + b, 0);
  const count = (n: number) =>
    t(plural('hooks.board.runs.times', n), { count: formatNumber(n, locale) });
  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-baseline gap-2">
        <span className="text-[22px] font-semibold leading-none tracking-[-0.02em]">
          {formatNumber(total, locale)}
        </span>
        <span className="text-[13px] text-ink-2">{t(plural('hooks.board.runs.label', total))}</span>
        <span className="ml-auto text-xs text-ink-3">
          {t('hooks.board.runs.timing', { p50: run.p50, p95: run.p95 })}
        </span>
      </div>
      <div
        className="hb-days"
        role="img"
        aria-label={run.days.map((v, i) => `${day(i)} ${count(v)}`).join(t('hooks.board.listSep'))}
      >
        {run.days.map((v, i) => (
          <Tooltip key={i} content={`${day(i)} ${count(v)}`}>
            <span className="flex h-14 w-9 items-end justify-center">
              <i style={{ height: v ? Math.max(2, (v / max) * 54) : 0 }} />
            </span>
          </Tooltip>
        ))}
      </div>
      <div className="flex justify-between text-[11px] text-ink-3">
        <span>{day(0)}</span>
        <span>{t('hooks.board.runs.week')}</span>
        <span>{day(run.days.length - 1)}</span>
      </div>
    </div>
  );
}

/** What can be done with one hook or program; the page decides which apply. */
export interface OwnerHandlers {
  busy: boolean;
  onToggle: (owner: HookOwner, on: boolean) => void;
  onRemove: (owner: HookOwner) => void;
  onEdit: (owner: HookOwner) => void;
  onView: (owner: HookOwner) => void;
  onFix: (owner: HookOwner) => void;
  onCompare: (owner: HookOwner) => void;
  onBlock: (owner: HookOwner) => void;
  onUnblock: (owner: HookOwner) => void;
  onHide: (owner: HookOwner) => void;
  onDrop: (owner: HookOwner, ids?: string[]) => void;
  onAdopt: (owner: HookOwner) => void;
}

export function OwnerSwitch({ owner, on }: { owner: HookOwner; on: OwnerHandlers }) {
  const t = useT();
  if (!owner.mine || !owner.entry || owner.problem) return null;
  return (
    <Switch
      checked={!owner.off}
      disabled={on.busy}
      aria-label={t('hooks.enableSwitch', { name: owner.name })}
      onChange={(v) => on.onToggle(owner, v)}
    />
  );
}

/** The buttons of one owner: what takes it away first, then what changes it. */
export function OwnerButtons({
  owner,
  on,
  brief,
}: {
  owner: HookOwner;
  on: OwnerHandlers;
  /** Beside the canvas, where each file's content opens from its own row. */
  brief?: boolean;
}) {
  const t = useT();
  if (owner.mine) {
    if (!owner.entry) return null;
    return (
      <>
        <Button size="sm" variant="ghost" onClick={() => on.onRemove(owner)}>
          <Trash2 size={14} />
          {t('mcp.remove')}
        </Button>
        <span className="flex-1" />
        {!brief && (
          <Button size="sm" variant="ghost" onClick={() => on.onView(owner)}>
            <Eye size={14} />
            {t('hooks.viewConfig')}
          </Button>
        )}
        <Button size="sm" variant="secondary" onClick={() => on.onEdit(owner)}>
          <Pencil size={14} />
          {t('mcp.edit')}
        </Button>
      </>
    );
  }
  if (owner.other) return null;
  return (
    <>
      {removableIds(owner).length > 0 && (
        <Button size="sm" variant="ghost" onClick={() => on.onDrop(owner)}>
          <Trash2 size={14} />
          {t('mcp.remove')}
        </Button>
      )}
      {/* Labels too long for one row leave the last button a row of its own, which it fills. */}
      <span className="grow-[1000]" />
      {Boolean(owner.rules?.length) && !owner.blocked && (
        <>
          <Button size="sm" variant="ghost" onClick={() => on.onHide(owner)}>
            <EyeOff size={14} />
            {t('hooks.board.hideHere')}
          </Button>
          <Button size="sm" variant="ghost" onClick={() => on.onBlock(owner)}>
            <Ban size={14} />
            {t('hooks.board.block')}
          </Button>
        </>
      )}
      {owner.blocked ? (
        <Button size="sm" variant="secondary" onClick={() => on.onUnblock(owner)}>
          {t('hooks.board.unblock')}
        </Button>
      ) : (
        adoptable(owner) && (
          <Button
            size="sm"
            variant="secondary"
            className={brief ? 'grow' : ''}
            onClick={() => on.onAdopt(owner)}
          >
            <Download size={14} />
            {t('hooks.board.adopt')}
          </Button>
        )
      )}
    </>
  );
}

/** What stands in the way of an owner's hooks, each with the way past it. */
export function OwnerNotes({ owner, on }: { owner: HookOwner; on: OwnerHandlers }) {
  const t = useT();
  const notes = [
    owner.problem && (
      <div key="fix" className="flex items-center gap-2">
        <AlertCircle size={15} className="shrink-0 text-bad" />
        <span className="min-w-0 flex-1 text-[13px] font-semibold text-bad">
          {t('hooks.fix.needed')}
        </span>
        <Button
          size="sm"
          variant="secondary"
          aria-label={t('hooks.fix.showFor', { name: owner.name })}
          onClick={() => on.onFix(owner)}
        >
          {t('hooks.fix.show')}
        </Button>
      </div>
    ),
    owner.conflicts.length > 0 && (
      <div key="conflict" className="flex items-center gap-2">
        <AlertCircle size={15} className="shrink-0 text-warn" />
        <span className="min-w-0 flex-1 text-[13px] font-semibold text-warn">
          {t('hooks.board.conflictNote')}
        </span>
        <Button size="sm" variant="secondary" onClick={() => on.onCompare(owner)}>
          {t('hooks.board.compare')}
        </Button>
      </div>
    ),
    // Why sync leaves this hook out, as the server words it.
    ...[...new Set(owner.hooks.flatMap((h) => (h.state === 'held' && h.reason) || []))].map(
      (reason) => (
        <p key={reason} className="text-[13px] text-warn">
          {hookMessage(t, reason)}
        </p>
      ),
    ),
    owner.blocked && owner.hooks.some((h) => h.state !== 'held') && (
      <p key="blocked" className="text-[13px] text-ink-2">
        {t('hooks.board.blockedNote')}
      </p>
    ),
    owner.other && (
      <p key="other" className="text-[13px] text-ink-2">
        {t('hooks.board.otherConfig')}
      </p>
    ),
    owner.mine && !owner.entry && (
      <p key="gone" className="text-[13px] text-ink-2">
        {t('hooks.board.leavingNote')}
      </p>
    ),
  ].filter(Boolean);
  if (!notes.length) return null;
  return <div className="flex flex-col gap-2.5">{notes}</div>;
}
