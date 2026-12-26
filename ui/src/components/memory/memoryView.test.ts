import { expect, it } from 'vitest';
import type { MemoryFinding, MemoryNote } from '../../api/memory';
import {
  charCount,
  checkoutLabel,
  groupFindings,
  handoffGoal,
  markTerms,
  mergeFindings,
  ownerTooLong,
  parseBudget,
  searchTerms,
  updatedNotes,
  validHandoffId,
} from './memoryView';

it('sorts real notes by time, omits untouched starters and unsupported files, and preserves the query cache', () => {
  const notes: MemoryNote[] = [
    { path: 'older.md', title: 'Older', version: 'a', modified_at: '2026-10-10T00:00:00Z' },
    {
      path: 'INDEX.md',
      title: 'Shared memory',
      version: 'b',
      starter: true,
      modified_at: '2026-10-12T00:00:00Z',
    },
    { path: 'wiki/new note.md', title: 'Newer', version: 'c', modified_at: '2026-10-11T00:00:00Z' },
    { path: 'invalid.md', title: 'Invalid', version: '', invalid: 'Unsupported' },
    {
      path: 'edited-index.md',
      title: 'Edited',
      version: 'd',
      modified_at: '2026-10-11T00:00:00.123Z',
    },
  ];
  const snapshot = [...notes];
  expect(updatedNotes(notes).map((note) => note.path)).toEqual([
    'edited-index.md',
    'wiki/new note.md',
    'older.md',
  ]);
  expect(notes).toEqual(snapshot);
});

it('splits a query like the server: lower case, each word once', () => {
  expect(searchTerms('  pnpm Docker\u3000PNPM 測試 ')).toEqual(['pnpm', 'docker', '測試']);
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

it.each([
  ['## Goal\n\n- Search by section\n\n## Done\nx', 'Search by section'],
  ['intro\r\n### goal\r\nFix it', 'Fix it'],
  ['## Goal\n\n## Done\n\nParsing', 'Parsing'],
  ['Just a line', 'Just a line'],
  ['## Goal\n\n## Done\n', ''],
])('finds what a handoff is about in %j', (content, goal) => {
  expect(handoffGoal(content)).toBe(goal);
});

it('takes the handoff names the server takes', () => {
  expect(['a', 'Search_tests-2', 'x'.repeat(64)].every(validHandoffId)).toBe(true);
  expect(['', '-a', 'a b', 'a.md', '測試', 'x'.repeat(65)].some(validHandoffId)).toBe(false);
});

it('measures an owner in bytes and a brief in code points', () => {
  expect(ownerTooLong('a'.repeat(128))).toBe(false);
  expect(ownerTooLong('測'.repeat(43))).toBe(true);
  expect(charCount('筆記 👍')).toBe(4);
});

it('accepts only a limit the server accepts', () => {
  expect(['1', ' 2000 ', '20000'].map(parseBudget)).toEqual([1, 2000, 20000]);
  expect(['', '0', '20001', '1.5', '-3', '1e3'].map(parseBudget)).toEqual(Array(6).fill(null));
});

it('names a checkout by what it has', () => {
  expect(checkoutLabel('main', '52de875a1b2c')).toBe('main @ 52de875');
  expect(checkoutLabel(undefined, '52de875a1b2c')).toBe('52de875');
  expect(checkoutLabel()).toBe('');
});
