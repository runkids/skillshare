import { describe, expect, it } from 'vitest';
import type { HookCandidate, HookEntry } from '../../api/hooks';
import { eventsText, keepFile } from './hooksCompare';

const item = (command: string) => ({ hooks: [{ type: 'command', command }] });
const entry = (commands: string[]): HookEntry => ({
  description: 'Guard',
  bindings: { claude: { events: { PreToolUse: commands.map(item) } } },
});
const found = (command: string): HookCandidate => ({
  name: 'claude-pretooluse',
  entry: entry([command]),
  problems: [],
  warnings: [],
});

describe('keepFile', () => {
  it('takes the command the file holds and keeps the rest of the entry', () => {
    expect(keepFile(entry(['guard']), 'claude', [found('guard -x')], ['guard -x'])).toEqual(
      entry(['guard -x']),
    );
  });

  it('refuses when replacing the event would drop a command that is in place', () => {
    expect(
      keepFile(entry(['guard', 'lint']), 'claude', [found('guard -x')], ['guard -x']),
    ).toBeUndefined();
  });
});

describe('eventsText', () => {
  it('shows only the named events, and the whole text when it cannot', () => {
    const file = JSON.stringify({ model: 'x', hooks: { Stop: [], PreToolUse: [] } });
    expect(eventsText(file, ['Stop'])).toBe(JSON.stringify({ hooks: { Stop: [] } }, null, 2));
    expect(eventsText('[section]', ['Stop'])).toBe('[section]');
  });
});
