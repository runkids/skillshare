import { useEffect, useRef, useState } from 'react';
import type { CSSProperties, ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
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
import Spinner from '../Spinner';
import { SkillContextMenu } from '../TargetMenu';
import { useToast } from '../Toast';
import NoteEditor from './NoteEditor';
import { findingNotice } from './findingText';
import { FEW_NOTES, groupFindings, noteList } from './memoryView';
import { linkPath } from './noteFixes';

// The fold of replaced notes. No folder is called this: a note's path has no empty part.
const OLD = '';

/** The notes on the left, the latest first, and the picked one on the right, to read or to edit. A search shows its results on the right instead. */
export default function MemoryBrowser({
  notes,
  root,
  busy,
  findings,
  onEdit,
  onEditEnd,
  onSaved,
  onMove,
  onDelete,
  onFix,
  search,
  results,
  onOpen,
}: {
  notes: MemoryNote[];
  root: string;
  busy: boolean;
  /** What the check found in these notes. */
  findings: MemoryFinding[];
  /** Opens a note's editor, which `?edit` keeps in the address. */
  onEdit: (path: string) => void;
  onEditEnd: () => void;
  onSaved: (note: MemoryNote) => void;
  onMove: (note: MemoryNote) => void;
  onDelete: (note: MemoryNote) => void;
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
  const [folds, setFolds] = useState<Record<string, boolean>>({});
  const nav = useRef<HTMLElement>(null);
  const [menu, setMenu] = useState<{ x: number; y: number } | null>(null);
  const navigate = useNavigate();
  const { toast } = useToast();
  const list = noteList(notes);
  const editing = params.has('edit');
  const listedNote = notes.find((note) => note.path === picked);
  // The note being edited stays when an agent moves or deletes it: a draft may be in its editor.
  const [held, setHeld] = useState<MemoryNote>();
  if (editing && listedNote && listedNote !== held) setHeld(listedNote);
  const selected =
    listedNote ??
    (editing && held?.path === picked ? held : undefined) ??
    list.index ??
    list.rows.flatMap((row) => ('note' in row ? [row.note] : []))[0] ??
    list.old[0];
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
    setFolds((prev) =>
      Object.fromEntries(
        Object.entries(prev).filter(
          ([folder, open]) => open || (folder !== OLD && !path.startsWith(`${folder}/`)),
        ),
      ),
    );
  }
  useEffect(() => {
    const box = nav.current;
    const on = box?.querySelector('[aria-current]');
    if (!box || !on) return;
    // Only the list moves; scrollIntoView would take the page along.
    const { top, bottom } = on.getBoundingClientRect();
    const frame = box.getBoundingClientRect();
    if (top < frame.top) box.scrollTop -= frame.top - top + 6;
    else if (bottom > frame.bottom) box.scrollTop += bottom - frame.bottom + 6;
  }, [path]);
  const paths = notes.map((note) => note.path);
  const titles = notes.map((note) => note.title);
  // The rest of the page calls this one by its file name, whatever its heading says.
  const titleOf = (note: MemoryNote) =>
    note.path === 'INDEX.md' ? note.path : note.title || note.path;
  const noteLink = (to: string) => {
    const next = new URLSearchParams(params);
    next.set('note', to);
    return `?${next}`;
  };
  const markdown: Components = {
    a: ({ href, id, children }) => {
      if (href && !/^(?:[a-z][a-z\d+.-]*:|\/\/|#)/i.test(href)) {
        const to = linkPath([...path.split('/').slice(0, -1), href].join('/'));
        if (paths.includes(to)) return <Link to={noteLink(to)}>{children}</Link>;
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
  const when = newer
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
  const notice = newer
    ? t('memory.fix.superseded.notice', { name: titleOf(newer) })
    : problem &&
      findingNotice(problem, mine.filter((f) => f.code === problem.code).length, path, notes, t);
  // Only the note asked for: another one may stand in while the list still loads.
  const edits = editing && path === picked && !!file.data;

  // Folders opened or closed by hand; the others go by how many notes there are.
  const isOpen = (folder: string) =>
    folds[folder] ?? (notes.length <= FEW_NOTES || path.startsWith(`${folder}/`));
  const shown = list.rows.filter((row) => {
    const parts = ('note' in row ? row.note.path : row.folder).split('/').slice(0, -1);
    return parts.every((_, i) => isOpen(parts.slice(0, i + 1).join('/')));
  });
  const row = (note: MemoryNote, depth = 0) => {
    const on = !results && note.path === path;
    // Two notes of one name are told apart by their files.
    const twin = titles.indexOf(note.title) !== titles.lastIndexOf(note.title);
    return (
      <button
        key={note.path}
        type="button"
        className={`ss-tn w-full shrink-0 text-start ${on ? 'sel' : ''}`}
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
      key={`${key}/`}
      type="button"
      className="ss-tn w-full shrink-0 text-start"
      style={{ '--d': depth } as CSSProperties}
      aria-expanded={open}
      onClick={() => setFolds((prev) => ({ ...prev, [key]: !open }))}
    >
      <ChevronRight
        size={14}
        aria-hidden
        className={`ms-1 shrink-0 text-ink-3 ${open ? 'rotate-90' : 'rtl:rotate-180'}`}
      />
      {key !== OLD && <Folder size={14} aria-hidden className="shrink-0 text-ink-3" />}
      <span className={`min-w-0 flex-1 truncate ${key === OLD ? 'text-ink-3' : ''}`}>{label}</span>
      <span className="shrink-0 text-[11.5px] text-ink-3">{count}</span>
    </button>
  );
  const oldOpen = folds[OLD] ?? list.old.some((note) => note.path === path);
  return (
    // Side by side, both halves have one height and scroll on their own, however many notes there are
    // and however long one is. In a single column the page scrolls.
    <div className="grid grid-cols-1 @min-[700px]:h-[clamp(400px,calc(100dvh-180px),600px)] @min-[700px]:grid-cols-[272px_minmax(0,1fr)] @min-[700px]:grid-rows-[minmax(0,1fr)] gap-6">
      <div className="flex max-h-[280px] @min-[700px]:max-h-none min-h-0 min-w-0 flex-col gap-2.5">
        {search}
        <nav
          ref={nav}
          className={`ss-list min-h-0 flex-1 !overflow-y-auto flex-col p-1.5 ${results ? 'hidden @min-[700px]:flex' : 'flex'}`}
          aria-label={t('memory.title')}
        >
          {list.index && row(list.index)}
          {shown.map((item) =>
            'note' in item
              ? row(item.note, item.depth)
              : fold(item.folder, item.label, item.count, item.depth, isOpen(item.folder)),
          )}
          {list.old.length > 0 && fold(OLD, t('memory.superseded'), list.old.length, 0, oldOpen)}
          {oldOpen && list.old.map((note) => row(note, 1))}
        </nav>
      </div>
      <div className="flex min-h-0 min-w-0 flex-col">
        {results}
        {selected && (
          // Kept while a search covers it, so a draft survives the search.
          <section
            className={`min-h-0 min-w-0 flex-1 flex-col gap-3.5 ${results ? 'hidden' : 'flex'}`}
            aria-label={titleOf(selected)}
          >
            <div className="flex items-start gap-3">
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
              <div className={`ss-note items-center ${newer ? 'inf' : 'warn'}`}>
                <span className="min-w-0 flex-1 [overflow-wrap:anywhere]">{notice}</span>
                <Button
                  variant="secondary"
                  size="sm"
                  className="shrink-0"
                  disabled={busy}
                  onClick={() => onFix(newer ? { superseded: selected } : problem)}
                >
                  {t(newer ? 'memory.fix.superseded.action' : `memory.fix.button.${problem.code}`)}
                </Button>
              </div>
            )}
            {edits ? (
              <NoteEditor
                key={path}
                note={file.data!}
                hint={notice}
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
                    <MarkdownView size="lg" components={markdown}>
                      {withoutTitle(file.data.content ?? '', titleOf(selected))}
                    </MarkdownView>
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
                  label: t(source ? 'memory.viewPreview' : 'memory.viewSource'),
                  icon: source ? <Eye size={14} /> : <Code size={14} />,
                  onSelect: () => setSource(!source),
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
