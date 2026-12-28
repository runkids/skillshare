import { describe, expect, it } from 'vitest';
import type { HookEntry, HookInventory } from '../../api/hooks';
import type { HookCatalog } from './hookCatalog';
import {
  MOMENTS,
  cellHooks,
  hookTimeline,
  pillFate,
  pillOnly,
  playStep,
  runsOf,
} from './hookTimeline';

const ev = (name: string, matcher = false) => ({ name, description: `${name} happens`, matcher });
const catalog: HookCatalog = {
  claude: {
    timeoutUnit: 'seconds',
    events: [
      ev('SessionStart'),
      ev('UserPromptSubmit'),
      ev('PreToolUse', true),
      ev('PostToolUse', true),
      ev('Stop'),
      ev('PreCompact'),
      ev('SessionEnd'),
      ev('Notification'),
      ev('PostToolUseFailure', true),
    ],
  },
  gemini: {
    timeoutUnit: 'milliseconds',
    events: [ev('SessionStart'), ev('BeforeAgent'), ev('BeforeTool', true), ev('AfterTool', true)],
  },
  cursor: {
    timeoutUnit: 'seconds',
    events: [ev('preToolUse', true), ev('beforeShellExecution', true), ev('stop')],
  },
  antigravity: { timeoutUnit: 'seconds', events: [ev('SessionStart'), ev('PreToolUse', true)] },
  muse: { timeoutUnit: 'seconds', events: [ev('PreToolUse', true)] },
};
const group = (command: string, matcher?: string) => [
  { ...(matcher && { matcher }), hooks: [{ type: 'command', command }] },
];
const target = (name: string, kind = 'command', agent?: string) => ({ name, kind, agent });
const inventory = (entries: Record<string, HookEntry>, targets = ['claude', 'gemini', 'cursor']) =>
  ({
    source: { path: '', configPath: '', entries, problems: [] as { name: string }[] },
    targets: [
      ...targets.map((n) => target(n)),
      target('omp', 'code'),
      target('git', 'git'),
      target('antigravity'),
    ],
  }) as unknown as Pick<HookInventory, 'source' | 'targets'>;
const col = (m: (typeof MOMENTS)[number]) => MOMENTS.indexOf(m);

describe('hookTimeline', () => {
  it("puts a hook under each target's own name for the same moment", () => {
    const { lanes } = hookTimeline(
      inventory({
        guard: {
          bindings: {
            claude: { events: { PreToolUse: group('a', 'Bash') } },
            gemini: { events: { BeforeTool: group('a', 'run_shell_command') } },
          },
        },
      }),
      catalog,
    );
    expect(lanes.map((l) => [l.key, l.cells[col('PreToolUse')]?.[0].name])).toEqual([
      ['claude', 'PreToolUse'],
      ['gemini', 'BeforeTool'],
    ]);
    expect(lanes[1].cells[col('PreToolUse')]?.[0].pills[0].name).toBe('guard');
  });

  it('leaves a moment empty where the target has no such event', () => {
    const { lanes } = hookTimeline(
      inventory({ a: { bindings: { gemini: { events: { SessionStart: group('a') } } } } }),
      catalog,
    );
    expect(lanes[0].cells[col('Stop')]).toBeNull();
    expect(lanes[0].cells[col('SessionEnd')]).toBeNull();
  });

  it('finds a moment by its own name where the equivalents table leaves the target out', () => {
    const { lanes } = hookTimeline(
      inventory({ a: { bindings: { antigravity: { events: { SessionStart: group('a') } } } } }),
      catalog,
    );
    expect(lanes[0].cells[col('SessionStart')]?.[0].pills).toHaveLength(1);
  });

  it("keeps a target's narrower tool events at the tool's moment", () => {
    const { lanes } = hookTimeline(
      inventory({
        guard: { bindings: { cursor: { events: { beforeShellExecution: [{ command: 'a' }] } } } },
      }),
      catalog,
    );
    const cell = lanes[0].cells[col('PreToolUse')]!;
    expect(cell.map((e) => [e.name, e.pills.length])).toEqual([
      ['preToolUse', 0],
      ['beforeShellExecution', 1],
    ]);
  });

  it('keeps a hook on an event that is none of the moments', () => {
    const { lanes } = hookTimeline(
      inventory({
        ping: { bindings: { claude: { events: { Notification: group('a'), Odd: 'x' } } } },
      }),
      catalog,
    );
    expect(lanes[0].other.map((e) => e.name)).toEqual(['Notification', 'Odd']);
    expect(lanes[0].hooks).toEqual(['ping']);
  });

  it('sets code and Git targets beside the line and lists command targets with no hook', () => {
    const timeline = hookTimeline(
      inventory({
        greet: { enabled: false, bindings: { omp: { code: 'x' } } },
        check: { bindings: { git: { commands: {} }, claude: { events: { Stop: group('a') } } } },
      }),
      catalog,
    );
    expect(timeline.off).toEqual([
      {
        key: 'omp',
        agent: 'omp',
        kind: 'code',
        hooks: [{ name: 'greet', off: true, broken: false }],
      },
      {
        key: 'git',
        agent: 'git',
        kind: 'git',
        hooks: [{ name: 'check', off: false, broken: false }],
      },
    ]);
    expect(timeline.unused).toEqual(['gemini', 'cursor', 'antigravity']);
  });

  it('puts an event written in another case under its own name, as the target reads it', () => {
    const { lanes } = hookTimeline(
      inventory({ a: { bindings: { claude: { events: { preToolUse: group('a') } } } } }),
      catalog,
    );
    expect(lanes[0].cells[col('PreToolUse')]?.[0].pills).toEqual([]);
    expect(lanes[0].other.map((e) => e.name)).toEqual(['preToolUse']);
  });

  it("puts a failed call's event at the moment after a tool", () => {
    const { lanes } = hookTimeline(
      inventory({ a: { bindings: { claude: { events: { PostToolUseFailure: group('a') } } } } }),
      catalog,
    );
    expect(lanes[0].cells[col('PostToolUse')]?.map((e) => e.name)).toEqual([
      'PostToolUse',
      'PostToolUseFailure',
    ]);
    expect(lanes[0].other).toEqual([]);
    expect(lanes[0].rest.map((e) => e.name)).toEqual(['Notification']);
  });

  it('keeps a hook that is bound to no target, and a key that is no target any more', () => {
    const { off, lanes } = hookTimeline(
      inventory({
        kept: { bindings: {} },
        left: { bindings: { 'codex-2': { events: { Stop: group('a') } } } },
      }),
      catalog,
    );
    expect(lanes).toEqual([]);
    expect(off.map((l) => [l.kind, l.key, l.hooks.map((h) => h.name)])).toEqual([
      ['gone', 'codex-2', ['left']],
      ['none', '', ['kept']],
    ]);
  });

  it('reads the old factory key as droid and keeps the lanes in target order', () => {
    const data = inventory({
      a: {
        bindings: {
          gemini: { events: { SessionStart: group('a') } },
          factory: { events: { SessionStart: group('a') } },
          claude: { events: { Stop: group('a') } },
        },
      },
    });
    data.targets.push(target('droid'));
    const { lanes } = hookTimeline(data, { ...catalog, droid: catalog.antigravity });
    expect(lanes.map((l) => [l.key, l.timeoutUnit])).toEqual([
      ['claude', 'seconds'],
      ['gemini', 'milliseconds'],
      ['droid', 'seconds'],
    ]);
    expect(lanes[2].cells[col('SessionStart')]?.[0].pills).toHaveLength(1);
  });

  it("gives one account of a target its own lane on that target's events", () => {
    const data = inventory({ a: { bindings: { work: { events: { Stop: group('a') } } } } });
    data.targets.push(target('work', 'command', 'claude'));
    const { lanes } = hookTimeline(data, catalog);
    expect(lanes.map((l) => [l.key, l.agent])).toEqual([['work', 'claude']]);
    expect(lanes[0].cells[col('Stop')]?.[0].pills).toHaveLength(1);
  });
});

describe('runsOf', () => {
  it('reads matcher groups, flat handlers and shapes it does not know', () => {
    expect(runsOf(group('a', 'Bash'))).toEqual([
      { matcher: 'Bash', cond: '', command: 'a', timeout: '' },
    ]);
    expect(runsOf([{ bash: 'b', timeoutSec: 5 }])).toEqual([
      { matcher: '', cond: '', command: 'b', timeout: '5' },
    ]);
    expect(runsOf('odd')).toEqual([{ matcher: '', cond: '', command: '', timeout: '' }]);
  });
});

describe('pillFate', () => {
  const pill = (
    events: Record<string, unknown>,
    agent = 'claude',
    more: Partial<HookEntry> = {},
  ) => {
    const data = inventory({ a: { ...more, bindings: { [agent]: { events } } } });
    const lane = hookTimeline(data, catalog).lanes[0];
    return [...lane.cells.flatMap((c) => c ?? []), ...lane.other].flatMap((e) => e.pills)[0];
  };

  it('runs every time without a matcher, and with one that matches everything', () => {
    expect(pillFate(pill({ PreToolUse: group('a') }))).toBe('always');
    expect(pillFate(pill({ PreToolUse: group('a', '*') }))).toBe('always');
    expect(pillFate(pill({ PreToolUse: group('a', ' .* ') }))).toBe('always');
  });

  it('waits for its matcher only when every command it runs there has one', () => {
    const narrowed = pill({ PreToolUse: [...group('a', 'Bash'), ...group('b', 'Edit')] });
    expect([pillFate(narrowed), pillOnly(narrowed)]).toEqual(['some', ['Bash', 'Edit']]);
    const mixed = pill({ PreToolUse: [...group('a', 'Bash'), ...group('b')] });
    expect([pillFate(mixed), pillOnly(mixed)]).toEqual(['always', []]);
  });

  it('runs for some calls only on an event one kind of tool fires', () => {
    const shell = pill({ beforeShellExecution: [{ command: 'a' }] }, 'cursor');
    expect([pillFate(shell), pillOnly(shell)]).toEqual(['some', ['beforeShellExecution']]);
  });

  it('ignores a matcher on an event that takes none', () => {
    expect(pillFate(pill({ SessionStart: group('a', 'startup') }))).toBe('always');
  });

  it('does not run while it is disabled or needs a fix', () => {
    expect(pillFate(pill({ Stop: group('a') }, 'claude', { enabled: false }))).toBe('off');
    const data = inventory({ a: { bindings: { claude: { events: { Stop: group('a') } } } } });
    data.source.problems = [{ name: 'a', message: '' }];
    expect(pillFate(hookTimeline(data, catalog).lanes[0].cells[col('Stop')]![0].pills[0])).toBe(
      'off',
    );
  });

  it('runs for some calls only when its one command has a condition of its own', () => {
    const events = {
      PreToolUse: [{ hooks: [{ type: 'command', command: 'a', if: 'Bash(git *)' }] }],
    };
    const muse = pill(events, 'muse');
    expect([pillFate(muse), pillOnly(muse)]).toEqual(['some', ['Bash(git *)']]);
    expect(pillFate(pill(events, 'claude'))).toBe('some');
    // Only where the target is known to read the field.
    expect(pillFate(pill({ BeforeTool: events.PreToolUse }, 'gemini'))).toBe('always');
  });

  it("is not stopped by a project's problem with a hook of the same name", () => {
    const data = inventory({ a: { bindings: { claude: { events: { Stop: group('a') } } } } });
    data.source.problems = [{ name: 'a', project: '/work/app', message: '' }];
    expect(pillFate(hookTimeline(data, catalog).lanes[0].cells[col('Stop')]![0].pills[0])).toBe(
      'always',
    );
  });

  it('shows a hook that needs a fix as off beside the line too', () => {
    const data = inventory({ a: { bindings: { omp: { events: {} } } } });
    data.source.problems = [{ name: 'a', message: '' }];
    expect(hookTimeline(data, catalog).off[0].hooks).toEqual([
      { name: 'a', off: true, broken: true },
    ]);
  });
});

describe('a handler that names a program', () => {
  it('shows a program and its arguments as the command', () => {
    expect(runsOf([{ exec: 'node', args: ['hook.js'] }])[0].command).toBe('node hook.js');
  });
});

describe('aliases', () => {
  it("puts a spelling the target documents as an alias on the target's own event", () => {
    const withAlias: HookCatalog = {
      ...catalog,
      cursor: { ...catalog.cursor, aliases: ['PreToolUse'] },
    };
    const { lanes } = hookTimeline(
      inventory({
        a: { bindings: { cursor: { events: { PreToolUse: group('a'), Stop: group('b') } } } },
      }),
      withAlias,
    );
    expect([
      lanes[0].cells[col('PreToolUse')]![0].pills.map((p) => p.name),
      lanes[0].other.map((e) => e.name),
    ]).toEqual([['a'], ['Stop']]);
  });

  it('counts a hook written under an event and under its alias once, with the runs of both', () => {
    const { lanes } = hookTimeline(
      inventory({
        a: {
          bindings: {
            cursor: { events: { PreToolUse: group('a'), preToolUse: group('b', 'Shell') } },
          },
        },
      }),
      {
        ...catalog,
        cursor: {
          timeoutUnit: 'seconds',
          events: [{ name: 'preToolUse', description: '', matcher: true }],
          aliases: ['PreToolUse'],
        },
      },
    );
    const pills = lanes[0].cells[col('PreToolUse')]![0].pills;
    expect(pills.map((p) => [p.name, p.runs.length])).toEqual([['a', 2]]);
  });
});

describe('beside the line', () => {
  it('says which hook waits for a fix, apart from one that is turned off', () => {
    const data = inventory({
      a: { bindings: { omp: { events: {} } } },
      b: { enabled: false, bindings: { omp: { events: {} } } },
    });
    data.source.problems = [{ name: 'a', message: '' }] as never;
    expect(hookTimeline(data, catalog).off[0].hooks).toEqual([
      { name: 'a', off: true, broken: true },
      { name: 'b', off: true, broken: false },
    ]);
  });
});

describe('playStep', () => {
  const timeline = hookTimeline(
    inventory({
      log: { bindings: { claude: { events: { PreToolUse: group('a') } } } },
      guard: {
        bindings: {
          claude: { events: { PreToolUse: group('a', 'Bash') } },
          gemini: { events: { BeforeTool: group('a', 'run_shell_command') } },
        },
      },
      old: { enabled: false, bindings: { cursor: { events: { preToolUse: [{ command: 'a' }] } } } },
      hi: { bindings: { antigravity: { events: { SessionStart: group('a') } } } },
    }),
    catalog,
  );

  it('tells hooks that always run from those that run for some calls, and skips disabled ones', () => {
    expect(playStep(timeline.lanes, 'PreToolUse')).toEqual({
      runs: [{ name: 'log', lanes: ['claude'] }],
      some: [{ name: 'guard', lanes: ['claude', 'gemini'] }],
      empty: ['cursor', 'antigravity'],
      absent: [],
    });
  });

  it('names the targets that have no such moment', () => {
    expect(playStep(timeline.lanes, 'Stop').absent).toEqual(['gemini', 'antigravity']);
  });

  it('counts a hook on two events of one point once, by the one that always runs', () => {
    const { lanes } = hookTimeline(
      inventory({
        both: {
          bindings: {
            cursor: {
              events: { preToolUse: [{ command: 'a' }], beforeShellExecution: [{ command: 'a' }] },
            },
          },
        },
      }),
      catalog,
    );
    expect(cellHooks(lanes[0].cells[col('PreToolUse')]!)).toEqual([
      { name: 'both', off: false, broken: false, fate: 'always' },
    ]);
    expect(playStep(lanes, 'PreToolUse').runs).toEqual([{ name: 'both', lanes: ['cursor'] }]);
  });
});
