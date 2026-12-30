import { useEffect, useEffectEvent, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { ChevronDown, Search } from 'lucide-react';
import { ApiError, type Skill } from '../../api/client';
import { plural, useT } from '../../i18n';
import { groupTargets, limitedSkills, switchedOn, type GroupTarget } from '../../lib/groupTargets';
import { useSyncMatrix } from '../../hooks/useSyncMatrix';
import { useMenuPresence } from '../../hooks/usePresence';
import { useDismiss } from '../../hooks/useDismiss';
import { useTargetSwitch } from '../../hooks/useTargetSwitch';
import AgentIcon from '../AgentIcon';
import ConfirmDialog from '../ConfirmDialog';
import { SwitchMark } from '../Switch';
import { useToast } from '../Toast';

const WIDTH = 300;

/** Turning targets off, waiting for the user to confirm. */
type Pending = { targets: string[]; all: boolean };

/** What the panel opens from: a button's box, or the point a menu was opened at. */
export type PanelAnchor = { left: number; right: number; top: number; bottom: number };

/** How many targets get every skill in `pool`, as the row logos show it. */
function useTargetCount(pool: Skill[]) {
  const { matrix } = useSyncMatrix();
  const rows = groupTargets(pool, matrix);
  return { on: rows.filter((r) => r.on === r.total).length, total: rows.length };
}

/**
 * The one place the Skills page sets where skills go (#1201): a panel with one switch per target,
 * for a group, a folder, a selection or one skill. Turning a target off writes the skills to its
 * exclude list, after a confirm; turning it on takes them off again. A target that no switch can
 * change (symlink mode, or the skills' own targets field) is shown locked, as on a skill's page.
 * `ignore` is the button that opened it, so a click on that button toggles instead of reopening.
 */
export function TargetPanel({
  open,
  onClose,
  anchor,
  align = 'start',
  name,
  pool,
  ignore,
}: {
  open: boolean;
  onClose: () => void;
  anchor: PanelAnchor | null;
  /** Which edge of the anchor the panel lines up with. */
  align?: 'start' | 'end';
  name: string;
  pool: Skill[];
  ignore?: React.RefObject<HTMLElement | null>;
}) {
  const t = useT();
  const { toast } = useToast();
  const { matrix } = useSyncMatrix();
  const [query, setQuery] = useState('');
  const [pending, setPending] = useState<Pending | null>(null);
  const [pos, setPos] = useState({ top: 0, left: 0, up: false });
  const panelRef = useRef<HTMLDivElement>(null);
  const menu = useMenuPresence(open);
  const write = useTargetSwitch();
  const busy = write.busy;

  const rows = groupTargets(pool, matrix);
  // A disabled skill syncs nowhere and has no row to count: the switches leave its filters alone.
  const names = pool.filter((s) => !s.disabled).map((s) => s.flatName);
  const limited = limitedSkills(pool, matrix);
  // One skill is on or off at a target; "1/1" says nothing more.
  const counts = pool.length > 1;
  // A fresh search the next time it opens.
  const close = () => {
    setQuery('');
    onClose();
  };

  // Under the anchor; above it when there is no room below.
  useLayoutEffect(() => {
    if (!open || !anchor) return;
    const height = panelRef.current?.offsetHeight ?? 0;
    const up = anchor.bottom + 6 + height > window.innerHeight - 8 && anchor.top - 6 - height > 8;
    const left = align === 'end' ? anchor.right - WIDTH : anchor.left;
    setPos({
      top: up ? anchor.top - 6 - height : anchor.bottom + 6,
      left: Math.max(8, Math.min(left, window.innerWidth - WIDTH - 8)),
      up,
    });
  }, [open, anchor, align, rows.length]);

  // Closes on a click outside it or its button, and on Escape; while a confirm is open, that owns
  // the keyboard and the clicks.
  useDismiss(panelRef, open && !pending, close, ignore);
  // And when the page scrolls under it. A scroll just before it opened, such as the one that brought
  // its button into view, is reported at the next frame: listen from that frame on.
  const onScroll = useEffectEvent((e: Event) => {
    if (!(e.target instanceof Node && panelRef.current?.contains(e.target))) close();
  });
  useEffect(() => {
    if (!open || pending) return;
    const listen = (e: Event) => onScroll(e);
    const frame = requestAnimationFrame(() =>
      window.addEventListener('scroll', listen, { passive: true, capture: true }),
    );
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener('scroll', listen, true);
    };
  }, [open, pending]);

  const apply = async (targets: string[], exclude: boolean) => {
    try {
      const res = await write.exclude.mutateAsync({ targets, names, exclude });
      for (const [target, count] of Object.entries(res.kept ?? {}))
        if (count > 0)
          toast(t(plural('resources.groupTargets.kept', count), { count, target }), 'warning');
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      setPending(null);
    }
  };

  // Lets the limited skills go to every target again; the target filters still apply.
  const clearLimits = async () => {
    const { done, failed } = await write.clearLimits.mutateAsync(limited);
    if (done > 0)
      toast(t(plural('resources.groupTargets.cleared', done), { count: done }), 'success');
    if (failed.length > 0) {
      const codeOf = (error: unknown) => (error instanceof ApiError ? error.code : undefined);
      const lines = failed.map(({ skill, error }) => {
        // One reason for every skill that is left, so it is said once.
        if (codeOf(error) === 'project_busy') return t('move.error.project_busy');
        const why =
          codeOf(error) === 'target_frontmatter'
            ? t('resources.targets.error.target_frontmatter')
            : (error as Error).message;
        return `${skill.name}: ${why}`;
      });
      toast([...new Set(lines)].join('\n'), 'error');
    }
  };

  // A partly on target turns on, as a mixed switch does; a full one asks before turning off.
  const flip = (r: GroupTarget) =>
    switchedOn(r) ? setPending({ targets: [r.target], all: false }) : apply([r.target], false);
  // A symlink-mode target gets every skill whatever the switch says, so "all" leaves it alone.
  const editable = rows.filter((r) => !r.locked);
  const allOn = editable.every(switchedOn);
  const flipAll = () =>
    allOn
      ? setPending({ targets: editable.map((r) => r.target), all: true })
      : apply(
          editable.filter((r) => !switchedOn(r)).map((r) => r.target),
          false,
        );

  const q = query.trim().toLowerCase();
  const shown = q ? rows.filter((r) => r.target.toLowerCase().includes(q)) : rows;
  const count = names.length;

  const item = ({
    key,
    label,
    onClick,
    checked,
    mixed,
    count,
    logo,
    locked,
    fixed = false,
    title,
  }: {
    key: string;
    label: string;
    onClick: () => void;
    checked: boolean;
    mixed: boolean;
    count?: string;
    logo?: string;
    locked?: GroupTarget['locked'];
    fixed?: boolean;
    title?: string;
  }) => (
    <button
      key={key}
      type="button"
      role="menuitemcheckbox"
      aria-checked={checked ? true : mixed ? 'mixed' : false}
      className="shrink-0 !h-[38px]"
      disabled={busy || fixed || !!locked}
      title={title}
      onClick={onClick}
    >
      {logo && <AgentIcon target={logo} size={16} />}
      <span className={`flex-1 truncate ${logo ? '' : 'font-medium'}`}>{label}</span>
      {locked && <span className="ss-tag">{locked}</span>}
      {counts && count && <span className="k">{count}</span>}
      {/* SwitchMark does not dim on :disabled; a locked one does, so it reads as fixed. */}
      <SwitchMark checked={checked} mixed={mixed} className={locked ? 'opacity-50' : ''} />
    </button>
  );

  // Why a row's switch cannot change all of it: the target's mode, or the skills' own targets field.
  const why = (r: GroupTarget) =>
    r.locked === 'symlink'
      ? t('resources.groupTargets.symlink')
      : r.locked === 'targets'
        ? t('resources.groupTargets.targetsField')
        : r.open < r.total
          ? t(plural('resources.groupTargets.partlyLimited', r.total - r.open), {
              count: r.total - r.open,
            })
          : undefined;
  // The "all" switch shows what it changes: the locked rows stay as they are.
  const allRows = editable.length > 0 ? editable : rows;
  const allCount = allRows.filter((r) => (r.locked ? r.on === r.total : switchedOn(r))).length;

  return (
    <>
      {menu.shown &&
        createPortal(
          <div
            ref={panelRef}
            role="dialog"
            aria-label={t('resources.groupTargets.button', { name })}
            {...menu.exitProps}
            className={`ss-menu fixed z-[60] ${pos.up ? 'origin-bottom-left' : 'origin-top-left'} ${menu.motion}`}
            style={{ top: pos.top, left: pos.left, width: WIDTH }}
          >
            <span className="px-[9px] pt-1.5 pb-1 text-xs font-semibold text-ink-3">
              {t(plural('resources.groupTargets.title', rows.length), { name, count: rows.length })}
            </span>
            {rows.length > 0 && (
              <label className="ss-inp mx-[3px] my-1">
                <Search size={14} />
                <input
                  type="text"
                  value={query}
                  placeholder={t('resources.groupTargets.search')}
                  aria-label={t('resources.groupTargets.search')}
                  onChange={(e) => setQuery(e.target.value)}
                  autoFocus
                />
              </label>
            )}
            {!q && rows.length > 0 && (
              <>
                {item({
                  key: '__all__',
                  label: t('resources.groupTargets.all'),
                  onClick: flipAll,
                  checked: allCount === allRows.length,
                  mixed: allCount > 0 && allCount < allRows.length,
                  count: `${allCount}/${allRows.length}`,
                  fixed: editable.length === 0,
                })}
                <hr />
              </>
            )}
            <div className="ss-menu !static !w-auto !p-0 !border-0 !shadow-none !bg-transparent ![backdrop-filter:none] max-h-80 overflow-auto">
              {shown.map((r) =>
                item({
                  key: r.target,
                  label: r.target,
                  onClick: () => flip(r),
                  // A symlink target gets them all; a target no switch can send them to gets none.
                  checked: r.locked ? r.on === r.total : switchedOn(r),
                  mixed: !r.locked && r.on > 0 && r.on < r.open,
                  count: `${r.on}/${r.total}`,
                  logo: r.target,
                  locked: r.locked,
                  title: why(r),
                }),
              )}
              {shown.length === 0 && (
                <span className="px-[9px] py-2 text-[13px] text-ink-3">
                  {/* Disabled skills have no matrix rows: nothing syncs them anywhere. */}
                  {t(
                    pool.every((x) => x.disabled)
                      ? 'resources.groupTargets.empty'
                      : 'resources.groupTargets.none',
                  )}
                </span>
              )}
            </div>
            {!q && limited.length > 0 && (
              <>
                <hr />
                <button
                  type="button"
                  role="menuitem"
                  className="shrink-0"
                  disabled={busy}
                  onClick={() => void clearLimits()}
                >
                  {t(plural('resources.groupTargets.clear', limited.length), {
                    count: limited.length,
                  })}
                </button>
              </>
            )}
          </div>,
          document.body,
        )}
      <ConfirmDialog
        open={!!pending}
        title={
          pending?.all
            ? t('resources.groupTargets.offAll.title', { name })
            : t('resources.groupTargets.off.title', { name, target: pending?.targets[0] ?? '' })
        }
        message={
          pending?.all
            ? t(plural('resources.groupTargets.offAll.message', count), {
                count,
                targets: pending.targets.length,
              })
            : t(plural('resources.groupTargets.off.message', count), {
                count,
                target: pending?.targets[0] ?? '',
              })
        }
        confirmText={t('resources.groupTargets.stop')}
        loading={busy}
        onConfirm={() => pending && void apply(pending.targets, true)}
        onCancel={() => setPending(null)}
      />
    </>
  );
}

/**
 * The group row's target button (#1201): how many targets get the whole group, opening the panel.
 * Text only: the rows under it already show the logos. `pool` is the whole group, not the rows a
 * filter left, so the switch always covers every skill in it.
 */
export default function GroupTargets({
  name,
  pool,
  align = 'start',
}: {
  name: string;
  pool: Skill[];
  align?: 'start' | 'end';
}) {
  const t = useT();
  const [anchor, setAnchor] = useState<PanelAnchor | null>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const { on, total } = useTargetCount(pool);
  if (total === 0) return null;
  const open = anchor !== null;
  return (
    <>
      <button
        ref={triggerRef}
        type="button"
        // Quiet like the rest of the group row; the hover fill says it opens something.
        className={`ss-door shrink-0 ${align === 'end' ? '-mr-2' : '-ml-2'} ${open ? '!bg-sel !text-sel-ink' : ''}`}
        aria-expanded={open}
        aria-label={t('resources.groupTargets.button', { name })}
        onClick={(e) => setAnchor(open ? null : e.currentTarget.getBoundingClientRect())}
      >
        {t('resources.groupTargets.count', { on, total })}
        <ChevronDown
          size={13}
          className={`transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${open ? 'rotate-180' : ''}`}
        />
      </button>
      <TargetPanel
        open={open}
        onClose={() => setAnchor(null)}
        anchor={anchor}
        align={align}
        name={name}
        pool={pool}
        ignore={triggerRef}
      />
    </>
  );
}
