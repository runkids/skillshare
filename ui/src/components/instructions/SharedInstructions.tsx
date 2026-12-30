import { useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ChevronDown,
  Copy,
  Ellipsis,
  FileText,
  FolderPlus,
  Info,
  NotebookText,
  Plus,
  Search,
  Trash2,
  X,
} from 'lucide-react';
import { api, ApiError } from '../../api/client';
import type {
  InstructionsWarning,
  SharedInstructionsFile,
  SharedInstructionsTarget,
} from '../../api/client';
import AgentStack from '../AgentStack';
import AgentTile from '../AgentTile';
import Button from '../Button';
import { Checkbox } from '../Checkbox';
import ConfirmDialog from '../ConfirmDialog';
import EmptyState from '../EmptyState';
import SourcePicture from '../SourcePicture';
import { PageSkeleton } from '../Skeleton';
import { SkillContextMenu } from '../TargetMenu';
import { useToast } from '../Toast';
import { useCutMotion } from '../../hooks/useCutMotion';
import { useT, plural } from '../../i18n';
import { copyText } from '../../lib/copyText';
import { queryKeys } from '../../lib/queryKeys';
import { shortenHome } from '../../lib/paths';
import AddLocationDialog from './AddLocationDialog';
import InstructionsEditorDialog from './InstructionsEditorDialog';
import LocationRows from './LocationRows';
import NewSharedDialog from './NewSharedDialog';
import ConnectOwnDialog from './ConnectOwnDialog';
import ModeDialog from './ModeDialog';
import type { ModeChange } from './ModeDialog';
import RestoreDialog from './RestoreDialog';
import SyncCopiesDialog from './SyncCopiesDialog';
import TargetList from './TargetList';
import TargetFileDialog from './TargetFileDialog';
import { BoxHeader, InstructionsPreview } from './ViewTabs';
import Tooltip from '../Tooltip';
import type { ConnectStep } from './instructionsView';
import {
  holdsManaged,
  instructionsErrorMessage,
  instructionsWarningMessage,
  connectExtras,
  connectPlan,
  connectedTo,
  needsSync,
  saveCopiesSummary,
  splitMemoryBlock,
  staleLocations,
  usesOf,
} from './instructionsView';
import { invalidate } from '../../lib/queryEvents';
import { bulkGhost } from '../../lib/exitGhost';

const PREVIEW_LINES = 8;
type Pending = {
  title: string;
  message: ReactNode;
  confirm: string;
  danger?: boolean;
  run: () => Promise<void>;
};

/** ④ Extras › AGENTS.md (global): shared files on the left, the selected file and its targets on the right. */
export default function SharedInstructions({
  creating,
  setCreating,
}: {
  creating: boolean;
  setCreating: (open: boolean) => void;
}) {
  const t = useT();
  const queryClient = useQueryClient();
  const [params, setParams] = useSearchParams();
  const [query, setQuery] = useState('');
  const { data, error, isPending } = useQuery({
    queryKey: queryKeys.instructions.shared,
    queryFn: () => api.listSharedInstructions(),
  });

  // A file just created: the dialog stays until the page shows it, since the list
  // and the address reach the page in separate renders.
  const created = useRef<string | null>(null);
  const pick = (name: string | null) =>
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        if (name) next.set('file', name);
        else next.delete('file');
        return next;
      },
      { replace: true },
    );

  // A ?file= naming no shared file shows the first one, and the address says so.
  const asked = params.get('file');
  const unknown = Boolean(data && asked && !data.files.some((f) => f.name === asked));
  useEffect(() => {
    if (unknown && data) pick(data.files[0]?.name ?? null);
  });
  useEffect(() => {
    if (
      created.current &&
      asked === created.current &&
      data?.files.some((f) => f.name === created.current)
    ) {
      created.current = null;
      setCreating(false);
    }
  }, [asked, data, setCreating]);

  if (isPending) return <PageSkeleton />;
  const failed = error && (
    <div className="ss-note bad">
      <span className="flex-1">{instructionsErrorMessage(error, t)}</span>
    </div>
  );
  // A failed reload keeps the page, and with it an edit that is not saved yet.
  if (!data) return failed;
  const { files, targets } = data;
  // An older server does not say; file links then work as before.
  const fileLinks = data.file_links ?? true;
  const current = files.find((f) => f.name === params.get('file')) ?? files[0];
  const shown = files.filter((f) => f.name.toLowerCase().includes(query.trim().toLowerCase()));

  return (
    <div className="flex flex-col gap-6">
      {failed}
      {!current ? (
        <EmptyState
          picture={<SourcePicture kind="instructions" />}
          title={t('instructions.shared.empty.title')}
          pictureText={t('instructions.shared.empty.description')}
          action={
            <Button variant="primary" onClick={() => setCreating(true)}>
              <Plus size={15} />
              {t('instructions.shared.new')}
            </Button>
          }
        />
      ) : (
        <div className="grid grid-cols-1 items-start gap-6 md:grid-cols-[220px_minmax(0,1fr)]">
          <div className="flex min-w-0 flex-col gap-2.5 md:sticky md:top-6 md:max-h-[calc(100dvh-48px)]">
            <label className="ss-inp h-[34px] w-full">
              <Search size={15} className="shrink-0 text-ink-3" />
              <input
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder={t('instructions.shared.search')}
                aria-label={t('instructions.shared.search')}
              />
            </label>
            <nav
              className="ss-list min-h-0 !overflow-y-auto max-md:max-h-[220px]"
              aria-label={t('instructions.shared.files')}
            >
              {shown.length === 0 && (
                <p className="px-4 py-3 text-[13px] text-ink-3">
                  {t('instructions.shared.noMatches')}
                </p>
              )}
              {shown.map((f) => {
                const using = connectedTo(targets, f.name);
                const on = f.name === current.name;
                return (
                  <button
                    key={f.name}
                    type="button"
                    aria-pressed={on}
                    onClick={() => pick(f.name)}
                    className={`ss-r link w-full !gap-2.5 text-left ${on ? 'sel' : ''}`}
                  >
                    <FileText size={15} className="shrink-0 text-ink-3" />
                    <span className="min-w-0 flex-1 truncate font-mono text-[13.5px] font-semibold">
                      {f.name}
                    </span>
                    {using.length > 0 && (
                      <AgentStack
                        targets={using.map((tg) => tg.name)}
                        max={3}
                        showRest
                        size="sm"
                        aria-hidden="true"
                      />
                    )}
                    <span className="sr-only">
                      {t(plural('instructions.shared.count', using.length), {
                        count: using.length,
                      })}
                    </span>
                  </button>
                );
              })}
            </nav>
          </div>
          <FilePanel
            key={current.name}
            file={current}
            targets={targets}
            fileLinks={fileLinks}
            onDeleted={() => pick(files.find((f) => f.name !== current.name)?.name ?? null)}
          />
        </div>
      )}

      {creating && (
        <NewSharedDialog
          targets={targets}
          fileLinks={fileLinks}
          onClose={() => setCreating(false)}
          onCreated={async (name) => {
            // The dialog closes once the page shows the file, so it does not show another one meanwhile.
            void invalidate(queryClient, 'instructionsChanged');
            await queryClient.refetchQueries({ queryKey: queryKeys.instructions.shared });
            created.current = name;
            pick(name);
          }}
        />
      )}
    </div>
  );
}

function FilePanel({
  file,
  targets,
  fileLinks,
  onDeleted,
}: {
  file: SharedInstructionsFile;
  targets: SharedInstructionsTarget[];
  fileLinks: boolean;
  onDeleted: () => void;
}) {
  const t = useT();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const name = file.name;
  // Off once deletion starts, so the refresh afterwards does not ask for a file that is gone.
  const [deleting, setDeleting] = useState(false);
  const content = useQuery({
    queryKey: queryKeys.instructions.sharedContent(name),
    queryFn: () => api.getSharedInstructionsContent(name),
    enabled: !deleting,
  });
  const [expanded, setExpanded] = useState(false);
  const { box: previewBox, mark: markPreview } = useCutMotion(expanded);
  // The card is read-only: Preview renders it (the default), Source shows the text as written.
  const [view, setView] = useState<'source' | 'preview'>('preview');
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [menu, setMenu] = useState<{ x: number; y: number } | null>(null);
  const [pending, setPending] = useState<Pending | null>(null);
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState(false);
  // Targets the restore dialog is open for.
  const [restoring, setRestoring] = useState<string[]>([]);
  // The target asked what happens to its own content.
  const [owning, setOwning] = useState<SharedInstructionsTarget | null>(null);
  const [syncing, setSyncing] = useState<{ targets: string[]; labels: string[] } | null>(null);
  const [modeChange, setModeChange] = useState<ModeChange | null>(null);
  const checking = useRef(false);
  // The target whose instruction file is open for a read-only look.
  const [peek, setPeek] = useState<SharedInstructionsTarget | null>(null);
  const [addingLocation, setAddingLocation] = useState(false);
  // Refusals the server gave for one target (another shared file holds it), shown in its row.
  const [held, setHeld] = useState<Record<string, string>>({});

  const connected = connectedTo(targets, name);
  const isOn = (tg: SharedInstructionsTarget) => !tg.same_as && usesOf(tg).includes(name);
  const selectable = targets.filter((tg) => !tg.same_as);
  const chosen = selectable.filter((tg) => selected.has(tg.name));
  const allOn = selectable.length > 0 && selectable.every((tg) => selected.has(tg.name));
  const connectAll = connectPlan(targets, file, true);
  const stale = needsSync(targets, name);
  const locations = file.locations ?? [];
  const staleLoc = staleLocations(locations);
  // A folder in the way has to be dealt with first; its row says so.
  const behind = stale.filter((tg) => !tg.assigned.find((a) => a.name === name)!.reason);
  const behindLoc = staleLoc.filter((l) => !l.reason);
  const staleCount = behind.length + behindLoc.length;
  const grouped = targets.length > 6;
  // Never empty: the server reads no targets as all of them, edited ones included.
  const syncAll = () =>
    staleCount > 0 &&
    setSyncing({
      targets: [...behind.map((tg) => tg.name), ...behindLoc.map((l) => l.path)],
      labels: [...behind.map((tg) => tg.name), ...behindLoc.map((l) => shortenHome(l.file))],
    });
  const list = (names: string[]) => names.join(t('instructions.shared.listSep'));

  // Runs one change with the page busy, reporting failures and refetching afterwards.
  const act = async (fn: () => Promise<void>) => {
    setBusy(true);
    setHeld({});
    try {
      await fn();
    } catch (err) {
      toast(instructionsErrorMessage(err, t), 'error');
    } finally {
      setBusy(false);
      void invalidate(queryClient, 'instructionsChanged');
    }
  };
  const ask = (p: Pending) => setPending(p);
  // A target another shared file holds is refused (409); its row says why, and the rest go on.
  const heldText = (err: unknown) =>
    err instanceof ApiError && err.code === 'instructions_target_held'
      ? instructionsErrorMessage(err, t)
      : null;
  const warn = (warnings?: InstructionsWarning[]) =>
    warnings?.forEach((w) => toast(instructionsWarningMessage(w, t), 'warning'));

  // A file that is kept goes through the preview, which refuses one it cannot rewrite safely.
  const attach = async ({
    target,
    extras,
    mode,
  }: Pick<ConnectStep, 'target' | 'extras' | 'mode'>) => {
    if (!mode) return api.assignSharedInstructions([target], extras);
    const { token } = await api.previewSharedAssign([target], extras, mode);
    return api.applySharedAssign([target], extras, mode, token);
  };
  const connect = async (steps: Pick<ConnectStep, 'target' | 'extras' | 'mode'>[]) => {
    const errors: string[] = [];
    const done: string[] = [];
    const refused: Record<string, string> = {};
    for (const s of steps) {
      try {
        const res = await attach(s);
        warn(res.warnings);
        if (res.success) done.push(s.target);
        else errors.push(...res.errors);
      } catch (err) {
        const why = heldText(err);
        if (why) refused[s.target] = why;
        else errors.push(instructionsErrorMessage(err, t));
      }
    }
    setHeld(refused);
    if (done.length)
      toast(t('instructions.shared.assigned', { targets: list(done), files: name }), 'success');
    if (errors.length) throw new Error(errors.join('; '));
  };
  const toggle = (tg: SharedInstructionsTarget) => {
    if (isOn(tg)) {
      setRestoring([tg.name]);
    } else if (!tg.import && tg.assigned.length > 0 && !holdsManaged(tg)) {
      const other = tg.assigned[0].name;
      ask({
        title: t('instructions.switchFrom.title', { target: tg.name, name }),
        message: t('instructions.switchFrom.message', { target: tg.name, other }),
        confirm: t('instructions.switchFrom.confirm', { name }),
        run: () => connect([{ target: tg.name, extras: [name] }]),
      });
    } else {
      void turnOn(tg);
    }
  };
  // A target that would lose sight of its own content is asked first; the server's preview says whether it has any.
  const turnOn = async (tg: SharedInstructionsTarget) => {
    if (checking.current) return;
    const run = () => act(() => connect([{ target: tg.name, extras: connectExtras(tg, name) }]));
    if (tg.import || tg.assigned.length > 0 || tg.linked_shared) return run();
    checking.current = true;
    try {
      const plan = await api.previewSharedAssign([tg.name], [name], 'prepend');
      const change = plan.changes[0];
      if (change && !change.created && change.before.trim()) setOwning(tg);
      else await run();
    } catch (err) {
      const why = heldText(err);
      if (why) setHeld({ [tg.name]: why });
      else toast(instructionsErrorMessage(err, t), 'error');
    } finally {
      checking.current = false;
    }
  };

  const connectNote = (s: ConnectStep) =>
    s.note === 'held'
      ? t('instructions.plan.held', { other: s.other ?? '' })
      : s.note === 'tooLong'
        ? t('instructions.plan.tooLong', { max: (s.max ?? 0).toLocaleString() })
        : s.note === 'link' || s.note === 'copy'
          ? t(`instructions.new.how.${fileLinks && s.note === 'link' ? 'link' : 'copy'}`)
          : t(`instructions.plan.${s.note}`);
  const planList = (rows: { target: string; note: string; warn: boolean }[], footer: string) => (
    <div className="flex flex-col gap-3">
      <div className="ss-list">
        {rows.map((r) => (
          <div key={r.target} className="ss-r !min-h-11 !gap-2.5 !py-1.5">
            <AgentTile target={r.target} size="md" />
            <span className="flex min-w-0 flex-1 flex-col sm:flex-row sm:items-center sm:gap-2.5">
              <span className="min-w-0 truncate font-mono text-[13px] font-semibold text-ink sm:flex-1">
                {r.target}
              </span>
              <span
                className={`text-[12.5px] sm:text-right ${r.warn ? 'text-warn' : 'text-ink-3'}`}
              >
                {r.note}
              </span>
            </span>
          </div>
        ))}
      </div>
      <p className="text-[13px]">{footer}</p>
    </div>
  );
  // Held targets are listed as skipped and left out of the run.
  const askConnect = (steps: ConnectStep[], confirm: string) => {
    const run = steps.filter((s) => s.note !== 'held');
    ask({
      title: t(plural('instructions.connectAll.title', run.length), { count: run.length, name }),
      message: planList(
        steps.map((s) => ({
          target: s.target,
          note: connectNote(s),
          warn: s.note === 'held' || s.note === 'tooLong',
        })),
        t('instructions.connectAll.message'),
      ),
      confirm,
      run: () => connect(run),
    });
  };
  // label names the row in the messages: a target's name or a location's path.
  // block: the file holds name as a content block, so only that block is collected or rewritten.
  const resolve = (
    label: string,
    on: { target: string } | { path: string },
    action: 'collect' | 'reapply',
    block = false,
  ) => {
    const key = (part: string) => `instructions.resolve.${action}.${part}${block ? 'Block' : ''}`;
    const message =
      action === 'collect' && !block
        ? plural('instructions.resolve.collect.message', connected.length)
        : key('message');
    return ask({
      title: t(key('title'), { name, target: label }),
      message: t(message, { name, target: label, count: connected.length }),
      confirm: t(key('item'), { name }),
      run: async () => {
        await api.resolveSharedInstructions(name, on, action);
        toast(t(key('done'), { name, target: label }), 'success');
      },
    });
  };

  const remove = () =>
    ask({
      title: t('instructions.delete.title', { name }),
      message: connected.length
        ? t(plural('instructions.delete.message', connected.length), {
            count: connected.length,
            targets: list(connected.map((tg) => tg.name)),
            name,
          })
        : t('instructions.delete.unused', { name }),
      confirm: t('instructions.detail.delete.confirm'),
      danger: true,
      run: async () => {
        setDeleting(true);
        try {
          await api.deleteExtra(name);
        } catch (err) {
          setDeleting(false);
          throw err;
        }
        toast(t('instructions.detail.delete.done', { name }), 'success');
        onDeleted();
      },
    });

  const copyPath = async () => {
    try {
      await copyText(file.path);
      toast(t('instructions.shared.pathCopied', { path: shortenHome(file.path) }), 'success');
    } catch (err) {
      toast(instructionsErrorMessage(err, t), 'error');
    }
  };

  const text = content.data?.content ?? '';
  const lines = text ? text.replace(/\n$/, '').split('\n') : [];
  const memory = splitMemoryBlock(text);
  const bulkOff = chosen.filter((tg) => !isOn(tg));
  const bulkOn = chosen.filter(isOn);

  return (
    <section className="flex min-w-0 flex-col gap-4" aria-label={name}>
      <div className="flex items-start gap-3">
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <h2 className="truncate font-mono text-[20px] font-bold">{name}</h2>
          <span className="truncate font-mono text-[12px] text-ink-3" title={file.path}>
            {shortenHome(file.path)}
          </span>
        </div>
        <Button
          variant="secondary"
          size="sm"
          onClick={() => setEditing(true)}
          disabled={!content.data}
        >
          {t('instructions.shared.edit')}
        </Button>
        <button
          type="button"
          className="ss-ib"
          aria-label={t('instructions.shared.more')}
          aria-haspopup="menu"
          aria-expanded={menu !== null}
          onClick={(e) => {
            const r = e.currentTarget.getBoundingClientRect();
            setMenu({ x: r.right - 200, y: r.bottom + 4 });
          }}
        >
          <Ellipsis size={16} />
        </button>
      </div>

      <div className="flex flex-wrap items-center gap-2 pt-1.5 pl-4">
        <Checkbox
          label={t('instructions.shared.selectAll')}
          hideLabel
          checked={allOn}
          indeterminate={!allOn && chosen.length > 0}
          onChange={() => setSelected(allOn ? new Set() : new Set(selectable.map((tg) => tg.name)))}
          disabled={selectable.length === 0}
        />
        <h3 className="ml-2 text-[15px] font-bold">{t('instructions.detail.targets')}</h3>
        {!fileLinks && (
          <Tooltip content={t('instructions.fileLinks.tooltip')}>
            <button
              type="button"
              className="ss-ib"
              aria-label={t('instructions.fileLinks.tooltip')}
            >
              <Info size={16} />
            </button>
          </Tooltip>
        )}
        <span className="text-[12.5px] text-ink-3">
          {t(plural('instructions.reads.count', connected.length), { count: connected.length })}
        </span>
        <span className="flex-1" />
        {staleCount > 0 && (
          <span className="text-[12.5px] text-warn">
            {t(plural('instructions.shared.needSync', staleCount), { count: staleCount })}
          </span>
        )}
        {/* With groups, the out-of-date one has this button. */}
        {staleCount > 1 && !(grouped && stale.length > 0) && (
          <Button variant="primary" size="sm" disabled={busy} onClick={syncAll}>
            {t('instructions.sync.all')}
          </Button>
        )}
        {connectAll.some((s) => s.note !== 'held') && (
          <Button
            variant="ghost"
            size="sm"
            disabled={busy}
            onClick={() => askConnect(connectAll, t('instructions.shared.connectAll'))}
          >
            {t('instructions.shared.connectAll')}
          </Button>
        )}
        {connected.length > 0 && (
          <Button
            variant="ghost"
            size="sm"
            disabled={busy}
            onClick={() => setRestoring(connected.map((tg) => tg.name))}
          >
            {t('instructions.shared.restoreAll')}
          </Button>
        )}
      </div>

      <TargetList
        file={file}
        targets={targets}
        fileLinks={fileLinks}
        busy={busy}
        selected={selected}
        onSelect={setSelected}
        held={held}
        onToggle={toggle}
        onMode={(tg, mode) =>
          setModeChange({
            on: { target: tg.name },
            label: tg.name,
            file: tg.path,
            from: tg.assigned.find((a) => a.name === name)?.mode ?? '',
            mode,
          })
        }
        onResolve={(tg, action, block) => resolve(tg.name, { target: tg.name }, action, block)}
        onPeek={setPeek}
        onSync={(tg) => setSyncing({ targets: [tg.name], labels: [tg.name] })}
        onSyncAll={staleCount > 0 ? syncAll : undefined}
      >
        {locations.length > 0 && (
          <div
            className="contents [&:not(:first-child)>.ss-r:first-child]:[border-top:var(--sep)]"
            role="group"
            aria-label={t('instructions.locations.title')}
          >
            <LocationRows
              name={name}
              locations={locations}
              fileLinks={fileLinks}
              busy={busy}
              act={act}
              warn={warn}
              onResolve={(label, path, action, block) => resolve(label, { path }, action, block)}
              onSync={(l) => setSyncing({ targets: [l.path], labels: [shortenHome(l.file)] })}
            />
          </div>
        )}
        <div className="ss-r !min-h-12 flex-wrap !gap-3 not-first:[border-top:var(--sep)]">
          <FolderPlus size={15} className="shrink-0 text-ink-3" />
          <span className="min-w-0 flex-[1_1_200px] text-[12.5px] text-ink-2">
            {t('instructions.elsewhere.hint')}
          </span>
          <Button variant="ghost" size="sm" disabled={busy} onClick={() => setAddingLocation(true)}>
            {t('instructions.locations.add')}
          </Button>
        </div>
      </TargetList>

      <div className="ss-list">
        <BoxHeader
          content={content.data ? text : undefined}
          view={view}
          onChange={setView}
          views={[
            { value: 'preview', label: t('instructions.target.view.preview') },
            { value: 'source', label: t('instructions.target.view.source') },
          ]}
        >
          {lines.length > PREVIEW_LINES && (
            <Button
              variant="ghost"
              size="sm"
              aria-expanded={expanded}
              onClick={() => {
                markPreview();
                setExpanded(!expanded);
              }}
            >
              {t(expanded ? 'instructions.preview.collapse' : 'instructions.preview.expand')}
              <ChevronDown
                size={14}
                className={`transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${expanded ? 'rotate-180' : ''}`}
              />
            </Button>
          )}
        </BoxHeader>
        {content.error ? (
          <div className="px-[18px] py-3 text-[13px] text-bad">
            {instructionsErrorMessage(content.error, t)}
          </div>
        ) : (
          // Collapsed, both views scroll inside the same height; expanded shows everything.
          <div
            key={view}
            ref={previewBox}
            className={expanded ? '' : 'ss-cut max-h-[230px] overflow-y-auto'}
          >
            {view === 'preview' ? (
              // The memory card scrolls with the text and sits where its part is in the file.
              <>
                {(memory.before.trim() || !memory.mode) && (
                  <InstructionsPreview content={memory.before} names={[]} className="" />
                )}
                {memory.mode && (
                  <div className="mx-6 mb-5 flex flex-wrap items-center gap-3 rounded-[var(--r-inner)] border border-dashed first:mt-5 border-line-2 px-4 py-3">
                    <NotebookText size={16} className="shrink-0 text-ink-3" />
                    <span className="flex min-w-0 flex-[1_1_220px] flex-col gap-0.5">
                      <span className="flex flex-wrap items-center gap-2 text-[13px] font-semibold">
                        {t('instructions.memory.title')}
                        <span className="ss-tag">{t(`memory.way.${memory.mode}`)}</span>
                      </span>
                      <span className="text-[12.5px] text-ink-2">
                        {t('instructions.memory.hint')}
                      </span>
                    </span>
                    <Link to="?tab=memory" className="ss-btn ghost sm">
                      {t('instructions.memory.open')}
                    </Link>
                  </div>
                )}
                {memory.after.trim() && (
                  <InstructionsPreview content={memory.after} names={[]} className="!pt-0" />
                )}
              </>
            ) : (
              <pre
                className="px-[18px] pt-3 pb-3.5 font-mono text-[12.5px] leading-[1.7] whitespace-pre-wrap text-ink"
                style={{ overflowWrap: 'anywhere' }}
              >
                {lines.join('\n') || ' '}
              </pre>
            )}
          </div>
        )}
      </div>

      {chosen.length > 0 && (
        <div
          ref={bulkGhost}
          className="ss-bulk"
          role="toolbar"
          aria-label={t('instructions.shared.selected', { count: chosen.length })}
        >
          <b>{t('instructions.shared.selectedShort', { count: chosen.length })}</b>
          <span className="dv" />
          <Button
            variant="secondary"
            size="sm"
            disabled={busy || bulkOff.length === 0}
            title={bulkOff.length === 0 ? t('instructions.shared.noneOff', { name }) : undefined}
            onClick={() =>
              askConnect(
                connectPlan(bulkOff, file, true),
                t('instructions.shared.connect', { name }),
              )
            }
          >
            {t('instructions.shared.connect', { name })}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            disabled={busy || bulkOn.length === 0}
            title={bulkOn.length === 0 ? t('instructions.shared.noneOn', { name }) : undefined}
            onClick={() => setRestoring(bulkOn.map((tg) => tg.name))}
          >
            {t('instructions.detail.restore')}
          </Button>
          <span className="dv" />
          <button
            type="button"
            className="ss-ib"
            aria-label={t('instructions.shared.clear')}
            onClick={() => setSelected(new Set())}
          >
            <X size={16} />
          </button>
        </div>
      )}

      {peek && (
        <TargetFileDialog
          target={peek}
          name={name}
          onClose={() => setPeek(null)}
          // The confirm dialog takes the dialog's place; the row shows the outcome.
          onResolve={(action) => {
            setPeek(null);
            resolve(peek.name, { target: peek.name }, action, true);
          }}
        />
      )}
      {restoring.length > 0 && (
        <RestoreDialog
          name={name}
          targets={targets.filter((tg) => restoring.includes(tg.name) && isOn(tg))}
          memory={memory.mode !== null}
          onDone={() => setSelected(new Set())}
          onClose={() => setRestoring([])}
        />
      )}
      {owning && (
        <ConnectOwnDialog
          name={name}
          target={owning.name}
          path={owning.path}
          fileLinks={fileLinks}
          onClose={() => setOwning(null)}
        />
      )}
      {modeChange && <ModeDialog name={name} {...modeChange} onClose={() => setModeChange(null)} />}
      {syncing && <SyncCopiesDialog name={name} {...syncing} onClose={() => setSyncing(null)} />}
      {addingLocation && (
        <AddLocationDialog
          name={name}
          file={file.file}
          fileLinks={fileLinks}
          onClose={() => setAddingLocation(false)}
          onAdded={(path, warnings) => {
            warn(warnings);
            toast(t('instructions.locations.added', { path: shortenHome(path), name }), 'success');
            setAddingLocation(false);
            void invalidate(queryClient, 'instructionsChanged');
          }}
        />
      )}
      {editing && content.data && (
        <InstructionsEditorDialog
          title={`${name} · ${file.file}`}
          path={file.path}
          content={content.data.content}
          contentVersion={content.data.contentVersion}
          readers={connected.map((tg) => tg.name)}
          warnings={connected
            .filter((tg) => tg.max_chars && file.chars > tg.max_chars)
            .map((tg) =>
              t('instructions.editor.tooLong', {
                target: tg.name,
                chars: file.chars.toLocaleString(),
                max: tg.max_chars!.toLocaleString(),
              }),
            )}
          onSave={async (next, version) => {
            const res = await api.putSharedInstructionsContent(name, next, version);
            void invalidate(queryClient, 'instructionsChanged');
            // Copy targets were rewritten; say which, and any problem, like the sync button.
            const copies = saveCopiesSummary(res.copies ?? []);
            copies.warnings.forEach((w) => toast(w, 'warning'));
            if (copies.errors.length) toast(copies.errors.join('; '), 'error');
            const message = copies.updated.length
              ? t('instructions.savedCopies', {
                  path: shortenHome(file.path),
                  targets: list(copies.updated),
                })
              : undefined;
            return { message, contentVersion: res.contentVersion };
          }}
          onClose={() => setEditing(false)}
        />
      )}
      <SkillContextMenu
        open={menu !== null}
        anchorPoint={menu ?? undefined}
        onClose={() => setMenu(null)}
        items={[
          {
            key: 'copy',
            label: t('instructions.shared.copyPath'),
            icon: <Copy size={14} />,
            onSelect: () => void copyPath(),
          },
          {
            key: 'delete',
            label: t('instructions.shared.delete', { name }),
            icon: <Trash2 size={14} />,
            danger: true,
            onSelect: remove,
          },
        ]}
      />
      <ConfirmDialog
        open={pending !== null}
        title={pending?.title ?? ''}
        message={pending?.message ?? ''}
        confirmText={pending?.confirm}
        variant={pending?.danger ? 'danger' : 'default'}
        loading={busy}
        onCancel={() => setPending(null)}
        onConfirm={async () => {
          const p = pending!;
          await act(p.run);
          setPending(null);
          if (!p.danger) setSelected(new Set());
        }}
      />
    </section>
  );
}
