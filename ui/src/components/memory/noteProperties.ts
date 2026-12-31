import { dayOf } from '../../lib/day';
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

/** A date the note holds, for a date field. A time after it is left out. */
export const day = (stamp = '') => /^\d{4}-\d\d-\d\d/.exec(stamp)?.[0] ?? '';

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

/** The tags with those typed in `text` after them. A comma of any script ends one. */
export const withTags = (tags: string[], text: string) =>
  [...new Set([...tags, ...text.split(/[,，、]/).map((word) => word.trim())])].filter(Boolean);

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/** What changed in the form. A field that was not touched is never sent, so the server leaves its
 *  lines alone. */
export function propertyEdits(from: PropertyForm, to: PropertyForm): MemoryPropertyEdits {
  const edits: MemoryPropertyEdits = {};
  if (to.type.trim() !== from.type) edits.type = to.type.trim();
  if (to.description.trim() !== from.description) edits.description = to.description.trim();
  if (!same(from.tags, to.tags)) edits.tags = to.tags;
  if (!same(from.sources, to.sources)) edits.sources = to.sources;
  if (to.supersededBy !== from.supersededBy) edits.superseded_by = to.supersededBy;
  // A replacement decides the status. Without one it is named even when it is empty: the note counts
  // again, and the server must not have to guess as what.
  if (!to.supersededBy && (from.supersededBy || to.status !== from.status))
    edits.status = to.status;
  if (to.reviewDays !== from.reviewDays) edits.review_days = to.reviewDays;
  if (to.staleAfter !== from.staleAfter) edits.stale_after = to.staleAfter;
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

/** The day `days` from `now`, as the clock here says it. */
export function dayAfter(days: number, now = new Date()) {
  const at = new Date(now.getFullYear(), now.getMonth(), now.getDate() + days);
  return dayOf(at);
}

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

export type FactName =
  | 'type'
  | 'description'
  | 'tags'
  | 'status'
  | 'supersededBy'
  | 'interval'
  | 'next'
  | 'verified'
  | 'sources';

/** The frontmatter keys the page can put in words, in the order it shows them. Each names the key
 *  whose own row it stands for. What the server could not read keeps its row as written. */
export function noteFacts(meta: MemoryMetadata | undefined): { name: FactName; key: string }[] {
  if (!meta) return [];
  const facts: { name: FactName; key: string; there: unknown }[] = [
    { name: 'description', key: 'description', there: meta.description },
    { name: 'status', key: 'status', there: meta.status },
    { name: 'type', key: 'type', there: meta.type },
    { name: 'tags', key: 'tags', there: meta.tags?.length },
    { name: 'next', key: 'stale_after', there: day(meta.stale_after) },
    { name: 'interval', key: 'x-skillshare-review-interval', there: meta.review_days },
    { name: 'verified', key: 'verified', there: meta.verified_at },
    { name: 'sources', key: 'sources', there: meta.sources?.length },
  ];
  return facts.filter(({ there }) => there).map(({ name, key }) => ({ name, key }));
}
