import { describe, expect, it } from 'vitest';
import type { ExtraDiffResult, ProjectList } from '../../api/client';
import type { HookChange, HookInventory } from '../../api/hooks';
import { inSegment, projectHealth, projectRows, syncBoxState, writeFolders } from './projectView';

const tools: ProjectList['tools'] = [
  { name: 'claude', skillsPath: '.claude/skills', agentsPath: '.claude/agents' },
  { name: 'codex', skillsPath: '.agents/skills', agentsPath: '' },
  { name: 'cursor', skillsPath: '.agents/skills', agentsPath: '.cursor/agents' },
];

describe('writeFolders', () => {
  it('writes a shared skills folder once', () => {
    expect(writeFolders(tools, ['claude', 'codex', 'cursor'], 'skill').folders).toEqual([
      { tools: ['claude'], path: '.claude/skills' },
      { tools: ['codex', 'cursor'], path: '.agents/skills' },
    ]);
  });

  it('sets apart the tools without a project agents folder', () => {
    expect(writeFolders(tools, ['claude', 'codex', 'cursor'], 'agent')).toEqual({
      folders: [
        { tools: ['claude'], path: '.claude/agents' },
        { tools: ['cursor'], path: '.cursor/agents' },
      ],
      none: ['codex'],
    });
  });
});

describe('inSegment', () => {
  it('counts every status but synced as skipped', () => {
    expect(
      ['synced', 'excluded', 'skill_target_mismatch'].map((s) => inSegment(s, 'skip')),
    ).toEqual([false, true, true]);
  });
});

describe('projectRows', () => {
  it('adds the folders only mcp.projects names, undeclared', () => {
    const list = {
      projects: [
        {
          root: '~/a',
          path: '/home/u/a',
          name: 'a',
          targets: ['claude'],
          skills: null,
          agents: null,
          groups: [],
          missing: false,
          hasOwnConfig: false,
        },
      ],
      convertible: [],
      tools,
    };
    const mcp = {
      source: { projects: { '/home/u/a': {}, '/home/u/work/b': {} } },
      projectConfigs: ['/home/u/work/b'],
    } as unknown as Parameters<typeof projectRows>[1];
    const rows = projectRows(list, mcp);
    expect(rows.map((p) => [p.name, p.declared, p.hasOwnConfig])).toEqual([
      ['a', true, false],
      ['b', false, true],
    ]);
  });
});

describe('projects and hooks', () => {
  const inventory = (projects: HookInventory['source']['projects'], changes: HookChange[] = []) =>
    ({
      source: { path: '', configPath: '', entries: {}, projects },
      projectConfigs: ['/home/u/work/b'],
      targets: [],
      paths: {},
      plan: { revision: 'r', fingerprint: 'fp', sourcePath: '', blocked: false, changes },
      previewError: '',
      backups: [],
      unmanaged: [],
    }) as HookInventory;
  const list = {
    projects: [
      {
        root: '~/a',
        path: '/home/u/a',
        name: 'a',
        targets: ['claude'],
        skills: null,
        agents: null,
        groups: [],
        missing: false,
        hasOwnConfig: false,
      },
    ],
    convertible: [],
    tools,
  };

  it('adds the folders only hooks.projects names, undeclared, with their own-config flag', () => {
    const rows = projectRows(list, undefined, inventory({ '/home/u/a': {}, '/home/u/work/b': {} }));
    expect(rows.map((p) => [p.name, p.declared, p.hasOwnConfig])).toEqual([
      ['a', true, false],
      ['b', false, true],
    ]);
  });

  it("counts a project's own hook changes and never another root's", () => {
    const hooks = inventory({ '/home/u/a': {}, '/home/u/z': {} }, [
      {
        target: 'codex',
        path: '/home/u/a/.codex/hooks.json',
        name: 'lint',
        root: '/home/u/a',
        action: 'add',
      },
      {
        target: 'codex',
        path: '/home/u/z/.codex/hooks.json',
        name: 'x',
        root: '/home/u/z',
        action: 'conflict',
      },
      { target: 'codex', path: '/home/.codex/hooks.json', name: 'g', action: 'add' },
    ]);
    const [a] = projectRows(list, undefined, hooks);
    expect(projectHealth(a, [], undefined, hooks)).toEqual({ state: 'pending', count: 1 });
  });

  it("counts a project's own extras, which make it more than idle", () => {
    const [a] = projectRows(
      {
        ...list,
        projects: list.projects.map((p) => ({
          ...p,
          extras: [{ name: 'instructions', source: '/x', targets: [p.path] }],
        })),
      },
      undefined,
      undefined,
    );
    const diff = (name: string, items: { action: string; file: string; reason: string }[]) => ({
      name,
      target: '/t',
      mode: 'merge',
      synced: items.length === 0,
      items,
    });

    expect(projectHealth(a, [], undefined, undefined, [diff('a@instructions', [])])).toEqual({
      state: 'synced',
      count: 0,
    });
    expect(
      projectHealth(a, [], undefined, undefined, [
        diff('a@instructions', [{ action: 'create', file: 'AGENTS.md', reason: 'missing' }]),
        diff('ab@instructions', [{ action: 'create', file: 'AGENTS.md', reason: 'missing' }]),
      ]),
    ).toEqual({ state: 'pending', count: 1 });
    // The API sends null instead of an empty list.
    const none = { ...diff('a@instructions', []), items: null } as unknown as ExtraDiffResult;
    expect(projectHealth(a, [], undefined, undefined, [none]).state).toBe('synced');
    // A folder in the file's place: only force, or not even force, replaces it.
    for (const reason of [
      'a folder is in its place',
      'a folder is in its place; move it out first',
    ])
      expect(
        projectHealth(a, [], undefined, undefined, [
          diff('a@instructions', [{ action: 'update', file: 'AGENTS.md', reason }]),
        ]),
      ).toEqual({ state: 'conflict', count: 1 });
  });

  it('reports a conflict in the projects hook files', () => {
    const hooks = inventory({ '/home/u/a': {} }, [
      { target: 'codex', path: '/p', name: 'lint', root: '/home/u/a', action: 'conflict' },
    ]);
    const [a] = projectRows(list, undefined, hooks);
    expect(projectHealth(a, [], undefined, hooks)).toEqual({ state: 'conflict', count: 1 });
  });

  it('does not call a project with a broken hook synced', () => {
    const hooks = {
      ...inventory({ '/home/u/a': {} }),
      plan: null,
      source: {
        ...inventory({ '/home/u/a': {} }).source,
        problems: [{ name: 'memory', project: '/home/u/a', message: 'x' }],
      },
    } as HookInventory;
    const [a] = projectRows(list, undefined, hooks);
    expect(projectHealth(a, [], undefined, hooks)).toEqual({ state: 'conflict', count: 1 });
  });

  it('does not call a project synced while a global hook holds every hooks sync', () => {
    const hooks = {
      ...inventory({ '/home/u/a': {} }),
      plan: null,
      source: {
        ...inventory({ '/home/u/a': {} }).source,
        problems: [{ name: 'memory', message: 'x' }],
      },
    } as HookInventory;
    const [a] = projectRows(list, undefined, hooks);
    expect(projectHealth(a, [], undefined, hooks).state).not.toBe('synced');
  });
});

describe('syncBoxState', () => {
  it('warns of a conflict rather than calling the project in sync', () => {
    expect(syncBoxState('conflict')).toEqual({ tone: 'warn', key: 'projects.state.conflict' });
  });

  it('says a missing folder is missing', () => {
    expect(syncBoxState('missing').key).toBe('projects.state.missing');
  });
});
