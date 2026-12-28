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

it('keeps a line that goes past the shared file clear of its box', () => {
  const configured = (name: string) => ({
    name,
    state: 'configured' as const,
    mode: 'active' as const,
    file: `/${name}.md`,
  });
  const hubs = [hub, { key: 'work', name: 'work', path: '/s/work.md' }];
  const work: PathSource = {
    ...alone('codex'),
    reads: [{ hub: 'work', how: 'symlink', stale: false }],
  };
  for (const sources of [
    [reads('claude', 'import'), reads('gemini', 'symlink'), alone('pi')],
    [reads('claude', 'import'), alone('pi')],
    [reads('claude', 'import'), work, reads('qwen', 'import'), alone('pi')],
  ]) {
    const picture = readingPath(sources, hubs, [
      configured('claude'),
      configured('qwen'),
      configured('codex'),
    ]);
    const past = picture.lines.filter((line) => line.x > 42 && line.x < 62);
    expect(past.length).toBeGreaterThan(1);
    // Half the box and half the label.
    for (const line of past)
      for (const { y } of picture.hubs) expect(Math.abs(line.y - y)).toBeGreaterThan(41);
  }
});

it('gives a target that reads two shared files one label, on a line that parts after it', () => {
  const work = { key: 'work', name: 'work', path: '/s/work.md' };
  const both: PathSource = {
    ...alone('claude'),
    reads: [hub, work].map(({ key }) => ({ hub: key, how: 'import', stale: false })),
  };
  const picture = readingPath([both, reads('gemini', 'import')], [hub, work], []);
  // The one that reads only the first file comes first, so its line does not cross the others.
  expect(picture.rows.map((row) => row.targets[0])).toEqual(['gemini', 'claude']);
  const lines = picture.lines.filter(({ key }) => key.startsWith('claude\0'));
  expect(lines.map(({ label }) => label)).toEqual([{ how: 'import' }, undefined]);
  const y = picture.rows[1].y;
  expect(lines[0].y).toBe(y);
  for (const { d } of lines) expect(d).toMatch(new RegExp(`^M24 ${y} H33 `));
});

it('puts a single target level with the middle of the notes', () => {
  const picture = readingPath([alone('claude')], [], []);
  expect(picture.rows[0].y).toBe(picture.height / 2);
});

it('puts a single target level with the one shared file it reads', () => {
  const picture = readingPath([reads('claude', 'import')], [hub], []);
  expect(picture.rows[0].y).toBe(picture.hubs[0].y);
});
