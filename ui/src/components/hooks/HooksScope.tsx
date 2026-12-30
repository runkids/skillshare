import { lazy, Suspense, useState, type ReactNode } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useQueryClient } from '@tanstack/react-query';
import {
  AlertCircle,
  Archive,
  Copy,
  Download,
  Eye,
  Info,
  Pencil,
  Plus,
  Target,
  Trash2,
  Webhook,
} from 'lucide-react';
import { hooksApi, type HookChange, type HookEntry, type HookInventory } from '../../api/hooks';
import { plural, useT } from '../../i18n';
import { copyText } from '../../lib/copyText';
import { relativeTo, shortenHome } from '../../lib/paths';
import Button from '../Button';
import HookPicture from './HookPicture';
import ConfirmDialog from '../ConfirmDialog';
import IconButton from '../IconButton';
import EmptyState from '../EmptyState';
import { RailLayout, RailRow, RailSection } from '../StatusRail';
import SourcePathButton from '../SourcePathButton';
import Tabs, { TabLink } from '../Tabs';
import Tooltip from '../Tooltip';
import { SkillContextMenu, type ContextMenuItem } from '../TargetMenu';
import { useToast } from '../Toast';
import ProjectSectionHead, { InfoTip } from '../mcp/ProjectSectionHead';
import AgentStack from '../AgentStack';
import { targetLabel } from '../mcp/mcpView';
import HookDialog from './HookDialog';
import HookFixDialog, { HooksPausedNote } from './HookFixDialog';
import { HooksConfigDialog } from './HooksConfigView';
import HooksImportDialog from './HooksImportDialog';
import HooksList from './HooksList';
import HooksRemoveDialog from './HooksRemoveDialog';
import HooksRestoreDialog from './HooksRestoreDialog';
import HooksSyncBox, { HooksSyncDialog } from './HooksSyncBox';
import HooksUnmanagedNote from './HooksUnmanagedNote';
import {
  boundAgents,
  blockedHint,
  hookAccounts,
  hookLabel,
  keyLabel,
  hookNote,
  scopeBackups,
  scopeChanges,
  scopeEntries,
  scopePaths,
  scopePlan,
  scopeProblems,
  scopeUnmanaged,
  unsyncedCount,
  writes,
} from './hooksView';
import { invalidate } from '../../lib/queryEvents';

interface Props {
  data: HookInventory;
  /** A root under hooks.projects. Left out, this is the global source; the two never show each other's hooks. */
  project?: string;
  /** Lays out what sits above the list; receives the buttons (backups, import, add). A project puts them in its section head instead. */
  header?: (actions: ReactNode) => ReactNode;
  /** The project's targets, so the rail can name those that take no hooks. */
  tools?: string[];
  /** After the project stops managing hooks here. */
  onRemoved?: () => void;
}

const HooksTimeline = lazy(() => import('./HooksTimeline'));

const TARGETS_SHOWN = 5;

/** The hooks of one scope with everything you do to them, on the Hooks page and in a project's tab. */
export default function HooksScope({ data, project, header, tools = [], onRemoved }: Props) {
  const t = useT();
  const { toast } = useToast();
  const cache = useQueryClient();
  const [params] = useSearchParams();
  // The timeline draws the global source; a project's tab keeps its list.
  const onTimeline = !project && params.get('tab') === 'timeline';
  const [editing, setEditing] = useState<string | null>(null); // '' adds a new hook
  const [importing, setImporting] = useState(false);
  const [removing, setRemoving] = useState('');
  const [takingOver, setTakingOver] = useState('');
  const [viewing, setViewing] = useState('');
  const [fixing, setFixing] = useState('');
  const [backupsOpen, setBackupsOpen] = useState(false);
  const [dropping, setDropping] = useState(false);
  const [allTargets, setAllTargets] = useState(false);
  const [busy, setBusy] = useState(false);
  const [menu, setMenu] = useState<{ x: number; y: number; items: ContextMenuItem[] } | null>(null);

  const refresh = () => void invalidate(cache, 'hooksChanged');
  const done = (message: string) => {
    setEditing(null);
    setImporting(false);
    setRemoving('');
    setBackupsOpen(false);
    refresh();
    toast(message, 'success');
  };

  const entries = scopeEntries(data, project);
  const problems = scopeProblems(data, project);
  const names = Object.keys(entries);
  const plan = scopePlan(data, project);
  // Global sync writes the whole plan, projects included, so the global rail shows all of it; a project's rail stays its root.
  const railPlan = project ? plan : data.plan;
  const unsynced = unsyncedCount(railPlan?.changes);
  const paths = scopePaths(data, project);
  const targets = data.targets;
  const accounts = project ? {} : hookAccounts(targets);
  const unmanaged = scopeUnmanaged(data, project);
  // Another tool's hooks stay in their files too, so previews list them as left as is.
  const untouched = [
    ...unmanaged,
    ...scopeUnmanaged({ ...data, unmanaged: data.external ?? [] }, project),
  ];
  const backups = scopeBackups(data, project);
  // A conflict of one of this scope's own hooks opens the same take-over preview as the row menu.
  const ownConflicts = new Set(
    scopeChanges(data, project)
      .filter((c) => c.action === 'conflict' && c.name in entries)
      .map((c) => `${c.root ?? ''}\0${c.name}`),
  );
  const canTakeOver = (c: HookChange) =>
    c.action === 'conflict' && ownConflicts.has(`${c.root ?? ''}\0${c.name}`);

  // Each save sends the revision it previewed, so the switch holds the others until it settles.
  const toggle = async (name: string, enabled: boolean) => {
    const entry: HookEntry = { ...entries[name] };
    if (enabled) delete entry.enabled;
    else entry.enabled = false;
    setBusy(true);
    try {
      await hooksApi.save({ ...(project && { project }), name, entry });
      toast(t(enabled ? 'hooks.toast.enabled' : 'hooks.toast.disabled', { name }), 'success');
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      setBusy(false);
      refresh();
    }
  };

  const openMenu = (e: React.MouseEvent<HTMLButtonElement>, name: string) => {
    const r = e.currentTarget.getBoundingClientRect();
    setMenu({
      x: r.left,
      y: r.bottom + 4,
      items: [
        {
          key: 'edit',
          label: t('mcp.edit'),
          icon: <Pencil size={14} />,
          onSelect: () => setEditing(name),
        },
        {
          key: 'view',
          label: t('hooks.viewConfig'),
          icon: <Eye size={14} />,
          onSelect: () => setViewing(name),
        },
        ...(scopeChanges(data, project).some((c) => c.name === name && c.action === 'conflict')
          ? [
              {
                key: 'takeover',
                label: t('hooks.takeoverMenu'),
                icon: <Download size={14} />,
                onSelect: () => setTakingOver(name),
              },
            ]
          : []),
        {
          key: 'remove',
          label: t('mcp.remove'),
          icon: <Trash2 size={14} />,
          danger: true,
          onSelect: () => setRemoving(name),
        },
      ],
    });
  };

  const drop = async () => {
    if (!project) return;
    setBusy(true);
    try {
      await hooksApi.save({ project, remove: true });
      refresh();
      toast(t('projects.hooks.stopped', { name: shortenHome(project) }), 'success');
      onRemoved?.();
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      setBusy(false);
      setDropping(false);
    }
  };

  // A project lists the targets that have a file there; the rest of its targets take no hooks.
  // Those its hooks go to come first, since a long list folds.
  const bound = new Set(Object.values(entries).flatMap((e) => boundAgents(e, accounts)));
  const listed = project ? targets.filter((tg) => paths[tg.name]) : targets;
  const shownTargets = [
    ...listed.filter((tg) => bound.has(tg.name)),
    ...listed.filter((tg) => !bound.has(tg.name)),
  ];
  const openTargets = allTargets ? shownTargets : shownTargets.slice(0, TARGETS_SHOWN);
  const moreTargets = shownTargets.length > TARGETS_SHOWN && (
    <Button variant="link" className="self-start" onClick={() => setAllTargets(!allTargets)}>
      {allTargets
        ? t('mcp.projects.showFewer', { count: TARGETS_SHOWN })
        : t('mcp.projects.showRest', { count: shownTargets.length - TARGETS_SHOWN })}
    </Button>
  );
  const noHooks = project ? tools.filter((x) => !targets.some((tg) => tg.name === x)) : [];

  const add = () => setEditing('');
  const projectActions = (
    <>
      {backups.length > 0 && (
        <Button variant="ghost" size="sm" onClick={() => setBackupsOpen(true)}>
          <Archive size={14} />
          {t('hooks.backupsButton')}
        </Button>
      )}
      <Button variant="ghost" size="sm" onClick={() => setImporting(true)}>
        <Target size={14} />
        {t('hooks.import')}
      </Button>
      <Button variant="ghost" size="sm" onClick={add}>
        <Plus size={14} />
        {t('hooks.add')}
      </Button>
    </>
  );
  const actions = (
    <span className="flex flex-wrap items-center gap-2.5">
      {!project && (
        <SourcePathButton
          path={data.source.path}
          configPath={data.source.configPath}
          section="hooks"
        />
      )}
      {backups.length > 0 ? (
        <Button variant="ghost" onClick={() => setBackupsOpen(true)}>
          <Archive size={15} />
          {t('hooks.backupsButton')}
        </Button>
      ) : null}
      <Button variant="secondary" onClick={() => setImporting(true)}>
        <Target size={15} />
        {t('hooks.import')}
      </Button>
      <Button variant="primary" onClick={add}>
        <Plus size={15} />
        {t('hooks.add')}
      </Button>
    </span>
  );

  // The drawing takes back the gap under the tabs (map.css), so what stands above it leaves that much.
  const noteGap = onTimeline ? 'mb-7' : 'mb-4';
  return (
    <>
      {header?.(actions)}
      {!project && (
        <Tabs aria-label={t('hooks.title')} className={onTimeline ? 'mb-7' : 'mb-6'}>
          <TabLink to="?" replace on={!onTimeline}>
            {t('hooks.tab.list')}
          </TabLink>
          <TabLink to="?tab=timeline" replace on={onTimeline}>
            {t('hooks.tab.timeline')}
          </TabLink>
        </Tabs>
      )}
      {/* A broken hook anywhere holds every sync, so the note lists them all; rows show only this scope's. */}
      <HooksPausedNote problems={data.source.problems ?? []} className={noteGap} />
      {!data.source.problems?.length && data.previewError && (
        <div className={`ss-note bad ${noteGap}`}>
          <AlertCircle size={16} />
          <span className="flex-1">{data.previewError}</span>
        </div>
      )}
      {/* The list's rail says what a sync would write; the timeline has no rail, so it says so here. */}
      {onTimeline && plan?.blocked && (
        <div className="ss-note warn mb-7 items-center">
          <AlertCircle size={16} />
          <span className="flex-1">{blockedHint(t, railPlan ?? plan)}</span>
          <Link to="?" replace className="ss-btn ghost sm">
            {t('hooks.timeline.pending.open')}
          </Link>
        </div>
      )}
      {onTimeline && !plan?.blocked && unsynced > 0 && (
        <div className="ss-note mb-7 items-center">
          <span className="flex-1">
            {t(plural('hooks.timeline.pending', unsynced), { count: unsynced })}
          </span>
          <Link to="?" replace className="ss-btn ghost sm">
            {t('hooks.timeline.pending.open')}
          </Link>
        </div>
      )}
      {onTimeline && (
        <Suspense fallback={null}>
          <HooksTimeline
            data={data}
            accounts={accounts}
            paths={paths}
            onEdit={setEditing}
            onAdd={() => setEditing('')}
          />
        </Suspense>
      )}
      <RailLayout
        className={`[&>aside]:static ${onTimeline ? 'hidden' : ''}`}
        rail={
          <>
            {/* Removing the last hook leaves native changes pending, so the box also shows without a source entry. */}
            {railPlan &&
              (names.length > 0 ||
                railPlan.changes.some((c) => writes(c) || c.action === 'conflict')) && (
                <HooksSyncBox
                  plan={railPlan}
                  project={project}
                  accounts={accounts}
                  canTakeOver={canTakeOver}
                  onTakeover={setTakingOver}
                />
              )}
            <HooksUnmanagedNote entries={unmanaged} onImport={() => setImporting(true)} />
            {project ? (
              shownTargets.length + noHooks.length > 0 && (
                <RailSection
                  title={t('hooks.targets')}
                  count={shownTargets.length}
                  action={<InfoTip hint={t('projects.hooks.targetsInfo')} />}
                >
                  <div className="flex flex-col">
                    {openTargets.map((tg) => (
                      <RailRow
                        key={tg.name}
                        target={tg.agent ?? tg.name}
                        label={hookLabel(tg.name)}
                        path={relativeTo(project, paths[tg.name])}
                        right={
                          <IconButton
                            icon={<Copy size={14} />}
                            label={t('hooks.copyPathOf', { name: hookLabel(tg.name) })}
                            size="sm"
                            onClick={() => {
                              void copyText(paths[tg.name]).then(
                                () => toast(t('mcp.copied'), 'success'),
                                () => toast(t('memory.copyFailed'), 'error'),
                              );
                            }}
                          />
                        }
                      />
                    ))}
                    {noHooks.length > 0 && (
                      <div
                        className="flex min-h-9 items-center gap-2.5 text-[13px] text-ink-3"
                        title={noHooks.map(targetLabel).join(', ')}
                      >
                        <AgentStack
                          targets={noHooks}
                          max={3}
                          showRest
                          className="shrink-0 opacity-55"
                        />
                        <span className="min-w-0 flex-1">
                          {t(plural('projects.hooks.unsupported', noHooks.length), {
                            count: noHooks.length,
                          })}
                        </span>
                      </div>
                    )}
                  </div>
                  {moreTargets}
                </RailSection>
              )
            ) : (
              <RailSection
                title={t('hooks.targets')}
                count={targets.length}
                action={
                  <Tooltip content={t('hooks.targetsInfo')}>
                    <Info size={14} className="text-ink-3" aria-label={t('hooks.targetsInfo')} />
                  </Tooltip>
                }
              >
                <div className="flex flex-col">
                  {openTargets.map((tg) => (
                    <RailRow
                      key={tg.name}
                      target={tg.agent ?? tg.name}
                      label={keyLabel(accounts, tg.name)}
                      path={paths[tg.name] && shortenHome(paths[tg.name])}
                      detail={
                        <>
                          <span>{hookNote(t, tg.agent ?? tg.name, tg.note)}</span>
                          {paths[tg.name] && (
                            <button
                              type="button"
                              className="flex items-center gap-1.5 text-xs font-semibold text-ink-2 hover:text-ink"
                              onClick={() => {
                                void copyText(paths[tg.name]).then(
                                  () => toast(t('mcp.copied'), 'success'),
                                  () => toast(t('memory.copyFailed'), 'error'),
                                );
                              }}
                            >
                              <Copy size={13} />
                              {t('mcp.copyPath')}
                            </button>
                          )}
                        </>
                      }
                    />
                  ))}
                </div>
                {moreTargets}
              </RailSection>
            )}
          </>
        }
      >
        {plan?.blocked && (
          <div className="ss-note warn">
            <AlertCircle size={16} />
            <span className="flex-1">{blockedHint(t, railPlan ?? plan)}</span>
          </div>
        )}
        {project ? (
          <section className="flex flex-col gap-3">
            <ProjectSectionHead
              icon={<Webhook size={16} />}
              title={t('projects.hooks.title')}
              count={names.length}
              hint={t('projects.hooks.hint')}
            >
              {projectActions}
            </ProjectSectionHead>
            {names.length > 0 ? (
              <HooksList
                compact
                accounts={accounts}
                entries={entries}
                plan={plan}
                disabled={busy}
                onToggle={(n, on) => void toggle(n, on)}
                onMenu={openMenu}
                problems={problems}
                onFix={setFixing}
              />
            ) : (
              <p className="text-[13px] text-ink-3">{t('hooks.empty')}</p>
            )}
            <Button
              className="flush mt-3 self-start"
              size="sm"
              variant="ghost"
              onClick={() => setDropping(true)}
            >
              <Trash2 size={14} />
              {t('projects.hooks.stop')}
            </Button>
          </section>
        ) : names.length > 0 ? (
          <HooksList
            accounts={accounts}
            entries={entries}
            plan={plan}
            disabled={busy}
            onToggle={(n, on) => void toggle(n, on)}
            onMenu={openMenu}
            problems={problems}
            onFix={setFixing}
          />
        ) : (
          <EmptyState
            picture={<HookPicture />}
            title={t('hooks.empty')}
            pictureText={t('hooks.emptyHint')}
            action={
              <div className="flex gap-2">
                <Button variant="secondary" onClick={() => setImporting(true)}>
                  <Target size={15} />
                  {t('hooks.import')}
                </Button>
                <Button variant="primary" onClick={add}>
                  <Plus size={15} />
                  {t('hooks.add')}
                </Button>
              </div>
            }
          />
        )}
      </RailLayout>

      {fixing && problems[fixing] && (
        <HookFixDialog
          name={fixing}
          problem={problems[fixing]}
          entry={entries[fixing]}
          project={project}
          accounts={accounts}
          onClose={() => setFixing('')}
          onFixed={() => {
            setFixing('');
            refresh();
          }}
        />
      )}
      {editing !== null && (
        <HookDialog
          accounts={accounts}
          initial={editing ? { name: editing, entry: entries[editing] } : undefined}
          existingNames={names}
          project={project}
          unmanaged={untouched}
          onClose={() => setEditing(null)}
          onSaved={(synced) => done(t(synced ? 'hooks.toast.savedSynced' : 'hooks.toast.saved'))}
        />
      )}
      {importing && (
        <HooksImportDialog
          data={data}
          project={project}
          onClose={() => setImporting(false)}
          onChanged={refresh}
          onImported={(count, changed) =>
            done(
              count > 0 || changed === 0
                ? t('hooks.toast.imported', { count })
                : t(plural('hooks.toast.nativeChanged', changed), { count: changed }),
            )
          }
        />
      )}
      {removing && (
        <HooksRemoveDialog
          name={removing}
          project={project}
          canUnmanage={!entries[removing]?.bindings.git}
          onClose={() => setRemoving('')}
          onSaved={(unmanaged) =>
            done(t(unmanaged ? 'hooks.toast.unmanaged' : 'hooks.toast.removed', { name: removing }))
          }
        />
      )}
      {viewing && entries[viewing] && (
        <HooksConfigDialog
          mutation={{ ...(project && { project }), name: viewing, entry: entries[viewing] }}
          sourcePath={data.source.path}
          onClose={() => setViewing('')}
        />
      )}
      {takingOver && entries[takingOver] && (
        <HooksSyncDialog
          project={project}
          takeover={{ name: takingOver, entry: entries[takingOver] }}
          canTakeOver={canTakeOver}
          onClose={() => {
            setTakingOver('');
            refresh();
          }}
        />
      )}
      {backupsOpen && (
        <HooksRestoreDialog
          backups={backups}
          onClose={() => setBackupsOpen(false)}
          onRestored={() => done(t('hooks.toast.restored'))}
        />
      )}
      {project && (
        <ConfirmDialog
          open={dropping}
          variant="danger"
          loading={busy}
          title={t('projects.hooks.stopTitle', { name: shortenHome(project) })}
          message={t('projects.hooks.stopMessage')}
          confirmText={t('projects.hooks.stop')}
          onCancel={() => setDropping(false)}
          onConfirm={() => void drop()}
        />
      )}
      <SkillContextMenu
        open={!!menu}
        anchorPoint={menu ?? undefined}
        items={menu?.items ?? []}
        onClose={() => setMenu(null)}
      />
    </>
  );
}
