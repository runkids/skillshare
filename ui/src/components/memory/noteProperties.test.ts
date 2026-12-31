import { describe, expect, it } from 'vitest';
import type { MemoryNote } from '../../api/memory';
import {
  dayAfter,
  formOf,
  hasProperties,
  noteFacts,
  propertyEdits,
  withInterval,
  withReplacement,
  withTags,
} from './noteProperties';

const plain = formOf({});
const replaced = formOf({
  metadata: { status: 'deprecated' },
  superseded_by: 'new.md',
});
const expired = formOf({ metadata: { stale_after: '2020-01-31', review_days: 30, tags: ['a'] } });

describe('propertyEdits', () => {
  it('names only what was changed', () => {
    expect(propertyEdits(expired, { ...expired, tags: ['a', 'b'] })).toEqual({ tags: ['a', 'b'] });
    expect(propertyEdits(expired, { ...expired })).toEqual({});
    expect(propertyEdits(plain, { ...plain, type: ' guide ' })).toEqual({ type: 'guide' });
  });

  it('gives a note that is no longer replaced the status that was picked', () => {
    const free = withReplacement(replaced, replaced, '');
    expect(free.status).toBe('');
    expect(propertyEdits(replaced, free)).toEqual({ superseded_by: '', status: '' });
    for (const status of ['draft', 'stable'])
      expect(propertyEdits(replaced, { ...free, status })).toEqual({ superseded_by: '', status });
  });

  it('leaves the status to the replacement', () => {
    const draft = formOf({ metadata: { status: 'draft' } });
    const gone = withReplacement(draft, { ...draft, status: 'stable' }, 'new.md');
    expect(propertyEdits(draft, gone)).toEqual({ superseded_by: 'new.md' });
    // Taken out again before saving, a status of the user's own is still there.
    const bare = formOf({ metadata: { status: 'deprecated' } });
    expect(
      propertyEdits(bare, withReplacement(bare, withReplacement(bare, bare, 'new.md'), '')),
    ).toEqual({});
  });
});

it('takes words between commas as tags, each once', () => {
  expect(withTags(['a'], ' b， a, c d、')).toEqual(['a', 'b', 'c d']);
  expect(withTags(['a'], ' ')).toEqual(['a']);
});

describe('withInterval', () => {
  const now = new Date(2026, 11, 31, 23, 30);
  it('gives a first date and never moves one that is there', () => {
    expect(withInterval(plain, 30, now)).toMatchObject({
      reviewDays: 30,
      staleAfter: '2027-01-30',
    });
    expect(propertyEdits(expired, withInterval(expired, 90, now))).toEqual({ review_days: 90 });
    expect(withInterval(plain, 0, now).staleAfter).toBe('');
    expect(dayAfter(1, now)).toBe('2027-01-01');
  });
});

it('offers no properties for a log, a folder index or a note that cannot be read', () => {
  const note = (path: string, more: Partial<MemoryNote> = {}): MemoryNote => ({
    path,
    title: '',
    version: '',
    ...more,
  });
  expect(
    [
      note('a.md'),
      note('index.md', { kept: true }),
      note('learned.md', { kept: true }),
      note('ops/index.md'),
      note('ops/index.md', { kept: true }),
      note('log.md', { kept: true }),
      note('a.md', { invalid: 'x' }),
    ].map(hasProperties),
  ).toEqual([true, true, true, true, false, false, false]);
});

it('puts only what the server could read in words', () => {
  expect(noteFacts({ status: 'draft', stale_after: 'soon', tags: [] })).toEqual([
    { name: 'status', key: 'status' },
  ]);
  expect(noteFacts(undefined)).toEqual([]);
});
