import { describe, expect, it, vi } from 'vitest';
import type { MemoryMetadata, MemoryNote } from '../../api/memory';
import {
  day,
  dayAfter,
  formOf,
  hasProperties,
  noteHead,
  propertyEdits,
  withInterval,
  withReplacement,
  withTags,
  isDue,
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
  // What the note holds already is left alone.
  expect(withTags(['a', 'a', 'b'], '')).toEqual(['a', 'a', 'b']);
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

  it('counts from the later of the day here and the one in UTC', () => {
    const at = (tz: string, time: string) => {
      vi.stubEnv('TZ', tz);
      return dayAfter(1, new Date(time));
    };
    // The server takes no day that has begun in UTC, and here the last day of the year is not over.
    expect(at('America/Los_Angeles', '2027-01-01T01:00:00Z')).toBe('2027-01-02');
    expect(at('Asia/Taipei', '2026-12-31T17:00:00Z')).toBe('2027-01-02');
    vi.unstubAllEnvs();
  });

  it('says so when the date it gave was cleared again', () => {
    const cleared = { ...withInterval(plain, 30, now), staleAfter: '' };
    expect(propertyEdits(plain, cleared)).toEqual({ review_days: 30, stale_after: '' });
    // The form cannot show these words, so it must not take them out either.
    expect(propertyEdits(plain, cleared, 'next spring')).toEqual({ review_days: 30 });
    expect(propertyEdits(expired, { ...expired, reviewDays: 0 })).toEqual({ review_days: 0 });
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

it('calls a review due when the server does', () => {
  vi.stubEnv('TZ', 'Asia/Taipei');
  // Three in the morning in Taipei, still the first where the server counts.
  const now = new Date('2027-01-02T03:00:00+08:00');
  const due = (stamps: string[]) => stamps.map((stamp) => isDue(stamp, now));
  expect(due(['2027-01-01', '2027-01-02'])).toEqual([true, false]);
  // A stamp with a time is due at that moment, whatever day it is written as.
  expect(
    due([
      '2027-01-01T18:59:59Z',
      '2027-01-01T19:00:01Z',
      '2027-01-02T03:00:00+08:00',
      '2027-01-02T03:00:01+08:00',
      '2027-01-01 23:30:00-05:00',
    ]),
  ).toEqual([true, false, true, false, false]);
  // The server calls neither a date.
  expect(due(['2026-01-01T10:00:00', 'soon', ''])).toEqual([false, false, false]);
  vi.unstubAllEnvs();
});

it('takes a day no month has for no date', () => {
  expect(['2027-02-31', '2028-02-29T10:00:00Z', 'soon', '2027-01-01junk'].map(day)).toEqual([
    '',
    '2028-02-29',
    '',
    '',
  ]);
});

describe('noteHead', () => {
  const head = (raw: Record<string, unknown>, meta?: MemoryMetadata) =>
    noteHead(
      Object.entries(raw).map(([key, value]) => [key, String(value)]),
      raw,
      meta,
    );

  it('keeps what an entry says beside what is shown of it', () => {
    const raw = {
      sources: [{ resource: 'a', title: 'A', author: 'Mia' }, 'c', { resource: 'b', n: { x: 1 } }],
      verified: [
        { by: 'human:mia', at: '2026-09-01', comment: 'ok' },
        { by: 'bo', at: '2026-01-01' },
      ],
    };
    const { sources, verified, others } = head(raw, {
      sources: [{ resource: 'a', title: 'A' }, { resource: 'b' }],
      verified_by: 'human:mia',
      verified_at: '2026-09-01',
    });
    expect(sources).toEqual([
      { resource: 'a', title: 'A', more: 'author: Mia' },
      { resource: '', title: '', more: 'c' },
      { resource: 'b', title: '', more: 'n: {"x":1}' },
    ]);
    expect(verified).toEqual({
      at: '2026-09-01',
      by: 'mia',
      more: ['comment: ok', 'by: bo · at: 2026-01-01'],
    });
    expect(others).toEqual([]);
  });

  it('gives what the server could not read, and keys of the user, a line of their own', () => {
    const raw = { status: 'draft', stale_after: 'soon', tags: ['a', { k: 'v' }], reviewed_in: 12 };
    const { others } = head(raw, { status: 'draft', stale_after: 'soon', tags: ['a'] });
    expect(others.map(({ key, label }) => [key, label])).toEqual([
      ['stale_after', 'Stale after'],
      ['tags', 'Tags'],
      ['reviewed_in', 'Reviewed in'],
    ]);
    expect(head({ type: 'x' }).others).toEqual([{ key: 'type', label: 'Type', value: 'x' }]);
  });

  it('shows every key of the user, whatever its name or value', () => {
    const raw = {
      '': 'x',
      owner: null,
      constructor: 'a',
      type: 'guide',
      'type.old': 'b',
      status: { why: 'c' },
      description: '',
    };
    const rows = [
      ['', 'x'],
      ['owner', ''],
      ['constructor', 'a'],
      ['type', 'guide'],
      ['type.old', 'b'],
      ['status.why', 'c'],
      ['description', ''],
    ];
    const { others } = noteHead(rows, raw, { type: 'guide', status: '?' });
    expect(others.map(({ label, value }) => `${label}: ${value}`)).toEqual([
      '"": x',
      'Owner: —',
      'Constructor: a',
      'Type old: b',
      'Status why: c',
    ]);
    const { sources } = head(
      { sources: [{ resource: 'a', title: { en: 'Hello' } }] },
      { sources: [{ resource: 'a' }] },
    );
    expect(sources[0].more).toBe('title: {"en":"Hello"}');
  });

  it('leaves out how the library is kept, unless it says something unusual', () => {
    const keys = (raw: Record<string, unknown>) => head(raw, {}).others.map(({ key }) => key);
    expect(keys({ okf_version: '0.3', 'x-skillshare-log': true })).toEqual([]);
    expect(keys({ okf_version: '9', 'x-skillshare-log': 'maybe' })).toEqual([
      'okf_version',
      'x-skillshare-log',
    ]);
  });
});
