import { describe, expect, it } from 'vitest';
import type { Skill } from '../api/client';
import {
  canUninstall,
  groupByFolder,
  groupBySource,
  limitGroups,
  descendantCount,
  foldersAsItems,
  nestSkills,
  outermost,
  parentPath,
  sortSkills,
  sourceName,
  withAncestors,
} from './resourceGrouping';

const skill = (relPath: string, extra: Partial<Skill> = {}): Skill => ({
  name: relPath.split('/').pop()!,
  kind: 'skill',
  flatName: relPath.replace(/\//g, '__'),
  relPath,
  sourcePath: '',
  isInRepo: false,
  ...extra,
});

it('keeps the name of a linked local folder', () => {
  const linked = skill('_drafts/a', { linkName: '_drafts', linkTarget: '/tmp/drafts' });
  expect(sourceName(linked)).toBe('_drafts');
});

describe('sortSkills', () => {
  it('puts skills without an install date last when sorting by newest', () => {
    const sorted = sortSkills(
      [
        skill('undated'),
        skill('old', { installedAt: '2024-01-01T00:00:00Z' }),
        skill('new', { installedAt: '2025-01-01T00:00:00Z' }),
      ],
      'newest',
    );

    expect(sorted.map((s) => s.name)).toEqual(['new', 'old', 'undated']);
  });
});

describe('groupBySource', () => {
  it('orders tracked repos before local skills and keeps one group per repo', () => {
    const groups = groupBySource([
      skill('solo'),
      skill('_repo-b/x', { isInRepo: true, type: 'tracked' }),
      skill('_repo-a/y', { isInRepo: true, type: 'tracked' }),
      skill('_repo-a/z', { isInRepo: true, type: 'tracked' }),
    ]);

    expect(groups.map((g) => [g.key, g.items.length])).toEqual([
      ['_repo-a', 2],
      ['_repo-b', 1],
      ['local', 1],
    ]);
  });

  it('gives each unpacked plugin its own group, ahead of the other sources', () => {
    const groups = groupBySource([
      skill('solo'),
      skill('aws-cdk', { bundle: 'aws-core', type: 'github' }),
      skill('aws-s3', { bundle: 'aws-core', type: 'github' }),
      skill('gh-skill', { type: 'github' }),
    ]);

    expect(groups.map((g) => [g.key, g.bundle, g.items.length])).toEqual([
      ['bundle:aws-core', 'aws-core', 2],
      ['github', undefined, 1],
      ['local', undefined, 1],
    ]);
  });

  it('groups a repo installed with --into under its full repo path', () => {
    const repo = { isInRepo: true, type: 'tracked', repoPath: 'org/_repo' };
    const groups = groupBySource([
      skill('org/_repo/skills/x', repo),
      skill('org/_repo/skills/y', repo),
    ]);

    expect(groups.map((g) => [g.key, g.items.length])).toEqual([['org/_repo', 2]]);
  });

  it('splits skills installed from GitHub by repository, keeping a copy in a folder with its repo (#1201)', () => {
    const from = (repoKey: string) => ({ type: 'github', repoKey });
    const groups = groupBySource([
      skill('tdd', from('github.com/mattpocock/skills')),
      skill('matt-pocock/tdd', from('github.com/mattpocock/skills')),
      skill('react', from('github.com/vercel-labs/agent-skills')),
      skill('loose', { type: 'github' }),
      skill('solo'),
    ]);

    expect(groups.map((g) => [g.key, g.upstream, g.items.length])).toEqual([
      ['github', undefined, 1],
      ['up:github.com/mattpocock/skills', 'github.com/mattpocock/skills', 2],
      ['up:github.com/vercel-labs/agent-skills', 'github.com/vercel-labs/agent-skills', 1],
      ['local', undefined, 1],
    ]);
  });
});

describe('groupByFolder', () => {
  it('lists the root group first and keeps item order within a group', () => {
    const groups = groupByFolder([skill('work/b'), skill('root'), skill('work/a')]);

    expect(groups.map((g) => [g.key, g.items.map((s) => s.name)])).toEqual([
      ['', ['root']],
      ['work', ['b', 'a']],
    ]);
  });

  it('orders folders by the label each one shows', () => {
    const groups = groupByFolder([
      skill('work/a'),
      skill('_zeta/b'),
      skill('_beta/c', { isInRepo: true }),
    ]);

    expect(groups.map((g) => g.key)).toEqual(['_zeta', '_beta', 'work']);
  });
});

describe('parentPath', () => {
  it('keeps plain folder names distinct and formats only a tracked repo', () => {
    expect(
      [
        skill('_drafts/a'),
        skill('drafts/b'),
        skill('org/_repo/skills/c', { isInRepo: true, repoPath: 'org/_repo' }),
      ].map((s) => parentPath(s)),
    ).toEqual(['_drafts', 'drafts', 'org/_repo/skills']);
  });
});

describe('limitGroups', () => {
  it('cuts the last visible group and drops groups past the limit', () => {
    const groups = [
      { items: [skill('a'), skill('b')] },
      { items: [skill('c'), skill('d')] },
      { items: [skill('e')] },
    ];

    expect(limitGroups(groups, 3).map((g) => g.items.map((s) => s.name))).toEqual([
      ['a', 'b'],
      ['c'],
    ]);
  });

  it('does not charge collapsed groups against the limit', () => {
    const groups = [
      { key: 'x', items: [skill('a'), skill('b')] },
      { key: 'y', items: [skill('c'), skill('d')] },
    ];

    expect(
      limitGroups(groups, 1, (g) => g.key === 'x').map((g) => g.items.map((s) => s.name)),
    ).toEqual([['a', 'b'], ['c']]);
  });
});

describe('nestSkills', () => {
  const pack = [
    skill('visual-pack'),
    skill('visual-pack/skills/cover'),
    skill('visual-pack/skills/portrait'),
    skill('visual-pack/skills/portrait/skills/wardrobe'),
    skill('visual-pack-extra'),
  ];

  it('nests each skill under the nearest skill folder above it', () => {
    const { roots, children } = nestSkills(pack);

    expect([
      roots.map((s) => s.relPath),
      [...children].map(([k, v]) => [k, v.map((s) => s.name)]),
    ]).toEqual([
      ['visual-pack', 'visual-pack-extra'],
      [
        ['visual-pack', ['cover', 'portrait']],
        ['visual-pack__skills__portrait', ['wardrobe']],
      ],
    ]);
  });

  it('counts every descendant, not only direct children', () => {
    expect(descendantCount(pack[0], pack)).toBe(3);
  });

  it('drops a selected skill that a selected package already holds', () => {
    expect(outermost([pack[3], pack[0], pack[4]]).map((s) => s.name)).toEqual([
      'visual-pack',
      'visual-pack-extra',
    ]);
  });

  it('keeps the skills under a package that cannot take them along', () => {
    expect(outermost([pack[0], pack[1]], []).map((s) => s.name)).toEqual(['visual-pack', 'cover']);
  });

  it('brings back the packages that hold a match', () => {
    expect(withAncestors([pack[3]], pack).map((s) => s.name)).toEqual([
      'visual-pack',
      'portrait',
      'wardrobe',
    ]);
  });

  it('keeps a child top-level when its parent is not in the list', () => {
    expect(nestSkills(pack.slice(1)).roots.map((s) => s.name)).toEqual([
      'cover',
      'portrait',
      'visual-pack-extra',
    ]);
  });
});

describe('canUninstall', () => {
  it('refuses a skill an unpacked plugin owns', () => {
    expect(canUninstall({ ...skill('aws-cdk'), bundle: 'aws-core' })).toBe(false);
    expect(canUninstall(skill('plain'))).toBe(true);
  });
});

describe('foldersAsItems', () => {
  it('shows a folder install once, named by its path, in place of its skills', () => {
    const folderInstall = { path: 'tools/pack', source: 'github.com/o/r/pack', repoUrl: 'u' };
    const member = (name: string): Skill => ({
      name,
      kind: 'skill',
      flatName: `tools__pack__${name}`,
      relPath: `tools/pack/${name}`,
      sourcePath: '',
      isInRepo: false,
      folderInstall,
    });
    const other: Skill = { ...member('other'), relPath: 'other', folderInstall: undefined };

    const items = foldersAsItems([member('alpha'), other, member('beta')]);

    expect(items.map((s) => [s.name, s.relPath, s.source])).toEqual([
      ['other', 'other', undefined],
      ['pack', 'tools/pack', 'github.com/o/r/pack'],
    ]);
  });
});
