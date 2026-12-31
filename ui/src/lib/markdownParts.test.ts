import { expect, it } from 'vitest';
import { linesAbove, rehypePassage, splitFrontmatter, type Placed } from './markdownParts';

it('puts the blocks that hold any of the lines asked for in one box', () => {
  const block = (tagName: string, start: number, end: number): Placed => ({
    type: 'element',
    tagName,
    position: { start: { line: start }, end: { line: end } },
  });
  const marked = (from: number, to: number) => {
    const gap: Placed = { type: 'text', value: '\n' };
    const tree: Placed = {
      type: 'root',
      children: [
        block('h1', 1, 1),
        gap,
        block('p', 3, 4),
        gap,
        block('h2', 6, 6),
        block('p', 8, 8),
      ],
    };
    rehypePassage({ from, to })(tree);
    return tree.children!.map(
      (el) => el.children?.map((inner) => inner.tagName).filter(Boolean) ?? el.tagName,
    );
  };
  expect(marked(4, 6)).toEqual(['h1', undefined, ['p', 'h2'], 'p']);
  expect(marked(8, 20)).toEqual(['h1', undefined, 'p', undefined, 'h2', ['p']]);
  expect(marked(9, 9)).toEqual(['h1', undefined, 'p', undefined, 'h2', 'p']);
});

it('counts the lines above the body, whatever ends them', () => {
  const above = (text: string) => linesAbove(text, splitFrontmatter(text).body);
  for (const eol of ['\n', '\r\n']) {
    const text = ['---', 'type: x', '---', '', '# A', ''].join(eol);
    // The body may keep the empty line under the block; what counts is where the heading is.
    const heading = splitFrontmatter(text)
      .body.split('\n')
      .findIndex((line) => line.startsWith('#'));
    expect(above(text) + heading + 1).toBe(5);
  }
  expect(above('\uFEFF---\ntype: x\n---\n# A\n')).toBe(3);
  expect(above('# A\n')).toBe(0);
});

it('keeps the values of a block beside its rows', () => {
  const { rows, raw } = splitFrontmatter('---\nowner: ops\nsources:\n  - resource: a\n---\n# A\n');
  expect(rows[0]).toEqual(['owner', 'ops']);
  expect(raw.sources).toEqual([{ resource: 'a' }]);
});
