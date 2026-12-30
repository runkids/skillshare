import { expect, it } from 'vitest';
import type { MemoryFinding } from '../../api/memory';
import {
  hasReviewSchedule,
  brokenLinkFixes,
  duplicateFixes,
  listAllFix,
  linkPath,
  nearestNote,
} from './noteFixes';

const note = (path: string, content: string) => ({ path, content, version: `${path}-v1` });

it('resolves a link the way the server does', () => {
  expect(linkPath('<a%20b/../c%20d.md#top>')).toBe('c d.md');
  expect(linkPath('./x.md')).toBe('x.md');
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
  expect(drop.changes[0].after).toBe(
    index.content.replace('- [Staging](staging.md) - old host\n', ''),
  );
});

it('does not take out a line that holds more than the broken link', () => {
  const index = note(
    'INDEX.md',
    'See [a](a.md) and [gone](gone.md).\n- [b](b.md), [gone](gone.md)',
  );
  expect(brokenLinkFixes(index, 'gone.md', ['a.md', 'b.md'])).toEqual([]);
});

it('offers nothing for a link it cannot find in the text', () => {
  expect(brokenLinkFixes(note('INDEX.md', '[x][ref]\n\n[ref]: gone.md'), 'gone.md', [])).toEqual(
    [],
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

it('lists every note INDEX.md leaves out, written as the server writes one', () => {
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
  const [fix] = brokenLinkFixes(index, 'ci.md', [], 'archived');
  expect(fix.changes[0].after).toBe('- CI — Keep the deploy lock.\n');
});

it('removes only the standalone archived link, preserving other links and examples', () => {
  const index = note(
    'INDEX.md',
    '- [Old](ci.md)\n- [New](new.md) or [Old](ci.md)\n~~~\n- [Old](ci.md)\n~~~',
  );
  const [fix] = brokenLinkFixes(index, 'ci.md', [], 'archived');
  expect(fix.changes[0].after).toBe('- [New](new.md) or Old\n~~~\n- [Old](ci.md)\n~~~');
});

it('ignores review dates shown in fenced examples', () => {
  const pair = '> Verified: 2025-12-01\n> Review after: 90d';
  expect(hasReviewSchedule('~~~md\n' + pair + '\n~~~')).toBe(false);
  expect(hasReviewSchedule(pair)).toBe(true);
});
