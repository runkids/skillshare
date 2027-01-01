import { describe, expect, it } from 'vitest';
import type { MemoryGuidanceTarget } from '../api/memory';
import { FILE, MEMORY, ROW, readingPath } from './readingPath';
import type { PathPicture, PathSource } from './readingPath';

const WIDTH = 1038;
const hub = (key: string) => ({ key, name: key, path: `/s/${key}.md` });
const target = (name: string, reads: PathSource['reads'] = []): PathSource => ({
  target: name,
  file: `${name}.md`,
  reads,
});
const reads = (name: string, how = 'symlink', key = 'agents', stale = false) =>
  target(name, [{ hub: key, how, stale }]);
const guided = (name: string, file: string): MemoryGuidanceTarget => ({
  name,
  state: 'configured',
  mode: 'active',
  file,
});
const words = (picture: PathPicture) => picture.lines.map(({ label }) => label);
const crossings = ({ rows, files, lines }: PathPicture) => {
  const y = (key: string) => [...rows, ...files].find((item) => item.key === key)!.y;
  const left = lines
    .filter((line) => rows.some((row) => row.key === line.from))
    .map((line) => [y(line.from), y(line.to)]);
  return left.flatMap((a, i) => left.slice(i + 1).filter((b) => (a[0] - b[0]) * (a[1] - b[1]) < 0))
    .length;
};

describe('what each target reads', () => {
  it('leads through the shared file to the notes', () => {
    const picture = readingPath(
      [reads('claude', 'import'), reads('codex')],
      [hub('agents')],
      [guided('codex', '/s/agents.md')],
      WIDTH,
    );
    expect(picture.files.map(({ hub: h, targets }) => [h?.key, targets])).toEqual([
      ['agents', ['claude', 'codex']],
    ]);
    expect(words(picture)).toEqual([{ how: 'import' }, { how: 'symlink' }, 'guide']);
  });

  it('keeps a target named memory apart from the notes', () => {
    const { rows, lines } = readingPath(
      [target('memory')],
      [],
      [guided('memory', '/memory.md')],
      WIDTH,
    );
    expect(lines.map(({ to }) => to)).not.toContain(rows[0].key);
  });

  it('gives a target without a shared file its own one', () => {
    const picture = readingPath([target('gemini')], [hub('agents')], [], WIDTH);
    expect(picture.files.map(({ hub: h, names }) => [h, names])).toEqual([
      [undefined, ['gemini.md']],
    ]);
  });

  it('names the guidance file separately from the project link', () => {
    const picture = readingPath(
      [{ ...reads('claude', 'link'), file: 'CLAUDE.local.md' }],
      [hub('agents')],
      [guided('claude', '/s/CLAUDE.md')],
      WIDTH,
    );
    expect(picture.files.find((file) => !file.hub)?.names).toEqual(['CLAUDE.md']);
  });

  it('gives a target both files when its own one carries the guidance', () => {
    const picture = readingPath(
      [reads('claude', 'import')],
      [hub('agents')],
      [guided('claude', '/claude.md')],
      WIDTH,
    );
    expect(picture.files.map((file) => [file.hub?.key, file.says])).toEqual([
      [undefined, 'ok'],
      ['agents', 'none'],
    ]);
  });

  it('draws one file for targets that read the same one', () => {
    const same = ['gemini', 'antigravity'].map((name) => ({
      ...target(name),
      file: 'GEMINI.md',
      path: '/home/me/.gemini/GEMINI.md',
    }));
    const picture = readingPath([...same, target('codex')], [], [], WIDTH);
    expect(picture.files.map(({ targets, paths }) => [targets.length, paths.length])).toEqual([
      [2, 1],
      [1, 1],
    ]);
  });

  it('never draws the own files of two rows as one', () => {
    const many = ['a', 'b', 'c', 'd', 'e', 'f', 'g'].map((name) => target(name));
    const picture = readingPath(many, [], [guided('a', '/a.md')], WIDTH);
    expect(picture.rows.map((row) => row.targets.length)).toEqual([1, 6]);
    expect(picture.files.map((file) => file.targets.length)).toEqual([1, 6]);
  });

  it('puts many targets on the same path in one row', () => {
    const picture = readingPath(
      [
        ...['a', 'b', 'c', 'd', 'e', 'f'].map((name) => reads(name)),
        reads('old', 'copy', 'agents', true),
        target('own'),
      ],
      [hub('agents')],
      [],
      WIDTH,
    );
    expect(picture.rows.map((row) => row.targets.length)).toEqual([6, 1, 1]);
  });
});

describe('what the lines say', () => {
  it('ends the line of a file without guidance before the notes', () => {
    const picture = readingPath([target('gemini')], [], [], WIDTH);
    const line = picture.lines.at(-1)!;
    expect([line.to, line.tone, line.label]).toEqual(['', 'none', 'none']);
  });

  it('does not say whether a shared file has guidance while its only copy is stale', () => {
    const picture = readingPath(
      [reads('a', 'copy', 'agents', true)],
      [hub('agents')],
      [{ name: 'a', state: 'broken', detail: 'not_synced', file: '/s/agents.md' }],
      WIDTH,
    );
    expect(words(picture)).toEqual(['stale', 'stale']);
    expect(picture.lines.at(-1)!.to).toBe('');
  });

  it('does not call a file with damaged guidance unconnected', () => {
    const picture = readingPath(
      [target('gemini')],
      [],
      [{ name: 'gemini', state: 'broken', detail: 'modified', file: '/gemini.md' }],
      WIDTH,
    );
    expect([picture.lines[1].label, picture.lines[1].tone]).toEqual(['broken', 'warn']);
  });

  it('gives a target that reads two shared files the same way one label', () => {
    const both = target(
      'claude',
      ['agents', 'work'].map((key) => ({ hub: key, how: 'import', stale: false })),
    );
    const picture = readingPath([both], [hub('agents'), hub('work')], [], WIDTH);
    expect(words(picture).slice(0, 2)).toEqual([{ how: 'import' }, undefined]);
  });
});

describe('the layout', () => {
  const scenes: Record<string, Parameters<typeof readingPath>> = {
    one: [[target('claude')], [], [], WIDTH],
    shared: [
      [reads('claude', 'import'), reads('codex'), reads('gemini', 'copy', 'agents', true)],
      [hub('agents')],
      [guided('codex', '/s/agents.md')],
      WIDTH,
    ],
    mixed: [
      [
        target('cursor'),
        reads('claude', 'import'),
        target('pi'),
        reads('codex', 'symlink', 'work'),
      ],
      [hub('agents'), hub('work')],
      [guided('pi', '/pi.md'), guided('claude', '/claude.md'), guided('codex', '/s/work.md')],
      WIDTH,
    ],
    many: [
      Array.from({ length: 14 }, (_, i) =>
        i % 5 === 4
          ? target(`t${i}`)
          : reads(`t${i}`, 'symlink', ['agents', 'work', 'home'][i % 3]),
      ),
      ['agents', 'work', 'home'].map(hub),
      [guided('t4', '/t4.md'), guided('t0', '/s/agents.md')],
      WIDTH,
    ],
  };
  for (const [name, scene] of Object.entries(scenes)) {
    it(`keeps every box apart, inside, and its lines uncrossed: ${name}`, () => {
      const picture = readingPath(...scene);
      const tall = [...picture.rows.map((row) => row.y), picture.height + ROW / 2];
      tall.forEach((y, i) => i && expect(y - tall[i - 1]).toBeGreaterThanOrEqual(ROW));
      picture.files.forEach(
        ({ y }, i) =>
          i && expect(y - picture.files[i - 1].y).toBeGreaterThanOrEqual(picture.fileHeight + 8),
      );
      for (const [y, height] of [
        ...picture.rows.map((row) => [row.y, ROW]),
        ...picture.files.map((file) => [file.y, picture.fileHeight]),
        [picture.memoryY, MEMORY],
      ]) {
        expect(y - height / 2).toBeGreaterThanOrEqual(-0.5);
        expect(y + height / 2).toBeLessThanOrEqual(picture.height + 0.5);
      }
      expect(crossings(picture)).toBe(0);
    });
  }

  it('puts a single target, its file and the notes on one level', () => {
    const picture = readingPath([target('claude')], [], [guided('claude', '/claude.md')], WIDTH);
    expect([picture.rows[0].y, picture.files[0].y, picture.memoryY]).toEqual(
      Array(3).fill(picture.height / 2),
    );
    expect(picture.fileHeight).toBe(FILE);
  });

  it('keeps its columns apart in a narrow page', () => {
    const { columns } = readingPath([target('claude')], [], [], 780);
    expect(columns.file - columns.rowWidth).toBeGreaterThan(110);
    expect(columns.memory - columns.file - columns.fileWidth).toBeGreaterThan(110);
    expect(columns.memory + columns.memoryWidth).toBeLessThanOrEqual(780);
  });
});
