import { describe, expect, it } from 'vitest';
import type { MemoryFinding } from '../../api/memory';
import {
  archivedLinkFixes,
  brokenLinkFixes,
  linkTargets,
  duplicateFixes,
  listAllFix,
  linkPath,
  nearestNote,
} from './noteFixes';

const note = (path: string, content: string) => ({ path, content, version: `${path}-v1` });

it('resolves a link the way the server does', () => {
  expect(linkPath('<a%20b/../c%20d.md#top>')).toBe('c d.md');
  expect(linkPath('./x.md')).toBe('x.md');
  expect(linkPath('../x.md', 'api/v2/index.md')).toBe('api/x.md');
  expect(linkPath('/x.md', 'api/index.md')).toBe('x.md');
  expect(linkPath('///x.md', 'api/index.md')).toBe('x.md');
  expect(linkPath('x.md?a:b#c:d')).toBe('x.md');
  // Out of the notes folder, and not back in again.
  expect(linkPath('../../x.md', 'index.md')).toBe('../../x.md');
  expect(linkPath('../../../x.md', 'api/index.md')).toBe('../../x.md');
  for (const outside of [
    'https://example.com/x.md',
    'HTTPS://example.com/x.md',
    'mailto:x.md',
    '//example.com/x.md',
    'api/a:b.md',
    'a%3Ab.md',
    'a\\b.md',
  ])
    expect(linkPath(outside)).toBe('');
});

it('leads a broken link to the note with the closest name, and leaves the rest of the file', () => {
  const index = note(
    'INDEX.md',
    '# Index\n\n- [Staging](staging.md) - old host\n- [API](api.md)\n\n```md\n[Staging](staging.md)\n```\n',
  );
  const [relink, drop] = brokenLinkFixes(index, 'staging.md', [
    'INDEX.md',
    'api.md',
    'staging-server.md',
  ]);
  expect(relink.path).toBe('staging-server.md');
  expect(relink.changes[0].after).toBe(
    index.content.replace('(staging.md) - old', '(<staging-server.md>) - old'),
  );
  // What is written beside the link is the user's, so only the link goes.
  expect(drop.changes[0].after).toBe(
    index.content.replace('- [Staging](staging.md) - old host\n', '- Staging - old host\n'),
  );
});

describe('taking out a link', () => {
  const taken = (path: string, content: string, missing: string) =>
    brokenLinkFixes(note(path, content), missing, []).find((fix) => fix.id === 'drop')?.changes[0]
      .after;

  it.each([
    ['a list item that is only the link', '- [A](a.md)\n- [Gone](gone.md)\n', '- [A](a.md)\n'],
    ['a numbered one', '1. [Gone](<gone.md> "Old")\n2. [A](a.md)\n', '2. [A](a.md)\n'],
    [
      'advice beside it',
      '- [部署](gone.md) — 發版前先備份資料庫\n',
      '- 部署 — 發版前先備份資料庫\n',
    ],
    ['advice before it', '- Back up first: [Gone](gone.md)\n', '- Back up first: Gone\n'],
    [
      'advice under it',
      '- [Gone](gone.md)\n  Back up first.\n- [Gone](gone.md)\n\n  - Then deploy.\n',
      '- Gone\n  Back up first.\n- Gone\n\n  - Then deploy.\n',
    ],
    [
      'other links of the line',
      'See [a](a.md) and [gone](gone.md).\n- [b](b.md), [gone](gone.md)',
      'See [a](a.md) and gone.\n- [b](b.md), gone',
    ],
    ['a line that is no list item', '[Gone](gone.md)\n', 'Gone\n'],
    [
      'examples and pictures beside a link',
      '[Gone](gone.md): write `[a](gone.md)` or ``- `[b](gone.md)` ``, \\[c](gone.md), ![d](gone.md) <!-- [e](gone.md) -->\n',
      'Gone: write `[a](gone.md)` or ``- `[b](gone.md)` ``, \\[c](gone.md), ![d](gone.md) <!-- [e](gone.md) -->\n',
    ],
    [
      'examples on lines of their own',
      '- [Gone](gone.md)\n\nExample:\n\n    - [Gone](gone.md)\n\n<!--\n- [Gone](gone.md)\n-->\n- `[Gone](gone.md)`\n',
      '\nExample:\n\n    - [Gone](gone.md)\n\n<!--\n- [Gone](gone.md)\n-->\n- `[Gone](gone.md)`\n',
    ],
    [
      'an item deep in a list, also after a blank line',
      '- Hosts\n\n    - [Gone](gone.md) — ask first\n',
      '- Hosts\n\n    - Gone — ask first\n',
    ],
    ['a line that only goes on', 'Hosts:\n    [Gone](gone.md) — ask\n', 'Hosts:\n    Gone — ask\n'],
    [
      'a file with a mark and frontmatter',
      '\uFEFF---\r\nnote: "[Gone](gone.md)"\r\n---\r\n- [Gone](gone.md)\r\n- [Gone](gone.md) — ask\r\n',
      '\uFEFF---\r\nnote: "[Gone](gone.md)"\r\n---\r\n- Gone — ask\r\n',
    ],
    ['a last line without an end', '- [A](a.md)\n- [Gone](gone.md)', '- [A](a.md)\n'],
    [
      'a first line after the mark',
      '\uFEFF- [Gone](gone.md)\n- [A](a.md)\n',
      '\uFEFF- [A](a.md)\n',
    ],
    [
      'a picture in the link',
      '- [![Build](ci.svg) result](gone.md)\n- [*![Build][ci]*](gone.md)\n- [Gone](gone.md)\n\n[ci]: ci.svg\n',
      '- ![Build](ci.svg) result\n- *![Build][ci]*\n\n[ci]: ci.svg\n',
    ],
    ['a list in a quote', '> - [Gone](gone.md)\n', '> - Gone\n'],
    ['a label with code in it', '- [`ship`](gone.md) — ask\n', '- `ship` — ask\n'],
  ])('minds %s', (_, before, after) => {
    expect(taken('INDEX.md', before, 'gone.md')).toBe(after);
  });

  it('works from the folder the index is in', () => {
    const before =
      '- [Gone](gone.md) — Keep the lock.\n- [Gone](./gone.md)\n- [Same name](../gone.md)\n';
    expect(taken('api/index.md', before, 'api/gone.md')).toBe(
      '- Gone — Keep the lock.\n- [Same name](../gone.md)\n',
    );
    expect(taken('api/index.md', before, 'gone.md')).toBe(
      '- [Gone](gone.md) — Keep the lock.\n- [Gone](./gone.md)\n',
    );
  });
});

it('leaves a website whose address holds the path of the missing note', () => {
  const missing = 'docs.example.com/guide.md';
  const web = [`//${missing}`, `https://${missing}`, `/${missing}`]
    .map((to) => `- [Web](${to})\n`)
    .join('');
  const index = note('index.md', `- [Local](${missing})\n${web}`);
  const [relink, drop] = brokenLinkFixes(index, missing, ['guide.md']);
  expect(drop.changes[0].after).toBe(web);
  expect(relink.changes[0].after).toBe(`- [Local](<guide.md>)\n${web}`);
});

it('takes out every link to an archived note, from the notes folder too', () => {
  const index = note('index.md', '- [Old](old.md)\n- [Old](/old.md) — ask\n- [Web](//old.md)\n');
  expect(archivedLinkFixes(index, 'old.md').map((fix) => fix.changes[0].after)).toEqual([
    '- Old — ask\n- [Web](//old.md)\n',
  ]);
});

it('offers nothing for a link it cannot find in the text', () => {
  expect(brokenLinkFixes(note('INDEX.md', '[x][ref]\n\n[ref]: gone.md'), 'gone.md', [])).toEqual(
    [],
  );
});

it('keeps the title of a link it leads elsewhere', () => {
  const index = note('INDEX.md', '[*Hosts*](host.md "Say \\"hi\\"") and `[Hosts](host.md)`');
  expect(brokenLinkFixes(index, 'host.md', ['hosts/host.md'])[0].changes[0].after).toBe(
    '[*Hosts*](<hosts/host.md> "Say \\"hi\\"") and `[Hosts](host.md)`',
  );
});

it('takes no note as close when no word is shared', () => {
  expect(nearestNote('staging.md', ['deploy.md', 'api.md'])).toBeUndefined();
});

const same = 'Wait for the health check to pass, then remove the old release from the server.';
const duplicate = (locations: MemoryFinding['locations']): MemoryFinding => ({
  code: 'duplicate',
  path: locations![0].path,
  paths: locations!.map((at) => at.path),
  detail: '',
  locations,
});

it('keeps a repeated passage in the chosen note and points to it from the other', () => {
  const release = note('release.md', `# Release\n\n## After a deploy\n\n${same}\n`);
  const api = note('api.md', `# API\n\n${same}\n\nLast line.\n`);
  const fixes = duplicateFixes(
    duplicate([
      { path: 'release.md', start: 5, end: 5 },
      { path: 'api.md', start: 3, end: 3 },
    ]),
    [release, api],
  );
  expect(fixes.map((fix) => fix.path)).toEqual(['release.md', 'api.md']);
  expect(fixes[0].changes).toEqual([
    {
      path: 'api.md',
      before: api.content,
      after: '# API\n\nSee "After a deploy" in release.md.\n\nLast line.\n',
      version: 'api.md-v1',
    },
  ]);
  expect(fixes[1].changes[0].after).toBe(
    '# Release\n\n## After a deploy\n\nSee "API" in api.md.\n',
  );
});

it('takes the second copy out of one note without a pointer', () => {
  const twice = note('a.md', `# A\n\n${same}\n\nMiddle.\n\n${same}\n`);
  const [fix] = duplicateFixes(
    duplicate([
      { path: 'a.md', start: 3, end: 3 },
      { path: 'a.md', start: 7, end: 7 },
    ]),
    [twice],
  );
  expect(fix.changes[0].after).toBe(`# A\n\n${same}\n\nMiddle.\n`);
});

it('refuses once a copy has changed since the check', () => {
  const places = [
    { path: 'a.md', start: 1, end: 1 },
    { path: 'b.md', start: 1, end: 1 },
  ];
  expect(
    duplicateFixes(duplicate(places), [note('a.md', same), note('b.md', `${same} More.`)]),
  ).toEqual([]);
});

it('lists every note the index leaves out, written as the server writes one', () => {
  const [fix] = listAllFix({ path: 'INDEX.md', version: 'v1', content: '# Notes' }, [
    { path: 'a b/測試.md', title: 'Use [x] \\ y' },
    { path: 'c.md', title: 'C' },
  ]);
  expect(fix.changes).toEqual([
    {
      path: 'INDEX.md',
      version: 'v1',
      before: '# Notes',
      after: '# Notes\n\n- [Use \\[x\\] \\\\ y](<a%20b/%E6%B8%AC%E8%A9%A6.md>)\n- [C](<c.md>)\n',
    },
  ]);
});

it('keeps surrounding advice when removing an archived link', () => {
  const index = note('INDEX.md', '- [CI](ci.md) — Keep the deploy lock.\n');
  const [fix] = brokenLinkFixes(index, 'ci.md', []);
  expect(fix.changes[0].after).toBe('- CI — Keep the deploy lock.\n');
});

it('removes only the standalone archived link, preserving other links and examples', () => {
  const index = note(
    'INDEX.md',
    '- [Old](ci.md)\n- [New](new.md) or [Old](ci.md)\n~~~\n- [Old](ci.md)\n~~~',
  );
  const [fix] = brokenLinkFixes(index, 'ci.md', []);
  expect(fix.changes[0].after).toBe('- [New](new.md) or Old\n~~~\n- [Old](ci.md)\n~~~');
});

it('mends a link in the index of a folder as it is written from there', () => {
  const index = note('api/index.md', '- [Deploy](deploy.md)\n- [Host](../host.md)\n');
  const after = (missing: string, near: string) =>
    brokenLinkFixes(index, missing, [near])[0].changes[0].after;
  expect(after('api/deploy.md', 'api/deploy-steps.md')).toContain('[Deploy](<deploy-steps.md>)');
  expect(after('host.md', 'ops/host.md')).toContain('[Host](<../ops/host.md>)');
});

it('does not point a broken link at the log Skillshare keeps', () => {
  const notes = [
    { path: 'log.md', kept: true },
    { path: 'learned.md', kept: true },
    { path: 'ops/log.md' },
    { path: 'old.md', archived: '2026-12-01' },
  ];
  expect(linkTargets(notes)).toEqual(['learned.md', 'ops/log.md']);
  // Without a log of its own, a folder may well have a note of that name.
  expect(linkTargets([{ path: 'log.md' }])).toEqual(['log.md']);
});
