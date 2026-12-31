import { dateOf, dayOf } from '../../lib/day';
import type {
  MemoryIndex,
  MemoryMetadata,
  MemoryNote,
  MemoryPropertyEdits,
  MemoryPropertyState,
  MemorySource,
} from '../../api/memory';

/** The fields of the form, as they are typed. */
export interface PropertyForm {
  type: string;
  description: string;
  tags: string[];
  status: string;
  supersededBy: string;
  /** 0 when there is no interval. */
  reviewDays: number;
  /** YYYY-MM-DD, or empty. */
  staleAfter: string;
  sources: MemorySource[];
}

/** A date the note holds, for a date field. A time after it is left out, and a day no month has is
 *  no date. */
export const day = (stamp = '') => {
  const found = /^\d{4}-\d\d-\d\d(?=$|[Tt ]\d)/.exec(stamp)?.[0] ?? '';
  return found && dayOf(dateOf(found)) === found ? found : '';
};

export const formOf = ({ metadata = {}, superseded_by }: MemoryPropertyState): PropertyForm => ({
  type: metadata.type ?? '',
  description: metadata.description ?? '',
  tags: metadata.tags ?? [],
  status: metadata.status ?? '',
  supersededBy: superseded_by ?? '',
  reviewDays: metadata.review_days ?? 0,
  staleAfter: day(metadata.stale_after),
  sources: metadata.sources ?? [],
});

/** The tags with those typed in `text` after them, each new one once. A comma of any script ends
 *  one. The tags that are there stay as they are. */
export const withTags = (tags: string[], text: string) => [
  ...tags,
  ...new Set(
    text
      .split(/[,，、]/)
      .map((word) => word.trim())
      .filter((word) => word && !tags.includes(word)),
  ),
];

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/** What changed in the form. A field that was not touched is never sent, so the server leaves its
 *  lines alone. `written` is the date as the note has it, which can be one the form cannot show. */
export function propertyEdits(
  from: PropertyForm,
  to: PropertyForm,
  written = '',
): MemoryPropertyEdits {
  const edits: MemoryPropertyEdits = {};
  if (to.type.trim() !== from.type) edits.type = to.type.trim();
  if (to.description.trim() !== from.description) edits.description = to.description.trim();
  if (!same(from.tags, to.tags)) edits.tags = to.tags;
  if (!same(from.sources, to.sources)) edits.sources = to.sources;
  if (to.supersededBy !== from.supersededBy) edits.superseded_by = to.supersededBy;
  // A replacement decides the status. Without one it is named even when it is empty: the note counts
  // again, and the server must not have to guess as what.
  if (!to.supersededBy && to.status !== from.status) edits.status = to.status;
  if (to.reviewDays !== from.reviewDays) edits.review_days = to.reviewDays;
  // An interval alone gives a first date, so a date that was cleared is named. It gives none over
  // words that are no date, and naming it would take those out.
  if (
    to.staleAfter !== from.staleAfter ||
    (edits.review_days && !to.staleAfter && (from.staleAfter || !written))
  )
    edits.stale_after = to.staleAfter;
  return edits;
}

/** The form with another replacement, or with none. A note that was replaced has no status of its own
 *  to go back to, so taking the replacement out leaves it unset until one is picked. */
export const withReplacement = (from: PropertyForm, form: PropertyForm, to: string) => ({
  ...form,
  supersededBy: to,
  status: !to && from.supersededBy && form.status === 'deprecated' ? '' : form.status,
});

/** The form with another interval. The first one also gives the first date; a date that is there
 *  stays, even one that has passed: only a review moves it. */
export const withInterval = (form: PropertyForm, days: number, now = new Date()) => ({
  ...form,
  reviewDays: days,
  staleAfter: form.staleAfter || (days ? dayAfter(days, now) : ''),
});

/** The day `days` from `now`. Dates start at midnight UTC, so it counts as the server does: from the
 *  later of the day here and the one there. */
export function dayAfter(days: number, now = new Date()) {
  const here = new Date(now.getFullYear(), now.getMonth(), now.getDate() + days);
  const there = new Date(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate() + days);
  return dayOf(here > there ? here : there);
}

const STAMP = /^\d{4}-\d\d-\d\d(?:[T ]\d\d:\d\d:\d\d(?:\.\d+)?(?:Z|[+-]\d\d:\d\d))?$/;

/** The moment a stamp names, as the server reads it: a day alone begins in UTC. NaN for what it
 *  takes for no date, such as a time without a zone. */
export const momentOf = (stamp = '') =>
  day(stamp) && STAMP.test(stamp) ? Date.parse(stamp.replace(' ', 'T')) : NaN;

/** Whether a review is due, as `doctor` counts. */
export const isDue = (stamp = '', now = new Date()) => momentOf(stamp) <= now.getTime();

/** An index below the root and a change log carry no frontmatter of their own. */
export const hasProperties = ({ path, kept, invalid }: MemoryNote) =>
  !invalid && !(kept && (path.includes('/') || /^log\.md$/i.test(path)));

/** Whether targets still get advice from a note: the ones another note can be replaced by. */
export function isCurrent(index: MemoryIndex | undefined) {
  // Elsewhere any other status is the user's own word, and searches keep the note.
  const served = (status = '') =>
    index?.declared ? ['', 'stable'].includes(status) : !['draft', 'deprecated'].includes(status);
  return ({ path, invalid, archived, superseded_by, metadata }: MemoryNote) =>
    !invalid &&
    !archived &&
    !superseded_by &&
    served(metadata?.status) &&
    !/(^|\/)(index|log)\.md$/i.test(path);
}

export interface NoteHead {
  tags: string[];
  /** A source, with what else its entry says. One that names no source has that only. */
  sources: { resource: string; title: string; more: string }[];
  /** Who checked the note last, and what the other entries say. */
  verified: { at: string; by: string; more: string[] } | undefined;
  /** Everything else, by its own name. */
  others: { key: string; label: string; value: string }[];
}

// How the library is kept, which is not about the note: only its root index says it.
const SETTINGS: Record<string, string[]> = {
  okf_version: ['0.3'],
  'x-skillshare-log': ['true', 'false'],
};

/** The frontmatter in the reader's words. Nothing in it is left out: what the server could not read
 *  is among `others` as it is written. `rows` and `raw` are the block as the page reads it. */
export function noteHead(
  rows: string[][],
  raw: Record<string, unknown>,
  meta: MemoryMetadata = {},
): NoteHead {
  const word = (value: unknown) => (typeof value === 'string' ? value : JSON.stringify(value));
  const known = (item: unknown) => (item ?? {}) as Record<string, unknown>;
  const list = (value: unknown) =>
    (Array.isArray(value) ? value : [value]).filter((item) => item != null && item !== '');
  const tell = (item: unknown, shown: string[] = []) =>
    typeof item === 'object' && !Array.isArray(item)
      ? Object.entries(known(item))
          .filter(([key]) => !shown.includes(key))
          .map(([key, value]) => `${key}: ${word(value)}`)
          .join(' · ')
      : word(item);

  const read = meta.sources?.values();
  const sources = !read
    ? []
    : list(raw.sources).map((item) => {
        const { resource, title } = known(item);
        const source =
          resource == null || typeof resource === 'object' || !word(resource).trim()
            ? undefined
            : read.next().value;
        return {
          resource: source?.resource ?? '',
          title: source?.title ?? '',
          more: tell(
            item,
            !source
              ? []
              : title && typeof title === 'object'
                ? ['resource']
                : ['resource', 'title'],
          ),
        };
      });
  const { verified_at: at = '', verified_by: by = '' } = meta;
  const verified = !at
    ? undefined
    : {
        at: day(at),
        // The part before the name says that it is a person.
        by: by.replace(/^human:/, ''),
        more: list(raw.verified)
          .map((item) =>
            tell(item, known(item).by === by && known(item).at === at ? ['by', 'at'] : []),
          )
          .filter(Boolean),
      };
  const tags = meta.tags ?? [];
  const text = (key: string, value: unknown) => typeof raw[key] !== 'object' && value;
  const told: Record<string, unknown> = {
    description: text('description', meta.description),
    status: text('status', meta.status),
    type: text('type', meta.type),
    tags: tags.length && !list(raw.tags).some((tag) => typeof tag === 'object'),
    stale_after: day(meta.stale_after),
    'x-skillshare-review-interval': meta.review_days,
    verified,
    sources: sources.length,
  };
  // A field of the form that is empty says nothing. An empty key of the user's own is still theirs.
  const shown = ([key, value]: string[]) => {
    // `a.b` is `b` in `a`, unless the block has a key of that very name.
    const name = Object.hasOwn(raw, key) ? key : key.split('.')[0];
    if (Object.hasOwn(told, name)) return !told[name] && !!value;
    return !(Object.hasOwn(SETTINGS, key) && SETTINGS[key].includes(value));
  };
  return {
    tags,
    sources,
    verified,
    others: rows.filter(shown).map(([key, value]) => {
      const words =
        key
          .replace(/^x-(skillshare-)?/, '')
          .replace(/[-_.]+/g, ' ')
          .trim() ||
        key ||
        '""';
      return { key, label: words[0].toUpperCase() + words.slice(1), value: value || '—' };
    }),
  };
}
