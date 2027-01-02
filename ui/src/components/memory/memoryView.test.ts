import { expect, it } from 'vitest';
import { ApiError } from '../../api/client';
import type { MemoryBrief, MemoryFinding, MemoryNote, MemoryRecap } from '../../api/memory';
import { translate, type TranslationParams } from '../../i18n';
import {
  agentPrompt,
  editLine,
  briefNotes,
  briefParts,
  bundleUnlisted,
  checkoutLabel,
  groupFindings,
  markTerms,
  memoryErrorMessage,
  mergeFindings,
  noteList,
  recapKinds,
  leftOut,
  logFiles,
  watchLine,
  briefOmission,
  charCount,
  topicAbove,
  recapGroups,
  recapLimits,
  skippedNotes,
  takesLinks,
  searchErrorMessage,
  recallExcerpt,
  statusText,
  titleOf,
  trialFile,
  validHandoffId,
  withoutTitle,
} from './memoryView';

it('counts the matching notes that are left out by the switch that adds them', () => {
  expect(leftOut({ archived: 1, superseded: 2, draft: 3, index: 1 })).toEqual({
    archived: 1,
    superseded: 2,
    inactive: 4,
    all: 7,
  });
  expect(leftOut(undefined).all).toBe(0);
  // Nothing can add a note that seems to hold a credential, so no switch counts it.
  expect(leftOut({ sensitive: 2, draft: 1 })).toMatchObject({ inactive: 1, all: 1 });
  expect(skippedNotes({ sensitive: 2, draft: 1, index: 1 })).toEqual({ sensitive: 2, inactive: 2 });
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

it('does not call a finding fixed because its index is no longer checked', () => {
  const [link, listed, other] = [
    finding('archived_link', 'ci/index.md', { target: 'ci/runner.md' }),
    finding('unindexed', 'new.md', { target: 'ci/index.md' }),
    finding('broken_link', 'index.md', { target: 'x.md' }),
  ];
  const two = finding('index_conflict', 'ci/INDEX.md', { paths: ['ci/INDEX.md', 'ci/index.md'] });
  expect(mergeFindings([link, listed, other], [two])).toEqual([other, two]);
});

it('counts unlisted notes as one finding, in the place of the first', () => {
  const [a, b] = ['a.md', 'b.md'].map((path) => finding('unindexed', path, { target: 'index.md' }));
  const link = finding('broken_link', 'INDEX.md', { target: 'x.md' });
  expect(bundleUnlisted([a, link, b])).toEqual([
    { ...a, path: 'index.md', paths: ['a.md', 'b.md'] },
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
  const notes = [
    note('INDEX.md', '2026-12-09'),
    note('a.md', '2026-12-01'),
    note('b.md', '2026-12-03'),
    note('old.md', '2026-12-04', { superseded_by: 'b.md' }),
    note('api/x.md', '2026-12-01'),
    note('api/v2/y.md', '2026-12-02'),
  ];
  const list = noteList(notes, 'INDEX.md');
  expect(list.index?.path).toBe('INDEX.md');
  expect(list.rows.map((row) => ('note' in row ? row.note.path : [row.folder, row.count]))).toEqual(
    [['api', 2], ['api/v2', 1], 'api/v2/y.md', 'api/x.md', 'b.md', 'a.md'],
  );
  expect(list.old.map(({ path }) => path)).toEqual(['old.md']);
  // Without an index, a file is not taken for one by its name.
  expect(noteList(notes).index).toBeUndefined();
});

it('puts the index of a folder first in it, and marks it as one', () => {
  const note = (path: string) => ({ path, title: path, version: 'v' });
  const notes = ['ops/a.md', 'ops/index.md', 'ops/sub/index.md', 'index.md'].map(note);
  const rows = (folders: string[]) =>
    noteList(notes, 'index.md', folders).rows.map((row) =>
      'folder' in row ? row.folder : [row.note.path, !!row.index],
    );
  expect(rows(['ops/index.md'])).toEqual([
    'ops',
    ['ops/index.md', true],
    'ops/sub',
    ['ops/sub/index.md', false],
    ['ops/a.md', false],
  ]);
  expect(rows([])[1]).toBe('ops/sub');
});

it('says what turning on the change log writes', () => {
  const index = (path: string) => ({ path, version: 'v', unindexed: [], broken_links: [] });
  const note = (path: string) => ({ path, title: path, version: 'v' });
  expect(logFiles(index('INDEX.md'), [note('INDEX.md'), note('LEARNED.md')])).toEqual({
    index: 'INDEX.md',
    creates: [],
  });
  expect(logFiles(index(''), [note('a.md')])).toEqual({
    index: 'index.md',
    creates: ['index.md', 'learned.md'],
  });
});

it('keeps archived notes apart, replaced ones too', () => {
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

it('names what a recap could not see, but not that there is no history, nor a note twice', () => {
  const shown = (limitations: MemoryRecap['limitations'], suggestions: MemoryFinding[] = []) =>
    recapLimits({ mode: 'file_times', limitations, suggestions } as MemoryRecap).map(
      ({ code }) => code,
    );
  expect(
    shown([
      { code: 'file_times' },
      { code: 'no_git' },
      { code: 'untracked_root' },
      { code: 'log_empty' },
      { code: 'shallow_history' },
    ]),
  ).toEqual(['shallow_history']);
  const unreadable = { code: 'unreadable', paths: ['a.md', 'b.md'] };
  expect(
    shown([unreadable], [finding('unreadable', 'a.md'), finding('unreadable', 'b.md')]),
  ).toEqual([]);
  expect(
    shown([unreadable], [finding('unreadable', 'a.md'), finding('large_index', 'b.md')]),
  ).toEqual(['unreadable']);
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
  const note = '---\r\ntype: note\r\nx-skillshare-watch: docs/ci.md#Runner\r\n---\r\n# CI\r\n';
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
    watchLine(`---\n${text}\n---\n`, finding('source_changed', 'ci.md', { start: 2, target }));
  expect(line('x-skillshare-watch: README.md#Build')).toBeUndefined();
  expect(line('x-skillshare-watch: docs/README.md')).toBeUndefined();
  expect(line('x-skillshare-watch: README.md')).toBe(2);
  expect(line('x-skillshare-watch:   "README.md"  \r')).toBe(2);
  expect(line('  - README.md')).toBe(2);
  expect(line('README.md')).toBeUndefined();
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
  expect(editLine('---\nx-skillshare-watch: docs/ci.md\n---\n', 'ci.md', { finding: watch })).toBe(
    2,
  );
  expect(
    editLine('---\nx-skillshare-watch: docs/ci.md\n---\n', 'INDEX.md', { finding: watch }),
  ).toBeUndefined();
  // An old replacement mark is shown only while that line still is one.
  const legacy = finding('legacy_replacement', 'old.md', { start: 3 });
  expect(editLine('# Old\n\n> Superseded by [New](new.md)\n', 'old.md', { finding: legacy })).toBe(
    3,
  );
  expect(editLine('# Old\n\ntext\n', 'old.md', { finding: legacy })).toBeUndefined();
  const planted = finding('suspicious_note', 'a.md', { start: 3 });
  expect(editLine('# A\n\ntext\n', 'a.md', { finding: planted })).toBe(3);
  expect(editLine('# A\n', 'a.md', { finding: planted })).toBeUndefined();
  // A finding with a line of another kind says nothing reliable about where to edit.
  expect(
    editLine('a\nb\n', 'ci.md', { finding: finding('replacement', 'ci.md', { start: 2 }) }),
  ).toBeUndefined();
});

const en = (key: string, params?: TranslationParams, fallback?: string) =>
  translate('en', key, params, fallback);

it('names an index by its file, so two in one folder can be told apart', () => {
  const titles = ['INDEX.md', 'index.md', 'ci/index.md'].map((path) =>
    titleOf({ path, title: 'Notes', version: 'v' }),
  );
  expect(titles).toEqual(['INDEX.md', 'index.md', 'Notes']);
});

it('leaves out the title below the frontmatter, also after a byte order mark', () => {
  for (const head of ['', '---\nstatus: draft\n---\n', '\uFEFF---\r\nstatus: draft\r\n---\r\n\r\n'])
    expect(withoutTitle(`${head}# Build notes\n\nUse pnpm.\n`, 'Build notes')).toBe(
      `${head}\nUse pnpm.\n`,
    );
  expect(withoutTitle('# Another\n', 'Build notes')).toBe('# Another\n');
});

it('calls a known status by its name and shows any other as written', () => {
  expect(statusText('draft', en)).toBe('draft');
  expect(statusText('deprecated', (key) => translate('zh-TW', key))).toBe('已棄用');
  expect(statusText('wip', en)).toBe('wip');
});

it('says why a note was not changed instead of the server text', () => {
  const told = (code: string) => memoryErrorMessage(new ApiError(409, 'raw text', { code }), en);
  expect(told('memory_frontmatter')).toMatch(/cannot be changed safely/);
  expect(told('memory_index_conflict')).toMatch(/keeps one index/);
});

it('tests reading only with a file that is there, in use and may be changed', () => {
  const note = (path: string, more: Partial<MemoryNote> = {}): MemoryNote => ({
    path,
    title: path,
    version: 'v',
    ...more,
  });
  const index = { path: 'INDEX.md', version: 'v', unindexed: [], broken_links: [] };
  const conflict = { ...index, conflict: ['INDEX.md', 'index.md'] };
  const unfit = [
    note('INDEX.md'),
    note('index.md'),
    note('ci/index.md'),
    note('log.md'),
    note('a.md', { invalid: 'too large' }),
    note('b.md', { archived: '2026-01-01' }),
    note('c.md', { superseded_by: 'd.md' }),
    note('d.md', { metadata: { status: 'draft' } }),
    note('e.md', { metadata: { status: 'deprecated' } }),
  ];
  const fit = note('z.md', { metadata: { status: 'stable' } });
  expect(trialFile(index, [...unfit, fit])).toBe('INDEX.md');
  expect(trialFile(conflict, [...unfit, fit])).toBe('z.md');
  expect(trialFile(conflict, unfit)).toBeUndefined();
  expect(trialFile({ ...index, path: '' }, [note('log.md'), fit])).toBe('z.md');
  expect(trialFile({ ...index, path: '' }, [])).toBeUndefined();
  expect(trialFile(undefined, [])).toBeUndefined();
  // A status of the user's own hides a note only where the format is declared.
  const own = note('own.md', { metadata: { status: 'active' } });
  expect(trialFile({ ...index, path: '' }, [own])).toBe('own.md');
  expect(trialFile({ ...index, path: '', declared: true }, [own])).toBeUndefined();
  // An index that cannot be read, and one that went away since.
  expect(trialFile(index, [note('INDEX.md', { invalid: 'not UTF-8' }), fit])).toBe('z.md');
  expect(trialFile(index, [fit])).toBe('z.md');
});

const LOCALES = import.meta.glob<Record<string, string>>('../../i18n/locales/*.json', {
  eager: true,
  import: 'default',
});

it('puts what must never be written down first in every text for an agent, in every language', () => {
  expect(Object.keys(LOCALES)).toHaveLength(12);
  for (const [file, words] of Object.entries(LOCALES)) {
    const text = agentPrompt('Do it.', (key) => words[key]);
    expect(text, file).toBe(`${words['memory.privacyRule']}\n\nDo it.`);
    expect(text, file).toMatch(/AGENTS\.md.*CLAUDE\.md/);
    // A brief is the user's own words and notes, so one line has to do.
    expect(words['memory.brief.head'], file).toMatch(/AGENTS\.md[^\n]*$/);
    // What the agent answers never needs the folder.
    expect(words['memory.trial.read.answer'], file).not.toContain('{root}');
  }
});

it('gives an agent paths without the marks that keep them left-to-right on screen', () => {
  const fa = (key: string, params?: TranslationParams) => translate('fa', key, params);
  const shown = fa('memory.trial.save.prompt', { root: '~/notes', file: 'a.md', marker: 'x' });
  expect(shown).toContain('\u2066~/notes/a.md\u2069');
  expect(agentPrompt(shown, fa)).not.toMatch(/[\u2066\u2069]/);
});

it('tells an agent how to find a folder that is not named', () => {
  expect(agentPrompt('Read <root>/a.md.', en, true)).toMatch(/list --json -p`[^]*\n\nRead <root>/);
  expect(agentPrompt('Read <root>/a.md.', en)).toContain('list --json -g`');
  expect(agentPrompt('In <project>.', en)).toContain('handoff -g --json`');
  expect(agentPrompt('Read ~/a.md.', en)).not.toMatch(/<root>|<project>/);
});

it('says that a search with a credential was refused, not that a save was', () => {
  const secret = new ApiError(400, 'server text', { code: 'memory_secret' });
  expect(searchErrorMessage(secret, en)).toBe(en('memory.error.secretSearch'));
  expect(memoryErrorMessage(secret, en)).toBe(en('memory.error.secret'));
});

it('lists the notes whose names are kept back once', () => {
  const nameless = finding('sensitive_note', '[hidden]');
  const named = finding('sensitive_note', 'a.md');
  expect(bundleUnlisted([nameless, named, { ...nameless }])).toEqual([nameless, named]);
});

it('adds nothing to an index that needs a repair first', () => {
  const index = { path: 'index.md', version: 'v', unindexed: [], broken_links: [] };
  const list = [{ path: 'index.md', title: 'index.md', version: 'v' }];
  expect(takesLinks(index, list)).toBe(true);
  expect(takesLinks(index, [{ ...list[0], sensitive: true }])).toBe(false);
  // Another note with a credential does not stand in the way.
  expect(takesLinks(index, [...list, { ...list[0], path: 'a.md', sensitive: true }])).toBe(true);
  expect(takesLinks({ ...index, conflict: ['INDEX.md', 'index.md'] }, list)).toBe(false);
  expect(takesLinks({ ...index, version: '' }, list)).toBe(false);
  expect(takesLinks(undefined, list)).toBe(false);
});
