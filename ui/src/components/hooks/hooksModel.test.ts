import { describe, expect, it } from 'vitest';
import type { HookChange, HookEntry, HookInventory, NativeHook, NativeList } from '../../api/hooks';
import type { HookCatalog } from './hookCatalog';
import { colEvent, eventSlot, matcherTool } from './hookMoments';
import { hooksModel, missingFiles, sumRuns } from './hooksModel';

const ev = (name: string, matcher = false) => ({ name, description: '', matcher });
const catalog: HookCatalog = {
  claude: {
    timeoutUnit: 'seconds',
    events: [ev('PreToolUse', true), ev('PostToolUse', true), ev('Stop'), ev('Notification')],
  },
  copilot: {
    timeoutUnit: 'seconds',
    events: [ev('preToolUse', true), ev('agentStop')],
    aliases: ['PreToolUse'],
  },
  antigravity: { timeoutUnit: 'seconds', events: [ev('PreToolUse', true)] },
};
const on = (event: string, command: string, matcher?: string): HookEntry['bindings'][string] => ({
  events: { [event]: [{ ...(matcher && { matcher }), hooks: [{ type: 'command', command }] }] },
});
const change = (c: Partial<HookChange>): HookChange => ({
  target: 'claude',
  path: '/h/settings.json',
  name: 'fmt',
  action: 'unchanged',
  ...c,
});
const inventory = (over: {
  entries?: Record<string, HookEntry>;
  projects?: Record<string, { entries: Record<string, HookEntry> }>;
  changes?: HookChange[];
  problems?: HookInventory['source']['problems'];
  unmanaged?: HookInventory['unmanaged'];
  plan?: null;
}) =>
  ({
    source: {
      path: '',
      configPath: '',
      entries: over.entries ?? {},
      projects: over.projects,
      problems: over.problems,
    },
    targets: [
      { name: 'claude', kind: 'command' },
      { name: 'claude-work', kind: 'command', agent: 'claude' },
      { name: 'copilot', kind: 'command' },
      { name: 'pi', kind: 'code' },
      { name: 'git', kind: 'git' },
    ],
    paths: { claude: '/h/settings.json', pi: '/h/pi/fmt.ts' },
    plan: over.plan === null ? null : { blocked: false, changes: over.changes ?? [] },
    previewError: '',
    backups: [],
    unmanaged: over.unmanaged ?? [],
  }) as unknown as HookInventory;
const row = (r: Partial<NativeHook>): NativeHook => ({
  id: 'n1',
  target: 'claude',
  path: '/h/settings.json',
  event: 'PostToolUse',
  commands: ['sh /h/fmt/run.sh'],
  group: 'hook::fmt',
  ...r,
});
const native = (hooks: NativeHook[], recorded = true): NativeList => ({
  hooks,
  recorded,
  modified: {},
});
const fmt = { bindings: { claude: on('PostToolUse', 'sh {files}/run.sh', 'Edit|Write') } };

describe('hooksModel', () => {
  it('shows what the file really runs for a hook that is in place', () => {
    const m = hooksModel(
      inventory({ entries: { fmt }, changes: [change({})] }),
      native([row({ entry: 'fmt', matcher: 'Edit|Write' })]),
      catalog,
    );
    expect(m.owners).toHaveLength(1);
    expect(m.hooks[0]).toMatchObject({
      command: 'sh /h/fmt/run.sh',
      state: 'live',
      slot: 'post',
      matcher: 'Edit|Write',
    });
  });

  it('shows what sync would write for one that is not', () => {
    const m = hooksModel(
      inventory({ entries: { fmt }, changes: [change({ action: 'update' })] }),
      native([row({ entry: 'fmt' })]),
      catalog,
    );
    expect(m.hooks.map((h) => [h.command, h.state])).toEqual([['sh {files}/run.sh', 'wait']]);
  });

  it('names the file with the code of a Pi Roam hook, not the first of its folder', () => {
    const at = (path: string) => change({ target: 'pi-roam', name: 'guard', action: 'add', path });
    const data = inventory({
      entries: { guard: { bindings: { 'pi-roam': { code: 'x' } } } },
      changes: [at('/h/guard/plugin.json'), at('/h/guard/plugin.ts'), at('/h/guard/worker.ts')],
    });
    const [hook] = hooksModel(data, undefined, catalog).owners[0].hooks;
    expect([hook.path, hook.event]).toEqual(['/h/guard/worker.ts', 'worker.ts']);
  });

  it('keeps a hook sync refuses apart from one that waits', () => {
    const m = hooksModel(
      inventory({
        entries: { fmt },
        changes: [],
        problems: [{ name: 'fmt', message: 'shape' }],
      }),
      native([]),
      catalog,
    );
    expect(m.owners[0].problem?.message).toBe('shape');
    expect(m.hooks[0].state).toBe('held');
  });

  it('counts a hook the file already holds as running while sync only records it', () => {
    const data = inventory({ entries: { fmt }, changes: [change({ action: 'adopt' })] });
    expect(hooksModel(data, native([]), catalog).owners[0].hooks[0].state).toBe('live');
  });

  it('marks what the source no longer holds as leaving', () => {
    const m = hooksModel(
      inventory({ entries: {}, changes: [change({ action: 'remove' })] }),
      native([row({ entry: 'fmt' })]),
      catalog,
    );
    expect(m.owners[0]).toMatchObject({ name: 'fmt', mine: true });
    expect(m.hooks[0].state).toBe('leaving');
  });

  it('marks a target the entry no longer names as leaving', () => {
    const m = hooksModel(
      inventory({
        entries: { fmt: { bindings: { copilot: on('agentStop', 'x') } } },
        changes: [change({ action: 'remove' }), change({ target: 'copilot' })],
      }),
      native([row({ entry: 'fmt' })]),
      catalog,
    );
    expect(m.hooks.map((h) => [h.key, h.state])).toEqual([
      ['claude', 'leaving'],
      ['copilot', 'live'],
    ]);
  });

  it('reads the files without a plan', () => {
    const m = hooksModel(
      inventory({ entries: { fmt }, plan: null }),
      native([row({ entry: 'fmt' })]),
      catalog,
    );
    expect(m.hooks[0].state).toBe('live');
  });

  it('keeps an account apart from its Agent', () => {
    const m = hooksModel(
      inventory({
        entries: { fmt: { bindings: { 'claude-work': on('Stop', 'x') } } },
        changes: [change({ target: 'claude-work', action: 'add' })],
      }),
      native([]),
      catalog,
    );
    expect(m.hooks[0]).toMatchObject({ key: 'claude-work', agent: 'claude', slot: 'stop' });
  });

  it('groups foreign hooks by the program that wrote them, in one scope', () => {
    const foreign = (over: Partial<NativeHook>) =>
      row({ program: 'watcher', rule: { command: 'watcher *' }, commands: ['watcher x'], ...over });
    const m = hooksModel(
      inventory({}),
      native([
        foreign({ id: 'a', group: 'program::watcher', event: 'Stop' }),
        foreign({ id: 'b', group: 'program::watcher', event: 'PreToolUse', new: true }),
        foreign({ id: 'c', group: 'program:/w:watcher', project: '/w' }),
      ]),
      catalog,
    );
    expect(m.owners.map((o) => [o.name, o.mine, o.project, o.hooks.length])).toEqual([
      ['watcher', false, undefined, 2],
      ['watcher', false, '/w', 1],
    ]);
    expect(m.hooks.filter((h) => h.fresh).map((h) => h.id)).toEqual(['b']);
  });

  it('counts nothing as new before the first record', () => {
    const m = hooksModel(
      inventory({}),
      native([row({ group: 'program::x', program: 'x', new: true })], false),
      catalog,
    );
    expect(m.hooks[0].fresh).toBe(false);
  });

  it('shows a blocked hook as leaving until sync takes it out', () => {
    const blocked = { command: 'watcher *' };
    const m = hooksModel(
      inventory({}),
      native([row({ group: 'program::watcher', program: 'watcher', blocked })]),
      catalog,
    );
    expect(m.owners[0].blocked).toEqual([blocked]);
    expect(m.hooks[0].state).toBe('leaving');
  });

  it('names a program by every rule its hooks need, and calls it blocked once all are', () => {
    const rules = [{ command: '*/guard' }, { command: '*/guard *' }];
    const rows = rules.map((rule, i) =>
      row({ id: `h${i}`, group: 'program::guard', program: 'guard', rule }),
    );
    const owner = hooksModel(inventory({}), native(rows), catalog).owners[0];
    expect(owner.rules).toEqual(rules);
    const one = rows.map((r, i) => (i ? r : { ...r, blocked: rules[0], hidden: rules[0] }));
    const partly = hooksModel(inventory({}), native(one), catalog);
    expect([partly.owners[0].blocked, partly.owners[0].hidden]).toEqual([undefined, undefined]);
    expect(partly.hooks.map((h) => h.state).sort()).toEqual(['leaving', 'live']);
  });

  it('holds a blocked hook that sync cannot take out of a linked file', () => {
    const data = inventory({
      changes: [
        change({ name: '', action: 'inactive', blocked: { command: 'x' }, message: 'why' }),
      ],
    });
    const blocked = native([row({ blocked: { command: 'x' } })]);
    const hook = hooksModel(data, blocked, catalog).hooks[0];
    expect([hook.state, hook.reason]).toEqual(['held', 'why']);
  });

  it("leaves another Skillshare config's hooks as they are", () => {
    const m = hooksModel(
      inventory({}),
      native([row({ entry: 'fmt', other: true, group: 'other::fmt' })]),
      catalog,
    );
    expect(m.owners[0]).toMatchObject({ mine: false, other: true });
    expect(m.hooks[0].state).toBe('live');
  });

  it("lists the user's own Git hooks", () => {
    const m = hooksModel(
      inventory({
        unmanaged: [
          {
            target: 'git',
            path: '/h/.gitconfig',
            names: ['lint'],
            git: { lint: { command: 'make lint', events: ['pre-push', 'pre-commit'] } },
            importable: false,
          },
        ],
      }),
      native([]),
      catalog,
    );
    expect(m.hooks.map((h) => [h.slot, h.path, h.event, h.command])).toEqual([
      ['git', '/h/.gitconfig', 'pre-push', 'make lint'],
      ['git', '/h/.gitconfig', 'pre-commit', 'make lint'],
    ]);
  });

  it('puts a project apart from a global hook of the same name', () => {
    const m = hooksModel(
      inventory({
        entries: { fmt },
        projects: { '/w': { entries: { fmt } } },
        changes: [change({}), change({ root: '/w', action: 'add' })],
      }),
      native([row({ entry: 'fmt' })]),
      catalog,
    );
    expect(m.owners.map((o) => [o.project, o.hooks[0].state])).toEqual([
      [undefined, 'live'],
      ['/w', 'wait'],
    ]);
  });

  it('names a script that is gone once', () => {
    const files = [{ path: '/gone.sh', missing: true }];
    const m = hooksModel(
      inventory({}),
      native([
        row({ id: 'a', group: 'program::x', files }),
        row({ id: 'b', group: 'program::x', files }),
      ]),
      catalog,
    );
    expect(missingFiles(m.hooks)).toEqual(['/gone.sh']);
  });

  it('adds up runs, and tells no record from zero', () => {
    const m = hooksModel(inventory({}), native([row({ id: 'a', group: 'program::x' })]), catalog);
    const runs = { dates: ['1', '2'], hooks: { a: { days: [2, 3], p50: 5, p95: 9 } }, groups: {} };
    expect(sumRuns(m.hooks, runs)).toEqual({ days: [2, 3], p50: 5, p95: 9 });
    expect(sumRuns(m.hooks, { ...runs, hooks: {} })).toBeUndefined();
  });
});

describe("a command's own condition", () => {
  const list = [{ matcher: 'Bash', hooks: [{ command: 'guard', if: 'Bash(git *)' }] }];

  it('comes from the source while the hook waits', () => {
    const guard = { bindings: { claude: { events: { PreToolUse: list } } } };
    const m = hooksModel(inventory({ entries: { guard } }), native([]), catalog);
    expect(m.hooks[0].cond).toBe('Bash(git *)');
  });

  it('comes from the file, only for an Agent that reads it', () => {
    const of = (target: string) =>
      hooksModel(inventory({}), native([row({ target, condition: 'Bash(git *)' })]), catalog)
        .hooks[0].cond;
    expect([of('claude'), of('codex')]).toEqual(['Bash(git *)', undefined]);
  });
});

describe('hookMoments', () => {
  it("finds an event's place, its other spellings included", () => {
    expect(eventSlot(catalog, 'claude', 'Notification')).toBe('other');
    expect(eventSlot(catalog, 'copilot', 'PreToolUse')).toBe('pre');
    expect(colEvent(catalog, 'copilot', 'stop')).toBe('agentStop');
    expect(colEvent(catalog, 'antigravity', 'stop')).toBe('');
  });

  it('reads the tool a matcher waits for', () => {
    expect(matcherTool('Write|Edit')).toBe('edit');
    expect(matcherTool('^run_shell_command$')).toBe('run');
    expect(matcherTool('Bash|Edit')).toBeUndefined();
    expect(matcherTool('mcp__github')).toBeUndefined();
  });
});

describe('a conflicting hook changed by hand', () => {
  const guard = { bindings: { claude: on('PreToolUse', 'guard-push', 'Bash') } };
  const changes = [change({ name: 'guard', action: 'conflict' })];
  const theirs = (over: Partial<NativeHook>) =>
    row({
      id: 'theirs',
      group: 'program::guard-push',
      event: 'PreToolUse',
      matcher: 'Bash',
      commands: ['guard-push --allow-lease'],
      ...over,
    });

  it('shows the file element with the hook, not as another program', () => {
    const m = hooksModel(inventory({ entries: { guard }, changes }), native([theirs({})]), catalog);
    expect(m.owners.map((o) => o.name)).toEqual(['guard']);
    expect(m.owners[0].conflicting.map((h) => h.command)).toEqual(['guard-push --allow-lease']);
  });

  it('counts as running, with the runs of what the file holds', () => {
    const m = hooksModel(inventory({ entries: { guard }, changes }), native([theirs({})]), catalog);
    expect(m.owners[0].hooks.map((h) => [h.id, h.state])).toEqual([['theirs', 'live']]);
  });

  it.each([
    ['bash -c "guard-push"', 'bash -c "my-own-audit"', 'Bash'],
    ['python3 -m guard', 'python3 -m mine', 'Bash'],
    ['make guard', 'make mine', 'Bash'],
    ['npx guard', 'npx mine', 'Bash'],
    ['guard-push', 'guard-push --mine', 'Edit'],
    ['guard-push', 'my-own-audit', 'Bash'],
    ['npm run format', 'npm run test', 'Bash'],
    ['docker run --rm fmt', 'docker run --rm audit', 'Bash'],
    ['cd web && npm test', 'cd web && git push', 'Bash'],
    ['timeout 5 make a', 'timeout 60 git push', 'Bash'],
    ['sh {files}/check.sh', 'sh ~/mine/check.sh', 'Bash'],
    ['sh ~/bin/run.sh fmt', 'sh ~/bin/run.sh audit', 'Bash'],
  ])('does not take a hook of the user: %s is not %s', (ours, own, matcher) => {
    const m = hooksModel(
      inventory({
        entries: { guard: { bindings: { claude: on('PreToolUse', ours, 'Bash') } } },
        changes,
      }),
      native([theirs({ commands: [own], matcher })]),
      catalog,
    );
    expect(m.owners[0].conflicting).toEqual([]);
  });

  it.each([
    ['npx guard', 'npx guard --soft', 'Bash'],
    ['sh {files}/guard.sh', "bash '/h/hooks/skillshare/guard/guard.sh' soft", 'Edit'],
    ['say "done"', 'say "done"', 'Bash'],
    ['make guard', 'make -s guard', 'Bash'],
    ['guard-push --strict', 'guard-push --soft', 'Bash'],
  ])('finds its own hook after an edit: %s became %s', (ours, own, matcher) => {
    const m = hooksModel(
      inventory({
        entries: { guard: { bindings: { claude: on('PreToolUse', ours, 'Bash') } } },
        changes,
      }),
      native([theirs({ commands: [own], matcher })]),
      catalog,
    );
    expect(m.owners[0].conflicting).toHaveLength(1);
  });

  it('keeps a second command of the hook waiting when the file holds only the first', () => {
    const list = [
      { matcher: 'Bash', hooks: ['guard-push', 'log-push'].map((command) => ({ command })) },
    ];
    const two = { bindings: { claude: { events: { PreToolUse: list } } } } as HookEntry;
    const m = hooksModel(
      inventory({ entries: { guard: two }, changes }),
      native([theirs({})]),
      catalog,
    );
    expect(m.owners[0].hooks.map((h) => [h.command, h.id === 'theirs'])).toEqual([
      ['guard-push', true],
      ['log-push', false],
    ]);
  });

  it('leaves the same program at another moment alone', () => {
    const m = hooksModel(
      inventory({ entries: { guard }, changes }),
      native([theirs({ event: 'PostToolUse' })]),
      catalog,
    );
    expect(m.owners[0].conflicting).toEqual([]);
    expect(m.owners).toHaveLength(2);
  });
});
