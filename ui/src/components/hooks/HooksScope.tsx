import { useEffect, useRef, useState, type ReactNode } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  AlertCircle,
  Archive,
  EyeOff,
  LayoutGrid,
  Plus,
  Target,
  Trash2,
  Users,
} from 'lucide-react';
import { api } from '../../api/client';
import { hooksApi, type HookChange, type HookEntry, type HookInventory } from '../../api/hooks';
import { plural, useT } from '../../i18n';
import { useMediaQuery } from '../../hooks/useMediaQuery';
import { shortenHome } from '../../lib/paths';
import { projectUrl } from '../projects/projectView';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import ConfirmDialog from '../ConfirmDialog';
import EmptyState from '../EmptyState';
import SourcePathButton from '../SourcePathButton';
import { useToast } from '../Toast';
import CodexTrustDialog from './CodexTrustDialog';
import HookComposer from './HookComposer';
import HookFixDialog, { HooksPausedNote } from './HookFixDialog';
import HookPicture from './HookPicture';
import { HooksConfigDialog } from './HooksConfigView';
import HooksImportDialog from './HooksImportDialog';
import HooksRemoveDialog from './HooksRemoveDialog';
import HooksRestoreDialog from './HooksRestoreDialog';
import HooksSyncDialog from './HooksSyncDialog';
import HooksAgentsDialog from './HooksAgentsDialog';
import HooksBlockDialog from './HooksBlockDialog';
import HooksBoard from './HooksBoard';
import HooksCanvas from './HooksCanvas';
import HooksCompareDialog from './HooksCompareDialog';
import HooksDropDialog from './HooksDropDialog';
import HooksReadDialog from './HooksReadDialog';
import HookWriters from './HookWriters';
import {
  HookCommand,
  OwnerButtons,
  OwnerNotes,
  OwnerSwitch,
  type OwnerHandlers,
  type RunLog,
} from './HookOwnerParts';
import { AgentPanel, MomentPanel, OwnerFacts, OwnerPanel } from './HooksSidePanel';
import { destHooks, ownerTitle, removableIds, runsNow, wireBinding } from './hooksBoardData';
import { catalogQuery } from './hookCatalog';
import { type Slot } from './hookMoments';
import { hooksModel, type HookOwner, type ModelHook } from './hooksModel';
import {
  agentOfKey,
  blockedHint,
  hookAccounts,
  hookAgentOf,
  keyLabel,
  scopeBackups,
  scopeEntries,
  scopePaths,
  scopePlan,
  scopeUnmanaged,
  writes,
} from './hooksView';

interface Props {
  data: HookInventory;
  /** A root under hooks.projects: only its hooks are shown. Left out, this is everything on this computer. */
  project?: string;
  /** Lays out the page's header; receives its buttons and the sentence under its title. */
  header?: (actions: ReactNode, subtitle?: string) => ReactNode;
  /** The project's targets, so those that take no hooks can be named. */
  tools?: string[];
  /** After the project stops managing hooks here. */
  onRemoved?: () => void;
}

interface Pick {
  owner?: string;
  col?: Slot;
  agent?: string;
}

/** The hooks of one scope with everything you do to them, on the Hooks page and in a project's tab. */
/** Runs a write per item, each after the one before. */
const each = async <T,>(list: T[], run: (item: T) => Promise<unknown>) => {
  for (const item of list) await run(item);
};

export default function HooksScope({ data, project, header, tools = [], onRemoved }: Props) {
  const t = useT();
  const { toast } = useToast();
  const cache = useQueryClient();
  const navigate = useNavigate();
  const [params, setParams] = useSearchParams();
  const desk = useMediaQuery('(min-width: 900px)');

  const native = useQuery({ queryKey: queryKeys.hooksNative, queryFn: () => hooksApi.native() });
  const catalog = useQuery(catalogQuery);
  const runs = useQuery({ queryKey: queryKeys.hooksRuns, queryFn: () => hooksApi.runs() });
  const log: RunLog = { runs: runs.data, loading: runs.isPending, error: runs.error?.message };
  const nativeData = native.data?.hooks ? native.data : undefined;

  const [editing, setEditing] = useState<string | null>(null); // '' adds a new hook
  // What a new hook starts from: the moment or the Agent it was added at.
  const [start, setStart] = useState<{ agent?: string; when?: string }>({});
  const add = (from: { agent?: string; when?: string } = {}) => {
    setStart(from);
    setEditing('');
  };
  const [importing, setImporting] = useState<{ from?: string } | null>(null);
  const [removing, setRemoving] = useState('');
  const [viewing, setViewing] = useState('');
  const [fixing, setFixing] = useState('');
  const [comparing, setComparing] = useState('');
  const [takingOver, setTakingOver] = useState('');
  const [blocking, setBlocking] = useState('');
  const [dropping, setDropping] = useState<{
    owner: string;
    ids: string[];
    places: string[];
  } | null>(null);
  const [reading, setReading] = useState<ModelHook[] | null>(null);
  const [panel, setPanel] = useState<'writers' | 'agents' | null>(null);
  const [syncing, setSyncing] = useState(false);
  const [trusting, setTrusting] = useState(false);
  const [backups, setBackups] = useState<{ ids?: string[] } | null>(null);
  const [stopping, setStopping] = useState(false);
  const [busy, setBusy] = useState(false);
  const [col, setCol] = useState<Slot>();
  const [near, setNear] = useState<string[]>([]);
  const [fresh, setFresh] = useState<string[]>([]);
  // A toast that leads to the backups: after a removal, and after unblocking what was removed.
  const [undo, setUndo] = useState<{ text: string; button: string; backupIds?: string[] } | null>(
    null,
  );

  const model = hooksModel(
    data,
    nativeData,
    catalog.data,
    runs.data?.hooks ? runs.data : undefined,
  );
  const inScope = model.owners.filter((o) => !project || o.project === project);
  const shown = inScope.filter((o) => !o.hidden);
  const hooks = shown.flatMap((o) => o.hooks);
  const running = shown.filter((o) => o.hooks.some(runsNow)).length;
  const hidden = inScope.length - shown.length;
  const byId = (id: string) => inScope.find((o) => o.id === id);
  const accounts = hookAccounts(data.targets);
  const paths = scopePaths(data, project);
  const plan = scopePlan(data, project);
  // Global sync writes the whole plan, projects included, so the global page counts all of it.
  const railPlan = project ? plan : data.plan;
  const pending = new Set(
    (railPlan?.changes ?? []).filter(writes).map((c) => `${c.root ?? ''}\0${c.name}`),
  ).size;
  const problems = data.source.problems ?? [];
  const scopeHooksBackups = scopeBackups(data, project);
  // Codex runs a hook only once it is trusted, which is asked for after the files are written.
  const trustable =
    !project &&
    !plan?.blocked &&
    Boolean(railPlan) &&
    !railPlan!.changes.some(writes) &&
    railPlan!.changes.some((c) => !c.root && agentOfKey(accounts, c.target) === 'codex');
  // A conflict of one of the source's own hooks can be taken over.
  const canTakeOver = (c: HookChange) =>
    c.action === 'conflict' &&
    c.name in scopeEntries(data, c.root) &&
    (project ? c.root === project : true);

  // A visit records what is there once, so that only hooks written later are announced. A GET never does.
  const recording = useRef(false);
  const markSeen = async () => {
    recording.current = true;
    try {
      await hooksApi.markSeen();
      void invalidate(cache, 'hooksChanged');
    } catch (e) {
      toast((e as Error).message, 'error');
    }
  };
  const unrecorded = nativeData?.recorded === false;
  const first = useRef(markSeen);
  useEffect(() => {
    if (unrecorded && !recording.current) void first.current();
  }, [unrecorded]);

  useEffect(() => {
    if (!undo) return;
    const id = setTimeout(() => setUndo(null), 7000);
    return () => clearTimeout(id);
  }, [undo]);

  /** What is open lives in the address, so the browser's Back and the sidebar both leave it. */
  const go = (to: Record<string, string | null>) => {
    const next = new URLSearchParams(params);
    Object.entries(to).forEach(([k, v]) => (v ? next.set(k, v) : next.delete(k)));
    if (next.toString() !== params.toString()) setParams(next);
  };
  const selHook = params.get('hook');
  const selAgent = params.get('agent');
  const select = (p: Pick | null) => {
    setNear([]);
    setFresh([]);
    setCol(p?.col);
    go({ hook: p?.owner ?? null, agent: p?.agent ?? null });
  };

  const refresh = () => invalidate(cache, 'hooksChanged');
  const done = (message: string) => {
    setEditing(null);
    setImporting(null);
    setRemoving('');
    setBackups(null);
    void refresh();
    toast(message, 'success');
  };
  /** One write without a dialog; the others wait for it, since each save sends the revision it previewed. */
  const act = async (run: () => Promise<unknown>, message: string) => {
    setBusy(true);
    try {
      await run();
      toast(message, 'success');
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      // The next save builds on what this one wrote, so its buttons wait for it.
      await refresh();
      setBusy(false);
    }
  };
  const scoped = (owner: HookOwner) => ({ ...(owner.project && { project: owner.project }) });

  const on: OwnerHandlers = {
    busy,
    onToggle: (owner, enabled) => {
      const entry: HookEntry = { ...owner.entry! };
      if (enabled) delete entry.enabled;
      else entry.enabled = false;
      void act(
        () => hooksApi.save({ ...scoped(owner), name: owner.name, entry }),
        t(enabled ? 'hooks.toast.enabled' : 'hooks.toast.disabled', { name: owner.name }),
      );
    },
    onRemove: (owner) => setRemoving(owner.id),
    onEdit: (owner) => setEditing(owner.id),
    onView: (owner) => setViewing(owner.id),
    onFix: (owner) => setFixing(owner.id),
    onCompare: (owner) => setComparing(owner.id),
    onBlock: (owner) => {
      setPanel(null);
      setBlocking(owner.id);
    },
    onUnblock: (owner) => unblock(owner.blocked!, owner.name),
    onHide: (owner) => {
      void act(
        // One at a time: each save rewrites the config file.
        () => each(owner.rules!, hooksApi.addExternal),
        t('hooks.board.toast.hidden', { name: owner.name }),
      );
      if (selHook === owner.id) select(null);
    },
    onDrop: (owner, ids = removableIds(owner)) => {
      setDropping({
        owner: owner.id,
        ids,
        places: owner.hooks.filter((h) => ids.includes(h.id)).map(placeOf),
      });
    },
    onAdopt: (owner) => setImporting({ from: owner.hooks.find((h) => h.native?.importable)?.key }),
  };
  // Unblocking brings nothing back, so the message leads to the backups that still hold the hooks.
  const unblock = async (rules: NonNullable<HookOwner['blocked']>, name: string) => {
    setBusy(true);
    try {
      await hooksApi.save({ unblock: rules });
      const text = t('hooks.board.toast.unblocked', { name });
      if (scopeHooksBackups.length) setUndo({ text, button: t('hooks.backupsButton') });
      else toast(text, 'success');
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      await refresh();
      setBusy(false);
    }
  };
  const writersOn = {
    ...on,
    onShow: (owner: HookOwner) =>
      void act(
        () => each(owner.hidden!, hooksApi.removeExternal),
        t('hooks.board.toast.shown', { name: owner.name }),
      ),
  };

  const stopManaging = async () => {
    if (!project) return;
    setBusy(true);
    try {
      await hooksApi.save({ project, remove: true });
      void refresh();
      toast(t('projects.hooks.stopped', { name: shortenHome(project) }), 'success');
      onRemoved?.();
    } catch (e) {
      toast((e as Error).message, 'error');
    } finally {
      setBusy(false);
      setStopping(false);
    }
  };

  const openWriters = () => setPanel('writers');
  const trust = trustable ? () => setTrusting(true) : undefined;
  const listed = project ? data.targets.filter((tg) => paths[tg.name]) : data.targets;
  const unsupported = project ? tools.filter((x) => !data.targets.some((tg) => tg.name === x)) : [];
  const stops = Boolean(project && inScope.some((o) => o.mine));

  const news = nativeData?.recorded
    ? shown.filter((o) => !o.mine && !o.blocked && o.hooks.some((h) => h.fresh))
    : [];
  const newsNames = [...new Set(news.map((o) => o.name))];
  const newsRow = newsNames.length > 0 && !project && (
    <div className="ss-note hw-news [&>svg]:!mt-0" role="status">
      <Users size={16} className="shrink-0 text-ink-2" />
      <span className="min-w-0 flex-1">
        {newsNames.length > 3
          ? t('hooks.board.news.many', {
              names: newsNames.slice(0, 2).join(t('hooks.board.listSep')),
              count: newsNames.length,
            })
          : t('hooks.board.news.added', { names: newsNames.join(t('hooks.board.listSep')) })}
      </span>
      <Button size="sm" variant="ghost" onClick={openWriters}>
        {t('hooks.board.news.see')}
      </Button>
      <Button size="sm" variant="secondary" onClick={() => void markSeen()}>
        {t('hooks.board.news.ok')}
      </Button>
    </div>
  );

  const picked = selHook ? byId(selHook) : undefined;
  // The hooks whose files hold something else, which stops every write until each is settled.
  const stuck = inScope.filter((o) => o.conflicts.length > 0);
  const notes = (
    <>
      {/* A broken hook anywhere holds every sync, so the note lists them all. */}
      <HooksPausedNote problems={problems} />
      {!problems.length && data.previewError && (
        <div className="ss-note bad">
          <AlertCircle size={16} />
          <span className="flex-1">{data.previewError}</span>
        </div>
      )}
      {native.error && (
        <div className="ss-note bad">
          <AlertCircle size={16} />
          <span className="flex-1">{native.error.message}</span>
        </div>
      )}
      {plan?.blocked && (
        <div className="ss-note warn items-center [&>svg]:!mt-0">
          <AlertCircle size={16} />
          <span className="flex-1">
            {stuck.length > 0
              ? t(plural('hooks.board.stuck', stuck.length), {
                  names: stuck.map(ownerTitle).join(t('hooks.board.listSep')),
                })
              : blockedHint(t, railPlan ?? plan)}
          </span>
          {stuck.length > 0 && (
            // The open panel has this button too; it keeps its room so the canvas stays put.
            <Button
              size="sm"
              variant="secondary"
              className={picked === stuck[0] ? 'invisible' : undefined}
              onClick={() => on.onCompare(stuck[0])}
            >
              {t('hooks.board.compare')}
            </Button>
          )}
        </div>
      )}
    </>
  );

  // Without a hook to take over or an ignore rule, the dialog has nothing to list.
  const importable =
    scopeUnmanaged(data, project).some((u) => u.importable) ||
    Boolean(data.source.external?.length);
  const addButtons = (
    <div className="flex gap-2">
      {importable && (
        <Button variant="secondary" onClick={() => setImporting({})}>
          <Target size={15} />
          {t('hooks.import')}
        </Button>
      )}
      <Button variant="primary" onClick={() => add({ agent: selAgent ?? undefined })}>
        <Plus size={15} />
        {t('hooks.add')}
      </Button>
    </div>
  );
  const empty = !hooks.length && !shown.some((o) => o.mine);
  const board = desk && !empty;
  const emptyState = project ? (
    <EmptyState title={t('hooks.empty')} action={addButtons} />
  ) : (
    <EmptyState
      picture={<HookPicture />}
      title={t('hooks.empty')}
      pictureText={t('hooks.emptyHint')}
      action={addButtons}
    />
  );

  const more = (
    <>
      {!project && !empty && (
        <Button variant="ghost" onClick={openWriters}>
          <Users size={15} />
          {t('hooks.board.writers.title')}
        </Button>
      )}
      {/* The wide board carries this link at its foot. */}
      {!project && (!desk || empty) && (
        <SourcePathButton
          path={data.source.path}
          configPath={data.source.configPath}
          section="hooks"
        />
      )}
      {scopeHooksBackups.length > 0 && (
        <Button variant="ghost" onClick={() => setBackups({})}>
          <Archive size={15} />
          {t('hooks.backupsButton')}
        </Button>
      )}
      {project && !empty && importable && (
        <Button variant="ghost" onClick={() => setImporting({})}>
          <Target size={15} />
          {t('hooks.import')}
        </Button>
      )}
      {stops && board && (
        <Button variant="ghost" onClick={() => setStopping(true)}>
          <Trash2 size={15} />
          {t('projects.hooks.stop')}
        </Button>
      )}
      {/* The wide board carries it over its column of Agents. */}
      {!empty && !board && (
        <Button variant="ghost" onClick={() => setPanel('agents')}>
          <LayoutGrid size={15} />
          {t('hooks.board.allTargets')}
        </Button>
      )}
    </>
  );

  const foot = (hidden > 0 || stops) && (
    <div className="flex flex-wrap items-center justify-end gap-x-4 gap-y-1 text-[13px] text-ink-3 max-sm:justify-start">
      {hidden > 0 && (
        <Button size="sm" variant="ghost" onClick={openWriters}>
          <EyeOff size={14} />
          {t(plural('hooks.board.hiddenCount', hidden), { count: hidden })}
        </Button>
      )}
      {stops && (
        <Button size="sm" variant="ghost" onClick={() => setStopping(true)}>
          <Trash2 size={14} />
          {t('projects.hooks.stop')}
        </Button>
      )}
    </div>
  );

  // The page's own header, or a row under the project's title and tabs.
  const top = (actions: ReactNode, subtitle: string) =>
    header ? (
      header(actions, subtitle)
    ) : (
      <div className="flex flex-wrap items-center gap-x-2.5 gap-y-3">
        <p className="min-w-0 flex-1 text-[13px] text-ink-2">{subtitle}</p>
        {actions}
      </div>
    );

  let view: ReactNode;
  if (board) {
    // The cards on the right: the Agents with a hook, and the set-up ones that could take one.
    const pick: Pick = { owner: picked?.id, col, agent: selAgent ?? undefined };
    const open = Boolean(pick.owner || pick.col || pick.agent);
    let side: ReactNode = null;
    if (pick.agent) {
      const under = destHooks(hooks, shown, pick.agent, project);
      side = (
        <AgentPanel
          dest={pick.agent}
          hooks={under}
          path={pick.agent.startsWith('p:') ? pick.agent.slice(2) : data.paths[pick.agent]}
          accounts={accounts}
          owners={shown}
          log={log}
          near={setNear}
          onRead={setReading}
          onAdd={() => add({ agent: pick.agent })}
        />
      );
    } else if (!pick.owner && pick.col) {
      side = (
        <MomentPanel
          slot={pick.col}
          hooks={hooks.filter((h) => h.slot === pick.col)}
          accounts={accounts}
          owners={shown}
          log={log}
          near={setNear}
          onRead={setReading}
        />
      );
    } else if (picked) {
      side = (
        <OwnerPanel
          owner={picked}
          slot={pick.col}
          hooks={picked.hooks.filter((h) => !pick.col || h.slot === pick.col)}
          accounts={accounts}
          owners={shown}
          log={log}
          near={setNear}
          onRead={setReading}
          on={on}
          onAll={() => select({ owner: picked.id })}
          onProject={(root) => navigate(projectUrl(root, 'hooks'))}
          onSync={() => setSyncing(true)}
        />
      );
    }
    // No wrapper: the map takes the panel's height only as a child of the page's .ss-map-host.
    view = (
      <>
        {top(
          <span className="flex flex-wrap items-center gap-2.5">
            {more}
            {trust && (
              <Button variant="secondary" onClick={trust}>
                {t('hooks.codexTrust.button')}
              </Button>
            )}
            <Button variant="primary" onClick={() => add({ agent: selAgent ?? undefined })}>
              <Plus size={15} />
              {t('hooks.add')}
            </Button>
          </span>,
          project
            ? t('hooks.board.sub.project')
            : t(plural('hooks.board.sub.auto', running), { count: running }),
        )}
        {/* The map pulls up under what is above it, so the notes keep their own room below. */}
        <div className={`flex flex-col gap-3 pb-5 ${project ? 'pt-5 empty:pb-0' : 'empty:hidden'}`}>
          {newsRow}
          {notes}
        </div>
        <BoardHooks
          hooks={hooks}
          owners={shown}
          data={data}
          project={project}
          tools={tools.filter((x) => paths[x] && data.targets.some((tg) => tg.name === x))}
          accounts={accounts}
          fresh={fresh}
          pick={open ? pick : null}
          onPick={select}
          panel={side}
          onClose={() => select(null)}
          saved={fresh.length > 0}
          pending={pending}
          near={near}
          hidden={hidden}
          onHidden={openWriters}
          onAllAgents={() => setPanel('agents')}
          onNew={(when) => add({ when })}
          onSync={() => setSyncing(true)}
          catalog={catalog.data}
          picked={picked}
          busy={busy}
          onSave={act}
        />
      </>
    );
  } else {
    view = (
      <HooksCanvas
        hooks={hooks}
        owners={shown}
        accounts={accounts}
        project={Boolean(project)}
        sel={selHook}
        setSel={(id) => go({ hook: id })}
        only={selAgent}
        setOnly={(key) => go({ agent: key, hook: null })}
        fresh={fresh}
        paths={paths}
        pending={pending}
        onSync={() => setSyncing(true)}
        onNew={() => add({ agent: selAgent ?? undefined })}
        onTrust={trust}
        onFix={on.onFix}
        onRemoveHooks={(list) => {
          const owner = byId(list[0].owner)!;
          if (owner.mine) on.onRemove(owner);
          else
            on.onDrop(
              owner,
              list.filter((h) => h.native?.removable).map((h) => h.id),
            );
        }}
        actions={(owner) => (
          <>
            <OwnerSwitch owner={owner} on={on} />
            {owner.hooks.length > 0 && (
              <Button variant="secondary" onClick={() => setReading(owner.hooks)}>
                {t('hooks.board.view')}
              </Button>
            )}
            <OwnerButtons owner={owner} on={on} />
          </>
        )}
        trouble={(owner) =>
          (owner.problem ||
            owner.hooks.some((h) => h.state === 'held' && h.reason) ||
            owner.conflicts.length > 0 ||
            owner.blocked ||
            owner.other ||
            (owner.mine && !owner.entry)) && (
            <section className="ss-box">
              <OwnerNotes owner={owner} on={on} />
            </section>
          )
        }
        facts={(owner) => (
          <OwnerFacts
            owner={owner}
            hooks={owner.hooks}
            accounts={accounts}
            log={log}
            command={(text) => <HookCommand text={text} />}
          />
        )}
        header={top}
        more={more}
        news={newsRow}
        notes={notes}
        foot={foot}
        emptyAction={emptyState}
      />
    );
  }

  const owned = (id: string) => (id ? byId(id) : undefined);
  const editOwner = owned(editing ?? '');
  const removeOwner = owned(removing);
  const viewOwner = owned(viewing);
  const fixOwner = owned(fixing);
  const compareOwner = owned(comparing);
  const takeOwner = owned(takingOver);
  const blockOwner = owned(blocking);
  const readOwner = reading ? byId(reading[0].owner) : undefined;
  // What is edited keeps its project's own names, accounts and unmanaged hooks.
  const editProject = editOwner ? editOwner.project : project;
  const external = data.external ?? [];
  const dropOwner = owned(dropping?.owner ?? '');
  const droppable = (dropOwner?.hooks ?? []).filter((h) => h.native?.removable);
  const named = droppable.filter((h) => dropping?.ids.includes(h.id));
  const dropHooks = named.length
    ? named
    : droppable.filter((h) => dropping?.places.includes(placeOf(h)));

  return (
    <>
      {view}

      {fixOwner?.problem && fixOwner.entry && (
        <HookFixDialog
          name={fixOwner.name}
          problem={fixOwner.problem}
          entry={fixOwner.entry}
          project={fixOwner.project}
          accounts={fixOwner.project ? {} : accounts}
          onClose={() => setFixing('')}
          onFixed={() => {
            setFixing('');
            void refresh();
          }}
        />
      )}
      {/* Creating and editing go through this one component. */}
      {editing !== null && (editing === '' || editOwner?.entry) && (
        <HookComposer
          key={editing}
          {...(editing === '' ? start : {})}
          accounts={editProject ? {} : accounts}
          initial={editOwner?.entry ? { name: editOwner.name, entry: editOwner.entry } : undefined}
          existingNames={Object.keys(scopeEntries(data, editProject))}
          project={editProject}
          projects={Object.keys(data.source.projects ?? {})}
          // Another tool's hooks stay in their files too, so previews list them as left as is.
          unmanaged={[
            ...scopeUnmanaged(data, editProject),
            ...scopeUnmanaged({ ...data, unmanaged: external }, editProject),
          ]}
          onClose={() => setEditing(null)}
          onSaved={(synced, name, root) => {
            setFresh(synced ? [] : [`hook:${root ?? ''}:${name}`]);
            done(t(synced ? 'hooks.toast.savedSynced' : 'hooks.toast.saved'));
          }}
        />
      )}
      {importing && (
        <HooksImportDialog
          data={data}
          project={project}
          from={importing.from}
          onClose={() => setImporting(null)}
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
      {removeOwner?.entry && (
        <HooksRemoveDialog
          name={removeOwner.name}
          project={removeOwner.project}
          canUnmanage={!removeOwner.entry.bindings.git}
          onClose={() => setRemoving('')}
          onSaved={(unmanaged) => {
            select(null);
            done(
              t(unmanaged ? 'hooks.toast.unmanaged' : 'hooks.toast.removed', {
                name: removeOwner.name,
              }),
            );
          }}
        />
      )}
      {viewOwner?.entry && (
        <HooksConfigDialog
          mutation={{ ...scoped(viewOwner), name: viewOwner.name, entry: viewOwner.entry }}
          sourcePath={data.source.path}
          onClose={() => setViewing('')}
        />
      )}
      {compareOwner && compareOwner.conflicts.length > 0 && (
        <HooksCompareDialog
          owner={compareOwner}
          accounts={accounts}
          onClose={() => setComparing('')}
          onUseSource={() => {
            setTakingOver(compareOwner.id);
            setComparing('');
          }}
          onKept={() => {
            setComparing('');
            toast(t('hooks.board.toast.kept'), 'success');
          }}
        />
      )}
      {takeOwner?.entry && (
        <HooksSyncDialog
          project={takeOwner.project}
          takeover={{
            name: takeOwner.name,
            entry: takeOwner.entry,
            rows: takeOwner.conflicting.map((h) => h.id),
          }}
          canTakeOver={canTakeOver}
          onSynced={() => void markSeen()}
          onClose={() => {
            setTakingOver('');
            void refresh();
          }}
        />
      )}
      {syncing && (
        <HooksSyncDialog
          project={project}
          canTakeOver={canTakeOver}
          onSynced={() => {
            setFresh([]);
            void markSeen();
          }}
          onClose={() => setSyncing(false)}
        />
      )}
      {trusting && <CodexTrustDialog onClose={() => setTrusting(false)} />}
      {blockOwner?.rules && (
        <HooksBlockDialog
          name={blockOwner.name}
          rules={blockOwner.rules}
          onClose={() => setBlocking('')}
          onBlocked={(synced) => {
            setBlocking('');
            toast(
              t(synced ? 'hooks.board.toast.blocked' : 'hooks.board.toast.blockSaved', {
                name: blockOwner.name,
              }),
              'success',
            );
          }}
        />
      )}
      {dropping && dropOwner && (
        <HooksDropDialog
          title={t(plural('hooks.board.drop.title', dropHooks.length), {
            count: dropHooks.length,
            name: dropOwner.name,
          })}
          hooks={dropHooks}
          accounts={accounts}
          onClose={() => setDropping(null)}
          onRemoved={(count, partial, backupIds) => {
            setDropping(null);
            select(null);
            const text = t(
              partial ? 'hooks.board.toast.partly' : plural('hooks.board.toast.dropped', count),
              { count },
            );
            if (backupIds.length) setUndo({ text, button: t('hooks.board.undo'), backupIds });
            else toast(text, partial ? 'warning' : 'success');
          }}
        />
      )}
      {reading && readOwner && (
        <HooksReadDialog
          owner={readOwner}
          hooks={reading}
          accounts={accounts}
          on={on}
          onClose={() => setReading(null)}
        />
      )}
      {panel === 'writers' && (
        <HookWriters
          owners={inScope}
          blocked={data.source.blocked ?? []}
          accounts={accounts}
          recorded={Boolean(nativeData?.recorded)}
          on={writersOn}
          onUnblockRules={unblock}
          onOpen={(owner) => {
            setPanel(null);
            select({ owner: owner.id });
          }}
          onRead={setReading}
          onImport={
            importable
              ? () => {
                  setPanel(null);
                  setImporting({});
                }
              : undefined
          }
          onClose={() => setPanel(null)}
        />
      )}
      {panel === 'agents' && (
        <HooksAgentsDialog
          targets={listed}
          paths={paths}
          project={project}
          unsupported={unsupported}
          accounts={accounts}
          hooks={hooks}
          onPick={(key) => {
            setPanel(null);
            setCol(undefined);
            go({ agent: key, hook: null });
          }}
          onClose={() => setPanel(null)}
        />
      )}
      {backups && (
        <HooksRestoreDialog
          key={backups.ids?.join() ?? ''}
          // An undo can point at a project's file, which the global list leaves out.
          backups={
            backups.ids
              ? data.backups.filter((b) => backups.ids!.includes(b.id))
              : scopeHooksBackups
          }
          onClose={() => setBackups(null)}
          onRestored={(id) => {
            done(t('hooks.toast.restored'));
            // One removal can change several files, each with its own backup.
            const left = backups.ids?.filter((other) => other !== id);
            if (left?.length) setBackups({ ids: left });
          }}
        />
      )}
      {project && (
        <ConfirmDialog
          open={stopping}
          variant="danger"
          loading={busy}
          title={t('projects.hooks.stopTitle', { name: shortenHome(project) })}
          message={t('projects.hooks.stopMessage')}
          confirmText={t('projects.hooks.stop')}
          onCancel={() => setStopping(false)}
          onConfirm={() => void stopManaging()}
        />
      )}
      {undo && (
        <div
          role="status"
          // Above the bar that says what still has to be synced.
          className="ss-toast fixed bottom-[88px] left-1/2 z-50 !w-auto -translate-x-1/2"
        >
          <span>{undo.text}</span>
          <Button
            size="sm"
            onClick={() => {
              // This button goes, so the dialog hands the focus back to the canvas.
              document.querySelector<HTMLElement>('.ss-map')?.focus({ preventScroll: true });
              setBackups({ ids: undo.backupIds });
              setUndo(null);
            }}
          >
            {undo.button}
          </Button>
        </div>
      )}
    </>
  );
}

interface BoardProps extends Omit<
  Parameters<typeof HooksBoard>[0],
  'agents' | 'quiet' | 'leaving' | 'wire' | 'onWire'
> {
  data: HookInventory;
  /** The Agents a project uses; the page of all hooks shows the set-up ones. */
  tools: string[];
  catalog: Parameters<typeof wireBinding>[0];
  picked?: HookOwner;
  busy: boolean;
  onSave: (run: () => Promise<unknown>, message: string) => Promise<void>;
}

/** The board with what only it needs: the set-up Agents' cards, and moving a hook from one to another. */
// A hook's id follows its content, so a file edited under an open preview is found again by place.
const placeOf = (h: ModelHook) => JSON.stringify([h.path, h.event, h.matcher]);

function BoardHooks({ data, tools, catalog, picked, busy, onSave, ...props }: BoardProps) {
  const t = useT();
  const targets = useQuery({ queryKey: queryKeys.targets.all, queryFn: () => api.listTargets() });
  const { accounts, project } = props;
  const setUp = [
    ...new Set(
      (targets.data?.targets ?? []).flatMap((c) => {
        if (data.targets.some((tg) => tg.name === c.name)) return [c.name];
        const agent = hookAgentOf(c.name, c.agent);
        return data.targets.some((tg) => tg.name === agent) ? [agent!] : [];
      }),
    ),
  ];
  const agents = project ? tools : setUp;
  const entry =
    picked?.mine && picked.project === project && !picked.problem && !picked.off
      ? picked.entry
      : undefined;
  const wire = { add: [] as string[], remove: [] as string[] };
  if (entry && !busy) {
    const dests = new Set([...agents, ...props.hooks.map((h) => h.key)]);
    wire.add = [...dests].filter(
      (key) => !entry.bindings[key] && wireBinding(catalog, entry, accounts, key),
    );
    const bound = Object.keys(entry.bindings);
    wire.remove = bound.length > 1 ? bound.filter((key) => entry.bindings[key].events) : [];
  }
  const onWire = (key: string, add: boolean) => {
    if (!picked || !entry) return;
    const bindings = { ...entry.bindings };
    if (add) bindings[key] = wireBinding(catalog, entry, accounts, key)!;
    else delete bindings[key];
    void onSave(
      () =>
        hooksApi.save({
          ...(project && { project }),
          name: picked.name,
          entry: { ...entry, bindings },
        }),
      t(add ? 'hooks.board.toast.wired' : 'hooks.board.toast.unwired', {
        agent: keyLabel(accounts, key),
        name: picked.note || picked.name,
      }),
    );
  };
  return (
    <HooksBoard
      {...props}
      agents={agents}
      quiet={false}
      leaving={new Set()}
      wire={wire}
      onWire={onWire}
    />
  );
}
