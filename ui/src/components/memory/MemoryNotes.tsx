import { Suspense, lazy, useCallback, useEffect, useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useSearchParams } from 'react-router-dom';
import { Info, RefreshCw, Search } from 'lucide-react';
import { ApiError, api } from '../../api/client';
import type { MemoryFinding, MemoryNote, MemoryRecallHit } from '../../api/memory';
import { useAppContext } from '../../context/AppContext';
import { useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import ConfirmDialog from '../ConfirmDialog';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import IconButton from '../IconButton';
import { Input } from '../Input';
import { PageSkeleton } from '../Skeleton';
import { useToast } from '../Toast';
import ProblemDialog from '../ProblemDialog';
import ChecksDialog from './ChecksDialog';
import ConnectDialog from './ConnectDialog';
import MemoryBrowser from './MemoryBrowser';
import MemoryGuidance from './MemoryGuidance';
import MemoryHandoffs from './MemoryHandoffs';
import MemoryRecall from './MemoryRecall';
import MemoryTools, { FirstMemory } from './MemoryTools';
import NoteFixDialog from './NoteFixDialog';
import OrganizeDialog from './OrganizeDialog';
import RecapDialog from './RecapDialog';
import TaskBriefDialog from './TaskBriefDialog';
import TrialDialog from './TrialDialog';
import type { MemoryDialog } from './memoryDialog';
import { useMemoryChecks } from './useMemoryChecks';
import { Checkbox } from '../Checkbox';
import { invalidate } from '../../lib/queryEvents';
import { editLine, findingKey, memoryErrorMessage, takesLinks, trialFile } from './memoryView';
import type { EditReason } from './memoryView';
import { needsFileSync } from './guidanceFiles';
import { useHandoffDraft } from './useHandoffDraft';
import { useLogWarning } from './useLogWarning';

/** Opened now and then, and large. */
const MemoryGraphDialog = lazy(() => import('./graph/MemoryGraphDialog'));

const NO_FINDINGS: MemoryFinding[] = [];

/** The Memory tab. */
export default function MemoryNotes({
  dialog,
  setDialog,
}: {
  /** Opened from the page header too, so the page holds it. */
  dialog: MemoryDialog | null;
  setDialog: (dialog: MemoryDialog | null) => void;
}) {
  const t = useT();
  const { isProjectMode, projectRoot } = useAppContext();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [search, setSearch] = useState('');
  const [refreshes, setRefreshes] = useState(0);
  const [fixing, setFixing] = useState<MemoryFinding | { superseded: MemoryNote } | null>(null);
  const [deleting, setDeleting] = useState<MemoryNote | null>(null);
  const [moving, setMoving] = useState<MemoryNote | null>(null);
  const [newPath, setNewPath] = useState('');
  const [archiving, setArchiving] = useState<MemoryNote | null>(null);
  const [reason, setReason] = useState('');
  const [params, setParams] = useSearchParams();
  const [name, setName] = useState('');
  const [busy, setBusy] = useState(false);
  const [linkIndex, setLinkIndex] = useState(true);
  const [notice, setNotice] = useState('');
  const [handoffDraft, setHandoffDraft] = useHandoffDraft();
  const [backupPath, setBackupPath] = useState('');
  /** A place to show in a note's editor, asked for from a finding. Never in the address. */
  const [locate, setLocate] = useState<{
    id: number;
    path: string;
    line?: number;
    text?: string;
  } | null>(null);
  const asked = useRef(0);
  /** What a search result led to. Never in the address: the lines belong to one version. */
  const [passage, setPassage] = useState<
    ({ id: number } & Pick<MemoryRecallHit, 'path' | 'start' | 'end' | 'version'>) | null
  >(null);
  /** A note picked in a dialog over the page: it comes into view once it is open. */
  const [arrived, setArrived] = useState<{ id: number; path: string } | null>(null);
  const query = search.trim();
  const { data, isPending, error } = useQuery({
    queryKey: queryKeys.memory.list,
    queryFn: () => api.listMemoryNotes(),
    staleTime: staleTimes.extras,
  });
  // The note being edited stays when an agent moves or deletes it, even as the last one: a draft may
  // be in its editor.
  const editing = params.has('edit') ? params.get('note') : null;
  const listed = data?.notes.find((note) => note.path === editing);
  const [lastListed, setLastListed] = useState<MemoryNote>();
  if (listed && listed !== lastListed) setLastListed(listed);
  const held = lastListed?.path === editing ? lastListed : undefined;
  const { data: findings = NO_FINDINGS } = useMemoryChecks(!!data?.notes.length);
  const { data: guidance } = useQuery({
    queryKey: queryKeys.memory.guidance,
    queryFn: api.getMemoryGuidance,
    enabled: !!data?.initialized,
    staleTime: staleTimes.extras,
  });
  /** Whose turn it is to change the page. A note is read before it opens, and an answer that comes
   *  after the user went elsewhere, or searched for something else, must not take them back. */
  const turn = useRef(0);
  useEffect(
    () => () => {
      turn.current++;
    },
    [params, search],
  );
  const closeDialog = () => setDialog(null);
  const errorMessage = (error: unknown) => memoryErrorMessage(error, t);
  // Named as the disk spells it. Texts about an index that is not there use the usual name.
  const indexPath = data?.index?.path ?? '';
  const index = indexPath || 'index.md';
  const refresh = () => invalidate(queryClient, 'memoryNotesChanged');
  const warnLog = useLogWarning();
  const remove = async () => {
    if (!deleting || busy) return;
    setBusy(true);
    try {
      const deleted = await api.deleteMemoryNote(deleting.path, deleting.version);
      setBackupPath(`${data?.root}/${deleting.path}`);
      setDeleting(null);
      void refresh();
      toast(t('memory.deleted'), 'success');
      warnLog(deleted);
    } catch (err) {
      toast(errorMessage(err), 'error');
    } finally {
      setBusy(false);
    }
  };
  /** Moves to a note. An editor with a draft asks before it lets go. */
  const openNote = useCallback(
    (path: string, edit = false) => {
      setSearch('');
      // A place asked for earlier and never reached, such as behind a draft that was kept.
      setLocate(null);
      setPassage(null);
      setArrived(null);
      setParams((prev) => {
        const next = new URLSearchParams(prev);
        next.set('note', path);
        if (edit) next.set('edit', '1');
        else next.delete('edit');
        return next;
      });
    },
    [setParams],
  );
  const showNote = (path: string) => {
    openNote(path);
    setArrived({ id: ++asked.current, path });
  };
  const endEdit = () => {
    setLocate(null);
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        next.delete('edit');
        return next;
      },
      { replace: true },
    );
  };
  const keepContent = (note: MemoryNote) =>
    queryClient.setQueryData(queryKeys.memory.content(note.path), note);
  /** Opens the note a search found, at the lines it found, as the file reads now. */
  const openHit = async ({ path, start, end, version }: MemoryRecallHit) => {
    const mine = ++turn.current;
    try {
      const note = await api.readMemoryNote(path);
      if (turn.current !== mine) return;
      keepContent(note);
      openNote(path);
      setPassage({ id: ++asked.current, path, start, end, version });
    } catch (err) {
      if (turn.current !== mine) return;
      const gone = err instanceof ApiError && err.code === 'memory_not_found';
      if (gone) void refresh();
      toast(gone ? t('memory.recall.gone') : errorMessage(err), 'error');
    }
  };
  /** Writes a note's new frontmatter. The dialog shows a refusal, so it is not caught here. */
  const describe = async (note: MemoryNote, content: string) => {
    try {
      const saved = await api.writeMemoryNote(note.path, content, note.version);
      setPassage(null);
      keepContent({ ...saved, content });
      toast(t('memory.properties.saved'), 'success');
      warnLog(saved);
    } finally {
      // A refused note is a stale one, too.
      void refresh();
    }
  };
  /** With a reason, the editor comes into view at the line the reason is about, if that is certain. */
  const editNote = async (path: string, reason?: EditReason) => {
    const mine = ++turn.current;
    try {
      // An edit starts from what is on disk now, not from a cached copy.
      const note = await api.readMemoryNote(path);
      if (turn.current !== mine) return;
      keepContent(note);
      openNote(path, true);
      if (!reason) return;
      const content = note.content ?? '';
      const line = editLine(content, path, reason);
      const text = line ? content.split('\n')[line - 1]?.replace(/\r$/, '') : undefined;
      setLocate({ id: ++asked.current, path, line, text });
    } catch (err) {
      if (turn.current === mine) toast(errorMessage(err), 'error');
    }
  };
  const move = async () => {
    if (!moving || busy) return;
    setBusy(true);
    try {
      const note = await api.moveMemoryNote(moving.path, newPath.trim(), moving.version);
      setBackupPath(`${data?.root}/${moving.path}`);
      setMoving(null);
      void refresh();
      openNote(note.path);
      toast(t('memory.moved'), 'success');
      warnLog(note);
    } catch (err) {
      toast(errorMessage(err), 'error');
    } finally {
      setBusy(false);
    }
  };
  /** Archives the note with the typed reason, or takes the mark off again. Both keep its text. */
  const setArchived = async (note: MemoryNote, why?: string) => {
    if (busy) return;
    setBusy(true);
    try {
      const saved =
        why === undefined
          ? await api.restoreMemoryNote(note.path, note.version)
          : await api.archiveMemoryNote(note.path, why, note.version);
      keepContent(saved);
      setArchiving(null);
      void refresh();
      toast(t(why === undefined ? 'memory.archive.restored' : 'memory.archive.done'), 'success');
      warnLog(saved);
    } catch (err) {
      // The note on screen may be the stale one that was refused.
      void refresh();
      toast(errorMessage(err), 'error');
    } finally {
      setBusy(false);
    }
  };
  const create = async () => {
    setBusy(true);
    setNotice('');
    try {
      let index = data?.index;
      let list = data?.notes ?? [];
      if (!data?.initialized) {
        await api.initMemory();
        ({ index, notes: list } = await api.listMemoryNotes());
      }
      const path = name.trim();
      const title = path.split('/').at(-1)?.replace(/\.md$/i, '') ?? path;
      const note = await api.writeMemoryNote(path, `# ${title}\n`, '');
      warnLog(note);
      if (linkIndex && index?.version && takesLinks(index, list) && path !== index.path) {
        try {
          await api.linkMemoryIndex(path, index.version);
          setNotice('');
        } catch (err) {
          setNotice(`${t('memory.indexPartial', { index: index.path })}: ${errorMessage(err)}`);
        }
      }
      closeDialog();
      setName('');
      await refresh();
      await editNote(note.path);
    } catch (err) {
      toast(errorMessage(err), 'error');
    } finally {
      setBusy(false);
    }
  };
  const canMove =
    !!moving && newPath.trim() !== moving.path && newPath.trim().toLowerCase().endsWith('.md');
  if (isPending) return <PageSkeleton />;
  const failed = error && (
    <div role="alert" className="ss-note bad">
      <span className="flex-1">{errorMessage(error)}</span>
    </div>
  );
  if (!data) return failed;
  const creating = dialog?.kind === 'create';
  const scope = t(`memory.scope.${isProjectMode ? 'project' : 'global'}`, {
    path: shortenHome(projectRoot ?? ''),
  });
  const newerTitle = (note: MemoryNote) =>
    data.notes.find((other) => other.path === note.superseded_by)?.title ||
    note.superseded_by ||
    '';

  return (
    <section className="@container flex flex-col gap-6" aria-label={t('memory.title')}>
      {/* The notes read before stay: one of them may have a draft in its editor. */}
      {failed}
      {data.initialized ? (
        <MemoryGuidance
          scope={scope}
          onTry={() => setDialog({ kind: 'trial' })}
          onConnect={(preselect) => setDialog({ kind: 'connect', preselect })}
        />
      ) : (
        <p className="flex items-start gap-2 text-[13px] leading-relaxed text-ink-2">
          <Info size={14} className="mt-1 shrink-0 text-ink-3" aria-hidden />
          {scope}
        </p>
      )}
      {!data.initialized && data.notes.length > 0 && (
        <div className="ss-note inf items-center">
          <span className="flex-1">{t('memory.startHint')}</span>
          <Button
            variant="secondary"
            size="sm"
            className="shrink-0"
            onClick={() => setDialog({ kind: 'connect' })}
          >
            {t('memory.init')}
          </Button>
        </div>
      )}
      {notice && (
        <div role="status" className="ss-note warn">
          {notice}
        </div>
      )}
      {backupPath && (
        <Link className="ss-more" to={`/backup?tab=files&path=${encodeURIComponent(backupPath)}`}>
          {t('memory.restoreNote')}
        </Link>
      )}
      {data.notes.length === 0 && !held ? (
        <FirstMemory onInit={() => setDialog({ kind: 'connect' })} />
      ) : (
        <div className="flex flex-col gap-3">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            <h2 className="ss-h2">{t('memory.notes')}</h2>
            <span className="min-w-0 flex-[1_1_200px] text-[12.5px] text-ink-3">
              {data.initialized &&
                data.notes.every((note) => note.starter) &&
                t('memory.starterHint')}
            </span>
            {data.initialized && <MemoryTools onOpen={setDialog} />}
          </div>
          <MemoryBrowser
            notes={data.notes}
            index={data.index}
            held={held}
            root={data.root}
            busy={busy}
            findings={findings}
            locate={locate}
            arrived={arrived}
            passage={passage}
            onEdit={(path) => void editNote(path)}
            onEditEnd={endEdit}
            onDescribe={describe}
            onSaved={(note) => {
              setPassage(null);
              keepContent(note);
              void refresh();
            }}
            onDelete={setDeleting}
            onArchive={(note) => {
              setArchiving(note);
              setReason('');
            }}
            onRestore={(note) => void setArchived(note)}
            onMove={(note) => {
              setMoving(note);
              setNewPath(note.path);
            }}
            onFix={(item) => {
              if ('code' in item && item.code === 'review_due')
                setDialog({ kind: 'checks', initial: findingKey(item) });
              else setFixing(item);
            }}
            search={
              <div className="flex shrink-0 items-center gap-1.5">
                <label className="ss-inp h-[34px] min-w-0 flex-1">
                  <Search size={15} className="shrink-0 text-ink-3" />
                  <input
                    type="search"
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    placeholder={t('memory.searchShort')}
                    aria-label={t('memory.search')}
                  />
                </label>
                <IconButton
                  icon={
                    // Half a turn per click: reading the disk is too quick for a spinner to be seen.
                    <RefreshCw
                      size={15}
                      className="transition-[rotate] duration-[430ms] ease-[var(--spring)] motion-reduce:transition-none"
                      style={{ rotate: `${refreshes * 180}deg` }}
                    />
                  }
                  label={t('memory.refresh')}
                  title={t('memory.tool.refresh')}
                  onClick={() => {
                    setRefreshes((n) => n + 1);
                    void invalidate(queryClient, 'memoryRefreshed');
                  }}
                />
              </div>
            }
            results={
              query ? (
                <MemoryRecall
                  query={query}
                  notes={data.notes}
                  onOpen={(hit) => void openHit(hit)}
                />
              ) : undefined
            }
            onOpen={openNote}
          />
        </div>
      )}
      {!query && (
        <MemoryHandoffs id="memory-handoffs" draft={handoffDraft} setDraft={setHandoffDraft} />
      )}
      {dialog?.kind === 'connect' && (
        <ConnectDialog
          fresh={!data.initialized}
          preselect={dialog.preselect}
          onClose={closeDialog}
        />
      )}
      {dialog?.kind === 'checks' && (
        <ChecksDialog
          initial={dialog.initial}
          onArchive={(note) => {
            closeDialog();
            setArchiving(note);
            setReason('');
          }}
          notes={data.notes}
          onOpen={showNote}
          onEdit={(path, reason) => void editNote(path, reason)}
          onOrganize={() => setDialog({ kind: 'organize' })}
          onClose={closeDialog}
        />
      )}
      {dialog?.kind === 'graph' && (
        <Suspense fallback={null}>
          <MemoryGraphDialog
            notes={data.notes}
            index={data.index}
            findings={findings}
            onOpen={(path) => {
              closeDialog();
              showNote(path);
            }}
            onClose={closeDialog}
          />
        </Suspense>
      )}
      {dialog?.kind === 'brief' && <TaskBriefDialog onClose={closeDialog} />}
      {dialog?.kind === 'trial' && guidance && (
        <TrialDialog
          root={data.root}
          rootLabel={data.root_label}
          file={trialFile(data.index, data.notes)}
          conflict={!!data.index?.conflict}
          connected={guidance.targets
            .filter(({ state }) => state === 'configured' || state === 'outdated')
            .map(({ name }) => name)}
          hasStale={guidance.targets.some(needsFileSync)}
          onConnect={() => setDialog({ kind: 'connect' })}
          onClose={closeDialog}
        />
      )}
      {dialog?.kind === 'organize' && (
        <OrganizeDialog rootLabel={data.root_label} index={data.index} onClose={closeDialog} />
      )}
      {dialog?.kind === 'recap' && (
        <RecapDialog
          notes={data.notes}
          index={data.initialized ? data.index : undefined}
          onOpen={(path) => {
            closeDialog();
            showNote(path);
          }}
          onChecks={(initial) => setDialog({ kind: 'checks', initial })}
          onClose={closeDialog}
        />
      )}
      {fixing && 'superseded' in fixing && (
        <ProblemDialog
          quiet
          title={t('memory.fix.superseded.title')}
          problem={t('memory.fix.superseded.problem', {
            name: fixing.superseded.title || fixing.superseded.path,
            newer: newerTitle(fixing.superseded),
          })}
          reason={t('memory.fix.superseded.reason')}
          confirmText={t('memory.fix.superseded.action')}
          onConfirm={() => {
            setFixing(null);
            openNote(fixing.superseded.superseded_by!);
          }}
          onClose={() => setFixing(null)}
        />
      )}
      {fixing && !('superseded' in fixing) && (
        <NoteFixDialog
          finding={fixing}
          notes={data.notes}
          onEdit={(path, reason) => void editNote(path, reason)}
          onClose={() => setFixing(null)}
        />
      )}
      <ConfirmDialog
        open={!!deleting}
        title={t('memory.deleteTitle', { path: deleting?.path ?? '' })}
        message={t('memory.deleteMessage', { index })}
        confirmText={t('memory.delete')}
        variant="danger"
        loading={busy}
        onCancel={() => setDeleting(null)}
        onConfirm={() => void remove()}
      />
      <DialogShell
        open={!!archiving}
        onClose={() => setArchiving(null)}
        preventClose={busy}
        ariaLabel={t('memory.archive')}
        padding="none"
      >
        <DialogHeader
          title={t('memory.archive.title', { path: archiving?.path ?? '' })}
          onClose={() => setArchiving(null)}
          closeDisabled={busy}
        />
        <div className="db flex flex-col gap-3">
          <Input
            autoFocus
            label={t('memory.archive.reason')}
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            disabled={busy}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && archiving && reason.trim())
                void setArchived(archiving, reason.trim());
            }}
          />
          <p className="text-[12px] text-ink-3">{t('memory.archive.hint', { index })}</p>
        </div>
        <div className="df">
          <Button variant="ghost" onClick={() => setArchiving(null)} disabled={busy}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="secondary"
            onClick={() => archiving && void setArchived(archiving, reason.trim())}
            loading={busy}
            disabled={!reason.trim()}
          >
            {t('memory.archive.confirm')}
          </Button>
        </div>
      </DialogShell>
      <DialogShell
        open={!!moving}
        onClose={() => setMoving(null)}
        preventClose={busy}
        ariaLabel={t('memory.move')}
        padding="none"
      >
        <DialogHeader
          title={t('memory.move')}
          onClose={() => setMoving(null)}
          closeDisabled={busy}
        />
        <div className="db flex flex-col gap-3">
          <Input
            autoFocus
            label={t('memory.newPath')}
            dir="ltr"
            value={newPath}
            onChange={(e) => setNewPath(e.target.value)}
            disabled={busy}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && canMove) void move();
            }}
          />
          <p className="text-[12px] text-ink-3">{t('memory.moveHint', { index })}</p>
        </div>
        <div className="df">
          <Button variant="ghost" onClick={() => setMoving(null)} disabled={busy}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="secondary"
            onClick={() => void move()}
            loading={busy}
            disabled={!canMove}
          >
            {t('memory.moveConfirm')}
          </Button>
        </div>
      </DialogShell>
      <DialogShell
        open={creating}
        onClose={() => {
          closeDialog();
          setName('');
        }}
        preventClose={busy}
        ariaLabel={t('memory.new')}
        padding="none"
      >
        <DialogHeader title={t('memory.new')} onClose={() => closeDialog()} closeDisabled={busy} />
        <div className="db flex flex-col gap-3">
          <Input
            autoFocus
            label={t('memory.fileName')}
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="projects/build.md"
            disabled={busy}
          />
          <p className="text-[12px] text-ink-3">{t('memory.fileHint')}</p>
          {takesLinks(data.index, data.notes) && (
            <Checkbox
              label={t('memory.linkFromIndex', { index })}
              checked={linkIndex}
              onChange={setLinkIndex}
              disabled={busy}
            />
          )}
        </div>
        <div className="df">
          <Button variant="ghost" onClick={() => closeDialog()} disabled={busy}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="secondary"
            onClick={() => void create()}
            loading={busy}
            disabled={!name.trim().toLowerCase().endsWith('.md')}
          >
            {t('memory.create')}
          </Button>
        </div>
      </DialogShell>
    </section>
  );
}
