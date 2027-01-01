import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api, ApiError, type DiffTarget, type ListingChange, type Target } from '../../api/client';
import { hooksApi, type HookPlan } from '../../api/hooks';
import { mcpApi, type MCPPlan } from '../../api/mcp';
import {
  countChanges,
  countEdited,
  discardable,
  extraGroups,
  failureExplanation,
  forceFixes,
  groupByFolder,
  groupInSync,
  sharedTopFolder,
  HOOKS_CHANGED,
  hooksGroups,
  listingFailure,
  listingRows,
  MCP_CHANGED,
  mcpGroups,
  otherWarnings,
  projectLabels,
  pendingCount,
  reviewSyncConfig,
  receivesSkill,
  resourceGroups,
  runSync,
  shortSkillName,
  skippedHintKeys,
  syncItems,
  type SyncFailure,
} from './syncView';

vi.mock('../../api/client', async (load) => ({
  ...(await load<typeof import('../../api/client')>()),
  api: { sync: vi.fn(), syncExtras: vi.fn() },
}));
vi.mock('../../api/mcp', async (load) => ({
  ...(await load<typeof import('../../api/mcp')>()),
  mcpApi: { preview: vi.fn(), configure: vi.fn() },
}));
vi.mock('../../api/hooks', async (load) => ({
  ...(await load<typeof import('../../api/hooks')>()),
  hooksApi: { preview: vi.fn(), configure: vi.fn(), syncProject: vi.fn() },
}));

const target = (name: string, mode = 'merge') =>
  ({ name, mode, path: `/home/${name}/skills` }) as Target;
const diff: DiffTarget[] = [
  {
    target: 'claude',
    items: [
      { skill: 'pdf', action: 'link', reason: 'source only' },
      { skill: 'notes', action: 'skip', reason: 'local copy (sync --force to replace)' },
      { skill: 'scratch', action: 'local', reason: 'local only' },
      { skill: 'reviewer.md', action: 'link', reason: 'source only', kind: 'agent' },
    ],
  },
  { target: 'codex', items: [{ skill: 'scratch', action: 'local', reason: 'local only' }] },
];

describe('resourceGroups', () => {
  it.each([false, true])('keeps edited copies comparable with force=%s', (force) => {
    const rows = resourceGroups(
      [
        {
          target: 'codex',
          items: [
            {
              skill: 'one',
              action: 'skip',
              reason: 'edited copy or unverifiable contents (sync --force to replace)',
            },
            { skill: 'other', action: 'skip', reason: 'local copy (sync --force to replace)' },
          ],
        },
      ],
      [target('codex', 'copy')],
      new Set(['skill']),
      force,
    ).groups[0].rows;
    expect(rows[0]).toMatchObject({ diff: 'one', counts: force, edited: true });
    expect(rows[1].diff).toBeUndefined();
  });
  it.each([false, true])('only removes edited copies without a source with force=%s', (force) => {
    const rows = resourceGroups(
      [
        {
          target: 'codex',
          items: [
            {
              skill: 'one',
              action: 'skip',
              reason: 'edited copy or unverifiable contents (sync --force to remove)',
            },
          ],
        },
      ],
      [target('codex', 'copy')],
      new Set(['skill']),
      force,
    ).groups[0].rows;
    expect(rows[0]).toMatchObject({ icon: force ? 'remove' : 'kept', counts: force, edited: true });
  });
  it('counts the rename but keeps local edits unless force is selected', () => {
    const reason =
      'renamed from old (target naming changed), edited copy or unverifiable contents (sync --force to replace)';
    const row = (force: boolean) =>
      resourceGroups(
        [{ target: 'codex', items: [{ skill: 'new', action: 'update', reason }] }],
        [target('codex', 'copy')],
        new Set(['skill']),
        force,
      ).groups[0].rows[0];
    expect(row(false)).toMatchObject({ counts: true, edited: true, text: null, detail: reason });
    expect(row(true)).toMatchObject({ counts: true, edited: true, text: 'sync.row.forceReplace' });
  });
  it('offers the changes for each skill or agent copy whose content changed', () => {
    const groups = resourceGroups(
      [
        {
          target: 'codex',
          items: [
            { skill: 'pdf', action: 'update', reason: 'content changed' },
            { skill: 'docx', action: 'update', reason: 'renamed from doc (target naming changed)' },
            { skill: 'reviewer.md', action: 'update', reason: 'content changed', kind: 'agent' },
          ],
        },
      ],
      [{ ...target('codex', 'copy'), agentMode: 'copy' }],
      new Set(['skill', 'agent']),
      false,
    ).groups;
    expect(groups[0].rows.filter((r) => r.diff).map((r) => r.diff)).toEqual(['pdf', 'reviewer.md']);
  });
  it('shows selection warnings as read-only rows even with force', () => {
    const diffs: DiffTarget[] = [
      {
        target: 'claude',
        items: [
          {
            skill: '(skill selection)',
            action: 'skip',
            reason:
              'Target "claude": skipped ambiguous claude variant _repo/skills/claude/fix; use include/exclude or a target override to select one',
          },
        ],
      },
    ];
    const groups = resourceGroups(diffs, [target('claude')], new Set(['skill']), true).groups;
    expect([
      countChanges(groups),
      groups[0].rows[0].name,
      groups[0].rows[0].text,
      groups[0].rows[0].detail,
    ]).toEqual([0, '_repo/skills/claude/fix', 'sync.skipped.ambiguousVariant', undefined]);
  });
  it('shows an unreadable manifest as a problem force cannot fix', () => {
    const reason = 'failed to read manifest: permission denied';
    const diffs: DiffTarget[] = [
      { target: 'claude', items: [{ skill: '(sync manifest)', action: 'skip', reason }] },
    ];
    const { groups } = resourceGroups(diffs, [target('claude')], new Set(['skill']), true);
    const { text, detail, counts } = groups[0].rows[0];
    expect([text, detail, counts, countEdited(groups)]).toEqual([null, reason, false, 0]);
  });
  it('counts the skills of an empty source folder only when force removes them', () => {
    const reason = 'kept 2 skills from /src/nas, which is empty';
    const diffs: DiffTarget[] = [
      { target: 'claude', items: [{ skill: '(empty source folder)', action: 'skip', reason }] },
    ];
    const row = (force: boolean) => {
      const { groups } = resourceGroups(diffs, [target('claude')], new Set(['skill']), force);
      const { name, icon, text, counts } = groups[0].rows[0];
      return [name, icon, text, counts, countEdited(groups)];
    };
    expect([row(false), row(true)]).toEqual([
      ['nas', 'kept', 'sync.row.emptyFolder', false, 1],
      ['nas', 'remove', 'sync.row.forceEmptyFolder', true, 1],
    ]);
  });
  it('keeps the skills of an unreadable source folder with force too', () => {
    const reason = 'kept 2 skills from /src/nas, which cannot be read';
    const diffs: DiffTarget[] = [
      {
        target: 'claude',
        items: [{ skill: '(unreadable source folder)', action: 'skip', reason }],
      },
    ];
    const { groups } = resourceGroups(diffs, [target('claude')], new Set(['skill']), true);
    const { name, icon, text, detail, counts } = groups[0].rows[0];
    expect([name, icon, text, detail, counts, countEdited(groups)]).toEqual([
      'nas',
      'kept',
      'sync.row.unreadableFolder',
      reason,
      false,
      0,
    ]);
  });
  it('names the empty source folder of agents too', () => {
    const reason = 'kept 1 agent from /src/agents/nas, which is empty';
    const diffs: DiffTarget[] = [
      {
        target: 'claude',
        items: [{ skill: '(empty source folder)', action: 'skip', reason, kind: 'agent' }],
      },
    ];
    const { groups } = resourceGroups(diffs, [target('claude')], new Set(['agent']), true);
    const { part, name, text } = groups[0].rows[0];
    expect([part, name, text]).toEqual(['agent', 'nas', 'sync.row.forceEmptyFolder']);
  });
  it('counts kept local copies only when force is on', () => {
    const targets = [target('claude'), target('codex')];
    const all = new Set(['skill', 'agent'] as const);
    expect([
      countChanges(resourceGroups(diff, targets, all, false).groups),
      countChanges(resourceGroups(diff, targets, all, true).groups),
    ]).toEqual([2, 3]);
  });

  it('shows a kept legacy entry without counting it, even with force', () => {
    const kept: DiffTarget[] = [
      {
        target: 'claude',
        items: [
          {
            skill: 'bmad-ux',
            action: 'kept',
            reason: 'local folder; the skill stays at _bmad__ux',
          },
        ],
      },
    ];
    const groups = resourceGroups(
      kept,
      [target('claude', 'copy')],
      new Set(['skill'] as const),
      true,
    ).groups;
    expect([countChanges(groups), groups[0].rows[0].detail]).toEqual([
      0,
      'local folder; the skill stays at _bmad__ux',
    ]);
  });

  it('keeps targets apart when their kept entries sit at different old names', () => {
    const kept: DiffTarget[] = [
      {
        target: 'claude',
        items: [
          {
            skill: 'bmad-ux',
            action: 'kept',
            reason: 'local folder; the skill stays at _bmad__ux',
          },
        ],
      },
      {
        target: 'cursor',
        items: [
          { skill: 'bmad-ux', action: 'kept', reason: 'local folder; the skill stays at ux' },
        ],
      },
    ];
    const groups = resourceGroups(
      kept,
      [target('claude', 'copy'), target('cursor', 'copy')],
      new Set(['skill'] as const),
      false,
    ).groups;
    expect(syncItems(groups)).toHaveLength(2);
  });

  it('says a copy-mode copy in a merge target is replaced by a link', () => {
    const copied: DiffTarget[] = [
      {
        target: 'claude',
        items: [
          { skill: 'pdf', action: 'update', reason: 'copy mode copy (sync replaces with link)' },
        ],
      },
    ];
    expect(
      resourceGroups(copied, [target('claude')], new Set(['skill']), false).groups[0].rows[0].text,
    ).toBe('sync.row.copyToLink');
  });

  it('says an agents folder that left symlink mode gets a folder of its own, at its own path', () => {
    const [row] = resourceGroups(
      [
        {
          target: 'claude',
          items: [
            {
              skill: '(entire directory)',
              action: 'update',
              reason: 'still a link to the whole source folder',
              kind: 'agent',
            },
          ],
        },
      ],
      [{ ...target('claude'), agentPath: '/home/claude/agents' }],
      new Set(['agent']),
      false,
    ).groups[0].rows;
    expect([row.name, row.icon, row.text]).toEqual([
      '/home/claude/agents',
      'update',
      'sync.row.folderUnlink',
    ]);
  });

  it('says an agents folder waits for its link, or is kept because it holds local files', () => {
    const row = (action: string, reason: string) =>
      resourceGroups(
        [
          {
            target: 'claude',
            items: [{ skill: '(entire directory)', action, reason, kind: 'agent' }],
          },
        ],
        [{ ...target('claude'), agentPath: '/home/claude/agents' }],
        new Set(['agent']),
        false,
      ).groups[0].rows[0];
    expect(row('link', 'still a folder of its own, not a link to the source')).toMatchObject({
      name: '/home/claude/agents',
      text: 'sync.row.folder',
      counts: true,
    });
    expect(row('skip', 'local copy (sync --force to replace)')).toMatchObject({
      name: '/home/claude/agents',
      text: 'sync.row.kept',
      counts: false,
    });
    expect(row('skip', 'link that leads elsewhere (sync agents --force to replace)')).toMatchObject(
      {
        name: '/home/claude/agents',
        text: 'sync.row.linkedElsewhere',
        counts: false,
      },
    );
  });

  it('says a kept link leads elsewhere, not that it was edited', () => {
    const row = (force: boolean) =>
      resourceGroups(
        [
          {
            target: 'claude',
            items: [
              {
                skill: 'tutor.md',
                action: 'skip',
                reason: 'link that leads elsewhere (sync agents --force to replace)',
                kind: 'agent',
              },
            ],
          },
        ],
        [target('claude')],
        new Set(['agent']),
        force,
      ).groups[0].rows[0];
    expect(row(false)).toMatchObject({ text: 'sync.row.linkedElsewhere', counts: false });
    expect(row(true)).toMatchObject({ text: 'sync.row.forceRelink', counts: true });
  });

  it('treats a target with only local items as in sync', () => {
    expect(
      resourceGroups(diff, [target('claude'), target('codex')], new Set(['skill', 'agent']), false)
        .inSync,
    ).toEqual(['codex']);
  });

  it('says an ignored skill is pruned because it is ignored', () => {
    const pruned: DiffTarget[] = [
      {
        target: 'claude',
        items: [{ skill: 'team__drafts', action: 'prune', reason: 'orphan symlink' }],
      },
    ];
    expect(
      resourceGroups(pruned, [target('claude')], new Set(['skill']), false, {
        skill: ['team/drafts'],
      }).groups[0].rows[0].text,
    ).toBe('sync.row.pruneIgnored');
  });

  it('says a folder is in the place of an agent, also with force', () => {
    const blocked: DiffTarget[] = [
      {
        target: 'claude',
        items: [
          {
            skill: 'a.md',
            kind: 'agent',
            action: 'skip',
            reason: 'a folder is in its place; move it out first',
          },
        ],
      },
    ];
    for (const force of [false, true])
      expect(
        resourceGroups(blocked, [target('claude')], new Set(['agent']), force).groups[0].rows[0],
      ).toMatchObject({ icon: 'kept', text: 'sync.row.extraFolderInPlace', counts: false });
  });

  it('leaves out agents when only skills are included', () => {
    const { groups } = resourceGroups(diff, [target('claude')], new Set(['skill']), false);
    expect(groups[0].rows.map((r) => r.name)).toEqual(['pdf', 'notes']);
  });
});

describe('syncItems', () => {
  it('lists a change shared by several targets once, naming each target', () => {
    const same: DiffTarget[] = ['claude', 'codex', 'cursor'].map((name) => ({
      target: name,
      items: [{ skill: name === 'cursor' ? 'other' : 'pdf', action: 'link', reason: 'new' }],
    }));
    const { groups } = resourceGroups(
      same,
      ['claude', 'codex', 'cursor'].map((n) => target(n)),
      new Set(['skill']),
      false,
    );
    expect(syncItems(groups).map((i) => [i.row.name, i.targets])).toEqual([
      ['pdf', ['claude', 'codex']],
      ['other', ['cursor']],
    ]);
  });
  it('keeps a copy whose changes can be shown apart from one re-copied for another reason', () => {
    const { groups } = resourceGroups(
      [
        { target: 'codex', items: [{ skill: 'pdf', action: 'update', reason: 'content changed' }] },
        {
          target: 'cursor',
          items: [{ skill: 'pdf', action: 'update', reason: 'cannot compute checksum' }],
        },
      ],
      [target('codex', 'copy'), target('cursor', 'copy')],
      new Set(['skill']),
      false,
    );
    expect(syncItems(groups).map((i) => i.targets)).toEqual([['codex'], ['cursor']]);
  });
  it('lists a new skill once whether a target links or copies it', () => {
    const fresh: DiffTarget[] = ['claude', 'cursor'].map((name) => ({
      target: name,
      items: [{ skill: 'pdf', action: 'link', reason: 'new' }],
    }));
    const { groups } = resourceGroups(
      fresh,
      [target('claude'), target('cursor', 'copy')],
      new Set(['skill']),
      false,
    );
    expect(syncItems(groups).map((i) => i.targets)).toEqual([['claude', 'cursor']]);
  });
  it('keeps the same file name in two extras apart', () => {
    const groups = extraGroups(
      ['rules', 'team'].map((name) => ({
        name,
        target: `/home/me/${name}`,
        mode: 'copy',
        synced: false,
        items: [{ file: 'a.md', action: 'create', reason: 'new' }],
      })),
      false,
    );
    expect(syncItems(groups)).toHaveLength(2);
  });
});

describe('shortSkillName', () => {
  it('drops the ids of a synced plugin skill', () => {
    expect(shortSkillName('synced__0a1b2c__pdf')).toBe('synced__…__pdf');
  });
});

describe('discardable', () => {
  const skill = (flatName: string) =>
    ({
      name: flatName,
      kind: 'skill',
      flatName,
      relPath: flatName,
      sourcePath: '',
      isInRepo: false,
    }) as const;
  const newRows: DiffTarget[] = [
    {
      target: 'claude',
      items: [
        { skill: 'fresh', action: 'link', reason: 'new' },
        { skill: 'old', action: 'link', reason: 'new' },
        { skill: 'handmade', action: 'link', reason: 'new' },
        { skill: 'gone', action: 'link', reason: 'missing in target' },
      ],
    },
  ];

  it('keeps skills already synced to another target and ones to copy again', () => {
    const { groups } = resourceGroups(newRows, [target('claude')], new Set(['skill']), false);
    const skills = ['fresh', 'old', 'handmade', 'gone'].map((n) => skill(n));
    const expected = (name: string) => (name === 'old' ? ['claude', 'codex'] : ['claude']);
    expect(discardable(groups, skills, expected).map((s) => s.flatName)).toEqual([
      'fresh',
      'handmade',
    ]);
  });

  it('leaves a tracked repo alone when only some of its skills are new', () => {
    // Uninstalling a tracked repo takes all of it, so one new skill must not trash synced siblings.
    const rows: DiffTarget[] = [
      {
        target: 'claude',
        items: [
          { skill: '_team__new', action: 'link', reason: 'new' },
          { skill: '_solo__a', action: 'link', reason: 'new' },
          { skill: '_solo__b', action: 'link', reason: 'new' },
        ],
      },
    ];
    const { groups } = resourceGroups(rows, [target('claude')], new Set(['skill']), false);
    const inRepo = (flatName: string, repoPath: string) => ({
      ...skill(flatName),
      isInRepo: true,
      repoPath,
    });
    const skills = [
      inRepo('_team__new', '_team'),
      inRepo('_team__old', '_team'),
      inRepo('_solo__a', '_solo'),
      inRepo('_solo__b', '_solo'),
    ];
    expect(discardable(groups, skills, () => ['claude']).map((s) => s.flatName)).toEqual([
      '_solo__a',
      '_solo__b',
    ]);
  });
});

describe('extraGroups', () => {
  it('keeps files edited in the target unless force is on', () => {
    const extras = [
      {
        name: 'rules',
        target: '/home/rules',
        mode: 'merge',
        items: [
          { action: 'create', file: 'a.md', reason: 'missing in target' },
          { action: 'update', file: 'b.md', reason: 'not a symlink' },
        ],
      },
    ] as Parameters<typeof extraGroups>[0];
    expect([
      countChanges(extraGroups(extras, false)),
      countChanges(extraGroups(extras, true)),
      countEdited(extraGroups(extras, false)),
    ]).toEqual([1, 2, 1]);
  });

  it('offers the changes for each file that differs from the source', () => {
    const extras = [
      {
        name: 'rules',
        target: '/home/rules',
        mode: 'copy',
        items: [
          { action: 'create', file: 'a.md', reason: 'missing in target' },
          { action: 'update', file: 'b.md', reason: 'content differs' },
          { action: 'update', file: 'CLAUDE.md', reason: 'drift' },
        ],
      },
    ] as Parameters<typeof extraGroups>[0];
    expect(extraGroups(extras, false)[0].rows.map((r) => r.diff)).toEqual([
      undefined,
      'b.md',
      'CLAUDE.md',
    ]);
  });

  it('keeps a copy that cannot be compared, with no file to compare', () => {
    const extras = [
      {
        name: 'rules',
        target: '/home/rules',
        mode: 'copy',
        items: [{ action: 'update', file: 'a.md', reason: 'cannot compare contents' }],
      },
    ] as Parameters<typeof extraGroups>[0];
    const [row] = extraGroups(extras, false)[0].rows;
    expect([row.text, row.edited, row.diff]).toEqual(['sync.row.kept', true, undefined]);
  });

  it('keeps a symlink-mode folder linked elsewhere or replaced by a real one, with no file to compare', () => {
    const extras = ['linked elsewhere', 'not a symlink'].map((reason, n) => ({
      name: `e${n}`,
      target: `/home/e${n}`,
      mode: 'symlink',
      items: [{ action: 'update', file: `e${n}`, reason }],
    })) as Parameters<typeof extraGroups>[0];
    const rows = extraGroups(extras, false).map((g) => g.rows[0]);
    expect(rows.map((r) => [r.text, r.edited, r.diff])).toEqual([
      ['sync.row.linkedElsewhere', true, undefined],
      ['sync.row.kept', true, undefined],
    ]);
  });

  it.each([
    [false, 'sync.row.linkedElsewhere', 0],
    [true, 'sync.row.forceRelink', 1],
  ])("keeps a file's link that leads elsewhere unless force (%s) is on", (force, text, changes) => {
    const extras = [
      {
        name: 'rules',
        target: '/home/rules',
        mode: 'merge',
        items: [
          {
            action: 'update',
            file: 'a.md',
            reason: 'link that leads elsewhere (sync extras --force to replace)',
          },
        ],
      },
    ] as Parameters<typeof extraGroups>[0];
    const groups = extraGroups(extras, force);
    expect([groups[0].rows[0].text, groups[0].rows[0].diff, countChanges(groups)]).toEqual([
      text,
      undefined,
      changes,
    ]);
  });

  it('says a folder that left symlink mode gets a folder of its own', () => {
    const extras = [
      {
        name: 'rules',
        target: '/home/rules',
        mode: 'merge',
        items: [
          { action: 'update', file: 'rules', reason: 'still a link to the whole source folder' },
        ],
      },
    ] as Parameters<typeof extraGroups>[0];
    expect(extraGroups(extras, false)[0].rows[0].text).toBe('sync.row.folderUnlink');
  });

  it("refuses a folder holding the user's own files, whatever force says", () => {
    const extras = [
      {
        name: 'rules',
        target: '/home/rules',
        mode: 'symlink',
        items: [
          { action: 'update', file: 'rules', reason: 'holds files skillshare did not place' },
        ],
      },
    ] as Parameters<typeof extraGroups>[0];
    expect(
      [false, true].map((force) => {
        const groups = extraGroups(extras, force);
        return [
          groups[0].rows[0].text,
          groups[0].rows[0].icon,
          countChanges(groups),
          countEdited(groups),
        ];
      }),
    ).toEqual([
      ['sync.row.extraHoldsOwnFiles', 'kept', 0, 0],
      ['sync.row.extraHoldsOwnFiles', 'kept', 0, 0],
    ]);
  });

  it('lists what sync removes, and what only force removes', () => {
    const kept = 'kept 1 file from /s/rules/nas, which is empty: if its drive is not connected';
    const gone = 'kept 1 file from /old/rules, which no longer exists: if this project was moved';
    const extras = [
      {
        name: 'rules',
        target: '/home/rules',
        mode: 'merge',
        items: [
          { action: 'prune', file: 'gone.md', reason: 'orphaned file' },
          { action: 'prune', file: 'out.md', reason: 'still in source, but no longer goes here' },
          { action: 'skip', file: '(empty source folder)', reason: kept },
          { action: 'skip', file: '(missing source folder)', reason: gone },
        ],
      },
    ] as Parameters<typeof extraGroups>[0];
    const rows = (force: boolean) =>
      extraGroups(extras, force)[0].rows.map((r) => [r.name, r.icon, r.text, r.counts]);
    expect(rows(false)).toEqual([
      ['gone.md', 'remove', 'sync.row.prune', true],
      ['out.md', 'remove', 'sync.row.pruneLeftOut', true],
      ['nas', 'kept', 'sync.row.emptyFolder', false],
      ['rules', 'kept', 'sync.row.missingFolder', false],
    ]);
    expect(rows(true)[2]).toEqual(['nas', 'remove', 'sync.row.forceEmptyFolder', true]);
    expect(rows(true)[3]).toEqual(['rules', 'remove', 'sync.row.forceMissingFolder', true]);
  });

  it.each([
    ['outdated copy made by sync', ['sync.row.extraUpdate', 1], ['sync.row.extraUpdate', 1]],
    ['a folder is in its place', ['sync.row.extraFolderInPlace', 0], ['sync.row.extraUpdate', 1]],
    [
      'a folder is in its place; move it out first',
      ['sync.row.extraFolderInPlace', 0],
      ['sync.row.extraFolderInPlace', 0],
    ],
    [
      'overlaps its own source; use a different source or target folder',
      ['sync.row.extraOwnSource', 0],
      ['sync.row.extraOwnSource', 0],
    ],
  ])('counts "%s" only when force writes the file', (reason, plain, forced) => {
    const extras = [
      {
        name: 'rules',
        target: '/home/rules',
        mode: 'copy',
        items: [{ action: 'update', file: 'a.md', reason }],
      },
    ] as Parameters<typeof extraGroups>[0];
    expect(
      [false, true].map((force) => {
        const groups = extraGroups(extras, force);
        return [groups[0].rows[0].text, countChanges(groups)];
      }),
    ).toEqual([plain, forced]);
  });

  it('offers no changes where sync writes no file: a wrong link, a block edited by hand', () => {
    const extras = [
      { mode: 'symlink', reason: 'drift' },
      { mode: 'append', reason: 'modified' },
    ].map((e, n) => ({
      name: `e${n}`,
      target: `/home/e${n}`,
      mode: e.mode,
      items: [{ action: 'update', file: 'CLAUDE.md', reason: e.reason }],
    })) as Parameters<typeof extraGroups>[0];
    expect(extraGroups(extras, false).map((g) => g.rows[0].diff)).toEqual([undefined, undefined]);
  });
});

describe('config file changes', () => {
  it('offers them for a file sync writes, not for conflicts or Git hooks', () => {
    const change = (target: string, action: string) => ({
      target,
      path: `/home/u/${target}.json`,
      name: 'x',
      action,
    });
    const mcp = mcpGroups({
      revision: 'r',
      sourcePath: '',
      blocked: true,
      changes: [change('claude', 'add'), change('cursor', 'conflict')],
    } as MCPPlan);
    const hooks = hooksGroups({
      revision: 'r',
      fingerprint: 'fp',
      sourcePath: '',
      blocked: false,
      changes: [change('codex', 'update'), change('git', 'add')],
    } as HookPlan);
    expect([...mcp, ...hooks].map((g) => g.diffs)).toEqual([true, false, true, false]);
  });
});

describe('hooksGroups', () => {
  it('makes one group per native file and names the project a file belongs to', () => {
    const plan: HookPlan = {
      revision: 'r',
      fingerprint: 'fp',
      sourcePath: '',
      blocked: false,
      changes: [
        { target: 'codex', path: '/home/me/.codex/hooks.json', name: 'lint', action: 'add' },
        {
          target: 'codex',
          path: '/work/app/.codex/hooks.json',
          name: 'fmt',
          root: '/work/app',
          action: 'conflict',
          message: 'not owned',
        },
        { target: 'codex', path: '/home/me/.codex/hooks.json', name: 'same', action: 'unchanged' },
      ],
    };
    const groups = hooksGroups(plan);
    expect(groups.map((g) => [g.path, g.project, g.rows.map((r) => r.name)])).toEqual([
      ['/home/me/.codex/hooks.json', undefined, ['lint']],
      ['/work/app/.codex/hooks.json', '/work/app', ['fmt']],
    ]);
    expect(countChanges(groups)).toBe(1);
  });
});

describe('pendingCount', () => {
  it('counts hook changes unless the hooks plan is blocked', () => {
    const changes = [{ target: 'codex', path: '/h.json', name: 'lint', action: 'add' }];
    expect(
      pendingCount(diff, [target('claude'), target('codex')], [], null, {
        revision: 'r',
        fingerprint: 'fp',
        sourcePath: '',
        blocked: false,
        changes,
      }),
    ).toBe(3);
    expect(
      pendingCount(diff, [target('claude'), target('codex')], [], null, {
        revision: 'r',
        fingerprint: 'fp',
        sourcePath: '',
        blocked: true,
        changes,
      }),
    ).toBe(2);
  });

  it('counts a skill synced to several targets once', () => {
    const both: DiffTarget[] = ['claude', 'codex'].map((name) => ({
      target: name,
      items: [{ skill: 'pdf', action: 'link', reason: 'new' }],
    }));
    expect(pendingCount(both, [target('claude'), target('codex')], [], null)).toBe(1);
  });

  it('leaves out kept copies and a blocked MCP plan', () => {
    const plan = {
      blocked: true,
      changes: [{ target: 'claude', path: '/claude.json', name: 'docs', action: 'add' }],
    } as unknown as MCPPlan;
    expect(pendingCount(diff, [target('claude'), target('codex')], [], plan)).toBe(2);
  });
});

describe('runSync', () => {
  const change = { target: 'claude', path: '/claude.json', name: 'docs', action: 'add' };
  const plan: MCPPlan = {
    revision: 'before',
    sourcePath: '/config.yaml',
    blocked: false,
    changes: [change],
  };
  const run = { resources: 'both' as const, extras: true, mcp: plan, force: false };

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(mcpApi.configure).mockResolvedValue({ applied: [], backupIds: [] });
    vi.mocked(api.sync).mockResolvedValue({
      results: [],
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
    });
    vi.mocked(api.syncExtras).mockResolvedValue({ extras: [] });
  });

  it('writes nothing when the MCP plan changed since it was reviewed', async () => {
    vi.mocked(mcpApi.preview).mockResolvedValueOnce({
      ...plan,
      changes: [{ ...change, action: 'update' }],
    });
    await expect(runSync(run)).rejects.toThrow(MCP_CHANGED);
    expect(api.sync).not.toHaveBeenCalled();
  });

  it('applies MCP with the fresh revision when only the revision moved', async () => {
    vi.mocked(mcpApi.preview)
      .mockResolvedValueOnce({
        ...plan,
        revision: 'mid',
        changes: [change, { ...change, name: 'other', action: 'unchanged' }],
      })
      .mockResolvedValueOnce({ ...plan, revision: 'after' });
    await runSync(run);
    expect(mcpApi.configure).toHaveBeenCalledWith({}, 'after', true);
  });

  it('reports a failed extras target and still applies MCP', async () => {
    vi.mocked(mcpApi.preview).mockResolvedValue(plan);
    vi.mocked(api.syncExtras).mockResolvedValueOnce({
      extras: [
        {
          name: 'rules',
          targets: [
            {
              target: 'claude',
              mode: 'merge',
              synced: 0,
              skipped: 0,
              pruned: 0,
              error: 'permission denied',
            },
            { target: 'codex', mode: 'merge', synced: 1, skipped: 0, pruned: 0 },
          ],
        },
      ],
    });
    const { failures } = await runSync(run);
    expect(failures).toEqual([
      { target: 'claude', part: 'extra', extra: 'rules', error: 'permission denied' },
    ]);
    expect(mcpApi.configure).toHaveBeenCalled();
  });

  it('returns the warnings of extras with their target', async () => {
    const warnings = ['kept 1 file from /src/rules, which is empty'];
    const result = { mode: 'merge', synced: 0, skipped: 0, pruned: 0, warnings };
    vi.mocked(api.syncExtras).mockResolvedValueOnce({
      extras: [
        {
          name: 'rules',
          targets: [
            { target: 'claude', ...result },
            { target: 'codex', ...result },
          ],
        },
      ],
    });
    expect((await runSync({ ...run, mcp: null })).extraWarnings).toEqual([
      'rules → claude: kept 1 file from /src/rules, which is empty',
      'rules → codex: kept 1 file from /src/rules, which is empty',
    ]);
  });

  it('reports the targets the server failed to sync', async () => {
    vi.mocked(mcpApi.preview).mockResolvedValue(plan);
    vi.mocked(api.sync).mockResolvedValueOnce({
      results: [],
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
      failed: [
        {
          target: 'codex',
          part: 'skill',
          error: 'conflict - symlink points to /x',
          message: 'codex: sync failed: conflict - symlink points to /x',
          conflict: true,
        },
        {
          target: 'claude',
          part: 'skill',
          error: 'local edits would be lost: notes/SKILL.md',
          message: 'claude: sync failed: local edits would be lost: notes/SKILL.md',
          local_edits: true,
        },
        {
          target: 'cursor',
          part: 'skill',
          error: 'links to other folders cannot move into the source: elsewhere',
          message:
            'cursor: sync failed: links to other folders cannot move into the source: elsewhere',
        },
      ],
    });
    const { failures } = await runSync(run);
    expect(failures.map((f) => [f.target, f.error, forceFixes(f)])).toEqual([
      ['codex', 'conflict - symlink points to /x', true],
      ['claude', 'local edits would be lost: notes/SKILL.md', true],
      ['cursor', 'links to other folders cannot move into the source: elsewhere', false],
    ]);
  });

  it('stops before MCP when its changes differ after syncing resources', async () => {
    vi.mocked(mcpApi.preview)
      .mockResolvedValueOnce(plan)
      .mockResolvedValueOnce({
        ...plan,
        revision: 'after',
        changes: [{ ...change, action: 'remove' }],
      });
    await expect(runSync(run)).rejects.toThrow(MCP_CHANGED);
    expect(mcpApi.configure).not.toHaveBeenCalled();
  });
});

describe('mcpGroups', () => {
  const plan = {
    revision: 'r',
    fingerprint: 'fp',
    sourcePath: '',
    blocked: false,
    changes: [
      {
        target: 'claude',
        path: '/home/u/.claude.json',
        name: 'context7',
        root: '/work/app',
        switch: true,
        action: 'remove',
      },
      {
        target: 'opencode',
        path: '/work/app/opencode.json',
        name: 'context7',
        root: '/work/app',
        switch: true,
        action: 'add',
      },
      {
        target: 'opencode',
        path: '/work/app/opencode.json',
        name: 'own',
        root: '/work/app',
        action: 'add',
      },
    ],
  };

  it('says a switch-only entry turns the server off or back on in the project', () => {
    expect(mcpGroups(plan).flatMap((g) => g.rows.map((r) => r.text))).toEqual([
      'sync.row.mcp.switch.remove',
      'sync.row.mcp.switch.add',
      'sync.row.mcp.add',
    ]);
  });

  it("names the project on Claude's off list, which sits in the global file", () => {
    expect(mcpGroups(plan).map((g) => g.project)).toEqual(['/work/app', undefined]);
  });

  // Issue #303: taking over an entry the Agent already has is a change Sync applies.
  it('counts taking over an existing entry as a change', () => {
    const adopt = {
      ...plan,
      changes: [
        { target: 'claude', path: '/home/u/.claude.json', name: 'mcp-test', action: 'adopt' },
      ],
    };
    expect(countChanges(mcpGroups(adopt))).toBe(1);
  });
});

describe('groupInSync', () => {
  it('keeps global targets apart and lists each project with its tools', () => {
    expect(
      groupInSync([
        'api-server@claude',
        'api-server@opencode',
        'claude',
        'shop-web@cursor',
        'universal',
      ]),
    ).toEqual({
      global: ['claude', 'universal'],
      projects: [
        { project: 'api-server', tools: ['claude', 'opencode'] },
        { project: 'shop-web', tools: ['cursor'] },
      ],
    });
  });
});

describe('groupByFolder', () => {
  it('writes a shared folder once', () => {
    expect(groupByFolder(['security/a', 'security/b', 'top'])).toEqual([
      { folder: 'security/', items: ['a', 'b'] },
      { folder: '', items: ['top'] },
    ]);
  });
});

describe('sharedTopFolder', () => {
  it('names the top folder every ignored name sits in', () => {
    expect(sharedTopFolder(['pack/skills/a', 'pack/skills/b', 'pack/c'])).toBe('pack');
  });

  it('names none when the names do not share one', () => {
    expect(sharedTopFolder(['pack/a', 'other/b', 'top'])).toBe('');
  });
});

describe('otherWarnings', () => {
  it('leaves out warnings that a failed target already reports', () => {
    const res = {
      results: [],
      ignored_count: 0,
      ignored_skills: [],
      ignore_root: '',
      ignore_repos: [],
      warnings: ['codex: sync failed: denied', 'backup skipped'],
      failed: [
        {
          target: 'codex',
          part: 'skill' as const,
          error: 'denied',
          message: 'codex: sync failed: denied',
        },
      ],
    };
    expect(otherWarnings(res)).toEqual(['backup skipped']);
  });
});

describe('failureExplanation', () => {
  const failure = (error: string, extra: Partial<SyncFailure> = {}): SyncFailure => ({
    target: 'codex',
    part: 'skill',
    error,
    ...extra,
  });

  it.each([
    [
      'symlink conflict',
      failure('conflict - symlink points to /x (use --force to override)', { conflict: true }),
      'sync.result.why.conflict',
    ],
    [
      'permission denied',
      failure('mkdir /home/me/.codex/skills: permission denied'),
      'sync.result.why.permission',
    ],
    [
      'read-only file system',
      failure('open /mnt/skills/a: read-only file system'),
      'sync.result.why.readOnly',
    ],
    [
      'not a directory',
      failure('mkdir /home/me/.codex/skills: not a directory'),
      'sync.result.why.notDir',
    ],
    [
      'no such file or directory',
      failure('lstat /home/me/.codex: no such file or directory'),
      'sync.result.why.missing',
    ],
    [
      'Windows access denial',
      failure('mkdir C:\\Users\\me\\.codex\\skills: Access is denied.'),
      'sync.result.why.permission',
    ],
    [
      'Windows missing path',
      failure('open C:\\x: The system cannot find the path specified.'),
      'sync.result.why.missing',
    ],
    [
      'invalid target settings',
      failure('unknown mode "mirror"', { part: 'config' }),
      'sync.result.why.config',
    ],
  ])('explains a %s', (_, f, key) => {
    expect(failureExplanation(f)).toBe(key);
  });

  it('leaves an unknown error unexplained', () => {
    expect(failureExplanation(failure('disk quota exceeded'))).toBeNull();
  });

  it('does not blame the target for a file in place of the source folder', () => {
    expect(failureExplanation(failure('agents source is not a directory: /s/agents'))).toBeNull();
  });

  describe('hooks', () => {
    const hookChange = { target: 'codex', path: '/h.json', name: 'lint', action: 'add' };
    const hooks: HookPlan = {
      revision: 'h1',
      fingerprint: 'fp',
      sourcePath: '',
      blocked: false,
      changes: [hookChange],
    };

    beforeEach(() => vi.clearAllMocks());

    it('shows a scoped conflict but only submits/counts the unblocked project', () => {
      const plan = {
        ...hooks,
        blocked: true,
        changes: [
          { ...hookChange, root: '/a', action: 'conflict' },
          { ...hookChange, root: '/b' },
        ],
      };
      const a = reviewSyncConfig(null, plan, '/a'),
        b = reviewSyncConfig(null, plan, '/b');
      expect(a.hookRows).toHaveLength(1);
      expect([a.count, a.run.hooks]).toEqual([0, null]);
      expect([b.count, b.run.hooks]).toEqual([1, plan]);
    });

    it('counts a global migration even without file rows', () => {
      const plan: MCPPlan = {
        revision: 'r',
        sourcePath: '',
        blocked: false,
        changes: [],
        migrates: true,
      };
      const reviewed = reviewSyncConfig(plan, null);
      expect([reviewed.count, reviewed.run.mcp]).toEqual([1, plan]);
    });

    it('applies the fresh revision of a reviewed hooks plan, after checking it is unchanged', async () => {
      vi.mocked(hooksApi.preview).mockResolvedValue({ ...hooks, revision: 'h2' });
      vi.mocked(hooksApi.configure).mockResolvedValue({ applied: [], backupIds: [] });
      await runSync({ resources: null, extras: false, mcp: null, hooks, force: false });
      expect(hooksApi.configure).toHaveBeenCalledWith({}, 'h2', true);
    });

    it('returns what the hooks sync warned about', async () => {
      vi.mocked(hooksApi.preview).mockResolvedValue(hooks);
      vi.mocked(hooksApi.configure).mockResolvedValue({
        plan: { ...hooks, warnings: ['trust again'] },
        applied: [],
        backupIds: [],
      });
      const run = { resources: null, extras: false, mcp: null, hooks, force: false } as const;
      expect((await runSync(run)).hookWarnings).toEqual(['trust again']);
    });

    it('applies nothing when the hooks plan moved since it was reviewed', async () => {
      vi.mocked(hooksApi.preview).mockResolvedValue({
        ...hooks,
        changes: [{ ...hookChange, action: 'update' }],
      });
      await expect(
        runSync({ resources: 'both', extras: false, mcp: null, hooks, force: false }),
      ).rejects.toThrow(HOOKS_CHANGED);
      expect(api.sync).not.toHaveBeenCalled();
      expect(hooksApi.configure).not.toHaveBeenCalled();
    });

    it('refuses a same-shaped plan whose content fingerprint differs, before any resource is written', async () => {
      vi.mocked(hooksApi.preview).mockResolvedValue({ ...hooks, fingerprint: 'other-command' });
      await expect(
        runSync({ resources: 'both', extras: false, mcp: null, hooks, force: false }),
      ).rejects.toThrow(HOOKS_CHANGED);
      expect(api.sync).not.toHaveBeenCalled();
      expect(hooksApi.configure).not.toHaveBeenCalled();
    });

    it('refuses hooks when the fingerprint changes during the run, after the resources were synced', async () => {
      vi.mocked(api.sync).mockResolvedValue({ results: [], failed: [] } as never);
      vi.mocked(hooksApi.preview)
        .mockResolvedValueOnce({ ...hooks, revision: 'h2' })
        .mockResolvedValueOnce({ ...hooks, revision: 'h3', fingerprint: 'edited-mid-run' });
      await expect(
        runSync({ resources: 'both', extras: false, mcp: null, hooks, force: false }),
      ).rejects.toThrow(HOOKS_CHANGED);
      expect(api.sync).toHaveBeenCalledTimes(1);
      expect(hooksApi.configure).not.toHaveBeenCalled();
    });

    it("syncs one project's root and ignores the other roots' changes", async () => {
      const reviewed: HookPlan = { ...hooks, changes: [{ ...hookChange, root: '/work/app' }] };
      vi.mocked(hooksApi.preview).mockResolvedValue({
        ...reviewed,
        revision: 'h3',
        changes: [...reviewed.changes, { ...hookChange, name: 'other', root: '/work/other' }],
      });
      vi.mocked(hooksApi.syncProject).mockResolvedValue({ applied: [], backupIds: [] });
      await runSync({
        resources: null,
        extras: false,
        mcp: null,
        hooks: reviewed,
        force: false,
        project: { root: '~/work/app', path: '/work/app' },
      });
      expect(hooksApi.syncProject).toHaveBeenCalledWith('/work/app', 'h3');
      expect(hooksApi.configure).not.toHaveBeenCalled();
    });

    it('refuses a project whose root now has a conflict', async () => {
      const reviewed: HookPlan = { ...hooks, changes: [{ ...hookChange, root: '/work/app' }] };
      vi.mocked(hooksApi.preview).mockResolvedValue({
        ...reviewed,
        changes: [{ ...hookChange, root: '/work/app', action: 'conflict' }],
      });
      await expect(
        runSync({
          resources: null,
          extras: false,
          mcp: null,
          hooks: reviewed,
          force: false,
          project: { root: '~/work/app', path: '/work/app' },
        }),
      ).rejects.toThrow(HOOKS_CHANGED);
    });
  });
});

describe('skippedHintKeys', () => {
  it.each([
    [{ skippedCount: 2 }, ['sync.skipped.hintSelection']],
    [{ namingSkippedCount: 1 }, ['sync.skipped.hintNaming']],
    [{ skippedCount: 1, sharedNameSkippedCount: 1 }, ['sync.skipped.hintSharedName']],
    [
      {
        skippedCount: 3,
        namingSkippedCount: 1,
        items: [{ skill: '(skill selection)', action: 'skip' }],
      },
      ['sync.skipped.hintNaming', 'sync.skipped.hintSelection'],
    ],
  ])('explains %o with %s', (counts, key) => {
    expect(skippedHintKeys({ target: 'codex', items: [], ...counts })).toEqual(key);
  });
});

// The matrix reports both as 'na'; only a symlinked folder carries the skill (issue #925).
describe('receivesSkill', () => {
  it.each([
    ['symlink mode — filters not applicable', 'sync_matrix.symlink_filters_not_applicable', true],
    ['skills off for this target', undefined, false],
  ])('reads %s as %s → %s', (reason, reasonCode, expected) => {
    expect(
      receivesSkill({ skill: 'pdf', target: 'copilot', status: 'na', reason, reasonCode }),
    ).toBe(expected);
  });
});

describe('listingRows', () => {
  const change = (action: ListingChange['action']): ListingChange => ({
    targets: ['codex'],
    file: '/home/me/.codex/config.toml',
    key: 'skills.max_context_tokens',
    action,
    value: '3000',
  });

  it('keeps the keys a sync changes and drops the ones already in place', () => {
    const rows = listingRows({
      applied: true,
      changes: [change('add'), change('update'), change('remove'), change('unchanged')],
    });
    expect(rows.map((r) => r.action)).toEqual(['add', 'update', 'remove']);
  });

  it('has no rows without settings', () => {
    expect(listingRows(undefined)).toEqual([]);
  });
});

describe('listingFailure', () => {
  const failure = (data: unknown) => new ApiError(500, 'x', { code: 'internal', data });

  it('returns the full result and the reason of a sync whose listing key was not written', () => {
    const data = { listing_error: 'not a regular file', results: [{ target: 'codex' }] };
    expect(listingFailure(failure(data))).toEqual({ resources: data, error: 'not a regular file' });
  });

  it.each([
    ['another failed sync', failure(undefined)],
    ['no results to show', failure({ listing_error: 'x' })],
    ['a plain error', new Error('disk full')],
  ])('is null for %s', (_, err) => {
    expect(listingFailure(err)).toBeNull();
  });
});

describe('projectLabels', () => {
  const managed = [{ root: '~/code/site', path: '/home/me/code/site', name: 'web' }];

  it("names a managed project's root, written either way, by the project's name", () => {
    const labels = projectLabels(
      ['~/code/site', '/home/me/code/site/'],
      [{ ...managed[0], root: '/home/me/code/site' }],
    );
    expect([...labels.values()]).toEqual(['web', 'web']);
  });

  it('names another root by its folder, with parent folders while names would clash', () => {
    const labels = projectLabels(
      ['~/a/blog', '/home/me/a/blog/', '/client-a/web', '/client-b/web', '/x/web'],
      managed,
    );
    expect([...labels.values()]).toEqual(['blog', 'blog', 'client-a/web', 'client-b/web', 'x/web']);
  });
});
