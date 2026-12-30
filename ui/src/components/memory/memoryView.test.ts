import { expect, it } from 'vitest';
import type { MemoryBrief, MemoryFinding } from '../../api/memory';
import {
  editLine,
  archiveKept,
  briefNotes,
  briefParts,
  bundleUnlisted,
  checkoutLabel,
  groupFindings,
  markTerms,
  mergeFindings,
  noteList,
  recapKinds,
  missingTerms,
  watchLine,
  briefOmission,
  charCount,
  topicAbove,
  recapGroups,
  recallExcerpt,
  searchTerms,
  validHandoffId,
  withoutArchiveMark,
} from './memoryView';

it('splits a query like the server: lower case, each word once', () => {
  expect(searchTerms('  pnpm Docker\u3000PNPM 測試 ')).toEqual(['pnpm', 'docker', '測試']);
  expect(searchTerms('修正 deploy，再跑測試。 a.b?c;--dry-run!')).toEqual([
    '修正',
    'deploy',
    '再跑測試',
    'a.b',
    'c',
    '--dry-run',
  ]);
});

it('lowers letters one by one, like Go, so a full match is not listed as missing', () => {
  expect(searchTerms('İstanbul ΟΔΟΣ')).toEqual(['istanbul', 'οδοσ']);
});

it('marks terms whatever their case, prefers the longer one and takes symbols literally', () => {
  const marked = (text: string, terms: string[]) =>
    markTerms(text, terms)
      .map((run) => (run.hit ? `[${run.text}]` : run.text))
      .join('');
  expect(marked('Use PNPM, not npm', ['npm', 'pnpm'])).toBe('Use [PNPM], not [npm]');
  expect(marked('C++ (a.b) axb 測試資料', ['c++', 'a.b', '測試'])).toBe(
    '[C++] ([a.b]) axb [測試]資料',
  );
  expect(marked('plain', [])).toBe('plain');
});

const finding = (code: string, path: string, more: Partial<MemoryFinding> = {}): MemoryFinding => ({
  code: code as MemoryFinding['code'],
  path,
  paths: [path],
  detail: '',
  ...more,
});

it('counts every finding in some group, a kind it does not know included', () => {
  const findings = [
    finding('unindexed', 'a.md'),
    finding('from_a_newer_server', 'b.md'),
    finding('broken_link', 'INDEX.md', { target: 'x.md' }),
    finding('unindexed', 'c.md'),
  ];
  const groups = groupFindings(findings);
  expect(groups.map((g) => [g.code, g.findings.length])).toEqual([
    ['broken_link', 1],
    ['unindexed', 2],
    ['from_a_newer_server', 1],
  ]);
});

it('keeps a fixed finding in its place and adds new ones after the rest', () => {
  const [x, y, z] = ['x.md', 'y.md', 'z.md'].map((target) =>
    finding('broken_link', 'INDEX.md', { target }),
  );
  expect(mergeFindings([x, y], [y, z]).map((f) => f.target)).toEqual(['x.md', 'y.md', 'z.md']);
});

it('counts unlisted notes as one finding, in the place of the first', () => {
  const [a, b] = ['a.md', 'b.md'].map((path) => finding('unindexed', path));
  const link = finding('broken_link', 'INDEX.md', { target: 'x.md' });
  expect(bundleUnlisted([a, link, b])).toEqual([
    { ...a, path: 'INDEX.md', paths: ['a.md', 'b.md'] },
    link,
  ]);
  expect(bundleUnlisted([a, link])).toEqual([a, link]);
});

it('takes the handoff names the server takes', () => {
  expect(['a', 'Search_tests-2', 'x'.repeat(64)].every(validHandoffId)).toBe(true);
  expect(['', '-a', 'a b', 'a.md', '測試', 'x'.repeat(65)].some(validHandoffId)).toBe(false);
});

it('names a checkout by what it has', () => {
  expect(checkoutLabel('main', '52de875a1b2c')).toBe('main @ 52de875');
  expect(checkoutLabel(undefined, '52de875a1b2c')).toBe('52de875');
  expect(checkoutLabel()).toBe('');
});

it('lists folders first, then the latest notes, and keeps replaced notes apart', () => {
  const note = (path: string, modified_at: string, more = {}) => ({
    path,
    title: path,
    version: 'v',
    modified_at,
    ...more,
  });
  const list = noteList([
    note('INDEX.md', '2026-12-09'),
    note('a.md', '2026-12-01'),
    note('b.md', '2026-12-03'),
    note('old.md', '2026-12-04', { superseded_by: 'b.md' }),
    note('api/x.md', '2026-12-01'),
    note('api/v2/y.md', '2026-12-02'),
  ]);
  expect(list.index?.path).toBe('INDEX.md');
  expect(list.rows.map((row) => ('note' in row ? row.note.path : [row.folder, row.count]))).toEqual(
    [['api', 2], ['api/v2', 1], 'api/v2/y.md', 'api/x.md', 'b.md', 'a.md'],
  );
  expect(list.old.map(({ path }) => path)).toEqual(['old.md']);
});

it('keeps archived notes apart, replaced ones too, and cuts only the generated mark', () => {
  const note = (path: string, more = {}) => ({ path, title: path, version: 'v', ...more });
  const list = noteList([
    note('a.md'),
    note('gone.md', { archived: '2026-12-30', archive_reason: 'Fixed' }),
    note('both.md', { archived: '2026-12-30', superseded_by: 'a.md' }),
    note('old.md', { superseded_by: 'a.md' }),
  ]);
  expect(list.rows.map((row) => 'note' in row && row.note.path)).toEqual(['a.md']);
  expect(list.old.map(({ path }) => path)).toEqual(['old.md']);
  expect(list.archived.map(({ path }) => path)).toEqual(['both.md', 'gone.md']);

  const mark = '> Archived: 2026-12-30\n> Reason: Fixed upstream\n\n';
  expect(withoutArchiveMark(`${mark}# Note\n`)).toBe('# Note\n');
  expect(withoutArchiveMark(mark.replace(/\n/g, '\r\n') + 'Body')).toBe('Body');
  for (const kept of [`# Note\n\n${mark}`, '> Archived: soon\n> Reason: x\n\nBody', `\n${mark}`])
    expect(withoutArchiveMark(kept)).toBe(kept);
  expect(['INDEX.md', 'learned.md'].every(archiveKept)).toBe(true);
  expect(['notes/INDEX.md', 'index.mdx', 'a.md'].some(archiveKept)).toBe(false);
});

it('orders recap counts by kind, unknown kinds last', () => {
  expect(
    recapKinds({ later: 1, modified: 2, archived: 3, added: 4 }).map(([kind]) => kind),
  ).toEqual(['added', 'archived', 'modified', 'later']);
});

it('leaves out the list of other files a brief ends with, and nothing a note says', () => {
  const brief = (text: string, paths: string[], truncated = false) =>
    briefNotes({
      text,
      truncated,
      omitted: 0,
      sections: paths.map((path) => ({ kind: 'index', path, included: true })),
    } as MemoryBrief);
  expect(brief('a.md:1-3 Deploy\n- b.md\n- b.md\n- c.md (stale)', ['b.md', 'c.md'])).toBe(
    'a.md:1-3 Deploy\n- b.md',
  );
  expect(brief('- b.md\n…', ['b.md'], true)).toBe('');
});

const NO_COUNTS = { budget: 2000, used: 0, archived: 0, superseded: 0 };

const part = (key: string, text: string, kind: 'match' | 'index' = 'match') => ({
  key,
  kind,
  path: `${key}.md`,
  start: 1,
  end: 2,
  heading: key,
  // Characters as the server counts them: an emoji is one.
  chars: Array.from(text).length,
  included: true,
  excluded: false,
});

it('splits a brief into its notes, past an emoji and without the files listed at the end', () => {
  const [a, b, index] = ['a.md:1-2 Ship 🚀🚀\n- first', 'b.md:1-2 Next\n- second', '- c.md'];
  const brief: MemoryBrief = {
    text: [a, b, index].join('\n'),
    truncated: false,
    omitted: 0,
    ...NO_COUNTS,
    sections: [part('a', a), part('b', b), part('c', index, 'index')],
  };
  expect(briefParts(brief, briefNotes(brief))).toEqual([
    { key: 'a', text: a },
    { key: 'b', text: b },
  ]);
});

it('keeps a brief whole when its notes do not add up to the text', () => {
  const brief: MemoryBrief = {
    text: 'something else',
    truncated: false,
    omitted: 0,
    ...NO_COUNTS,
    sections: [part('a', 'a note')],
  };
  expect(briefParts(brief, briefNotes(brief))).toEqual([{ key: 'all', text: 'something else' }]);
});

it('summarizes repeated findings and counts those outside the first three groups', () => {
  const result = recapGroups(
    ['large_index', 'archived_link', 'archived_link', 'broken_link', 'unreadable'].map((code) =>
      finding(code, 'INDEX.md'),
    ),
  );
  expect(result.groups.map((g) => [g.code, g.findings.length])).toEqual([
    ['unreadable', 1],
    ['broken_link', 1],
    ['archived_link', 2],
  ]);
  expect(result.hidden).toBe(1);
});

it('keeps matching index entries on separate lines as plain text', () => {
  expect(recallExcerpt('- [Ship](release.md)\n- [Tests](ci.md)', ['ship'])).toBe(
    '• Ship · release.md\n• Tests · ci.md',
  );
  expect(recallExcerpt('a\nb\nc\nd\ne', ['d'])).toBe('c\nd\ne');
});

it('counts what is copied as the server counts, and says why a match is left out', () => {
  expect(charCount('a😀測')).toBe(3);
  expect(briefOmission({ included: true, excluded: false })).toBeUndefined();
  expect(briefOmission({ included: false, excluded: false })).toBe('noRoom');
  expect(briefOmission({ included: false, excluded: true })).toBe('unchecked');
});

it('shows only the part of a topic that the heading does not already say', () => {
  expect(topicAbove('ops / Deploy / Paging', 'Paging')).toBe('ops / Deploy');
  expect(topicAbove('Paging', 'Paging')).toBe('');
  expect(topicAbove('ops', '')).toBe('ops');
  expect(topicAbove(undefined, 'Paging')).toBe('');
});

it('puts a watched source that is gone among what breaks reading, a changed one among the rest', () => {
  const codes = groupFindings(
    ['review_due', 'source_changed', 'unindexed', 'source_missing'].map((code) =>
      finding(code, 'a.md'),
    ),
  ).map((group) => [group.code, group.tone]);
  expect(codes).toEqual([
    ['source_missing', 'warn'],
    ['unindexed', 'off'],
    ['source_changed', 'off'],
    ['review_due', 'off'],
  ]);
});

it('keeps a pinned note that ends in … when the brief is full and nothing was added after it', () => {
  const pin = `Pinned\n${'x'.repeat(1992)}…`;
  const brief: MemoryBrief = {
    text: pin,
    truncated: true,
    omitted: 1,
    ...NO_COUNTS,
    sections: [
      { ...part('pin', pin), kind: 'pinned' },
      { ...part('a', 'a note'), included: false },
    ],
  };
  expect(briefNotes(brief)).toBe(pin);
  expect(briefParts(brief, briefNotes(brief))).toEqual([{ key: 'pin', text: pin }]);
  // With room left, the server ends the text with a mark of its own, and that one goes.
  expect(briefNotes({ ...brief, text: `${pin}\n…` })).toBe(pin);
});

it('points at the line that names a watched source only while it is still there', () => {
  const note = '# CI\r\n\r\n> Watch: docs/ci.md#Runner\r\nUse the new runner.\r\n';
  const watch = (start?: number, target = 'docs/ci.md#Runner') =>
    watchLine(note, finding('source_changed', 'ci.md', { start, target }));
  expect(watch(3)).toBe(3);
  // The note was edited since the check: no line is better than the wrong one.
  expect(watch(4)).toBeUndefined();
  expect(watch(3, 'docs/other.md')).toBeUndefined();
  expect(watch()).toBeUndefined();
  // The whole target, as the check reads it: a line that now names a heading of the same file is
  // another source.
  const line = (text: string, target = 'README.md') =>
    watchLine(`# CI\n${text}\n`, finding('source_changed', 'ci.md', { start: 2, target }));
  expect(line('> Watch: README.md#Build')).toBeUndefined();
  expect(line('> Watch: docs/README.md')).toBeUndefined();
  expect(line('> Watch: README.md')).toBe(2);
  expect(line('> Watch:   README.md  \r')).toBe(2);
  expect(line('Watch: README.md')).toBeUndefined();
});

it('does not call a long Han phrase missing when pieces of it were found, and keeps the other terms', () => {
  const terms = searchTerms('Dashboard 修正搜尋渲染問題 docker');
  expect(missingTerms(terms, ['dashboard', '搜尋', '渲染'])).toEqual(['docker']);
  expect(missingTerms(terms, ['dashboard'])).toEqual(['修正搜尋渲染問題', 'docker']);
  // Only a two-character Han piece stands for its phrase, not any other term that is part of a word.
  expect(missingTerms(['pnpm', 'npm'], ['npm'])).toEqual(['pnpm']);
  expect(missingTerms(terms, null)).toEqual(terms);
});

it('finds the line an edit starts at only in the note opened, as it was read', () => {
  const before = '# Notes\n\n- [One](one.md)\n- [Two](two.md)\n';
  const change = { path: 'INDEX.md', before, after: before.replace('- [One](one.md)\n', '') };
  expect(editLine(before, 'INDEX.md', { change })).toBe(3);
  // Lines only added at the end: the last line there is.
  expect(
    editLine('# Notes', 'INDEX.md', {
      change: { path: 'INDEX.md', before: '# Notes', after: '# Notes\n- [a](a.md)' },
    }),
  ).toBe(1);
  // Another note, or the same one changed since.
  expect(editLine(before, 'a.md', { change })).toBeUndefined();
  expect(editLine(`intro\n${before}`, 'INDEX.md', { change })).toBeUndefined();
  const watch = finding('source_changed', 'ci.md', { start: 2, target: 'docs/ci.md' });
  expect(editLine('# CI\n> Watch: docs/ci.md\n', 'ci.md', { finding: watch })).toBe(2);
  expect(editLine('# CI\n> Watch: docs/ci.md\n', 'INDEX.md', { finding: watch })).toBeUndefined();
  // A finding with a line of another kind says nothing reliable about where to edit.
  expect(
    editLine('a\nb\n', 'ci.md', { finding: finding('replacement', 'ci.md', { start: 2 }) }),
  ).toBeUndefined();
});
