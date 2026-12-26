import { useState } from 'react';
import { flushSync } from 'react-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useSearchParams } from 'react-router-dom';
import { BookOpen, Plus, Search } from 'lucide-react';
import { ApiError, api } from '../../api/client';
import type { MemoryNote } from '../../api/memory';
import { plural, useT } from '../../i18n';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import ConfirmDialog from '../ConfirmDialog';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import EmptyState from '../EmptyState';
import { Input } from '../Input';
import { PageSkeleton } from '../Skeleton';
import { useToast } from '../Toast';
import InstructionsEditorDialog from '../instructions/InstructionsEditorDialog';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import MemoryBrowser from './MemoryBrowser';
import MemoryChecks from './MemoryChecks';
import MemoryGuidance from './MemoryGuidance';
import MemoryHandoffs from './MemoryHandoffs';
import type { HandoffDraft } from './NewHandoffDialog';
import { MemorySummary } from './MemoryOverview';
import MemoryRecall from './MemoryRecall';
import { useMemoryHandoffs } from './useMemoryHandoffs';
import { useReturnFocus } from './useReturnFocus';
import { Checkbox } from '../Checkbox';
import { invalidate } from '../../lib/queryEvents';

const HANDOFFS_ID = 'memory-handoffs';

/** creating: the New note dialog, opened from the page header. */
export default function MemoryNotes({
  creating,
  setCreating,
}: {
  creating: boolean;
  setCreating: (open: boolean) => void;
}) {
  const t = useT();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [search, setSearch] = useState('');
  const [editing, setEditing] = useState<MemoryNote | null>(null);
  useReturnFocus(!!editing);
  const [deleting, setDeleting] = useState<MemoryNote | null>(null);
  const [moving, setMoving] = useState<MemoryNote | null>(null);
  const [newPath, setNewPath] = useState('');
  const [, setParams] = useSearchParams();
  const [name, setName] = useState('');
  const [busy, setBusy] = useState(false);
  const [linkIndex, setLinkIndex] = useState(true);
  const [notice, setNotice] = useState('');
  const [handoffDraft, setHandoffDraft] = useState<HandoffDraft | null>(null);
  const [backupPath, setBackupPath] = useState('');
  const query = search.trim();
  const { data, isPending, error, refetch } = useQuery({
    queryKey: queryKeys.memory.list,
    queryFn: () => api.listMemoryNotes(),
    staleTime: staleTimes.extras,
  });
  const { data: handoffs } = useMemoryHandoffs();
  const pending = handoffs?.handoffs.filter((handoff) => handoff.status === 'pending').length ?? 0;
  const errorMessage = (error: unknown) =>
    error instanceof ApiError && error.code === 'memory_conflict'
      ? t('memory.conflict')
      : error instanceof ApiError && error.code === 'memory_destination_exists'
        ? t('memory.destinationExists')
        : instructionsErrorMessage(error, t);
  const refresh = () => invalidate(queryClient, 'memoryNotesChanged');
  const initialize = async () => {
    setBusy(true);
    try {
      await api.initMemory();
      void refresh();
    } catch (err) {
      toast(errorMessage(err), 'error');
    } finally {
      setBusy(false);
    }
  };
  const remove = async () => {
    if (!deleting || busy) return;
    setBusy(true);
    try {
      await api.deleteMemoryNote(deleting.path, deleting.version);
      setBackupPath(`${data?.root}/${deleting.path}`);
      setDeleting(null);
      setEditing(null);
      void refresh();
      toast(t('memory.deleted'), 'success');
    } catch (err) {
      toast(errorMessage(err), 'error');
    } finally {
      setBusy(false);
    }
  };
  const openNote = (path: string) => {
    setSearch('');
    setParams((prev) => {
      const next = new URLSearchParams(prev);
      next.set('note', path);
      return next;
    });
  };
  const openHit = async (path: string) => {
    // Recall reads disk, so the tree may predate a note created by another tool.
    if (!data?.notes.some((note) => note.path === path)) {
      const latest = await refetch();
      if (latest.error || !latest.data?.notes.some((note) => note.path === path)) {
        toast(latest.error ? errorMessage(latest.error) : t('memory.noMatches'), 'error');
        return;
      }
    }
    void queryClient.invalidateQueries({ queryKey: queryKeys.memory.content(path) });
    openNote(path);
  };
  const editNote = async (path: string) => {
    try {
      setEditing(await api.readMemoryNote(path));
    } catch (err) {
      toast(errorMessage(err), 'error');
    }
  };
  const addToIndex = async (path: string) => {
    if (!data?.index?.version || busy) return;
    setBusy(true);
    try {
      await api.linkMemoryIndex(path, data.index.version);
      setNotice('');
    } catch (err) {
      toast(
        err instanceof ApiError && err.code === 'memory_conflict'
          ? t('memory.indexChanged')
          : errorMessage(err),
        'error',
      );
    }
    // Also after a refusal: INDEX.md may have moved on, and the next try needs its new version.
    try {
      await refresh();
    } finally {
      setBusy(false);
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
    } catch (err) {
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
      if (!data?.initialized) {
        await api.initMemory();
        index = (await api.listMemoryNotes()).index;
      }
      const path = name.trim();
      const title = path.split('/').at(-1)?.replace(/\.md$/i, '') ?? path;
      const note = await api.writeMemoryNote(path, `# ${title}\n`, '');
      if (linkIndex && index?.version && path !== 'INDEX.md') {
        try {
          await api.linkMemoryIndex(path, index.version);
          setNotice('');
        } catch (err) {
          setNotice(`${t('memory.indexPartial')}: ${errorMessage(err)}`);
        }
      }
      setCreating(false);
      setName('');
      setEditing(note);
      void refresh();
    } catch (err) {
      toast(errorMessage(err), 'error');
    } finally {
      setBusy(false);
    }
  };
  const canMove =
    !!moving && newPath.trim() !== moving.path && newPath.trim().toLowerCase().endsWith('.md');
  if (isPending) return <PageSkeleton />;
  if (error)
    return (
      <div className="ss-note bad">
        <span className="flex-1">{errorMessage(error)}</span>
      </div>
    );
  if (!data) return null;
  const footer = (
    <>
      <MemoryHandoffs id={HANDOFFS_ID} draft={handoffDraft} setDraft={setHandoffDraft} />
      <MemoryGuidance
        initialized={data.initialized}
        instructions={data.instructions}
        root={data.root}
      />
    </>
  );

  return (
    <section className="@container flex flex-col gap-6" aria-label={t('memory.title')}>
      <MemorySummary data={data}>
        {/* Also when a starter file is gone: that is one of the things it reports. */}
        {data.notes.length > 0 && (
          <MemoryChecks data={data} onOpen={openNote} onEdit={editNote} onLinkIndex={addToIndex} />
        )}
        {pending > 0 && (
          <button
            type="button"
            className="ss-more"
            onClick={() => {
              // The handoffs are off the page during a search.
              flushSync(() => setSearch(''));
              document.getElementById(HANDOFFS_ID)?.scrollIntoView();
            }}
          >
            {t(plural('memory.handoff.pending', pending), { count: pending })}
          </button>
        )}
      </MemorySummary>
      {data.initialized &&
        data.notes.length > 0 &&
        data.notes.every((note) => note.starter) &&
        !query && <div className="ss-note inf">{t('memory.starterHint')}</div>}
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
      {data.notes.length === 0 ? (
        <>
          <EmptyState
            icon={BookOpen}
            title={t('memory.empty')}
            description={t('memory.emptyHint')}
            action={
              !data.initialized && (
                <Button variant="primary" disabled={busy} onClick={() => void initialize()}>
                  <Plus size={15} />
                  {t('memory.init')}
                </Button>
              )
            }
          />
          {footer}
        </>
      ) : (
        <MemoryBrowser
          notes={data.notes}
          root={data.root}
          busy={busy}
          onEdit={setEditing}
          onDelete={setDeleting}
          onMove={(note) => {
            setMoving(note);
            setNewPath(note.path);
          }}
          search={
            <label className="ss-inp shrink-0 h-[34px] w-full">
              <Search size={15} className="shrink-0 text-ink-3" />
              <input
                type="search"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder={t('memory.searchShort')}
                aria-label={t('memory.search')}
              />
            </label>
          }
          results={
            query ? <MemoryRecall query={query} notes={data.notes} onOpen={openHit} /> : undefined
          }
          onOpen={openNote}
          footer={footer}
          index={data.index}
          onLinkIndex={addToIndex}
        />
      )}
      {editing && (
        <InstructionsEditorDialog
          key={editing.path}
          title={editing.path}
          path={`${data.root}/${editing.path}`}
          content={editing.content ?? ''}
          note={t('memory.editorHint')}
          onDelete={() => setDeleting(editing)}
          onReadLatest={async () => {
            const latest = await api.readMemoryNote(editing.path);
            setEditing(latest);
            return latest.content ?? '';
          }}
          onClose={() => setEditing(null)}
          onSave={async (content) => {
            const saved = await api.writeMemoryNote(editing.path, content, editing.version);
            setEditing(saved);
            void refresh();
            return t('memory.saved');
          }}
        />
      )}
      <ConfirmDialog
        open={!!deleting}
        title={t('memory.deleteTitle', { path: deleting?.path ?? '' })}
        message={t('memory.deleteMessage')}
        confirmText={t('memory.delete')}
        variant="danger"
        loading={busy}
        onCancel={() => setDeleting(null)}
        onConfirm={() => void remove()}
      />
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
            value={newPath}
            onChange={(e) => setNewPath(e.target.value)}
            disabled={busy}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && canMove) void move();
            }}
          />
          <p className="text-[12px] text-ink-3">{t('memory.moveHint')}</p>
        </div>
        <div className="df">
          <Button variant="ghost" onClick={() => setMoving(null)} disabled={busy}>
            {t('common.cancel')}
          </Button>
          <Button variant="primary" onClick={() => void move()} loading={busy} disabled={!canMove}>
            {t('memory.moveConfirm')}
          </Button>
        </div>
      </DialogShell>
      <DialogShell
        open={creating}
        onClose={() => {
          setCreating(false);
          setName('');
        }}
        preventClose={busy}
        ariaLabel={t('memory.new')}
        padding="none"
      >
        <DialogHeader
          title={t('memory.new')}
          onClose={() => setCreating(false)}
          closeDisabled={busy}
        />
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
          {data.index?.version && (
            <Checkbox
              label={t('memory.linkFromIndex')}
              checked={linkIndex}
              onChange={setLinkIndex}
              disabled={busy}
            />
          )}
        </div>
        <div className="df">
          <Button variant="ghost" onClick={() => setCreating(false)} disabled={busy}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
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
