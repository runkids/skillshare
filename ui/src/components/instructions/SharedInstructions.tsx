import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ChevronDown,
  Copy,
  Ellipsis,
  FileText,
  NotebookText,
  Plus,
  Route,
  Search,
  Trash2,
} from 'lucide-react';
import { api } from '../../api/client';
import type {
  InstructionsWarning,
  SharedInstructionsFile,
  SharedInstructionsTarget,
} from '../../api/client';
import Button from '../Button';
import ConfirmDialog from '../ConfirmDialog';
import EmptyState from '../EmptyState';
import { ReadingPathDialog } from '../ReadingPath';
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
import NewSharedDialog from './NewSharedDialog';
import ResolveDialog from './ResolveDialog';
import ReaderPicker from './ReaderPicker';
import ReadersLine from './ReadersLine';
import SyncCopiesDialog from './SyncCopiesDialog';
import { useFillHeight } from './useFillHeight';
import { BoxHeader, InstructionsPreview } from './ViewTabs';
import type { Reader } from './instructionsView';
import {
  blockMode,
  connectedTo,
  instructionsErrorMessage,
  instructionsWarningMessage,
  readersOf,
  readerNames,
  readerUse,
  saveCopiesSummary,
  splitMemoryBlock,
} from './instructionsView';
import { invalidate } from '../../lib/queryEvents';

// The page's bottom padding, and the least of a file that is worth showing.
const PAGE_BOTTOM = 40;
const MIN_PREVIEW = 420;
// More files than this can be searched.
const MANY = 6;
type Pending = {
  title: string;
  message: ReactNode;
  confirm: string;
  danger?: boolean;
  /** An edited file to settle: what that changes is shown too. */
  settle?: { reader: Reader; action: 'collect' | 'reapply' };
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

  const [path, setPath] = useState(false);

  // A file just created: the dialog stays until the page shows it, since the list
  // and the address reach the page in separate renders.
  const created = useRef<string | null>(null);
  const pick = (name: string | null) =>
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        if (name) next.set('file', name);
        else next.delete('file');
        // It opened something in the file shown first, not in every one picked later.
        next.delete('target');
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
  // Deleting files can take the search away; what was typed then no longer counts.
  const wanted = files.length > MANY ? query.trim().toLowerCase() : '';
  const shown = files.filter((f) => f.name.toLowerCase().includes(wanted));

  return (
    <div className="flex flex-col gap-6">
      {failed}
      {!current ? (
        <EmptyState
          picture={<SourcePicture kind="instructions" />}
          title={t('instructions.shared.empty.title')}
          pictureText={t('instructions.shared.empty.description')}
          action={
            <>
              <Button variant="primary" onClick={() => setCreating(true)}>
                <Plus size={15} />
                {t('instructions.shared.new')}
              </Button>
              <Button variant="ghost" onClick={() => setPath(true)}>
                {t('readingPath.title')}
              </Button>
            </>
          }
        />
      ) : (
        <div className="grid grid-cols-1 items-start gap-6 md:grid-cols-[220px_minmax(0,1fr)] lg:grid-cols-[272px_minmax(0,1fr)]">
          <div className="flex min-w-0 flex-col gap-2.5 md:sticky md:top-6 md:max-h-[calc(100dvh-48px)]">
            {files.length > MANY && (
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
            )}
            <nav
              className="-m-1 min-h-0 overflow-y-auto p-1 max-md:max-h-[220px]"
              aria-label={t('instructions.shared.files')}
            >
              {shown.length === 0 && (
                <p className="px-2.5 py-3 text-[13px] text-ink-3">
                  {t('instructions.shared.noMatches')}
                </p>
              )}
              {shown.map((f) => {
                const count = readersOf(targets, f.name).length;
                const on = f.name === current.name;
                return (
                  <button
                    key={f.name}
                    type="button"
                    aria-pressed={on}
                    onClick={() => pick(f.name)}
                    className={`ss-nv !h-10 w-full text-left ${on ? 'on' : ''}`}
                  >
                    <FileText size={15} className="shrink-0" />
                    <span className="min-w-0 flex-1 truncate font-mono text-[13px] font-semibold">
                      {f.name}
                    </span>
                    <span className="shrink-0 text-[12.5px] font-normal">
                      {count > 0
                        ? t(plural('instructions.shared.count', count), { count })
                        : t('extras.map.noTargets')}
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
            sought={targets.find((tg) => tg.name === params.get('target'))?.name}
            onPath={() => setPath(true)}
            onDeleted={() => pick(files.find((f) => f.name !== current.name)?.name ?? null)}
          />
        </div>
      )}

      {path && <ReadingPathDialog onClose={() => setPath(false)} />}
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
  sought,
  onPath,
  onDeleted,
}: {
  file: SharedInstructionsFile;
  targets: SharedInstructionsTarget[];
  fileLinks: boolean;
  /** The target whose page led here: what there is to it opens right away. */
  sought?: string;
  onPath: () => void;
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
  const [fillRef, height = MIN_PREVIEW] = useFillHeight<HTMLDivElement>(PAGE_BOTTOM, MIN_PREVIEW);
  // The card is read-only: Preview renders it (the default), Source shows the text as written.
  const [view, setView] = useState<'source' | 'preview'>('preview');
  const [menu, setMenu] = useState<{ x: number; y: number } | null>(null);
  const [pending, setPending] = useState<Pending | null>(null);
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState(false);
  const [syncing, setSyncing] = useState<{ targets: string[]; labels: string[] } | null>(null);
  const [addingLocation, setAddingLocation] = useState(false);
  // The list of who reads it: open at one row's file, or looking for a target that does not read it yet.
  const [picking, setPicking] = useState<{ start?: string; sought?: string } | null>(() => {
    const asked = targets.find((tg) => tg.name === sought);
    if (!asked) return null;
    const own = asked.same_as || asked.name;
    return connectedTo(targets, name).some((tg) => tg.name === own)
      ? { start: own }
      : { sought: asked.name };
  });

  const connected = connectedTo(targets, name);
  // Never empty: the server reads no targets as all of them, edited ones included.
  const sync = (rs: Reader[]) =>
    rs.length > 0 &&
    setSyncing({ targets: rs.map((r) => r.key), labels: rs.map((r) => readerNames(r, t)) });
  const list = (names: string[]) => names.join(t('instructions.shared.listSep'));

  // Runs one change with the page busy, reporting failures and refetching afterwards.
  const act = async (fn: () => Promise<void>) => {
    setBusy(true);
    try {
      await fn();
    } catch (err) {
      toast(instructionsErrorMessage(err, t), 'error');
    } finally {
      // The list is read again first, so what was just added does not look open for a moment.
      await invalidate(queryClient, 'instructionsChanged');
      setBusy(false);
    }
  };
  const ask = (p: Pending) => setPending(p);
  const warn = (warnings?: InstructionsWarning[]) =>
    warnings?.forEach((w) => toast(instructionsWarningMessage(w, t), 'warning'));

  // A file that holds the shared one as a block has only that block collected or rewritten.
  const resolve = (r: Reader, action: 'collect' | 'reapply') => {
    const label = readerNames(r, t);
    const block = blockMode(readerUse(r, name).mode);
    const key = (part: string) => `instructions.resolve.${action}.${part}${block ? 'Block' : ''}`;
    const message =
      action === 'collect' && !block
        ? plural('instructions.resolve.collect.message', connected.length)
        : key('message');
    return ask({
      title: t(key('title'), { name, target: label }),
      message: t(message, { name, target: label, count: connected.length }),
      confirm: t(key('item'), { name }),
      settle: { reader: r, action },
      run: async () => {
        await api.resolveSharedInstructions(
          name,
          r.target ? { target: r.target.name } : { path: r.location.path },
          action,
        );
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
  const memory = splitMemoryBlock(text);
  // Whether the box cuts the file off; its text can take a moment to be drawn.
  const [cutShort, setCutShort] = useState(false);
  useLayoutEffect(() => {
    const el = previewBox.current;
    if (!el) return;
    const look = () => setCutShort(el.scrollHeight > height + 1);
    look();
    const ro = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(look);
    ro?.observe(el);
    return () => ro?.disconnect();
  }, [previewBox, height, view, text]);

  const confirming = {
    open: pending !== null,
    title: pending?.title ?? '',
    message: pending?.message ?? '',
    confirmText: pending?.confirm,
    variant: pending?.danger ? ('danger' as const) : ('default' as const),
    loading: busy,
    onCancel: () => setPending(null),
    onConfirm: async () => {
      await act(pending!.run);
      setPending(null);
    },
  };

  return (
    <section className="flex min-w-0 flex-col gap-4" aria-label={name}>
      <div className="flex items-end gap-3">
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <h2 className="truncate font-mono text-[20px] font-bold">{name}</h2>
          <span className="flex min-w-0 flex-wrap gap-x-2 text-[12px] text-ink-3">
            <span className="min-w-0 truncate font-mono" title={file.path}>
              {shortenHome(file.path)}
            </span>
            <span>{t('readingPath.scope.global')}</span>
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

      <ReadersLine
        file={file}
        targets={targets}
        busy={busy}
        onPick={(start) => setPicking({ start })}
        onSync={sync}
        onResolve={resolve}
      />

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
          {cutShort && (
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
        <div ref={fillRef}>
          {content.error ? (
            <div className="px-[18px] py-3 text-[13px] text-bad">
              {instructionsErrorMessage(content.error, t)}
            </div>
          ) : (
            // Collapsed, both views scroll inside the same height, which ends near the bottom of the window;
            // expanded shows everything. The height is there before the text is.
            <div
              key={`${view}:${!content.data}`}
              ref={previewBox}
              className={`ss-swap ${expanded ? '' : 'ss-cut overflow-y-auto'}`}
              style={{
                maxHeight: expanded ? undefined : height,
                minHeight: content.data ? undefined : height,
              }}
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
                  {text.replace(/\n$/, '') || ' '}
                </pre>
              )}
            </div>
          )}
        </div>
      </div>

      {picking && (
        <ReaderPicker
          file={file}
          targets={targets}
          fileLinks={fileLinks}
          memory={memory.mode !== null}
          {...picking}
          onAddFolder={() => setAddingLocation(true)}
          onSync={sync}
          onResolve={resolve}
          onClose={() => setPicking(null)}
        />
      )}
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
            key: 'path',
            label: t('readingPath.title'),
            icon: <Route size={14} />,
            onSelect: onPath,
          },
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
      {pending?.settle ? (
        <ResolveDialog name={name} path={file.path} {...pending.settle} dialog={confirming} />
      ) : (
        <ConfirmDialog {...confirming} />
      )}
    </section>
  );
}
