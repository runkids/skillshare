import { scalarText } from '../../lib/scalarText';
import { Fragment, useCallback, useEffect, useState, type ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { ArrowUpRight, Ban, Ellipsis, Link2, Lock, Package, Pencil } from 'lucide-react';
import { useT, plural } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import Reveal from '../Reveal';
import { mcpOffTargets } from '../../api/mcp';
import {
  canFollowDefaults,
  describeEndpoint,
  followsDefaults,
  hasToolPolicy,
  overrideParts,
  targetLabel,
  toolSummary,
  usingChanges,
  writes,
  type MatrixRow,
} from './mcpView';
import { TargetPill, TargetToggles } from './TargetPicker';
import type { MCPCheckFinding } from '../../api/mcpCheck';
import MCPCheckFindings, { MCPCheckTag } from './MCPCheckFindings';
import MCPProjectPicker from './MCPProjectPicker';
import Button from '../Button';
import ConfirmDialog from '../ConfirmDialog';
import SharedStatus, { type SharedLookup } from './SharedStatus';
import AgentIcon from '../AgentIcon';
import AgentStack from '../AgentStack';

interface Props {
  rows: MatrixRow[];
  targets: string[];
  targetsOf: (name: string) => string[];
  /**
   * `follow` is true when the open row followed the defaults before its ticks changed: ticks
   * that match them again follow them again, so unticking and reticking an Agent changes nothing.
   */
  onToggle: (name: string, target: string, on: boolean, follow: boolean) => void;
  onMenu: (e: React.MouseEvent<HTMLButtonElement>, name: string) => void;
  /** Agents a switch-only entry can go to. mcp.projects cannot reach Claude's off list. */
  offTargets?: readonly string[];
  /** Holds the toggles while a save is on its way: each sends the revision it previewed. */
  disabled?: boolean;
  /** The last check's errors and warnings, by server name. */
  problems?: Record<string, MCPCheckFinding[]>;
  /** The projects that use each server that loads only in those (`global: false`). */
  users?: Record<string, string[]>;
  /** The projects that override each global server, listed under its row. */
  overriders?: Record<string, string[]>;
  /** The mcp.projects roots such a server can be ticked for. */
  roots?: string[];
  /** Saves the projects ticked for such a server; left out, they are not offered. */
  onProjects?: (name: string, picked: string[]) => void;
  /** How each project that uses such a server loads it, and where to change that. */
  shared?: SharedLookup & { onOverride: (name: string, root: string) => void };
  /** Opens a project's MCP tab from the projects listed under a shared server. */
  onOpenProject?: (root: string) => void;
  /** Project ticks not saved in another list on the page, which opening a project would drop. */
  locked?: boolean;
  /** Hears whether any row has project ticks not saved yet, which leaving the page would drop. */
  onUnsavedChange?: (unsaved: boolean) => void;
  /** mcp.targets, which a server without its own targets follows. */
  defaults?: string[];
  /** The rows are a project's own, which follow that project's targets instead. */
  inProject?: boolean;
  /** Drops a server's own targets so it follows the defaults; left out, it is not offered. */
  onInherit?: (name: string) => void;
  /** The unpacked plugin that owns a server, if any; its tag opens that plugin's menu. */
  bundleOf?: (name: string) => string | undefined;
}

/**
 * One row per server. The agents it writes to are logos on its pill and toggles under it, not columns:
 * the list grows downwards as more CLIs gain MCP support, so it never scrolls sideways.
 */
export default function MCPServerList({
  rows,
  targets,
  targetsOf,
  onToggle,
  onMenu,
  offTargets = mcpOffTargets,
  disabled = false,
  problems = {},
  users = {},
  overriders = {},
  roots = [],
  onProjects,
  shared,
  onOpenProject,
  locked = false,
  onUnsavedChange,
  defaults = [],
  inProject = false,
  onInherit,
  bundleOf,
}: Props) {
  const t = useT();
  const [open, setOpen] = useState<string[]>([]);
  // The server whose own targets are about to be dropped, while the user confirms.
  const [inheriting, setInheriting] = useState('');
  // Open rows that followed the defaults before their ticks changed.
  const [followed, setFollowed] = useState<string[]>([]);
  // Rows whose project ticks are not saved; any of them keeps every project link waiting.
  const [unsavedRows, setUnsavedRows] = useState<string[]>([]);
  const markUnsaved = useCallback(
    (name: string, unsaved: boolean) =>
      setUnsavedRows((prev) => {
        const rest = prev.filter((x) => x !== name);
        return unsaved ? [...rest, name] : rest;
      }),
    [],
  );
  const anyUnsaved = unsavedRows.length > 0;
  // Leaving the page drops unsaved ticks, so the project links wait for a save or revert.
  const waitsForSave = locked || anyUnsaved;
  // Only a list holding unsaved ticks speaks, and it takes them back when they go or it unmounts,
  // so a clean list shown beside it never clears them.
  useEffect(() => {
    if (!anyUnsaved || !onUnsavedChange) return;
    onUnsavedChange(true);
    return () => onUnsavedChange(false);
  }, [anyUnsaved, onUnsavedChange]);
  const overridden = (name: string) =>
    (users[name] ?? []).filter(
      (root) =>
        shared &&
        !shared.replaced(name, root) &&
        overrideParts(t, shared.overrideOf(name, root)).length > 0,
    ).length;
  // A project's own server, or what it changes in this one or inherits, and the way to change that.
  const detail = (name: string, root: string, using: boolean) => {
    if (!shared) return undefined;
    const own = shared.replaced(name, root);
    if (!using && !own) return undefined;
    const parts = own ? [] : overrideParts(t, shared.overrideOf(name, root));
    return (
      <span className="flex shrink-0 items-center gap-2">
        <SharedStatus name={name} root={root} using={using} shared={shared} />
        {using && !own && (
          <Button
            size="sm"
            variant="ghost"
            disabled={disabled}
            onClick={() => shared.onOverride(name, root)}
          >
            <Pencil size={13} />
            {t(parts.length > 0 ? 'mcp.override.edit' : 'mcp.override.add')}
          </Button>
        )}
      </span>
    );
  };

  return (
    <div className="ss-list">
      {rows.map((row) => {
        // A switch-only entry works in a few Agents, so it offers and counts only those.
        const offered = row.server?.disabled
          ? targets.filter((x) => offTargets.includes(x))
          : targets;
        // A server no Agent receives is not on a project's MCP tab, so there is nothing to open.
        const overriddenIn = row.server?.targets?.length === 0 ? [] : (overriders[row.name] ?? []);
        const overrides = (shared ? overridden(row.name) : 0) + overriddenIn.length;
        const selected = row.server ? targetsOf(row.name).filter((x) => offered.includes(x)) : [];
        const expanded = open.includes(row.name);
        const http = Boolean(row.server?.url);
        const inherits = Boolean(row.server && followsDefaults(row.server));
        const canInherit = Boolean(
          onInherit && row.server && canFollowDefaults(row.server, defaults, offered),
        );
        // Dropping a list that names Agents asks first: they have to be ticked again to get it back.
        const inherit = () =>
          row.server?.targets?.length ? setInheriting(row.name) : onInherit?.(row.name);
        const exposure = scalarText(row.server?.piOptions?.exposure ?? 'codemode');
        // Tools allowed or set one by one stay reachable, so the row cannot call them hidden.
        const partlyHidden =
          exposure === 'hidden' &&
          Boolean(row.server?.tools?.allow?.length || row.server?.piOptions?.toolExposure);
        // The default, also under its old name, needs no note on the row.
        const showsExposure =
          selected.includes('pi') &&
          !row.server?.disabled &&
          row.server?.piOptions?.enabled !== false &&
          !partlyHidden &&
          !['codemode', 'codemode-deferred'].includes(exposure);
        const unsynced =
          !row.server?.disabled && row.server?.targets?.length === 0 && selected.length === 0;
        const count = `${selected.length}/${offered.length}`;
        // A plugin's server changes from Plugins, its targets too.
        const owner = row.server ? bundleOf?.(row.name) : undefined;
        const targetPill = owner ? (
          <span
            className="inline-flex shrink-0 items-center gap-1.5 text-[13px] text-ink-2"
            title={t('bundle.manage.targetsInPlugins')}
          >
            {selected.length > 0 && (
              <AgentStack targets={selected} max={6} showRest aria-hidden="true" />
            )}
            {count}
            <Lock size={13} />
          </span>
        ) : (
          <TargetPill
            selected={selected}
            text={count}
            expanded={expanded}
            label={t('mcp.chooseAgents', { name: row.name })}
            onClick={() => {
              setOpen((prev) =>
                expanded ? prev.filter((x) => x !== row.name) : [...prev, row.name],
              );
              setFollowed((prev) => prev.filter((x) => x !== row.name));
            }}
          />
        );
        return (
          <Fragment key={row.name}>
            <div className="ss-r !items-stretch !flex-col !gap-2 !py-3">
              <span className="flex min-w-0 items-center gap-2">
                <span
                  title={row.name}
                  className={`max-w-[45%] truncate font-mono font-semibold ${row.server ? '' : 'text-ink-3 line-through'}`}
                >
                  {row.name}
                </span>
                {owner && (
                  <Link
                    to="/plugins"
                    className="ss-tag shrink-0"
                    title={t('bundle.manage.managedBy', { name: owner })}
                  >
                    <Package size={11} className="shrink-0" />
                    {owner}
                  </Link>
                )}
                {row.server && Object.values(row.cells).some(writes) && (
                  <span className="ss-tag warn">{t('plugins.pending')}</span>
                )}
                {row.server && users[row.name] && (
                  <span className={`ss-tag ${users[row.name].length === 0 ? 'warn' : ''}`}>
                    {users[row.name].length === 0
                      ? t('mcp.shared.unused')
                      : t(plural('mcp.shared.badge', users[row.name].length), {
                          count: users[row.name].length,
                        })}
                  </span>
                )}
                {overrides > 0 && (
                  <span className="ss-tag inf">
                    {t(plural('mcp.override.count', overrides), { count: overrides })}
                  </span>
                )}
                {problems[row.name] && <MCPCheckTag findings={problems[row.name]} />}
                {row.server && !row.server.disabled && hasToolPolicy(row.server.tools) && (
                  <span className="ss-tag">
                    {t('mcp.tools.chip', { summary: toolSummary(t, row.server.tools) })}
                  </span>
                )}
                {!row.server && <span className="ss-st bad">{t('mcp.removedFromSource')}</span>}
                <span
                  dir="ltr"
                  className="min-w-0 flex-1 truncate font-mono text-xs text-ink-3 rtl:text-right"
                >
                  {row.server && !row.server.disabled && describeEndpoint(row.server)}
                </span>
                {row.server && targetPill}
                {row.server && (
                  <button
                    type="button"
                    className="ss-ib -my-1.5 -mr-2 shrink-0"
                    aria-label={t('mcp.moreActions', { name: row.name })}
                    onClick={(e) => onMenu(e, row.name)}
                  >
                    <Ellipsis size={16} />
                  </button>
                )}
              </span>
              {showsExposure && (
                <RowNote icon={<AgentIcon target="pi" size={13} />}>
                  {/* A value Pi adds later shows as written. */}
                  {t(
                    `mcp.piNote.${exposure}`,
                    undefined,
                    t('mcp.override.partExposure', { value: exposure }),
                  )}
                </RowNote>
              )}
              {inherits && (
                <RowNote icon={<Link2 size={13} />}>
                  {t(inProject ? 'mcp.followsProject' : 'mcp.followsDefaults')}
                </RowNote>
              )}
              {unsynced && <RowNote icon={<Ban size={13} />}>{t('mcp.notSynced')}</RowNote>}
              {row.server && users[row.name] && users[row.name].length > 0 && (
                <span dir="ltr" className="truncate font-mono text-xs text-ink-3 rtl:text-right">
                  {users[row.name].map(shortenHome).join(', ')}
                </span>
              )}
              {row.server && overriddenIn.length > 0 && (
                <span className="flex min-w-0 flex-wrap items-center gap-x-4 gap-y-1 text-xs text-ink-3">
                  {overriddenIn.map((root) => (
                    <span key={root} className="inline-flex min-w-0 items-center gap-1.5">
                      {onOpenProject ? (
                        <Button
                          variant="link"
                          className="min-h-6 min-w-0 font-mono !text-xs"
                          title={waitsForSave ? t('mcp.projectsPick.openHint') : root}
                          aria-label={t('mcp.projectsPick.open', { project: shortenHome(root) })}
                          disabled={disabled || waitsForSave}
                          onClick={() => onOpenProject(root)}
                        >
                          <span dir="ltr" className="truncate rtl:text-right">
                            {shortenHome(root)}
                          </span>
                          <ArrowUpRight size={12} className="shrink-0" />
                        </Button>
                      ) : (
                        <span dir="ltr" className="truncate font-mono rtl:text-right" title={root}>
                          {shortenHome(root)}
                        </span>
                      )}
                      <span className="shrink-0">
                        {overrideParts(t, shared?.overrideOf(row.name, root), row.server).join(
                          t('mcp.tools.partSeparator'),
                        )}
                      </span>
                    </span>
                  ))}
                </span>
              )}
              {(!row.server || row.server.disabled) && (
                <span className="flex min-w-0 items-center gap-2 text-xs text-ink-3">
                  <span className="truncate">
                    {row.server ? t('mcp.offHere') : t('mcp.removedHint')}
                  </span>
                </span>
              )}
            </div>
            {problems[row.name] && <MCPCheckFindings findings={problems[row.name]} />}
            <Reveal open={expanded && Boolean(row.server) && !owner} className="ss-rv">
              <div className="ss-r fold !min-h-0 flex-wrap gap-x-6 gap-y-3.5 !py-3.5">
                <TargetToggles
                  offered={offered}
                  selected={selected}
                  http={http}
                  disabled={disabled}
                  onToggle={(target, on) => {
                    if (inherits)
                      setFollowed((prev) => [...prev.filter((x) => x !== row.name), row.name]);
                    onToggle(row.name, target, on, inherits || followed.includes(row.name));
                  }}
                />
                {canInherit && (
                  <div className="flex basis-full justify-end">
                    <Button
                      variant="link"
                      className="min-h-6 !text-xs"
                      onClick={inherit}
                      disabled={disabled}
                    >
                      {t('mcp.inherit.action')}
                    </Button>
                  </div>
                )}
                {users[row.name] && onProjects && (
                  <RowProjects
                    // A save changes who uses it, which starts the ticks again from there.
                    key={users[row.name].join('\n')}
                    name={row.name}
                    roots={roots}
                    saved={users[row.name]}
                    disabled={disabled}
                    onSave={(picked) => onProjects(row.name, picked)}
                    detail={shared && ((root, using) => detail(row.name, root, using))}
                    onOpen={onOpenProject}
                    locked={anyUnsaved}
                    onUnsaved={markUnsaved}
                  />
                )}
              </div>
            </Reveal>
          </Fragment>
        );
      })}
      <ConfirmDialog
        open={inheriting !== ''}
        title={t('mcp.inherit.title', { name: inheriting })}
        message={t('mcp.inherit.message', {
          targets: (rows.find((row) => row.name === inheriting)?.server?.targets ?? [])
            .map(targetLabel)
            .join(', '),
        })}
        confirmText={t('mcp.inherit.action')}
        onCancel={() => setInheriting('')}
        onConfirm={() => {
          setInheriting('');
          onInherit?.(inheriting);
        }}
      />
    </div>
  );
}

/** What sets a row apart from the others, said in a sentence under its name. */
function RowNote({ icon, children }: { icon: ReactNode; children: ReactNode }) {
  return (
    <span className="flex items-center gap-1.5 text-xs text-ink-2">
      <span className="flex shrink-0">{icon}</span>
      {children}
    </span>
  );
}

/** The projects ticked for one server in its row, saved with one button rather than per tick. */
function RowProjects({
  name,
  roots,
  saved,
  disabled,
  onSave,
  detail,
  onOpen,
  locked,
  onUnsaved,
}: {
  name: string;
  roots: string[];
  saved: string[];
  disabled: boolean;
  onSave: (picked: string[]) => void;
  detail?: (root: string, using: boolean) => ReactNode;
  onOpen?: (root: string) => void;
  locked: boolean;
  onUnsaved: (name: string, unsaved: boolean) => void;
}) {
  const t = useT();
  const [picked, setPicked] = useState(saved);
  const changed = usingChanges(name, saved, picked).length > 0;
  useEffect(() => {
    if (!changed) return;
    onUnsaved(name, true);
    return () => onUnsaved(name, false);
  }, [changed, name, onUnsaved]);
  return (
    <div className="basis-full pt-3.5 [border-top:var(--sep)]">
      <MCPProjectPicker
        roots={roots}
        saved={saved}
        picked={picked}
        onChange={setPicked}
        disabled={disabled}
        hint={t('mcp.projectsPick.hint')}
        detail={detail}
        onOpen={onOpen}
        locked={locked}
      >
        <Button
          size="sm"
          variant="secondary"
          disabled={!changed || disabled}
          onClick={() => setPicked(saved)}
        >
          {t('mcp.projectsPick.revert')}
        </Button>
        <Button
          size="sm"
          variant="primary"
          disabled={!changed || disabled}
          onClick={() => onSave(picked)}
        >
          {t('common.save')}
        </Button>
      </MCPProjectPicker>
    </div>
  );
}
