import { describe, expect, it } from 'vitest';

import {
  bareExtraName,
  cleanRelPath,
  fullExtraName,
  groupActions,
  leavesProject,
  projectDest,
  projectSourceHint,
  relPathOf,
} from './projectExtras';

describe('leavesProject', () => {
  it.each(['/etc/rules', '~/rules', '\\share\\rules', 'C:\\rules', 'c:/rules'])(
    'refuses the absolute path %s',
    (path) => expect(leavesProject(path)).toBe(true),
  );

  it.each(['..', '../shared/rules', 'a/../../b', 'a\\..\\..\\b'])(
    'refuses %s, which climbs out of the folder',
    (path) => expect(leavesProject(path)).toBe(true),
  );

  it.each(['.', './', 'AGENTS.md', '.cursor/rules', 'a/../b', 'a/b/../..', '', '  docs  '])(
    'accepts %j, which stays inside',
    (path) => expect(leavesProject(path)).toBe(false),
  );
});

describe('cleanRelPath', () => {
  it.each([
    ['', ''],
    ['  ', ''],
    ['.', '.'],
    ['./', '.'],
    ['.cursor/rules/', '.cursor/rules'],
    ['./docs//rules', 'docs/rules'],
    ['a/../b', 'b'],
    ['a\\b', 'a/b'],
    ['a/..', '.'],
  ])('turns %j into %j', (path, want) => expect(cleanRelPath(path)).toBe(want));
});

describe('names', () => {
  it('takes the project off a project extra and leaves a top-level one alone', () => {
    expect(bareExtraName({ name: 'shop-web@cursor-rules', project: 'shop-web' })).toBe(
      'cursor-rules',
    );
    expect(bareExtraName({ name: 'rules' })).toBe('rules');
  });

  it('builds the name every extras call takes', () => {
    expect(fullExtraName('shop-web', 'instructions')).toBe('shop-web@instructions');
  });
});

describe('paths', () => {
  it('prefers the path from the project folder and falls back to the listed one', () => {
    expect(relPathOf({ path: '/work/shop-web/.cursor/rules', rel_path: '.cursor/rules' })).toBe(
      '.cursor/rules',
    );
    expect(relPathOf({ path: '/work/shop-web' })).toBe('/work/shop-web');
  });

  it('names where a target writes, with the file for a single-file extra', () => {
    expect(projectDest('shop-web', '.cursor/rules')).toBe('shop-web/.cursor/rules');
    expect(projectDest('shop-web', '.', 'AGENTS.md')).toBe('shop-web/AGENTS.md');
    expect(projectDest('shop-web', 'docs', 'AGENTS.md')).toBe('shop-web/docs/AGENTS.md');
  });

  it('points a directory extra at its own folder and a single file at the project folder', () => {
    expect(projectSourceHint('~/extras', 'shop-web', 'cursor-rules')).toBe(
      '~/extras/projects/shop-web/cursor-rules',
    );
    expect(projectSourceHint('~/extras', 'shop-web')).toBe('~/extras/projects/shop-web/');
  });
});

describe('groupActions', () => {
  it('offers the map, edit and remove for a top-level extra', () => {
    expect(groupActions({}, false)).toEqual(['map', 'sync', 'force', 'edit', 'remove']);
  });

  it('sends a project extra on the Extras page to its project', () => {
    expect(groupActions({ project: 'shop-web' }, false)).toEqual([
      'sync',
      'force',
      'editInProject',
    ]);
  });

  it('offers the map, edit and remove for a project extra on its own project page', () => {
    expect(groupActions({ project: 'shop-web' }, true)).toEqual([
      'map',
      'sync',
      'force',
      'edit',
      'remove',
    ]);
  });
});
