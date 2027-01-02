import { useQuery } from '@tanstack/react-query';
import { Plus, X } from 'lucide-react';
import { useEffect, useId, useMemo, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { ApiError, api } from '../../api/client';
import type { MemoryIndex, MemoryNote, MemoryPropertyState, MemorySource } from '../../api/memory';
import { useT } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import ConfirmDialog from '../ConfirmDialog';
import DateField from '../DateField';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import IconButton from '../IconButton';
import { Input } from '../Input';
import { Select } from '../Select';
import Spinner from '../Spinner';
import { memoryErrorMessage, statusText, titleOf } from './memoryView';
import {
  day,
  dayAfter,
  formOf,
  isCurrent,
  propertyEdits,
  withInterval,
  withReplacement,
  withTags,
} from './noteProperties';
import type { PropertyForm } from './noteProperties';

const INTERVALS = [30, 60, 90, 180];

/** Edits what a note's frontmatter says, in fields. The server works the text out, so every key it
 *  does not name and the note itself stay as they are written. */
export default function PropertiesDialog({
  note,
  content,
  notes,
  index,
  draft = false,
  onApply,
  onClose,
}: {
  note: MemoryNote;
  /** The text to change: the saved note, or the draft in its editor. */
  content: string;
  notes: MemoryNote[];
  index?: MemoryIndex;
  /** The result goes into an editor's draft, and nothing is saved here. */
  draft?: boolean;
  onApply: (content: string) => Promise<void> | void;
  onClose: () => void;
}) {
  const t = useT();
  const [busy, setBusy] = useState(false);
  const [dirty, setDirty] = useState(false);
  const [discarding, setDiscarding] = useState(false);
  // ✕, Esc and the backdrop ask before what was typed is dropped.
  const close = () => (dirty ? setDiscarding(true) : onClose());
  const { data, error } = useQuery({
    queryKey: queryKeys.memory.properties(note.path, content),
    queryFn: () => api.planMemoryProperties(note.path, content, {}),
    gcTime: 0,
    retry: false,
  });
  return (
    <DialogShell
      open
      onClose={close}
      preventClose={busy || discarding}
      padding="none"
      ariaLabel={t('memory.properties')}
    >
      <DialogHeader
        title={t('memory.properties.title', { name: titleOf(note) })}
        onClose={close}
        closeDisabled={busy}
      />
      {data ? (
        <Fields
          state={data}
          note={note}
          content={content}
          notes={notes}
          index={index}
          draft={draft}
          busy={busy}
          setBusy={setBusy}
          onDirty={setDirty}
          onApply={onApply}
          onCancel={close}
          onClose={onClose}
        />
      ) : (
        <>
          <div className="db">
            {error ? (
              <div role="alert" className="ss-note bad">
                {memoryErrorMessage(error, t)}
              </div>
            ) : (
              <div className="grid min-h-[200px] place-items-center">
                <Spinner />
              </div>
            )}
          </div>
          <div className="df">
            <Button variant="secondary" onClick={onClose}>
              {t('common.close')}
            </Button>
          </div>
        </>
      )}
      <ConfirmDialog
        open={discarding}
        title={t('config.discard.title')}
        message={t('config.discard.message')}
        confirmText={t('config.discard.confirmText')}
        variant="danger"
        onCancel={() => setDiscarding(false)}
        onConfirm={onClose}
      />
    </DialogShell>
  );
}

/** Fields that answer one question, ruled off from the next. */
function Section({ children }: { children: ReactNode }) {
  return (
    <div className="flex flex-col gap-3.5 border-line py-4 first:pt-0 last-of-type:pb-0 [&+&]:border-t">
      {children}
    </div>
  );
}

/** Tags as words in one box: Enter or a comma ends one, and Backspace takes back the last. */
function TagField({
  tags,
  typed,
  onTyped,
  onTags,
  disabled,
}: {
  tags: string[];
  typed: string;
  onTyped: (typed: string) => void;
  onTags: (tags: string[]) => void;
  disabled: boolean;
}) {
  const t = useT();
  const id = useId();
  const field = useRef<HTMLInputElement>(null);
  const add = (text: string) => {
    onTags(withTags(tags, text));
    onTyped('');
  };
  return (
    <div className="ss-fld">
      <label htmlFor={id}>{t('memory.properties.tags')}</label>
      <div
        className="ss-inp ss-tags"
        onMouseDown={(e) => {
          if (e.target !== e.currentTarget) return;
          e.preventDefault();
          field.current?.focus();
        }}
      >
        {tags.length > 0 && (
          <ul className="contents">
            {tags.map((name, at) => (
              <li key={`${at}:${name}`} className="ss-tag">
                <bdi>{name}</bdi>
                <button
                  type="button"
                  aria-label={t('memory.properties.remove', { name })}
                  disabled={disabled}
                  onClick={() => {
                    onTags(tags.filter((_, i) => i !== at));
                    field.current?.focus();
                  }}
                >
                  <X size={12} />
                </button>
              </li>
            ))}
          </ul>
        )}
        <input
          ref={field}
          id={id}
          value={typed}
          dir="auto"
          placeholder={tags.length > 0 ? undefined : t('memory.properties.tagAdd')}
          disabled={disabled}
          onChange={(e) =>
            /[,，、]/.test(e.target.value) ? add(e.target.value) : onTyped(e.target.value)
          }
          onKeyDown={(e) => {
            if (e.nativeEvent.isComposing) return;
            if (e.key === 'Enter' && typed.trim()) {
              e.preventDefault();
              add(typed);
            } else if (e.key === 'Backspace' && !typed && tags.length > 0) {
              onTags(tags.slice(0, -1));
            }
          }}
        />
      </div>
    </div>
  );
}

/** Where the note comes from. The fields for another source open when they are asked for. */
function SourceField({
  sources,
  typed,
  onTyped,
  onAdd,
  onSources,
  disabled,
}: {
  sources: MemorySource[];
  typed: { resource: string; title: string };
  onTyped: (typed: { resource: string; title: string }) => void;
  onAdd: () => void;
  onSources: (sources: MemorySource[]) => void;
  disabled: boolean;
}) {
  const t = useT();
  const id = useId();
  const [adding, setAdding] = useState(false);
  const first = useRef<HTMLInputElement>(null);
  const more = useRef<HTMLButtonElement>(null);
  const add = () => {
    onAdd();
    first.current?.focus();
  };
  return (
    <div role="group" aria-labelledby={id} className="flex flex-col gap-2">
      <div className="flex min-h-[30px] items-center justify-between gap-3">
        <span id={id} className="text-[13px] font-semibold">
          {t('memory.properties.sources')}
        </span>
        {!adding && (
          <Button
            ref={more}
            variant="ghost"
            size="sm"
            disabled={disabled}
            onClick={() => setAdding(true)}
          >
            <Plus size={14} />
            {t('memory.properties.sourceNew')}
          </Button>
        )}
      </div>
      {sources.length > 0 && (
        <ul className="ss-list !shadow-none">
          {sources.map((item, at) => (
            <li key={`${at}:${item.resource}`} className="ss-r min-h-10 !py-1.5 !pe-2">
              <span className="min-w-0 flex-1 text-[13px] [overflow-wrap:anywhere]">
                {item.title && (
                  <span className="block">
                    <bdi>{item.title}</bdi>
                  </span>
                )}
                <bdi className="font-mono text-[12px] text-ink-3">{item.resource}</bdi>
              </span>
              <IconButton
                size="sm"
                icon={<X size={14} />}
                label={t('memory.properties.remove', { name: item.title || item.resource })}
                disabled={disabled}
                onClick={() => {
                  onSources(sources.filter((_, i) => i !== at));
                  (first.current ?? more.current)?.focus();
                }}
              />
            </li>
          ))}
        </ul>
      )}
      {adding && (
        <div
          className="grid gap-2 sm:grid-cols-[minmax(0,3fr)_minmax(0,2fr)_auto]"
          onKeyDown={(e) => {
            if (e.key !== 'Enter' || e.nativeEvent.isComposing || !typed.resource.trim()) return;
            if (!(e.target instanceof HTMLInputElement)) return;
            e.preventDefault();
            add();
          }}
        >
          <Input
            ref={first}
            autoFocus
            aria-label={t('memory.properties.sourceResource')}
            // A title alone names no source, and saving would drop it without a word.
            required={!!typed.title.trim()}
            pattern={typed.title.trim() ? '.*\\S.*' : undefined}
            placeholder={t('memory.properties.sourceResource')}
            dir={typed.resource ? 'ltr' : undefined}
            value={typed.resource}
            onChange={(e) => onTyped({ ...typed, resource: e.target.value })}
            disabled={disabled}
          />
          <Input
            aria-label={t('memory.properties.sourceTitle')}
            placeholder={t('memory.properties.sourceTitle')}
            value={typed.title}
            dir="auto"
            onChange={(e) => onTyped({ ...typed, title: e.target.value })}
            disabled={disabled}
          />
          <Button variant="secondary" onClick={add} disabled={disabled || !typed.resource.trim()}>
            {t('memory.properties.sourceAdd')}
          </Button>
        </div>
      )}
    </div>
  );
}

function Fields({
  state,
  note,
  content,
  notes,
  index,
  draft,
  busy,
  setBusy,
  onDirty,
  onApply,
  onCancel,
  onClose,
}: {
  state: MemoryPropertyState;
  note: MemoryNote;
  content: string;
  notes: MemoryNote[];
  index?: MemoryIndex;
  draft: boolean;
  busy: boolean;
  setBusy: (busy: boolean) => void;
  /** Something typed here is not saved yet. */
  onDirty: (dirty: boolean) => void;
  onApply: (content: string) => Promise<void> | void;
  /** Leaves the form, with a question when something is not saved. */
  onCancel: () => void;
  onClose: () => void;
}) {
  const t = useT();
  const [from] = useState(() => formOf(state));
  const [form, setForm] = useState(from);
  const [tag, setTag] = useState('');
  const [source, setSource] = useState({ resource: '', title: '' });
  const [failed, setFailed] = useState('');
  /** Somebody else wrote the note meanwhile: these fields show what it said before. */
  const [stale, setStale] = useState(false);
  const problem = useRef<HTMLDivElement>(null);
  // Save is disabled while it runs, which drops the focus, and the reason can be below the fold.
  useEffect(() => {
    if (failed) problem.current?.focus();
  }, [failed]);
  const set = (change: Partial<PropertyForm>) => setForm((prev) => ({ ...prev, ...change }));

  // Words left in a field that adds to a list count as added.
  const withSource = (sources: PropertyForm['sources']) => {
    const resource = source.resource.trim();
    const title = source.title.trim();
    return resource ? [...sources, title ? { resource, title } : { resource }] : sources;
  };
  const edits = propertyEdits(
    from,
    {
      ...form,
      tags: withTags(form.tags, tag),
      sources: withSource(form.sources),
    },
    state.metadata?.stale_after,
  );
  const dirty = Object.keys(edits).length > 0 || !!source.title.trim();
  useEffect(() => onDirty(dirty), [dirty, onDirty]);
  const addSource = () => {
    set({ sources: withSource(form.sources) });
    setSource({ resource: '', title: '' });
  };

  const save = async () => {
    if (busy || !dirty || stale) return;
    setBusy(true);
    setFailed('');
    try {
      const plan = await api.planMemoryProperties(note.path, content, edits);
      await onApply(plan.content);
      onClose();
    } catch (err) {
      const changed = err instanceof ApiError && err.code === 'memory_conflict';
      setStale(changed);
      setFailed(changed ? t('memory.properties.changed') : memoryErrorMessage(err, t));
    } finally {
      setBusy(false);
    }
  };

  const known = ['', 'draft', 'stable'];
  const statuses =
    known.includes(from.status) || from.supersededBy ? known : [...known, from.status];
  const status = (value: string) =>
    value === ''
      ? t('memory.properties.statusNone')
      : value === 'stable'
        ? t('memory.status.stable')
        : statusText(value, t);
  const locked = !!state.archived || !!form.supersededBy;
  // A folder can hold thousands of notes, and typing in a field draws the form again.
  const replacements = useMemo(() => {
    const newer = notes.filter(isCurrent(index)).filter(({ path }) => path !== note.path);
    return [
      { value: '', label: t('memory.properties.supersededNone') },
      ...(from.supersededBy && !newer.some(({ path }) => path === from.supersededBy)
        ? [{ value: from.supersededBy, label: from.supersededBy }]
        : []),
      ...newer.map((other) => ({
        value: other.path,
        label: titleOf(other),
        description: titleOf(other) === other.path ? undefined : other.path,
      })),
    ];
  }, [notes, index, note.path, from.supersededBy, t]);
  const intervals = [...new Set([...INTERVALS, from.reviewDays])].filter(Boolean);
  const meta = state.metadata;
  return (
    <form
      className="contents"
      onSubmit={(e) => {
        e.preventDefault();
        void save();
      }}
    >
      <div className="db !gap-0">
        <Section>
          <div className="grid gap-3.5 sm:grid-cols-2">
            <Input
              autoFocus
              label={t('memory.properties.type')}
              value={form.type}
              placeholder="guide"
              dir="auto"
              onChange={(e) => set({ type: e.target.value })}
              disabled={busy}
            />
            {!note.kept && (
              <Select
                label={t('memory.properties.status')}
                value={form.supersededBy ? 'deprecated' : form.status}
                options={(locked ? ['deprecated'] : statuses).map((value) => ({
                  value,
                  label: status(value),
                }))}
                onChange={(value) => set({ status: value })}
                disabled={busy || locked}
              />
            )}
            {state.archived && (
              <p className="-mt-2 text-[12.5px] text-ink-3 sm:col-span-2">
                {t('memory.properties.archivedHint')}
              </p>
            )}
          </div>
          <Input
            label={t('memory.properties.description')}
            value={form.description}
            dir="auto"
            onChange={(e) => set({ description: e.target.value })}
            disabled={busy}
          />
          <TagField
            tags={form.tags}
            typed={tag}
            onTyped={setTag}
            onTags={(tags) => set({ tags })}
            disabled={busy}
          />
          {!note.kept && !state.archived && (
            <div className="flex flex-col gap-1.5">
              <Select
                label={t('memory.properties.supersededBy')}
                value={form.supersededBy}
                options={replacements}
                search={{
                  placeholder: t('memory.searchShort'),
                  empty: t('memory.noMatches'),
                  clear: t('resources.search.clear'),
                }}
                onChange={(value) => setForm((prev) => withReplacement(from, prev, value))}
                disabled={busy}
              />
              <p className="text-[12.5px] text-ink-3">{t('memory.properties.supersededHint')}</p>
            </div>
          )}
        </Section>
        <Section>
          <div className="grid gap-3.5 sm:grid-cols-2">
            <Select
              label={t('memory.properties.interval')}
              value={String(form.reviewDays || '')}
              options={[
                { value: '', label: t('memory.properties.intervalNone') },
                ...intervals.map((count) => ({
                  value: String(count),
                  label: t('memory.recap.days', { count }),
                })),
              ]}
              onChange={(value) => setForm((prev) => withInterval(prev, Number(value)))}
              disabled={busy}
            />
            <DateField
              label={t('memory.properties.next')}
              value={form.staleAfter}
              min={dayAfter(1)}
              onChange={(staleAfter) => set({ staleAfter })}
              disabled={busy}
            />
          </div>
          {meta?.verified_at && (
            <p className="text-[12.5px] text-ink-3 [overflow-wrap:anywhere]">
              {t('memory.properties.verified')}{' '}
              <bdi className="font-medium text-ink-2">
                {day(meta.verified_at)} · {meta.verified_by}
              </bdi>
              <span className="block">{t('memory.properties.verifiedHint')}</span>
            </p>
          )}
        </Section>
        <Section>
          <SourceField
            sources={form.sources}
            typed={source}
            onTyped={setSource}
            onAdd={addSource}
            onSources={(sources) => set({ sources })}
            disabled={busy}
          />
        </Section>
        {failed && (
          <div ref={problem} tabIndex={-1} role="alert" className="ss-note bad mt-4 outline-none">
            {failed}
          </div>
        )}
      </div>
      <div className="df flex-wrap">
        <span className="basis-full text-[12px] text-ink-3 sm:min-w-[140px] sm:flex-1 sm:basis-0">
          {t('memory.properties.keeps')}
        </span>
        <Button variant="ghost" onClick={onCancel} disabled={busy}>
          {t('common.cancel')}
        </Button>
        <Button type="submit" variant="primary" loading={busy} disabled={!dirty || stale}>
          {t(draft ? 'memory.properties.apply' : 'common.save')}
        </Button>
      </div>
    </form>
  );
}
