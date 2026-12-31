import { describe, expect, it } from 'vitest';
import type { HookEntry } from '../../api/hooks';
import type { HookCatalog } from './hookCatalog';
import { shareRows, wireBinding } from './hooksBoardData';

const ev = (name: string, matcher = false) => ({ name, description: '', matcher });
const catalog: HookCatalog = {
  claude: { timeoutUnit: 'seconds', events: [ev('PostToolUse', true), ev('PreCompact')] },
  gemini: { timeoutUnit: 'milliseconds', events: [ev('AfterTool', true)] },
};
const entry = (event: string, handler: object, matcher?: string): HookEntry => ({
  bindings: {
    claude: { events: { [event]: [{ ...(matcher && { matcher }), hooks: [handler] }] } },
  },
});
const command = { type: 'command', command: './fmt.sh' };

describe('wireBinding', () => {
  it('copies to another Agent in its own event, tool names and timeout unit', () => {
    const out = wireBinding(
      catalog,
      entry('PostToolUse', { ...command, timeout: 30 }, 'Edit|Write'),
      {},
      'gemini',
    );
    expect(out?.events).toEqual({
      AfterTool: [
        {
          matcher: '^(write_file|replace)$',
          hooks: [{ type: 'command', command: './fmt.sh', timeout: 30000 }],
        },
      ],
    });
  });

  it('refuses when the other Agent has no such moment', () => {
    expect(wireBinding(catalog, entry('PreCompact', command), {}, 'gemini')).toBeUndefined();
  });

  it('refuses when a field would be dropped', () => {
    const e = entry('PostToolUse', { ...command, statusMessage: 'Formatting' });
    expect(wireBinding(catalog, e, {}, 'gemini')).toBeUndefined();
  });
});

describe('shareRows', () => {
  it('leaves groups that fit alone', () => {
    expect(shareRows([6, 8], 14)).toEqual([6, 8]);
  });

  it('gives a large group what a small one does not need', () => {
    expect(shareRows([4, 60], 14)).toEqual([4, 10]);
    expect(shareRows([60, 4], 14)).toEqual([10, 4]);
  });

  it('splits the rows between two large groups', () => {
    expect(shareRows([40, 60], 14)).toEqual([7, 7]);
  });

  it('keeps room for a hook and the row below it on a very low canvas', () => {
    expect(shareRows([40, 60], 2)).toEqual([3, 3]);
  });
});
