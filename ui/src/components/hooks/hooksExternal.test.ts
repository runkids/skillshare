import { describe, expect, it } from 'vitest';
import type { HookInventory } from '../../api/hooks';
import {
  commandRules,
  ruleMatchesRow,
  ruleProblem,
  scopeHooks,
  suggestRule,
  wildcard,
} from './hooksExternal';
import type { ImportRow } from './hooksImport';

const settingsRow = (...commands: string[]): ImportRow => ({
  id: 'claude:Stop',
  target: 'claude',
  adopt: true,
  candidate: {
    name: 'claude-stop',
    problems: [],
    warnings: [],
    entry: {
      bindings: {
        claude: {
          events: { Stop: [{ hooks: commands.map((command) => ({ type: 'command', command })) }] },
        },
      },
    },
  },
});

const fileRow = (source: string): ImportRow => ({
  id: `omp:${source}`,
  target: 'omp',
  adopt: true,
  candidate: { name: 'moshi', problems: [], warnings: [], source, entry: { bindings: {} } },
});

describe('wildcard', () => {
  it('matches the whole string, * spanning folders and spaces', () => {
    expect(wildcard('*/moshi-hook *', '/opt/moshi/bin/moshi-hook stop now')).toBe(true);
  });
  it('does not match a part of the string', () => {
    expect(wildcard('moshi-hook', '/opt/moshi-hook')).toBe(false);
  });
});

describe('suggestRule', () => {
  it('names the program in any folder, with any arguments', () => {
    expect(suggestRule(settingsRow('/opt/moshi/bin/moshi-hook stop'), 'claude')).toEqual({
      command: '*/moshi-hook *',
    });
  });
  it('keeps a bare program without arguments as it is', () => {
    expect(suggestRule(settingsRow('afplay'), 'claude')).toEqual({ command: 'afplay' });
  });
  it('keeps a quoted program with spaces whole', () => {
    const row = settingsRow('"/Users/me/My Tools/hook" stop');
    expect(suggestRule(row, 'claude')).toEqual({ command: '*/hook" *' });
    expect(ruleMatchesRow(suggestRule(row, 'claude'), row)).toBe(true);
  });
  it('names the file for a file-based Agent', () => {
    expect(suggestRule(fileRow('moshi-hooks.ts'), 'omp')).toEqual({ file: 'moshi-hooks.ts' });
  });
});

const groupsRow = (...groups: string[][]): ImportRow => ({
  ...settingsRow(),
  candidate: {
    ...settingsRow().candidate,
    entry: {
      bindings: {
        claude: {
          events: {
            Stop: groups.map((commands) => ({
              hooks: commands.map((command) => ({ type: 'command', command })),
            })),
          },
        },
      },
    },
  },
});

describe('ruleMatchesRow', () => {
  it('needs every command of a group to match', () => {
    const row = settingsRow('/opt/moshi/bin/moshi-hook stop', 'echo mine');
    expect(ruleMatchesRow({ command: '*/moshi-hook *' }, row)).toBe(false);
  });
  it('needs the commands a Muse handler runs on Windows and on failure to match too', () => {
    const row = settingsRow('/opt/moshi/bin/moshi-hook stop');
    const handler = (row.candidate.entry.bindings.claude.events as { Stop: { hooks: object[] }[] })
      .Stop[0].hooks;
    handler[0] = { ...handler[0], onFailure: { type: 'command', command: 'echo mine' } };
    expect(ruleMatchesRow({ command: '*/moshi-hook *' }, row)).toBe(false);
    handler[0] = { type: 'command', commandWindows: 'echo mine' };
    expect(ruleMatchesRow({ command: '*/moshi-hook *' }, row)).toBe(false);
  });
  it('offers each group’s program when an event mixes the user’s hooks with a tool’s', () => {
    const row = groupsRow(['~/bin/guard.sh'], ['/opt/moshi/bin/moshi-hook pre']);
    expect(commandRules(row).map((r) => r.rule)).toEqual([
      { command: '*/guard.sh' },
      { command: '*/moshi-hook *' },
    ]);
  });
  it('takes one group of an event, leaving the user’s own', () => {
    const row = groupsRow(['echo mine'], ['/opt/moshi/bin/moshi-hook stop']);
    expect(ruleMatchesRow(suggestRule(row, 'claude'), row)).toBe(true);
  });
  it('names an OpenCode package by its folder', () => {
    const row = {
      ...fileRow(''),
      candidate: { ...fileRow('').candidate, source: undefined, package: 'moshi-hooks-tui' },
    };
    expect(ruleMatchesRow(suggestRule(row, 'opencode'), row)).toBe(true);
  });
  it('takes an Antigravity block whole, as the server does', () => {
    const row: ImportRow = {
      id: 'antigravity:lint',
      target: 'antigravity',
      adopt: true,
      candidate: {
        name: 'lint',
        problems: [],
        warnings: [],
        source: 'lint',
        entry: {
          bindings: {
            antigravity: {
              events: {
                Stop: [{ command: 'tool stop' }],
                SessionStart: [{ command: 'echo mine' }],
              },
            },
          },
        },
      },
    };
    expect([ruleMatchesRow({ command: 'tool *' }, row), commandRules(row).length]).toEqual([
      false,
      0,
    ]);
  });
  it('matches a file rule against the file name', () => {
    expect(ruleMatchesRow({ file: 'moshi-hooks*' }, fileRow('moshi-hooks-tui'))).toBe(true);
  });
});

describe('ruleProblem', () => {
  it('refuses a rule that matches every hook', () => {
    expect(ruleProblem({ command: '**' })).toBe('hooks.external.matchesAll');
  });
  it('refuses a path in a file rule', () => {
    expect(ruleProblem({ file: 'a/b.ts' })).toBe('hooks.external.notAPath');
  });
});

describe('scopeHooks', () => {
  it('lists only the hooks of the scope the dialog shows, with their targets and commands', () => {
    const data = { source: { projects: { '/work/app': {} } } } as unknown as HookInventory;
    const list = [
      {
        target: 'claude',
        path: '/home/.claude/settings.json',
        names: ['Stop', 'Notification'],
        commands: { Stop: ['/opt/moshi/moshi-hook stop'] },
        importable: false,
      },
      {
        target: 'gemini',
        path: '/home/.gemini/settings.json',
        names: ['AfterAgent'],
        importable: false,
      },
      {
        target: 'claude',
        path: '/work/app/.claude/settings.json',
        names: ['Stop'],
        importable: false,
        project: '/work/app',
      },
    ];
    expect(scopeHooks(data, list)).toEqual([
      { target: 'claude', name: 'Stop', commands: ['/opt/moshi/moshi-hook stop'] },
      { target: 'claude', name: 'Notification', commands: [] },
      { target: 'gemini', name: 'AfterAgent', commands: [] },
    ]);
  });
});
