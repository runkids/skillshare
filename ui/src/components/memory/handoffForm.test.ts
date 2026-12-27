import { expect, it } from 'vitest';
import { emptyHandoffForm, handoffMarkdown, handoffSections, handoffSummary } from './handoffForm';

it("writes the filled fields under the template's headings, in its order", () => {
  expect(
    handoffMarkdown({
      ...emptyHandoffForm,
      next: ' Add tests ',
      goal: 'Search',
      tried: 'Regex',
      verify: 'make test',
    }),
  ).toBe(
    '## Goal\n\nSearch\n\n## Failed attempts\n\nRegex\n\n## Next step\n\nAdd tests\n\n## Verification\n\nmake test\n',
  );
});

it('puts the next step first and keeps headings of its own', () => {
  const content =
    '# Search work\n\n## Goal\n\nSearch\n\n### Why\n\nSlow\n\n## My own notes\n\nKeep me\n\n## Next step\n\nAdd tests\n';
  expect(handoffSections(content)).toEqual([
    { field: 'next', body: 'Add tests' },
    { heading: 'Search work', body: '' },
    { field: 'goal', body: 'Search\n\n### Why\n\nSlow' },
    { heading: 'My own notes', body: 'Keep me' },
  ]);
});

it('does not cut at a heading inside a code block', () => {
  expect(handoffSections('## Next step\n\n```sh\n# run this\nmake\n```\n\n## Done\n\nx')).toEqual([
    { field: 'next', body: '```sh\n# run this\nmake\n```' },
    { field: 'done', body: 'x' },
  ]);
});

it('shows a handoff without headings whole, and leaves out empty template headings', () => {
  expect(handoffSections('Just text\n\n## Done\n')).toEqual([{ body: 'Just text' }]);
});

it.each([
  ['## Goal\n\n- Search\n\n## Next step\n\n1. Add tests\n2. Ship', 'Search', 'Add tests'],
  ['intro\r\n### goal\r\nFix it', 'Fix it', ''],
  ['## Goal\n\n## Done\n\nParsing', 'Parsing', ''],
  ['Just a line', 'Just a line', ''],
  ['## Next step\n\nShip', 'Ship', 'Ship'],
  ['## Goal\n\n## Done\n', '', ''],
])('sums up %j', (content, goal, next) => {
  expect(handoffSummary(content)).toEqual({ goal, next });
});
