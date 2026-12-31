import { describe, expect, it } from 'vitest';
import type { MemoryIndex, MemoryNote } from '../../../api/memory';
import { buildGraph, foldersThatFit, noteToward, placeNotes, reach } from './noteGraph';
import type { NoteGraph } from './noteGraph';

const note = (path: string, extra: Partial<MemoryNote> = {}) =>
  ({ path, title: path, ...extra }) as MemoryNote;
const index = (extra: Partial<MemoryIndex> = {}) =>
  ({ path: 'index.md', version: 'v', unindexed: [], ...extra }) as MemoryIndex;
const many = (count: number, path: (i: number) => string) =>
  Array.from({ length: count }, (_, i) => note(path(i)));
const node = (graph: NoteGraph, path: string) => graph.nodes.find((n) => n.path === path)!;
/** Everything listed in the index. */
const listing = (notes: MemoryNote[]) => ({ 'index.md': notes.map((n) => n.path) });

/** The least room between two dots that are drawn, edge to edge. */
function leastRoom({ nodes }: NoteGraph) {
  const byX = [...nodes].sort((a, b) => a.x - b.x);
  let least = Infinity;
  byX.forEach((a, i) => {
    for (let j = i + 1; j < byX.length && byX[j].x - a.x < 40; j++)
      least = Math.min(least, Math.hypot(byX[j].x - a.x, byX[j].y - a.y) - a.r - byX[j].r);
  });
  return least;
}

it('counts a note that another listed note leads to as found', () => {
  const graph = buildGraph(
    [note('index.md'), note('a/hub.md'), note('a/leaf.md'), note('b/alone.md')],
    index({ unindexed: ['a/leaf.md', 'b/alone.md'] }),
    { 'index.md': ['a/hub.md'], 'a/hub.md': ['a/leaf.md'] },
  );
  const { found, lost } = reach(graph);
  expect([found, lost.map((n) => n.path)]).toEqual([3, ['b/alone.md']]);
});

it('never asks for retired or unreadable notes and the change log to be reached', () => {
  const graph = buildGraph(
    [note('index.md'), note('old.md'), note('broken.md', { invalid: 'too large' }), note('log.md')],
    index({ log: true }),
    {},
    { retired: ['old.md'] },
  );
  expect(reach(graph).lost).toEqual([]);
});

it('draws no note that seems to hold a credential, and does not ask for it to be reached', () => {
  const graph = buildGraph(
    [note('index.md'), note('a.md'), note('ops.md', { sensitive: true }), note('b.md')],
    index(),
    { 'index.md': ['a.md', 'ops.md'], 'ops.md': ['b.md'] },
  );
  const { found, lost } = reach(graph);
  expect(graph.nodes.map((n) => n.path)).toEqual(['index.md', 'a.md', 'b.md']);
  expect([graph.edges.length, found, lost.map((n) => n.path)]).toEqual([1, 2, ['b.md']]);
});

it('does not walk from an index that seems to hold a credential', () => {
  const notes = [note('index.md', { sensitive: true }), note('a.md')];
  const graph = buildGraph(notes, index({ unindexed: ['a.md'] }), { 'index.md': ['a.md'] });
  expect([graph.root, graph.nodes.length, reach(graph).lost.length]).toEqual([-1, 1, 0]);
});

it('has no lost notes when there is no index to start from', () => {
  const graph = buildGraph(
    many(3, (i) => `${i}.md`),
    undefined,
    {},
  );
  expect([graph.root, reach(graph).lost.length]).toEqual([-1, 0]);
});

it('starts from both spellings of an index', () => {
  const graph = buildGraph(
    [note('index.md'), note('INDEX.md'), note('a.md')],
    index({ conflict: ['INDEX.md', 'index.md'] }),
    { 'INDEX.md': ['a.md'] },
  );
  expect(node(graph, 'a.md').depth).toBe(1);
});

it('draws one line for two notes that link to each other, and none to a note that is not listed', () => {
  const graph = buildGraph([note('a.md'), note('b.md')], undefined, {
    'a.md': ['b.md', 'gone.md', 'a.md'],
    'b.md': ['a.md'],
  });
  expect(graph.edges).toEqual([{ from: 0, to: 1, old: false }]);
});

const LIBRARIES: [string, MemoryNote[], boolean][] = [
  ['one note', [note('index.md')], true],
  ['30 notes in one folder', many(30, (i) => `${i}.md`), true],
  ['300 notes in one folder', many(300, (i) => `${i}.md`), true],
  ['300 notes without an index', many(300, (i) => `${i}.md`), false],
  ['nested folders', many(60, (i) => `f${i % 3}/g${i % 7}/${i}.md`), true],
  ['100 folders', many(899, (i) => `f${i % 100}/${i}.md`), true],
  ['1,000 folders', many(5000, (i) => `f${i % 1000}/${i}.md`), true],
  [
    'one large folder and 200 small ones',
    many(3000, (i) => `f${i < 2000 ? 0 : i % 200}/${i}.md`),
    true,
  ],
  [
    '1,000 folders of very different sizes',
    many(10_000, (i) => `f${Math.floor(1000 * ((i * 0.618) % 1) ** 4)}/${i}.md`),
    true,
  ],
  ['10,000 notes without an index', many(10_000, (i) => `${i}.md`), false],
];
it.each(LIBRARIES)('puts no dot on another one: %s', (_, notes, indexed) => {
  const all = indexed ? [note('index.md'), ...notes.filter((n) => n.path !== 'index.md')] : notes;
  const graph = buildGraph(all, indexed ? index() : undefined, indexed ? listing(notes) : {});
  placeNotes(graph, false);
  expect(leastRoom(graph)).toBeGreaterThan(0);
});

it.each([30, 300, 10_000])('keeps %i notes that nothing leads to apart', (count) => {
  const graph = buildGraph([note('index.md'), ...many(count, (i) => `${i}.md`)], index(), {});
  placeNotes(graph, false);
  expect(leastRoom(graph)).toBeGreaterThan(0);
});

it('places the same notes the same way each time', () => {
  const place = () => {
    const graph = buildGraph(
      many(500, (i) => `f${i % 40}/${i}.md`),
      undefined,
      {},
    );
    placeNotes(graph, false);
    return graph.nodes.map((n) => [n.x, n.y]);
  };
  expect(place()).toEqual(place());
});

it('keeps the folders in one row and always shows the chosen one', () => {
  const names = ['a', 'b', 'c', 'd', 'e', 'f', 'g'];
  expect([
    foldersThatFit(names, () => 50, 1000, 80),
    foldersThatFit(names, () => 50, 240, 80),
    foldersThatFit(names, () => 50, 240, 80, 'g'),
    foldersThatFit(names.slice(0, 3), () => 50, 150, 80),
  ]).toEqual([
    ['a', 'b', 'c', 'd', 'e'],
    ['a', 'b', 'c'],
    ['a', 'b', 'g'],
    ['a', 'b', 'c'],
  ]);
});

it('goes to a linked note before a nearer one that is not', () => {
  const graph = buildGraph([note('a.md'), note('near.md'), note('far.md')], undefined, {
    'a.md': ['far.md'],
  });
  graph.nodes.forEach((n, i) => Object.assign(n, { x: i * 10, y: 0 }));
  expect(noteToward(graph, graph.nodes[0], 1, 0)?.path).toBe('far.md');
});

describe('a few notes', () => {
  const dozen = () => {
    const graph = buildGraph(
      many(12, (i) => (i ? `${i % 2 ? 'ops' : 'guides'}/${i}.md` : 'index.md')),
      index(),
      {
        'index.md': ['ops/1.md', 'guides/2.md', 'ops/3.md'],
        'ops/1.md': ['guides/4.md', 'ops/5.md'],
        'guides/2.md': ['guides/6.md', 'ops/7.md'],
        'ops/3.md': ['guides/8.md'],
      },
    );
    placeNotes(graph, false);
    return graph;
  };

  it('stand the same on the left and on the right of the index', () => {
    const { nodes, root } = dozen();
    const places = new Set(nodes.map((n) => `${Math.round(n.x)} ${Math.round(n.y)}`));
    expect([nodes[root].x, nodes[root].y]).toEqual([0, 0]);
    expect(nodes.filter((n) => !places.has(`${Math.round(-n.x)} ${Math.round(n.y)}`))).toEqual([]);
  });

  it('have no line that runs through another note', () => {
    const { nodes, edges } = dozen();
    const through = edges.flatMap(({ from, to }) => {
      const [a, b] = [nodes[from], nodes[to]];
      const long = Math.hypot(b.x - a.x, b.y - a.y);
      return nodes.filter((n) => {
        if (n === a || n === b) return false;
        const along = ((n.x - a.x) * (b.x - a.x) + (n.y - a.y) * (b.y - a.y)) / long;
        const off = Math.abs((n.x - a.x) * (b.y - a.y) - (n.y - a.y) * (b.x - a.x)) / long;
        return along > 0 && along < long && off < n.r;
      });
    });
    expect(through).toEqual([]);
  });

  it('never leave a ring to one note alone when there are others to stand with', () => {
    const graph = buildGraph(
      many(5, (i) => (i ? `${i}.md` : 'index.md')),
      index(),
      { 'index.md': ['1.md', '2.md'], '2.md': ['3.md'] },
    );
    placeNotes(graph, false);
    expect(graph.orbits.length).toBe(1);
  });

  it('can be one note, with or without an index', () => {
    const alone = ['index.md', 'a.md'].map((path) => {
      const graph = buildGraph([note(path)], path === 'index.md' ? index() : undefined, {});
      placeNotes(graph, false);
      return [graph.nodes[0].x, graph.nodes[0].y];
    });
    expect(alone).toEqual([
      [0, 0],
      [0, 0],
    ]);
  });
});

it('counts neither retired notes nor the change log as found', () => {
  const notes = [note('index.md'), note('old.md'), note('log.md')];
  const graph = buildGraph(notes, index({ log: true }), listing(notes), { retired: ['old.md'] });
  expect(reach(graph).found).toBe(1);
});

it('asks for a deprecated note that searches still show', () => {
  const notes = [note('index.md'), note('dep.md', { metadata: { status: 'deprecated' } })];
  expect(reach(buildGraph(notes, index({ declared: true }), {})).lost.length).toBe(1);
});

it('calls no note lost when the index cannot be read', () => {
  const graph = buildGraph(
    [note('index.md', { invalid: 'not UTF-8' }), note('a.md')],
    index({ version: '' }),
    {},
  );
  expect([graph.root, reach(graph).lost.length]).toEqual([-1, 0]);
});

it('takes log.md for a change log only where Skillshare writes one', () => {
  const lost = (extra: Partial<MemoryIndex>) =>
    reach(buildGraph([note('index.md'), note('log.md'), note('a/log.md')], index(extra), {}))
      .lost.map((n) => n.path)
      .sort();
  expect([lost({}), lost({ log: true }), lost({ declared: true })]).toEqual([
    ['a/log.md', 'log.md'],
    ['a/log.md'],
    [],
  ]);
});

it('follows a replaced note to the one that replaced it', () => {
  const graph = buildGraph(
    [note('index.md'), note('old.md', { superseded_by: 'new.md' }), note('new.md')],
    index(),
    { 'index.md': ['old.md'] },
    { retired: ['old.md'] },
  );
  expect([reach(graph).lost.length, graph.edges.map((e) => e.old)]).toEqual([0, [false, true]]);
});

it('leads nowhere through the links of a retired note', () => {
  const notes = ['index.md', 'old.md', 'a.md'].map((path) => note(path));
  const links = { 'index.md': ['old.md'], 'old.md': ['a.md'] };
  const graph = buildGraph(notes, index(), links, { retired: ['old.md'] });
  expect(reach(graph).lost.map((n) => n.path)).toEqual(['a.md']);
});

it('does not list a note as linked with itself', () => {
  const graph = buildGraph([note('index.md'), note('a.md')], index(), { 'a.md': ['a.md'] });
  expect([node(graph, 'a.md').out, node(graph, 'a.md').in]).toEqual([[], []]);
});

it('asks for neither of two indexes in one folder to be reached', () => {
  const graph = buildGraph(
    ['index.md', 'a/index.md', 'a/INDEX.md', 'b/index.md'].map((path) => note(path)),
    index(),
    {},
  );
  expect(reach(graph).lost.map((n) => n.path)).toEqual(['b/index.md']);
});

it('tells folders apart that differ only in the case of their name', () => {
  const notes = ['index.md', 'Ops/index.md', 'ops/index.md'].map((path) => note(path));
  const { lost } = reach(buildGraph(notes, index(), {}));
  expect(lost.map((n) => n.path).sort()).toEqual(['Ops/index.md', 'ops/index.md']);
});
