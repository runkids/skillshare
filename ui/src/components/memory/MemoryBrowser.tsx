import { useEffect, useMemo, useRef, useState } from 'react';
import type { CSSProperties, ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  Archive,
  ArchiveRestore,
  FileText,
  Folder,
  ChevronRight,
  Code,
  Copy,
  Ellipsis,
  Eye,
  FolderInput,
  History,
  Trash2,
} from 'lucide-react';
import type { Components } from 'react-markdown';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { api } from '../../api/client';
import type { MemoryFinding, MemoryNote } from '../../api/memory';
import { formatDateTime, formatRelativeTime, useI18n, useT } from '../../i18n';
import { copyText } from '../../lib/copyText';
import { shortenHome } from '../../lib/paths';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import CodeView from '../CodeView';
import MarkdownView from '../MarkdownView';
import Reveal from '../Reveal';
import Spinner from '../Spinner';
import { SkillContextMenu } from '../TargetMenu';
import { useToast } from '../Toast';
import NoteEditor from './NoteEditor';
import { findingNotice } from './findingText';
import { FEW_NOTES, archiveKept, groupFindings, noteList, withoutArchiveMark } from './memoryView';
import { linkPath } from './noteFixes';

const titleOf = (note: MemoryNote) =>
  note.path === 'INDEX.md' ? note.path : note.title || note.path;

// The folds of replaced and of archived notes. No folder is called either: a note's path has no
// empty part.
const OLD = '';
const ARCHIVED = '/';

/** The notes on the left, the latest first, and the picked one on the right, to read or to edit. A search shows its results on the right instead. */
export default function MemoryBrowser({
  notes,
  held,
  root,
  busy,
  findings,
  locate,
  onEdit,
  onEditEnd,
  onSaved,
  onMove,
  onDelete,
  onArchive,
  onRestore,
  onFix,
  search,
  results,
  onOpen,
}: {
  notes: MemoryNote[];
  /** The note being edited, which stays when it leaves the list. */
  held?: MemoryNote;
  root: string;
  busy: boolean;
  /** What the check found in these notes. */
  findings: MemoryFinding[];
  /** A place to show in the editor of one note, once per `id`. */
  locate?: { id: number; path: string; line?: number; text?: string } | null;
  /** Opens a note's editor, which `?edit` keeps in the address. */
  onEdit: (path: string) => void;
  onEditEnd: () => void;
  onSaved: (note: MemoryNote) => void;
  onMove: (note: MemoryNote) => void;
  onDelete: (note: MemoryNote) => void;
  onArchive: (note: MemoryNote) => void;
  onRestore: (note: MemoryNote) => void;
  onFix: (finding: MemoryFinding | { superseded: MemoryNote }) => void;
  search: ReactNode;
  /** Search results, shown in place of the note. */
  results?: ReactNode;
  /** A note was picked in the list. */
  onOpen: (path: string) => void;
}) {
  const t = useT();
  const { locale } = useI18n();
  const [params] = useSearchParams();
  const picked = params.get('note') ?? '';
  const [source, setSource] = useState(false);
  /** The draft is shown as it will read. Apart from `source`, which belongs to reading. */
  const [draftShown, setDraftShown] = useState(false);
  const [folds, setFolds] = useState<Record<string, boolean>>({});
  const nav = useRef<HTMLElement>(null);
  const [menu, setMenu] = useState<{ x: number; y: number } | null>(null);
  const navigate = useNavigate();
  const { toast } = useToast();
  const list = useMemo(() => noteList(notes), [notes]);
  const editing = params.has('edit');
  const listedNote = notes.find((note) => note.path === picked);
  const selected =
    listedNote ??
    held ??
    list.index ??
    list.rows.find((row) => 'note' in row)?.note ??
    list.old[0] ??
    list.archived[0];
  const path = selected?.path ?? '';
  const invalid = selected?.invalid;
  const file = useQuery({
    queryKey: queryKeys.memory.content(path),
    queryFn: () => api.readMemoryNote(path),
    enabled: !!path && !invalid,
    staleTime: staleTimes.extras,
  });
  // A note opened from a link or a search shows in the list too, whatever was closed by hand.
  const [listed, setListed] = useState(path);
  if (listed !== path) {
    setListed(path);
    // Another note's editor may open straight from this one's, and starts as an editor.
    setDraftShown(false);
    setFolds((prev) =>
      Object.fromEntries(
        Object.entries(prev).filter(
          ([folder, open]) =>
            open || (folder !== OLD && folder !== ARCHIVED && !path.startsWith(`${folder}/`)),
        ),
      ),
    );
  }
  useEffect(() => {
    const box = nav.current;
    // A folder shrinking away still holds the row that was picked before: that one does not count.
    const on = [...(box?.querySelectorAll('[aria-current]') ?? [])].find(
      (el) => !el.closest('[inert]'),
    );
    if (!box || !on) return;
    const show = () => {
      // Only the list moves; scrollIntoView would take the page along.
      const { top, bottom } = on.getBoundingClientRect();
      const frame = box.getBoundingClientRect();
      if (top < frame.top) box.scrollTop -= frame.top - top + 6;
      else if (bottom > frame.bottom) box.scrollTop += bottom - frame.bottom + 6;
    };
    show();
    // Another note can open the folder around it and shut one above it: the note is looked for
    // again where it ends up, once every folder moving now has come to rest. A folder opened or
    // closed by hand later moves nothing.
    const moving = (box.getAnimations?.({ subtree: true }) ?? []).filter(
      (a) => (a as CSSTransition).transitionProperty === 'grid-template-rows',
    );
    if (!moving.length) return;
    let current = true;
    // One cut short by the next change is left alone.
    void Promise.all(moving.map((a) => a.finished)).then(
      () => current && show(),
      () => {},
    );
    return () => {
      current = false;
    };
  }, [path]);
  const paths = useMemo(() => new Set(notes.map((note) => note.path)), [notes]);
  // Searching keeps the editor mounted. Reuse the rendered note too, especially
  // a long INDEX.md with hundreds of links behind the results.
  const title = selected && titleOf(selected);
  const render = useMemo(() => {
    const noteLink = (to: string) => {
      const next = new URLSearchParams(params);
      next.set('note', to);
      // A link in a draft's preview opens the other note to read, as the list does.
      next.delete('edit');
      return `?${next}`;
    };
    const markdown: Components = {
      a: ({ href, id, children }) => {
        if (href && !/^(?:[a-z][a-z\d+.-]*:|\/\/|#)/i.test(href)) {
          const to = linkPath([...path.split('/').slice(0, -1), href].join('/'));
          if (paths.has(to)) return <Link to={noteLink(to)}>{children}</Link>;
          if (/\.md$/i.test(to))
            return (
              <span className="text-warn">
                {children}
                {t('memory.deadLink', { path: to })}
              </span>
            );
        }
        return href?.startsWith('#') ? (
          <a href={href} id={id}>
            {children}
          </a>
        ) : (
          <a href={href} target="_blank" rel="noopener noreferrer">
            {children}
          </a>
        );
      },
    };
    return (content: string) => (
      <MarkdownView size="lg" components={markdown}>
        {withoutTitle(withoutArchiveMark(content), title ?? '')}
      </MarkdownView>
    );
  }, [title, params, path, paths, t]);
  const preview = useMemo(
    () =>
      !file.data || source || (editing && path === picked) ? null : render(file.data.content ?? ''),
    [file.data, source, editing, picked, path, render],
  );
  const unavailable = busy || !!invalid || !file.data || file.isFetching;
  const notePath = `${root}/${path}`;
  const copyPath = async () => {
    try {
      await copyText(notePath);
      toast(t('instructions.shared.pathCopied', { path: shortenHome(notePath) }), 'success');
    } catch {
      toast(t('memory.copyFailed'), 'error');
    }
  };
  const newer = notes.find((note) => note.path === selected?.superseded_by);
  const unlisted = findings.some((f) => f.code === 'unindexed' && f.path === path);
  const archived = selected?.archived;
  const when = archived
    ? 'memory.when.archived'
    : newer
      ? 'memory.when.old'
      : path === 'INDEX.md'
        ? 'memory.when.always'
        : unlisted
          ? 'memory.when.unlisted'
          : 'memory.when.related';
  const mine = groupFindings(findings.filter((f) => f.paths.includes(path))).flatMap(
    (group) => group.findings,
  );
  // One at a time: the next one shows once this one is dealt with.
  const problem = mine[0];
  const notice = archived
    ? t('memory.archive.notice', { date: archived, reason: selected.archive_reason ?? '' })
    : newer
      ? t('memory.fix.superseded.notice', { name: titleOf(newer) })
      : problem &&
        findingNotice(problem, mine.filter((f) => f.code === problem.code).length, path, notes, t);
  // Only the note asked for: another one may stand in while the list still loads.
  const edits = editing && path === picked && !!file.data;
  // The next edit starts in the editor.
  if (!edits && draftShown) setDraftShown(false);
  // A place asked for is in the editor, so a draft shown as it will read gives way to it, once.
  const here = edits && locate?.path === path ? locate : undefined;
  const [located, setLocated] = useState(0);
  if (here && here.id !== located) {
    setLocated(here.id);
    setDraftShown(false);
  }

  const searching = !!results;
  const navigation = useMemo(() => {
    const titles = new Map<string, number>();
    for (const note of notes) titles.set(note.title, (titles.get(note.title) ?? 0) + 1);
    // Folders opened or closed by hand; the others go by how many notes there are.
    const isOpen = (folder: string) =>
      folds[folder] ?? (notes.length <= FEW_NOTES || path.startsWith(`${folder}/`));
    const row = (note: MemoryNote, depth = 0) => {
      const on = !searching && note.path === path;
      // Two notes of one name are told apart by their files.
      const twin = (titles.get(note.title) ?? 0) > 1;
      return (
        <button
          key={note.path}
          type="button"
          className={`ss-tn w-full shrink-0 text-start focus-visible:!-outline-offset-2 ${on ? 'sel' : ''}`}
          style={{ '--d': depth } as CSSProperties}
          disabled={busy}
          aria-current={on ? 'true' : undefined}
          title={note.path}
          onClick={() => onOpen(note.path)}
        >
          <FileText size={14} aria-hidden className="ms-1 shrink-0 text-ink-3" />
          <span className="min-w-0 flex-1 truncate">
            {titleOf(note)}
            {twin && <span className="font-mono text-[11.5px] text-ink-3"> {note.path}</span>}
          </span>
          {note.invalid ? (
            <span className="ss-tag warn">{t('memory.invalid')}</span>
          ) : (
            <span className="shrink-0 text-[11.5px] text-ink-3">
              {note === list.index
                ? t('memory.group.always')
                : note.modified_at && formatRelativeTime(note.modified_at, locale)}
            </span>
          )}
        </button>
      );
    };
    const fold = (key: string, label: string, count: number, depth: number, open: boolean) => (
      <button
        key={`//toggle/${key}`}
        type="button"
        className="ss-tn w-full shrink-0 text-start focus-visible:!-outline-offset-2"
        style={{ '--d': depth } as CSSProperties}
        aria-expanded={open}
        onClick={() => setFolds((prev) => ({ ...prev, [key]: !open }))}
      >
        <ChevronRight
          size={14}
          aria-hidden
          className={`ms-1 shrink-0 text-ink-3 transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${open ? 'rotate-90' : 'rtl:rotate-180'}`}
        />
        {key !== OLD && key !== ARCHIVED && (
          <Folder size={14} aria-hidden className="shrink-0 text-ink-3" />
        )}
        <span
          className={`min-w-0 flex-1 truncate ${key === OLD || key === ARCHIVED ? 'text-ink-3' : ''}`}
        >
          {label}
        </span>
        <span className="shrink-0 text-[11.5px] text-ink-3">{count}</span>
      </button>
    );
    // What a folder holds grows in under it and shrinks away, and is drawn only while it is open. One
    // open from the start is there at once.
    const inside = (key: string, open: boolean, rows: () => ReactNode) => (
      // No path starts with //, so these keys and the folder buttons' are no note's.
      <Reveal key={`//body/${key}`} open={open} still className="!grow-0 shrink-0">
        {open && rows()}
      </Reveal>
    );
    // The rows come flat, each folder before what it holds: everything deeper, up to the next row
    // at its own depth.
    const tree = (from: number, to: number): ReactNode[] => {
      const { rows } = list;
      const out: ReactNode[] = [];
      for (let i = from; i < to; i++) {
        const item = rows[i];
        if ('note' in item) {
          out.push(row(item.note, item.depth));
          continue;
        }
        let end = i + 1;
        while (end < to && rows[end].depth > item.depth) end++;
        const start = i + 1;
        const stop = end;
        const open = isOpen(item.folder);
        out.push(
          fold(item.folder, item.label, item.count, item.depth, open),
          inside(item.folder, open, () => tree(start, stop)),
        );
        i = end - 1;
      }
      return out;
    };
    const oldOpen = folds[OLD] ?? list.old.some((note) => note.path === path);
    const archivedOpen = folds[ARCHIVED] ?? list.archived.some((note) => note.path === path);
    return (
      <nav
        ref={nav}
        className={`ss-list min-h-0 !overflow-y-auto flex-col p-1.5 ${searching ? 'hidden @min-[700px]:flex' : 'flex flex-1'}`}
        aria-label={t('memory.title')}
      >
        {list.index && row(list.index)}
        {tree(0, list.rows.length)}
        {list.old.length > 0 && fold(OLD, t('memory.superseded'), list.old.length, 0, oldOpen)}
        {inside(OLD, oldOpen, () => list.old.map((note) => row(note, 1)))}
        {list.archived.length > 0 &&
          fold(ARCHIVED, t('memory.archived'), list.archived.length, 0, archivedOpen)}
        {inside(ARCHIVED, archivedOpen, () => list.archived.map((note) => row(note, 1)))}
      </nav>
    );
  }, [busy, folds, list, locale, notes, onOpen, path, searching, t]);
  return (
    <div
      className={`grid grid-cols-1 @min-[700px]:grid-cols-[272px_minmax(0,1fr)] @min-[700px]:grid-rows-[minmax(0,1fr)] gap-6 ${searching ? '@min-[700px]:max-h-[clamp(400px,calc(100dvh-180px),600px)]' : '@min-[700px]:h-[clamp(400px,calc(100dvh-180px),600px)]'}`}
    >
      <div className="flex max-h-[280px] @min-[700px]:max-h-none min-h-0 min-w-0 flex-col gap-2.5">
        {search}
        {navigation}
      </div>
      <div className="flex min-h-0 min-w-0 flex-col">
        {results}
        {selected && (
          // Kept while a search covers it, so a draft survives the search.
          <section
            className={`min-h-0 min-w-0 flex-1 flex-col gap-3.5 ${results ? 'hidden' : 'flex'}`}
            aria-label={titleOf(selected)}
          >
            <div className="flex items-end gap-3">
              <div className="flex min-w-0 flex-1 flex-col gap-1">
                <h2 className="text-[20px] font-bold [overflow-wrap:anywhere]">
                  {titleOf(selected)}
                </h2>
                <p
                  className="text-[13px] text-ink-3 [overflow-wrap:anywhere]"
                  title={[
                    shortenHome(notePath),
                    selected.modified_at && formatDateTime(selected.modified_at, locale),
                  ]
                    .filter(Boolean)
                    .join('\n')}
                >
                  {t(when)}
                  {titleOf(selected) !== path && (
                    <>
                      {' · '}
                      <span className="font-mono">{path}</span>
                    </>
                  )}
                </p>
              </div>
              {!edits && (
                <Button
                  variant="secondary"
                  size="sm"
                  disabled={unavailable}
                  onClick={() => onEdit(path)}
                >
                  {t('instructions.edit')}
                </Button>
              )}
              <button
                type="button"
                className="ss-ib"
                aria-label={t('instructions.shared.more')}
                aria-haspopup="menu"
                aria-expanded={menu !== null}
                onClick={(e) => {
                  const r = e.currentTarget.getBoundingClientRect();
                  setMenu({ x: r.right, y: r.bottom + 4 });
                }}
              >
                <Ellipsis size={16} />
              </button>
            </div>
            {notice && !edits && (
              <div className={`ss-note items-center ${archived || newer ? 'inf' : 'warn'}`}>
                <span className="min-w-0 flex-1 [overflow-wrap:anywhere]">
                  <bdi>{notice}</bdi>
                </span>
                <Button
                  variant="secondary"
                  size="sm"
                  className="shrink-0"
                  disabled={archived ? unavailable : busy}
                  onClick={() =>
                    archived
                      ? file.data && onRestore(file.data)
                      : onFix(newer ? { superseded: selected } : problem)
                  }
                >
                  {t(
                    archived
                      ? 'memory.archive.restore'
                      : newer
                        ? 'memory.fix.superseded.action'
                        : `memory.fix.button.${problem.code}`,
                  )}
                </Button>
              </div>
            )}
            {edits ? (
              <NoteEditor
                key={path}
                note={{ ...file.data!, superseded_by: selected.superseded_by }}
                hint={notice}
                preview={draftShown ? render : undefined}
                locate={here}
                onSaved={onSaved}
                onClose={onEditEnd}
              />
            ) : (
              // Another note starts at its top.
              <div key={path} className="ss-list min-h-0 flex-1 !overflow-y-auto">
                <div className="px-6 py-5">
                  {invalid ? (
                    <div className="ss-note warn">
                      <span>
                        {invalid}
                        <br />
                        {t('memory.invalidHint')}
                      </span>
                    </div>
                  ) : file.error ? (
                    <div className="ss-note bad">{file.error.message}</div>
                  ) : !file.data ? (
                    <div className="grid min-h-[200px] place-items-center">
                      <Spinner />
                    </div>
                  ) : source ? (
                    <CodeView content={file.data.content ?? ''} lang={path} />
                  ) : (
                    preview
                  )}
                </div>
              </div>
            )}
            <SkillContextMenu
              open={menu !== null}
              anchorPoint={menu ?? undefined}
              align="end"
              onClose={() => setMenu(null)}
              items={[
                {
                  key: 'source',
                  // While editing, the source is the editor and the preview shows the draft.
                  label: t(
                    (edits ? !draftShown : source) ? 'memory.viewPreview' : 'memory.viewSource',
                  ),
                  icon: (edits ? !draftShown : source) ? <Eye size={14} /> : <Code size={14} />,
                  onSelect: () => (edits ? setDraftShown(!draftShown) : setSource(!source)),
                },
                {
                  key: 'copy',
                  label: t('instructions.shared.copyPath'),
                  icon: <Copy size={14} />,
                  onSelect: () => void copyPath(),
                },
                {
                  key: 'history',
                  label: t('memory.history'),
                  icon: <History size={14} />,
                  onSelect: () =>
                    navigate(`/backup?tab=files&path=${encodeURIComponent(notePath)}`),
                },
                // A draft would be left behind under the old name.
                ...(unavailable || edits
                  ? []
                  : [
                      {
                        key: 'move',
                        label: t('memory.move'),
                        icon: <FolderInput size={14} />,
                        onSelect: () => file.data && onMove(file.data),
                      },
                      ...(archived
                        ? [
                            {
                              key: 'restore',
                              label: t('memory.archive.restore'),
                              icon: <ArchiveRestore size={14} />,
                              onSelect: () => file.data && onRestore(file.data),
                            },
                          ]
                        : archiveKept(path)
                          ? []
                          : [
                              {
                                key: 'archive',
                                label: t('memory.archive'),
                                icon: <Archive size={14} />,
                                onSelect: () => file.data && onArchive(file.data),
                              },
                            ]),
                      {
                        key: 'delete',
                        label: t('memory.delete'),
                        icon: <Trash2 size={14} />,
                        danger: true,
                        onSelect: () => file.data && onDelete(file.data),
                      },
                    ]),
              ]}
            />
          </section>
        )}
      </div>
    </div>
  );
}

/** The page already shows the title, so the note's own first heading is not drawn again. */
function withoutTitle(content: string, title: string) {
  const [first, ...rest] = content.split('\n');
  return /^#\s/.test(first) && first.replace(/^#\s+/, '').trim() === title.trim()
    ? rest.join('\n')
    : content;
}
