import { describe, expect, it } from 'vitest';
import type { HookCatalog } from './hookCatalog';
import { momentEvents, runsOf } from './hookTimeline';

const ev = (name: string) => ({ name, description: '', matcher: true });
const catalog: HookCatalog = {
  claude: {
    timeoutUnit: 'seconds',
    events: [ev('PreToolUse'), ev('PostToolUse'), ev('PostToolUseFailure')],
  },
  gemini: { timeoutUnit: 'milliseconds', events: [ev('BeforeTool')] },
  cursor: { timeoutUnit: 'seconds', events: [ev('preToolUse'), ev('beforeShellExecution')] },
  antigravity: { timeoutUnit: 'seconds', events: [ev('SessionStart')] },
};

describe('momentEvents', () => {
  it("gives each target's own name for the same moment", () => {
    expect(momentEvents(catalog, 'gemini', 'PreToolUse')).toEqual(['BeforeTool']);
  });

  it('is empty where the target has no such event', () => {
    expect(momentEvents(catalog, 'gemini', 'Stop')).toEqual([]);
  });

  it('finds a moment by its own name where the equivalents table leaves the target out', () => {
    expect(momentEvents(catalog, 'antigravity', 'SessionStart')).toEqual(['SessionStart']);
  });

  it("keeps narrower tool events at the tool's moment, after the general one", () => {
    expect(momentEvents(catalog, 'cursor', 'PreToolUse')).toEqual([
      'preToolUse',
      'beforeShellExecution',
    ]);
  });

  it("puts a failed call's event at the moment after a tool", () => {
    expect(momentEvents(catalog, 'claude', 'PostToolUse')).toEqual([
      'PostToolUse',
      'PostToolUseFailure',
    ]);
  });
});

describe('runsOf', () => {
  it('reads matcher groups, flat handlers and shapes it does not know', () => {
    const group = [{ matcher: 'Bash', hooks: [{ type: 'command', command: 'a' }] }];
    expect(runsOf(group)).toEqual([{ matcher: 'Bash', cond: '', command: 'a', timeout: '' }]);
    expect(runsOf([{ bash: 'b', timeoutSec: 5 }])).toEqual([
      { matcher: '', cond: '', command: 'b', timeout: '5' },
    ]);
    expect(runsOf('odd')).toEqual([{ matcher: '', cond: '', command: '', timeout: '' }]);
  });

  it('shows a program and its arguments as the command', () => {
    expect(runsOf([{ exec: 'node', args: ['hook.js'] }])[0].command).toBe('node hook.js');
  });
});
