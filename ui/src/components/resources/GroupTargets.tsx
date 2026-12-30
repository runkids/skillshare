import { useEffect, useEffectEvent, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { useQuery } from '@tanstack/react-query';
import { ChevronDown, Folder, FolderX, Link2, ListFilter, PowerOff, Search } from 'lucide-react';
import { api, ApiError, type Project, type Skill } from '../../api/client';
import { useAppContext } from '../../context/AppContext';
import { plural, useT } from '../../i18n';
import {
  groupProjects,
  groupTargets,
  limitedSkills,
  switchedOn,
  type GroupProject,
  type GroupTarget,
} from '../../lib/groupTargets';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import { useSyncMatrix } from '../../hooks/useSyncMatrix';
import { useMenuPresence } from '../../hooks/usePresence';
import { useDismiss } from '../../hooks/useDismiss';
import { useTargetSwitch } from '../../hooks/useTargetSwitch';
import AgentIcon from '../AgentIcon';
import ConfirmDialog from '../ConfirmDialog';
import { SwitchMark } from '../Switch';
import { useTooltip } from '../../hooks/useTooltip';
import { useToast } from '../Toast';

const WIDTH = 300;

/** Turning targets or projects off, waiting for the user to confirm. */
type Pending = { targets: string[] } | { projects: GroupProject[] };
type PendingOff = Pending & { all: boolean };

const NO_PROJECTS: Project[] = [];

/** What a locked row shows in place of a word; hovering it says why. */
const LOCK_ICONS = {
  symlink: Link2,
  targets: ListFilter,
  off: PowerOff,
  missing: FolderX,
};

interface RowProps {
  label: string;
  onClick: () => void;
  checked: boolean;
  mixed: boolean;
  count?: string;
  icon?: React.ReactNode;
  locked?: keyof typeof LOCK_ICONS;
  fixed?: boolean;
  title?: string;
  busy: boolean;
  /** Off for a single skill, where "1/1" says nothing. */
  counts: boolean;
}

function SwitchRow({
  label,
  onClick,
  checked,
  mixed,
  count,
  icon,
  locked,
  fixed = false,
  title,
  busy,
  counts,
}: RowProps) {
  const LockIcon = locked && LOCK_ICONS[locked];
  const lockRef = useRef<HTMLSpanElement>(null);
  const { handlers, tip } = useTooltip({ content: locked && title });
  const shown = Boolean(tip);
  const hide = handlers.onBlur;
  // The tip is fixed to the page: scrolling the list would leave it beside another row.
  useEffect(() => {
    if (!shown) return;
    window.addEventListener('scroll', hide, true);
    return () => window.removeEventListener('scroll', hide, true);
  }, [shown, hide]);
  // The tip stands at the icon, also when the row itself is pressed or tabbed to.
  const atIcon =
    <E extends React.SyntheticEvent>(show: ((e: E) => void) | undefined) =>
    (e: E) =>
      lockRef.current && show?.({ ...e, currentTarget: lockRef.current });
  return (
    <button
      type="button"
      role="menuitemcheckbox"
      aria-checked={checked ? true : mixed ? 'mixed' : false}
      className="shrink-0 !h-[38px]"
      disabled={busy || fixed}
      // Not `disabled`, so its icon still answers the pointer and the row can take the focus.
      aria-disabled={locked ? true : undefined}
      title={locked ? undefined : title}
      onClick={locked ? atIcon(handlers.onMouseEnter) : onClick}
      onFocus={atIcon(handlers.onFocus)}
      onBlur={handlers.onBlur}
      onMouseLeave={handlers.onMouseLeave}
    >
      {icon}
      <span className={`flex-1 truncate ${icon ? '' : 'font-medium'}`}>{label}</span>
      {LockIcon && (
        <span
          ref={lockRef}
          role="img"
          aria-label={title}
          className="lock flex p-1"
          onMouseEnter={handlers.onMouseEnter}
          onMouseLeave={handlers.onMouseLeave}
          onMouseDown={handlers.onMouseDown}
        >
          <LockIcon size={14} aria-hidden="true" />
        </span>
      )}
      {counts && count && <span className="k">{count}</span>}
      {/* SwitchMark does not dim on :disabled; a locked one does, so it reads as fixed. */}
      <SwitchMark checked={checked} mixed={mixed} className={locked ? 'opacity-50' : ''} />
      {tip}
    </button>
  );
}

/** What the panel opens from: a button's box, or the point a menu was opened at. */
export type PanelAnchor = { left: number; right: number; top: number; bottom: number };

/** The targets and projects the switches list for `pool`. Only the global config has projects. */
function useSwitchRows(pool: Skill[]) {
  const { matrix, loaded } = useSyncMatrix();
  const { isProjectMode } = useAppContext();
  const { data } = useQuery({
    queryKey: queryKeys.projects,
    queryFn: () => api.listProjects(),
    staleTime: staleTimes.targets,
    enabled: !isProjectMode,
  });
  return {
    matrix,
    rows: groupTargets(pool, matrix),
    projects: groupProjects(pool, matrix, (loaded && data?.projects) || NO_PROJECTS),
  };
}

/**
 * The one place the Skills page sets where skills go (#1201): a panel with one switch per target,
 * for a group, a folder, a selection or one skill. Turning a target off writes the skills to its
 * exclude list, after a confirm; turning it on takes them off again. A target that no switch can
 * change (symlink mode, or the skills' own targets field) is shown locked, as on a skill's page.
 * The projects follow below the targets, one switch each, by the same rules (#2199).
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
  const { matrix, rows, projects } = useSwitchRows(pool);
  const [query, setQuery] = useState('');
  const [pending, setPending] = useState<PendingOff | null>(null);
  const [pos, setPos] = useState({ top: 0, left: 0, up: false });
  const panelRef = useRef<HTMLDivElement>(null);
  const menu = useMenuPresence(open);
  const write = useTargetSwitch();
  const busy = write.busy;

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

  // Under the anchor; above it when there is no room below, and inside the window when neither fits.
  useLayoutEffect(() => {
    if (!open || !anchor) return;
    const height = panelRef.current?.offsetHeight ?? 0;
    const up = anchor.bottom + 6 + height > window.innerHeight - 8 && anchor.top - 6 - height > 8;
    const left = align === 'end' ? anchor.right - WIDTH : anchor.left;
    setPos({
      top: up
        ? anchor.top - 6 - height
        : Math.max(8, Math.min(anchor.bottom + 6, window.innerHeight - height - 8)),
      left: Math.max(8, Math.min(left, window.innerWidth - WIDTH - 8)),
      up,
    });
  }, [open, anchor, align, rows.length, projects.length]);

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

  const apply = async (what: Pending, exclude: boolean) => {
    try {
      const res =
        'projects' in what
          ? await write.excludeInProjects.mutateAsync({
              projects: what.projects.map((p) => p.root),
              names,
              exclude,
            })
          : await write.exclude.mutateAsync({ targets: what.targets, names, exclude });
      // The server names a project by its root; the user knows it by its name.
      const nameOf = (key: string) =>
        ('projects' in what && what.projects.find((p) => p.root === key)?.name) || key;
      for (const [key, count] of Object.entries(res.kept ?? {}))
        if (count > 0)
          toast(
            t(plural('resources.groupTargets.kept', count), { count, target: nameOf(key) }),
            'warning',
          );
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

  // A partly on row turns on, as a mixed switch does; a full one asks before turning off.
  const flip = (r: GroupTarget | GroupProject) => {
    const what: Pending = 'target' in r ? { targets: [r.target] } : { projects: [r] };
    if (switchedOn(r)) setPending({ ...what, all: false });
    else void apply(what, false);
  };
  // One switch over a whole section. A locked row stays as it is whatever the switch says, so
  // "all" shows and changes the others.
  const allOf = <R extends GroupTarget | GroupProject>(list: R[], what: (list: R[]) => Pending) => {
    const editable = list.filter((r) => !r.locked);
    const counted = editable.length > 0 ? editable : list;
    const on = counted.filter((r) => (r.locked ? r.on === r.total : switchedOn(r))).length;
    return {
      onClick: () =>
        editable.every(switchedOn)
          ? // One row is named, not counted.
            setPending({ ...what(editable), all: editable.length > 1 })
          : void apply(what(editable.filter((r) => !switchedOn(r))), false),
      checked: on === counted.length,
      mixed: on > 0 && on < counted.length,
      count: `${on}/${counted.length}`,
      fixed: editable.length === 0,
    };
  };

  const q = query.trim().toLowerCase();
  const shown = rows.filter((r) => r.target.toLowerCase().includes(q));
  const shownProjects = projects.filter((p) => p.name.toLowerCase().includes(q));
  const count = names.length;

  const item = ({ key, ...row }: Omit<RowProps, 'busy' | 'counts'> & { key: string }) => (
    <SwitchRow key={key} {...row} busy={busy} counts={counts} />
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
  // The same for a project; an ordinary row says which folder it is.
  const whyProject = (p: GroupProject) =>
    p.locked === 'symlink'
      ? t('resources.groupTargets.project.symlink')
      : p.locked === 'targets'
        ? t('resources.groupTargets.project.targetsField')
        : p.locked === 'off'
          ? t('resources.groupTargets.project.off')
          : p.locked === 'missing'
            ? `${t('projects.state.missing')}\n${p.root}`
            : p.open === p.total
              ? p.root
              : t(plural('resources.groupTargets.project.partlyLimited', p.total - p.open), {
                  count: p.total - p.open,
                });
  // A symlink row gets them all; a row no switch can send them to gets none.
  const state = (r: GroupTarget | GroupProject) => ({
    checked: r.locked ? r.on === r.total : switchedOn(r),
    mixed: !r.locked && r.on > 0 && r.on < r.open,
    // Nothing to count at a project that takes no skills or whose folder is gone.
    count: r.locked === 'off' || r.locked === 'missing' ? undefined : `${r.on}/${r.total}`,
    locked: r.locked,
    onClick: () => flip(r),
  });

  const searchLabel = t(
    projects.length > 0
      ? 'resources.groupTargets.searchWithProjects'
      : 'resources.groupTargets.search',
  );
  const offTarget =
    pending && ('projects' in pending ? pending.projects[0].name : pending.targets[0]);
  const [offAllTitle, offAllMessage] =
    pending && 'projects' in pending
      ? [
          'resources.groupTargets.offAllProjects.title',
          'resources.groupTargets.offAllProjects.message',
        ]
      : ['resources.groupTargets.offAll.title', 'resources.groupTargets.offAll.message'];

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
              {rows.length === 0 && projects.length > 0
                ? name
                : t(plural('resources.groupTargets.title', rows.length), {
                    name,
                    count: rows.length,
                  })}
            </span>
            {rows.length + projects.length > 0 && (
              <label className="ss-inp mx-[3px] my-1">
                <Search size={14} />
                <input
                  type="text"
                  value={query}
                  placeholder={searchLabel}
                  aria-label={searchLabel}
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
                  ...allOf(rows, (list) => ({ targets: list.map((r) => r.target) })),
                })}
                <hr />
              </>
            )}
            <div className="ss-menu !static !w-auto !p-0 !border-0 !shadow-none !bg-transparent ![backdrop-filter:none] max-h-[min(420px,55vh)] overflow-auto">
              {shown.map((r) =>
                item({
                  key: r.target,
                  label: r.target,
                  icon: <AgentIcon target={r.target} size={16} />,
                  title: why(r),
                  ...state(r),
                }),
              )}
              {shown.length > 0 && shownProjects.length > 0 && <hr />}
              {!q && projects.length > 0 && (
                <>
                  {item({
                    key: '__all_projects__',
                    label: t('resources.groupTargets.allProjects'),
                    ...allOf(projects, (list) => ({ projects: list })),
                  })}
                  <hr />
                </>
              )}
              {shownProjects.map((p) =>
                item({
                  // Beside the targets: a project may share a name with one.
                  key: `project:${p.root}`,
                  label: p.name,
                  icon: <Folder size={16} aria-hidden="true" />,
                  title: whyProject(p),
                  ...state(p),
                }),
              )}
              {shown.length + shownProjects.length === 0 && (
                <span className="px-[9px] py-2 text-[13px] text-ink-3">
                  {/* Disabled skills have no matrix rows: nothing syncs them anywhere. */}
                  {t(
                    pool.every((x) => x.disabled)
                      ? 'resources.groupTargets.empty'
                      : projects.length > 0
                        ? 'resources.noMatches.title'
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
            ? t(offAllTitle, { name })
            : t('resources.groupTargets.off.title', { name, target: offTarget ?? '' })
        }
        message={
          pending?.all
            ? t(plural(offAllMessage, count), {
                count,
                targets: 'projects' in pending ? pending.projects.length : pending.targets.length,
              })
            : t(plural('resources.groupTargets.off.message', count), {
                count,
                target: offTarget ?? '',
              })
        }
        confirmText={t('resources.groupTargets.stop')}
        loading={busy}
        onConfirm={() => pending && void apply(pending, true)}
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
  const { rows, projects } = useSwitchRows(pool);
  // The row logos show the targets, so the count is theirs; with projects alone it is the projects'.
  const counted = rows.length > 0 ? rows : projects;
  if (counted.length === 0) return null;
  const on = counted.filter((r) => r.on === r.total).length;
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
        {t(
          rows.length > 0 ? 'resources.groupTargets.count' : 'resources.groupTargets.countProjects',
          { on, total: counted.length },
        )}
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
