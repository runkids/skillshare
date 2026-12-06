import { describe, expect, it } from 'vitest';
import { markWords, parseRunDiff } from './runDiff';

describe('parseRunDiff', () => {
  it('reads each run change and keeps changed fields without values apart', () => {
    expect(parseRunDiff(['changed: args, env', 'args: a==1 https://x → a==2 https://x'])).toEqual({
      changes: [{ field: 'args', before: 'a==1 https://x', after: 'a==2 https://x' }],
      also: ['env'],
      other: [],
    });
  });

  it('shows only the new value when the old one is not the plugin’s', () => {
    expect(parseRunDiff(['command: now uvx', 'args: now a → b']).changes).toEqual([
      { field: 'command', after: 'uvx' },
      { field: 'args', after: 'a → b' },
    ]);
  });
});

describe('markWords', () => {
  it('marks only the words between the common start and end', () => {
    expect(markWords('a==1 https://x', 'a==2 https://x')).toEqual([
      { text: 'a==1', changed: true },
      { text: 'https://x', changed: false },
    ]);
  });
});
