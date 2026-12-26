import { expect, it } from 'vitest';
import { readingPath } from './readingPath';
import type { PathSource } from './readingPath';

const hub = { key: 'agents', name: 'agents', path: '/s/AGENTS.md' };
const reads = (target: string, how: string, stale = false): PathSource => ({
  target,
  file: `${target}.md`,
  reads: [{ hub: 'agents', how, stale }],
});
const alone = (target: string): PathSource => ({ target, file: `${target}.md`, reads: [] });

it('draws a target that reads the shared file to it, and another one straight to the notes', () => {
  const picture = readingPath(
    [alone('gemini'), reads('claude', 'import'), reads('opencode', 'copy', true)],
    [hub],
    [
      { name: 'claude', state: 'configured', mode: 'passive', file: '/s/AGENTS.md' },
      { name: 'gemini', state: 'unconfigured', file: '/g/GEMINI.md' },
    ],
  );
  // Readers of the shared file come first, so lines do not cross.
  expect(picture.rows.map((row) => row.targets[0])).toEqual(['claude', 'opencode', 'gemini']);
  expect(picture.lines.map(({ label, tone }) => [label, tone])).toEqual([
    [{ how: 'import' }, 'ok'],
    ['stale', 'warn'],
    ['none', 'none'],
    [{ way: 'passive' }, 'ok'],
  ]);
});

it('puts many targets on the same path in one row', () => {
  const picture = readingPath(
    [
      ...Array.from({ length: 6 }, (_, i) => reads(`t${i}`, 'symlink')),
      reads('old', 'copy', true),
      alone('own'),
    ],
    [hub],
    [],
  );
  expect(picture.rows.map((row) => row.targets.length)).toEqual([6, 1, 1]);
});

it('keeps two shared files apart', () => {
  const work = { key: 'work', name: 'work', path: '/s/work.md' };
  const picture = readingPath(
    [
      reads('claude', 'import'),
      { ...alone('codex'), reads: [{ hub: 'work', how: 'symlink', stale: false }] },
    ],
    [hub, work],
    [],
  );
  expect(picture.hubs[1].y - picture.hubs[0].y).toBeGreaterThanOrEqual(72);
});

it('does not call a file with damaged guidance unconnected', () => {
  const picture = readingPath(
    [alone('gemini')],
    [hub],
    [
      {
        name: 'gemini',
        state: 'broken',
        detail: 'modified',
        mode: 'passive',
        file: '/g/GEMINI.md',
      },
    ],
  );
  expect(picture.lines.map(({ label, tone }) => [label, tone])).toEqual([['broken', 'warn']]);
});
